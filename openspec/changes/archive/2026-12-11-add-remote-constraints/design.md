# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. These facts of the current code and of the
pinned archive (0.11.0+oscal.1.2.3) shape the design:

1. `internal/constraint` builds the entries of the manifest once (`Entries`) and evaluates them
   through the `Evaluator` interface ([CEV-002]). The group `indexes` in `groups.go` builds one
   index for each `index-name`. It skips each `index-has-key` entry whose index has a `Partial`
   entry. The member `remote` is not read.
2. One entry of the pinned manifest has `remote`: the `index` entry
   `oscal-ssp-by-component-uuid-index` (index `by-component-uuid`, context
   `$['system-security-plan']`). Its link query is
   `$[0]['system-implementation']['leveraged-authorizations'][*]['links'][?@['rel'] == 'system-security-plan']`.
   The one `index-has-key` entry of that index is `oscal-by-component-uuid-index`, with the key
   field `$[0]['href']` and the prefix `#`.
3. `internal/reference` imports `internal/constraint` (for `KeyTargets`). Thus
   `internal/constraint` cannot import `internal/reference`.
4. `reference.DocumentLink(root, location, baseURI, fetch, parse)` resolves one document link
   ([REF-016]). It checks the base URI, checks that its table of document links selects the
   location, follows the `href`, reads the target through `fetch`, parses it with `parse`, and
   checks the root key. `oscal/v1` gives it `checkDocument`, so a target meets the schema and the
   manifest.
5. A `run` of `internal/constraint` counts the work of [CEV-007] and has the helpers
   `contextNodes`, `targetNodes` and `keysOf`. A failure of an entry with an empty `ID` is not
   recorded ([CEV-003]). `RunWith` with a negative failure budget truncates nothing.
6. The `Adapter` of `internal/conformance` has no method for `check-remote-constraints`, so the
   runner reports its 11 cases as not run. The case field `strict` is not read. The runner
   already builds a resolver from the `resolver` table and records the requests (`resolverFor`).
7. The reference evaluator of the contract store, `scripts/constraints-manifest.ts`
   (`evaluateRemote`), resolves each link once, in the order of locations, and filters the
   failures to the `index-has-key` entries of each index that has a `remote` entry.

## Goals / Non-Goals

**Goals:**

1. The steps of [CNS-027] to [CNS-030] run on `jsontree` trees in `internal/constraint`, with
   unit tests on trees from JSON text and a fake link resolution.
2. No change to the `Evaluator` interface, to the parse path, or to the result of `Parse`, `Valid`
   and `ValidateElement`.
3. The same target parse as `ResolveDocumentLink`.

**Non-Goals:**

1. A resolver that the binding offers ([REF-012] stays `not-implemented`).
2. A failure limit for this operation. Decision 7 gives the reason.
3. A cache of targets across calls. Each call keeps nothing.

## Decisions

### 1. Package layout and dependency direction

The change adds or edits these parts:

1. `internal/constraint/manifest.go`: the type `Remote` and the field `Entry.Remote` (decision 2),
   and the field `Entry.RemoteKeys` (decision 3).
2. `internal/constraint/groups.go`: the group `indexes` reads `RemoteKeys` (decision 3).
3. `internal/constraint/remote.go` (new): the type `ResolveLink` and the function `CheckRemote`
   (decision 4).
4. `oscal/v1/remote.go` (new): `CheckRemoteConstraints` (decision 5).
5. `internal/conformance`: the field `Strict`, the adapter method and the case check (decision 9).

`CheckRemote` receives the resolution of a link as a function. `oscal/v1` builds that function
with `reference.DocumentLink`. Thus the dependency graph keeps its direction:
`oscal/v1` → `internal/reference` → `internal/constraint`.

Alternatives:

1. A new package `internal/remote` that imports both. Rejected: it needs the key encoding, the
   location table and the work count of a `run`, so `internal/constraint` must export them. The
   callback keeps them unexported.
2. All steps in `oscal/v1`. Rejected for the same reason, and because `oscal/v1` holds only thin
   operations over the internal packages.
3. The steps in `internal/reference`. Rejected: the steps are constraint evaluation, and
   `internal/reference` would need the internals of the index group.

### 2. The `remote` member of an entry

`rawEntry` gets `Remote *struct{ Link, Target []string }` with the JSON name `remote`.
`buildEntry` compiles it into:

```go
// Remote holds the queries of the member remote of an index entry [CNS-027].
type Remote struct {
	Link      query.Query // runs on an array that holds only the context node
	LinkTexts []string    // the texts of Link, for the test of decision 10, item 3
	Target    query.Query // runs on an array that holds only the value of the root key of a target
}
```

`Entry.Remote` is `*Remote`, nil for an entry with no `remote`. `buildEntry` panics, as for each
other manifest shape that the code does not know ([design decision 1] of the constraint package):

1. When `remote` is on an entry whose kind is not `index`.
2. When an `index` entry has `partial` true and no `remote`. [CNS-027] states that such an entry
   holds `remote`. A partial index that no remote keys can complete would make decision 4 wrong.

The package comment of `manifest.go` drops the sentence "The `remote` member and the operation of
[CNS-028] are not here".

### 3. Remote keys reach the index through copied entries

`Entry` gets `RemoteKeys map[string]struct{}`. Only the entries that `CheckRemote` builds hold
it. A key is the text that `keysOf` gives, so a remote key and a local key compare equal when
their values are equal ([CNS-012]).

In `indexes`, the type `index` gets `remote map[string]struct{}`. For each `index` entry, each key
of `RemoteKeys` goes into `remote`. An `index-has-key` target fails for a key only when the key is
in neither `first` nor `remote`. A remote key has no node, so it gives no failure and never
replaces a local node as the first node of a key ([CNS-029]).

Alternative: a new method or a new argument of `Evaluator.Check` for the remote keys. Rejected:
[CEV-002] states that the interface names no kind of entry. An entry is data, so the keys travel
with the entries, and a test evaluator that ignores them stays valid.

### 4. The steps of `CheckRemote`

```go
// ResolveLink resolves the document link at location and returns the tree of its target. When
// stop is true, CheckRemote returns err at once, in each mode.
type ResolveLink func(location jsontree.Path) (target jsontree.Value, stop bool, err error)

func CheckRemote(ev Evaluator, root jsontree.Value, resolve ResolveLink, strict bool) (Result, error)
```

`CheckRemote` calls the unexported `checkRemote` with `WorkPerNode`. The tests call
`checkRemote` with a small value for each node. The steps are:

1. Select the links. Make one `run` on `root` with the limit of [CEV-007]. For each entry with
   `Remote`, in the order of the manifest, select its context nodes (`contextNodes`) and, from each
   context node, the nodes of `Remote.Link` (`SelectKeysFrom`, as `targetNodes` does). The location
   of a link is the location of the context node followed by the steps after `$[0]` ([CNS-024]).
   Keep pairs of the link key and the entry index.
2. Sort the pairs with `run.table.Compare` on the link key, then by entry index ([CNS-026]).
3. Resolve each distinct link location once, in that order. Before the first call, the result of
   an earlier pair with the same location is reused. For each result:
   1. `stop` true: return `err`.
   2. `err` not nil and `strict` true: return `err`. This is the first unresolved link in the
      order of locations ([CNS-030]). No later link is resolved.
   3. `err` not nil and `strict` false: mark the `index-name` of the entry as incomplete.
   4. No error: take the value of the first member of the target root whose key is not
      `$schema`. Run `Remote.Target` on an array that holds only that value, with a new `run` whose
      limit is [CEV-007] for that array. Add each key (`keysOf` with the key fields of the entry)
      to the remote keys of the `index-name`.
4. Build the entries. For each `index-name` that has an entry with `Remote` and is not
   incomplete:
   1. Copy each `index` entry of that name, with `ID` empty and `Partial` false. The copies build
      the index and give no failure of their own ([CEV-003]). The first copy holds the remote
      keys.
   2. Copy each `index-has-key` entry of that name, with `Partial` false.
5. Call `ev.Check` with these entries, the limit of [CEV-007] for `root`, and no failure limit
   (`Failures: -1`). Return its result.

A name with a remote entry and no link gets an empty set of remote keys. Its index is then
complete, and its `index-has-key` entry gives failures ([CNS-028.03]). A name that is
incomplete gives no entry and thus no failure ([CNS-030.01], [CNS-030.05]). The step never runs a
link query on a target, so no link of a target reaches the resolver ([CNS-029.02]).
`ErrWorkLimit` from any `run` or from `ev.Check` returns at once.

Alternative: in strict mode, resolve each link and report the first error at the end, as the
reference evaluator does. Rejected: the reported error is the same, and the early stop makes fewer
calls of the caller's resolver. No corpus case compares the requests of a strict case with two
errors.

### 5. The public operation

```go
func CheckRemoteConstraints(ctx context.Context, doc OscalDocument, baseURI string,
	resolver Resolver, strict bool) ([]Failure, error)
```

The steps, in this order:

1. `checkResolveArguments(doc, resolver, "CheckRemoteConstraints")` ([ROP-006], [ROP-009]).
2. `resolveBaseURI(baseURI)` ([REF-002], [CNS-030.04]). The resolver is not called.
3. `resolveDocumentTree(doc)`. An error of `Serialize` is unchanged.
4. `schemacheck.Check(tree)` ([ROP-010]). Its error is the parse error with the schema entries.
5. `constraint.CheckRemote(constraintEvaluator, tree, resolve, strict)`. The function `resolve`
   is:
   1. When `ctx.Err()` is not nil: `nil, true, oscalerr.NewReadError(location.String(), ctx.Err())`
      ([ROP-011]).
   2. Otherwise: `refops.DocumentLink(tree, location.String(), baseURI, fetchWith(ctx, resolver),
      checkDocument)`. When it returns an error and `ctx.Err()` is not nil, the callback returns
      `nil, true, oscalerr.NewReadError(location.String(), ctx.Err())`, so a context that ends
      during the call of the resolver also stops the operation ([ROP-011]). Otherwise `stop` is
      false.
6. `ErrWorkLimit` becomes `oscalerr.NewLimitExceeded(constraint.WorkLimitName)`. Each other error
   is returned unchanged.
7. The result is `entriesOf(res.Failures)`: the location as a Normalized Path, the message
   "constraint <id> fails", and `ConstraintID`. With no failure, the slice has the length 0.

The godoc states these facts:

1. The arguments, the result, and the categories of the table in decision 6.
2. The strict mode and the non-strict mode.
3. The cost: one write and one read of `doc` and one schema check. For each link, one scan of the
   document-link table and one parse of the target.
4. Safe use from several goroutines when `resolver` is safe.

The godoc of `Resolver` names `CheckRemoteConstraints` with the other
operations.

The schema check in step 4 is the owner of the precondition of [CNS-028] and of [CEV-002]. The
caller of `oscal/v1` can build a `doc` that does not conform. `internal/constraint` trusts its
caller, as it does for `Check`.

### 6. Errors

The operation logs nothing. Each error goes to the caller as an `*Error`, except the error of a
missing argument.

| Condition | Mode | Result | Category |
|---|---|---|---|
| `doc` nil or a nil wrapper pointer, `resolver` nil | each | error, no call | none |
| `baseURI` not empty and not an absolute URI | each | error, no call | `ErrReference` |
| `Serialize` fails | each | its error | its category |
| `doc` does not conform to the schema | each | error, no call | `ErrParse`, with entries |
| `ctx` done before or during a call of the resolver | each | error, stops | `ErrRead`, wraps `ctx.Err()` |
| A link does not resolve: `ErrNotFound`, `ErrRead`, `ErrReference`, `ErrIntegrity`, `ErrParse`, `ErrDocumentTypeMismatch` or `ErrAccess` from `DocumentLink` | strict | error of the first link | that category |
| The same | non-strict | no failure of that index | none |
| Work over `constraint-work` | each | error, no failure | `ErrLimitExceeded` |

Each failure of a link is recoverable for the caller: a caller can fix the target or the resolver
and call again. A missing argument is a defect of the caller.

### 7. Limits

The work limit of [CEV-007] applies to the link selection and the evaluation on `doc`. It also
applies to the key selection on each target. Each `run` has its own limit. The parse of a target applies the
limits of the parse path, and their errors are errors of the link.

The operation has no failure limit. The failures come only from the `index-has-key` entries of the
remote indexes. Each failure is one target node and one key of `doc`. Thus their number is
linear in the size of `doc`, and the caller already holds `doc` in memory. A limit would add a result field
or an error, and a truncated list. `docs/limits.md` adds `CheckRemoteConstraints` to the
operations of `json-depth` (the write and read of `doc`, the parse of each target) and of
`constraint-work`, and states that it has no failure limit. The note on the resolver bytes
(item 4 of the notes) names it too.

### 8. The target parse

A target goes through `checkDocument`, the parse function of `ResolveDocumentLink`. Thus a target
that fails the manifest does not resolve. This differs from the reference evaluator, which checks
a target against the schema only. The corpus targets meet the manifest, so no case depends on the
difference.

Alternative: the schema check only, as `ResolveProfile` does for [PRR-002]. Rejected: [CNS-028]
resolves a link "as [REF-016] states", and this binding has one parse for [REF-016]. A second
parse would give two answers to "does this link resolve" in one package.

### 9. The conformance runner

1. `Case` gets `Strict bool` with the JSON name `strict`.
2. `operationFields` gets `"check-remote-constraints": {"expected-category",
   "expected-constraints", "expected-requests"}`. `run` dispatches it to
   `checkRemoteConstraints` in `resolve.go`.
3. `checkRemoteConstraints` builds the resolver with `resolverFor`, and calls
   `a.CheckRemoteConstraints(in.Text, cs.BaseURI, resolve, cs.Strict)`. With
   `expected-category`, it calls `expectError`. Otherwise it calls `noError` and
   `sameConstraints`. Then it compares the requests when `ExpectedRequests` is not nil.
4. `Adapter` gets `CheckRemoteConstraints(text string, baseURI *string, resolve Resolve, strict
   bool) (failures []oscalerr.Failure, err error)`. `fakeAdapter` returns `ErrNotImplemented`
   for it by default.
5. The body in `oscal/v1/conformance_test.go` calls `oscal.ParseString` and
   `oscal.CheckRemoteConstraints` with a resolver that ignores the context. It uses the public API
   only.
6. `conformance-expected-failures.txt` loses the 11 ids and the two comment lines about them.

### 10. Tests

1. Unit tests in `internal/constraint/remote_test.go`, on trees from JSON text with a fake
   `ResolveLink` that records its locations:
   1. The build of `remote` for the pinned entry, and the two panics of decision 2 with a
      manifest from JSON text.
   2. [CNS-027.01] and [CNS-027.02] on the corpus files `ssp-remote-satisfied.json` and
      `ssp-leveraged-remote-key.json` of the pinned archive.
   3. The scenarios of [CNS-028] to [CNS-030], except [CNS-030.04], which is a step of `oscal/v1`.
      [CNS-030.06] also checks that the second link is not resolved.
   4. One location that two remote entries select resolves once, with a manifest from JSON text.
   5. `stop` true returns at once in the non-strict mode.
   6. The work limit with `checkRemote` and a small value for each node.
2. A unit test in `internal/constraint/groups_test.go`: a remote key satisfies an
   `index-has-key` target, and a local node with the same key gives no failure.
3. A test in `internal/reference`: for each entry with `Remote`, each context text joined with
   each link text after `$[0]` is the `QueryText` of a row of `documentLinks`. This catches a pin
   move that changes one table and not the other.
4. Tests in `oscal/v1/remote_test.go` (package `oscal`) for each scenario of [ROP-009] to
   [ROP-011]. [ROP-011.02] tests the error mapping of decision 5, step 6, with a fake evaluator
   that returns `ErrWorkLimit`.
5. Tests of the runner in `internal/conformance/resolve_test.go` with `fakeAdapter`: a pass, a
   difference in the constraints, a difference in the category, and a difference in the requests.
6. The conformance run: the 11 cases pass.

### 11. Traceability and documentation

1. `openspec/traceability.json` gets `{"name": "CheckRemoteConstraints", "requirements":
   ["CNS-012", "CNS-014", "CNS-015", "CNS-026", "CNS-027", "CNS-028", "CNS-029", "CNS-030",
   "REF-001", "REF-002", "REF-015", "REF-016", "ERR-001", "ERR-014"]}`. [CNS-027] to [CNS-030]
   get `implemented`. The install script of the pinned archive, run again with the same `--record`
   and `--hooks-dir`, refreshes `badge`.
2. `README.md` gets a paragraph and an example after "Resolve a reference".
3. The knowledge base (`components.md`, `interfaces.md`, `codebase_info.md`, `workflows.md`) and
   items 1 and 12 of the code map in `AGENTS.md` name the operation and `remote.go`. Gotcha 4 of
   `AGENTS.md` adds `CheckRemoteConstraints` to the adapter methods that call the public API only.
4. At archive, the Purpose of `openspec/specs/reference-operations/spec.md` also names the check
   of the constraints that read another document.

## Risks / Trade-offs

1. [Each link scans the document-link table of `DocumentLink` again] → A plan has few leveraged
   authorizations. The godoc states the cost, as for `ResolveDocumentLink`.
2. [A target that fails the manifest does not resolve, unlike the reference evaluator] → Decision
   8. The godoc states it.
3. [A pin move changes the link query of the manifest and not the table of `internal/reference`]
   → `DocumentLink` gives `ErrAccess` for each link, and the test of decision 10, item 3 fails
   first.
4. [A pin move adds a partial index with no `remote`, or `remote` on another kind] → `Entries`
   panics, so each test fails at the pin move, and the code gets a change before release.

## Migration Plan

The change adds one function and changes no existing behavior. Rollback is a revert of the
commit.

## Assumptions

1. The Go form takes `ctx` and returns `[]Failure`, as the other operations of `oscal/v1` take a
   context and report failures as `Failure` values.
2. The stop on a done context ([ROP-011]) is binding-local and in scope, because without it a
   cancelled non-strict call returns no failure.
3. The schema check of `doc` ([ROP-010]) is binding-local and in scope, because the constraint
   evaluation is defined only for a tree that conforms to the schema.

[design decision 1]: ../archive/2026-12-09-apply-constraint-manifest/design.md#1-one-package-internalconstraint-and-one-interface
[CEV-002]: ../../specs/constraint-evaluation/spec.md#requirement-cev-002-one-interface-evaluates-the-entries-on-a-tree
[CEV-003]: ../../specs/constraint-evaluation/spec.md#requirement-cev-003-an-entry-with-no-id-or-no-context-node-gives-no-failure
[CEV-007]: ../../specs/constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[ROP-006]: ../../specs/reference-operations/spec.md#requirement-rop-006-a-missing-argument-is-an-error-with-no-category
[ROP-009]: specs/reference-operations/spec.md#requirement-rop-009-checkremoteconstraints-checks-the-entries-that-read-another-document
[ROP-010]: specs/reference-operations/spec.md#requirement-rop-010-checkremoteconstraints-checks-the-document-against-the-schema
[ROP-011]: specs/reference-operations/spec.md#requirement-rop-011-checkremoteconstraints-stops-for-the-work-limit-and-for-a-done-context
[ROP-011.02]: specs/reference-operations/spec.md#scenario-rop-01102-work-over-the-limit
[CNS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-012-a-key-is-the-list-of-the-values-of-the-key-fields
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order
[CNS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-027-an-index-entry-that-reads-another-document-holds-the-queries-of-that-part
[CNS-027.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#scenario-cns-02701-the-link-queries-of-the-system-security-plan-entry
[CNS-027.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#scenario-cns-02702-the-target-queries-of-the-system-security-plan-entry
[CNS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-028-check-the-entries-that-read-another-document
[CNS-028.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#scenario-cns-02803-a-document-with-no-document-link
[CNS-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-029-a-remote-node-adds-a-key-and-gives-no-other-result
[CNS-029.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#scenario-cns-02902-a-leveraged-ssp-with-a-leveraged-ssp
[CNS-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-030-an-unresolved-document-link-gives-no-failure-or-an-error-in-strict-mode
[CNS-030.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#scenario-cns-03001-a-target-that-the-resolver-does-not-find
[CNS-030.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#scenario-cns-03004-a-relative-base-uri
[CNS-030.05]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#scenario-cns-03005-one-document-link-resolves-and-one-does-not
[CNS-030.06]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#scenario-cns-03006-two-document-links-that-do-not-resolve-in-strict-mode
[PRR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md
[REF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-002-the-caller-gives-the-base-uri-of-a-document
[REF-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-012-a-resolver-that-a-binding-offers-reports-a-refused-uri-as-a-read-error
[REF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-016-resolve-a-document-link
