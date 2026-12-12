# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. These facts of the current code and of the
pinned archive shape the design:

1. `internal/reference.Import(root, location, baseURI, fetch, parse)` resolves one import reference
   of a `jsontree` tree ([REF-010]). It reads a target only through `fetch`. It wraps an error of
   `fetch` in an `*Error` of the category `ErrNotFound` or `ErrRead`, and `Unwrap` gives the error
   of `fetch` back. It gives the tree of the target and its base URI. For an `rlink`, that base
   URI is the retrieval URI. For a `base64` object, it is the base URI of the resource.
2. `checkDocument` in `oscal/v1/codec.go` is the parse path: the JSON reader, the schema check and
   the constraint manifest. `ResolveImport` gives it to `internal/reference` as `parse`. A target of
   profile resolution gets the first two steps only, because the corpus README says that a target
   is schema-valid and can fail the manifest ([PRR-002]).
3. `schemacheck.Check` checks a document tree against the schema only. It returns an `*Error` of
   the category `ErrParse` with the failure entries.
4. The generated decoders, such as `decodeOscalDocument`, read a tree that passed the schema check
   and build new values. The encoder writes the members of each object in the model order of the
   vendored metaschema.
5. A parameter is a union in the model: a `param` with `select` and a `param` with `values` are two
   types. A group with `controls` and a group with `groups` are two types too. A Go value cannot
   hold the schema-invalid result of [PRR-002.02], so the check of [PRR-002] needs a tree.
6. `internal/conformance/canonical.go` holds the canonical form of `docs/canonical-json.md`.
   `internal/conformance` is the corpus runner, and only tests import it.
7. `internal/uuid.V5` makes a UUID version 5. `internal/uuid` holds the namespace of the resource
   key as a variable.
8. `internal/oscalerr` has a constructor for each category except `ErrResolution`.
9. The `Adapter` of `internal/conformance` has no method for `resolve-profile`, and the runner
   reports its 102 cases as not run. No case has the field `yaml`. Each case has `timestamp`.
10. The reference resolver of the contract store, `scripts/profile-resolver.ts` at the tag of the
    pinned release, produced the expected results of the corpus. It is read-only context. This
    design keeps its order of steps, because `expected-requests` compares the order of the reads
    in each case, also in the cases that expect an error.

## Goals / Non-Goals

**Goals:**

1. One path for an import. Each import goes through `internal/reference.Import`, so an import gives
   the errors of `ResolveImport` ([PRO-004]). The parse function of a target is the JSON reader and
   the schema check, with no constraint manifest.
2. The steps of profile resolution run on trees in an internal package with no reference to
   `oscal/v1`, as `internal/reference` does. Only the public layer decodes.
3. The same inputs give the same bytes. No step reads the iteration order of a Go map.
4. No change to the generator or to `models_gen.go`.

**Non-Goals:**

1. A cache of targets. Two imports of one URI give two reads, as the case
   `resolve-profile/two-imports` expects.
2. A check of the input profile against the schema or the manifest. The operation takes the
   document as the caller gives it. The check of the result ([PRR-002]) catches a result that does
   not conform.
3. A new limit. The resolver decides how many targets it reads (see
   [Risks / Trade-offs](#risks--trade-offs)).

## Decisions

### 1. Package layout

The change adds these parts:

1. `oscal/v1/profile.go`: `ResolveProfile`. It checks the arguments, writes the document to a tree,
   calls `internal/profile`, and decodes the result.
2. `internal/profile`: the chain, the import phase, the merge phase, the modify phase, the metadata,
   the back-matter, the pruning and the assembly of the catalog. It has no I/O of its own.
3. `internal/canonical`: the canonical form, moved from `internal/conformance` (decision 9).
4. `internal/uuid`: the variable `ResolvedCatalogNamespace` (decision 9).
5. `internal/oscalerr`: `NewResolutionError(msg string) *Error`, which follows
   `NewReferenceError`.
6. `internal/schemacheck`: `IsDateTimeWithTimezone(s string) bool` (decision 3).

Alternative: the steps in `oscal/v1` on the Go model types. Rejected: the types cannot hold the
invalid results of [PRR-002], and [PRR-025] and [PRR-038] walk each string and each object at any
depth, which on Go structs needs reflection. Alternative: put the steps in `internal/reference`.
Rejected: that package resolves one reference, and profile resolution is a separate concern with
its own tests.

### 2. The public operation

```go
func ResolveProfile(ctx context.Context, doc OscalDocument, baseURI string, resolver Resolver,
	timestamp string) (*CatalogDocument, error)
```

The argument `doc` is an `OscalDocument` and not a `*ProfileDocument`, because [PRR-001.02] gives
a catalog to the operation and expects the access-error category. The timestamp is a `string`,
because each datetime of the model is a `string`, and [PRO-003] keeps its text. A `time.Time`
loses the offset `-00:00` and the trailing zeros of a fraction. The steps, in this order:

1. `checkResolveArguments(doc, resolver, "ResolveProfile")` of `oscal/v1/resolve.go` ([PRO-002]).
2. `refops.BaseURIError(baseURI)` ([REF-002], [PRR-001]).
3. `doc.(*ProfileDocument)`. Another type gives the access error of decision 10.
4. `schemacheck.IsDateTimeWithTimezone(timestamp)`. False gives the resolution error of
   decision 10 ([PRO-003]).
5. `resolveDocumentTree(doc)` of `oscal/v1/resolve.go`: the write with `Serialize` and `Compact`,
   and the read with `jsontree.Parse`.
6. `profile.Resolve(tree, baseURI, timestamp, fetchProfileTarget(ctx, resolver), parseProfileTarget)`.
   `parseProfileTarget` is `jsontree.Parse` and `schemacheck.Check`. `fetchProfileTarget` returns
   `ctx.Err()` before a call of the resolver when the context is done, and otherwise calls the
   resolver ([PRO-004]).
7. `decodeOscalDocument(result).(*CatalogDocument)`. The decoder builds a new value, so the result
   shares no memory with `doc` ([PRO-001]).

The godoc states the categories of decision 10, the cost of decision 11, the limits of the parse of
each target, and safe use from several goroutines when the resolver is safe.

### 3. The check of the timestamp

`schemacheck.IsDateTimeWithTimezone` compiles the schema
`oscal_complete_schema.json#/definitions/DateTimeWithTimezoneDatatype` once, in the loader of the
embedded schema, with the same compiler and formats as `Check`. It validates `s` as a Go `string`
against it. The check then uses the pattern and the format `date-time` of the vendored schema, and
copies neither. A pin move that changes the definition changes the check with no code change.

Alternative: check the timestamp only through the schema check of the result. Rejected: the
resolver would read each target first, and the error would name a location in the result and not
the argument.

### 4. A mutable tree with identity

`internal/profile` reads each body into a private tree that it changes in place:

```go
type object struct{ members []member } // the pointer is the identity of the object
type member struct {
	key   string
	value any // *object, []any, string, jsontree.Number, bool or nil
}
```

1. `fromTree(jsontree.Value) any` and `toTree(any) jsontree.Value` convert in linear time. A
   `jsontree.Null` becomes `nil` and back.
2. The methods are `get`, `str`, `objects(key) []*object`, `set`, `remove`, and
   `setObjects(key, []*object)`. `setObjects` removes the member when the slice is empty. Each step
   writes an array of objects only through `setObjects`, so no step can leave an empty array
   ([PRR-037]).
3. `clone(any) any` makes a deep copy. `cloneExcept(o *object, keys ...string) *object` copies the
   object without the named members.
4. A step reads the members of an object in a fixed order that decision 6 states, and not in the
   order of `members`. The member order of a target is the order of its source, and [PRR-045]
   needs the model order. The output order does not matter, because the decoder reads by key.

The selection and the pruning keep sets of objects in `map[*object]bool` values. They test
membership only. No step iterates a map to make output (goal 3).

Alternative: work on `jsontree.Object` values. Rejected: a `jsontree.Object` is a slice, so it has
no identity for the sets of the selection and the pruning, and a change in a nested object needs a
copy of each object that holds it.

### 5. The import phase and the chain

`profile.Resolve` makes the chain and calls `resolveBody` for the input profile. The chain is a
slice of entries. Each entry holds the `uuid` of a profile and a set of tracked URIs ([PRR-031]).
The first entry holds the `uuid` of the input profile and, when the caller gives a base URI, that
URI without its fragment. The fragment is the text from the first `#`.

`resolveBody(root jsontree.Value, body *object, baseURI string)` resolves each `import` of `body` in
document order. For the import at index `i`:

1. Make a `Fetch` that wraps the `Fetch` of the caller. When the chain tracks the URI, it returns a
   `*trackedURIError` and does not call the caller's `Fetch`. Otherwise it records the URI as the
   request URI of this import, and calls the caller's `Fetch` ([PRR-042]).
2. Call `reference.Import(root, "$['profile']['imports'][<i>]['href']", baseURI, fetch, parse)`. The
   target type check of [REF-004] is in that call.
3. When `errors.As(err, &tracked)` is true, return the resolution error of decision 10. Return each
   other error with no change ([PRO-004]).
4. Read the root member of the target that is not `$schema`. For `catalog`, the imported body is
   `fromTree` of its value, and the versions are its `oscal-version`.
5. For `profile`, apply [PRR-040]. The `uuid` of the target is on the chain, or a request URI
   exists and the retrieval URI (the base URI of the target, without its fragment) is on the chain.
   Each gives the resolution error of decision 10.
6. Push an entry with the `uuid` of the target. Its tracked URIs are the request URI and the
   retrieval URI, when a request exists. A `base64` target has no request, so the entry tracks no
   URI. Call `resolveBody` with the tree of the target and its base URI without its fragment. Pop
   the entry when the call returns, also on an error.
7. Assemble the result of step 6 with decision 8, steps 2 to 4, so a schema-invalid catalog of an
   imported profile is an error ([PRR-002.03]). The imported body is the body of that catalog.
   The versions are the `oscal-version` of the target profile and the versions of its imports.
8. Build the selection of the import (decision 6, item 1).

A loop that comes back reaches step 1 or step 5 at the URI or the `uuid` of a profile on the chain,
so the chain ends each cycle ([PRR-004]). A catalog has no chain entry, so one catalog in two
imports is not a cycle ([PRR-031.01]).

### 6. The selection, the merge and the modify phases

The steps follow the rules of [PRR-005] to [PRR-025], [PRR-032] to [PRR-034], [PRR-039],
[PRR-043] to [PRR-045], [PRR-047] and [PRR-048]. This decision states the data and the orders that
the rules leave to the binding.

1. The index of an imported body, built once in one walk: the controls in document order with their
   position, the parent control of each control (nil under the catalog or a group), the groups in
   document order, and the pool of loose params. A loose param is a `param` of the catalog or of a
   group, with the group that holds it ([PRR-011]). The selection holds the set of included
   controls ([PRR-005] to [PRR-010]) and, for each group, whether it holds an included control at
   any depth. A walk from the bottom of each group computes the second set once.
2. A `matching` pattern is a glob over the code points of the `id` ([PRR-007]). A two-index matcher
   with one saved position for the last `*` compares the runes. Its time is at most the product of
   the two lengths, and it makes no regular expression.
3. The flat and the `as-is` merges copy an included control without its `controls`, and add its
   included descendants to the copy. The included children of a control that is not included go to
   the container of that control ([PRR-013], [PRR-014]). The flat merge reads the groups in
   document order and drops them. A loose param of a group that appears in the result stays in its
   group. Each other loose param of the pool goes under `catalog`, in import order and then
   document order.
4. The `custom` merge follows [PRR-015], [PRR-016], [PRR-032], [PRR-033] and [PRR-047]. The source
   group of a custom group is the first group with the same `id`, in import order and then document
   order, that holds an included control. An `insert-controls` puts each selected control under its
   nearest selected ancestor. One walk of the controls in document order finds that ancestor through
   the parent map. `ascending` and `descending` compare the `id` values as Go strings, which is the
   order of the code points ([PRR-033]). The sort is stable.
5. The set of `custom` params holds each `param` of each custom group copy. The set of `modify`
   params holds each target of a `set-parameter` and each `param` that an `add` puts in the result.
   Pruning reads both sets ([PRR-046]).
6. The document order of [PRR-045]:
   1. The params: the params of the catalog, then each control in document order with its params
      before its child controls, then each group in document order with its params, its controls
      and then its child groups.
   2. The controls: the controls of the catalog, depth-first, then the controls of each group in
      document order.
   3. The objects inside a control for `by-id`: its params, then its parts depth-first with each
      part before its child parts, then each child control, followed by the objects inside it. Only
      these objects have an `id`.
7. All `set-parameters` come before all `alters`, as in the reference resolver. Neither changes an
   `id` or adds a control, so one map from an `id` to its first param, and one map from an `id` to
   its first control, are built once before the modify phase. A `set-parameter` copies the members
   of [PRR-019] that it has, with `clone`.
8. A `remove` walks the params of the control with their `props` and `links`, the `params`, `props`
   and `links` of the control, and its parts depth-first with their `props` and `links`. It never
   enters a child control ([PRR-025]). The kind of an object is `param`, `prop`, `link` or `part`.
   The values `mapping` and `map` of `by-item-name` match no object of a control.

### 7. Metadata, back-matter and pruning

1. The versions of [PRR-027] and [PRR-041]: a version is three strings of ASCII digits split by
   `.`. The comparison of two components removes the leading zeros, then compares the lengths, then
   the text. No component can overflow. The result writes each component with no leading zero. The
   active release is `specpin.Release()`. The versions are checked after the modify phase, as in the
   reference resolver, so the reads of all imports come first.
2. The metadata has the members of [PRR-028] in this order: `title`, `last-modified`, `version`,
   `oscal-version`, `links` or `props`, `roles` and `parties`.
3. The back-matter of [PRR-029] uses a map from a `uuid` to its index in the output list, so the
   merge is linear.
4. The pruning of [PRR-030], [PRR-038], [PRR-046] and [PRR-050] uses a work queue of root objects
   and a set of scanned objects, as the reference resolver does. A control root skips its
   `controls`. A group root skips its `params`, `controls` and `groups`. The roots are each control
   and each group, each kept prunable object, each `custom` and `modify` param, and each role and
   party with `keep` `always`.
5. The identifiers of [PRR-038] are each `id` and each `uuid` string of each object of the body.
   The set of their distinct lengths, sorted from long to short, serves the longest match. For each
   `#` in a string, the scan tests the text after it against the set of identifiers for each length,
   and stops at the first hit. The cost is the number of `#` characters times the number of
   distinct lengths.
6. An insert marker matches the expression
   `\{\{\s*insert\s*:\s*param\s*,\s*([^\s}]+?)\s*\}\}`. In Go, `\s` is space, tab, line feed, form
   feed and carriage return. A string with no `{{` skips the expression.

### 8. The assembly of a catalog

For the input profile and for each imported profile:

1. Build the body: `metadata`, then the `params`, `controls` and `groups` of the merge, then
   `back-matter`. Then prune it.
2. `name, err := canonical.Tree(toTree(body))`. Only a number that is not an IEEE 754 double can
   cause an error. The error gives the resolution error of decision 10.
3. The `uuid` is `uuid.V5(uuid.ResolvedCatalogNamespace, name)`. The catalog object has `uuid` as
   its first member, and then the members of the body ([PRR-026]).
4. `schemacheck.Check` on `{"catalog": <catalog>}`. An error gives the resolution error of
   decision 10 ([PRR-002]). The constraint manifest does not run on the catalog.

`profile.Resolve` returns the tree of step 4 for the input profile.

### 9. The canonical form and the namespace

`internal/conformance/canonical.go` and its tests move to `internal/canonical`. The exported names
are `JSON(data []byte) ([]byte, error)`, the former `Canonical`, and `NormalizeDateTime`. The new
function `Tree(v jsontree.Value) ([]byte, error)` converts the tree to the sorted form of the
package and writes it with the same writer, with no JSON text between the two.
`internal/conformance` calls `canonical.JSON` and `canonical.NormalizeDateTime`. The package has no
reference to `oscal/v1`.

`internal/uuid` gets `ResolvedCatalogNamespace`, the UUID `97163b2a-fc30-5474-beff-01068438979c`
of `docs/resolved-catalog-uuid.md`, as a `UUID` literal next to `ResourceKeyNamespace`. No code and
no test derives it from the URL, as the document requires.

Alternative: import `internal/conformance` from `internal/profile`. Rejected: the library would then
hold the corpus runner. Alternative: a second canonical writer in `internal/profile`. Rejected: two
copies of the JCS rules can differ.

### 10. The errors

Each error of a step has the dynamic type `*Error`, except the errors of decision 2, step 1, and of
the encoder. The package has no logger and logs nothing. Each error is fatal for the call. The call
returns a nil catalog and the error. The caller can try again with another resolver, base URI or
timestamp.

| Failure | Category | Message after `oscal: <category>: ` |
|---|---|---|
| `doc` is nil, or a nil wrapper pointer | none | `oscal: ResolveProfile needs a document, and received nil` |
| `resolver` is nil | none | `oscal: ResolveProfile needs a resolver, and received nil` |
| The base URI is not a URI | `ErrReference` | the message of `BaseURIError` |
| `doc` is not a profile | `ErrAccess` | `ResolveProfile needs a profile, and received a <%T of doc>` |
| The timestamp is not valid | `ErrResolution` | `the timestamp "<t>" is not a DateTimeWithTimezoneDatatype value` |
| The encoder cannot write `doc` | none | the error of the encoder, with no change |
| An import fails | the category of the import | the error of `reference.Import`, with no change |
| A URI on the chain | `ErrResolution` | `the import "<location>" reads "<uri>", which a profile on the import chain has` |
| A `uuid` on the chain | `ErrResolution` | `the profile "<uuid>" is already on the import chain` |
| A retrieval URI on the chain | `ErrResolution` | `the retrieval URI "<r>" is already on the import chain` |
| A version that is not `MAJOR.MINOR.PATCH` | `ErrResolution` | `the oscal-version "<v>" is not MAJOR.MINOR.PATCH` |
| Another major version | `ErrResolution` | `the oscal-version "<v>" has another major version than the release <r>` |
| A number with no canonical form | `ErrResolution` | `the resolved catalog has no canonical form: <text of err>` |
| A catalog that does not conform | `ErrResolution` | `the resolved catalog is not schema-valid: <n> failures, first at <location>: <message>` |

For an imported profile, the last four messages start with `the catalog of the profile at "<base URI
or #uuid>"` in place of `the resolved catalog`. The godoc of `ErrResolution` in `oscal/v1/errors.go`
names `ResolveProfile` and loses "No operation of this package reports it yet".

| Input | Required | Rule | On failure |
|---|---|---|---|
| `ctx` | yes | not checked, as Go code does for a context | the resolver decides |
| `doc` | yes | not nil, a `*ProfileDocument`, and the encoder can write it | no category, or `ErrAccess` |
| `resolver` | yes | not nil | no category |
| `baseURI` | no, `""` is none | the production `URI` of RFC 3986 | `ErrReference` |
| `timestamp` | yes | the definition `DateTimeWithTimezoneDatatype` of the schema | `ErrResolution` |
| the results of the resolver | — | as for `ResolveImport` | as for `ResolveImport` |

### 11. Which layer owns each invariant

1. A target is read only through the resolver: `internal/reference`, which receives `Fetch`.
   `internal/profile` imports no package for files or networks.
2. No call of the resolver for a tracked URI: the wrapper of decision 5, step 1. It is the only
   `Fetch` that `internal/profile` gives to `reference.Import`.
3. The chain holds exactly the profiles of the current import path: the push and the pop of
   decision 5, step 6, in one function with `defer`.
4. A catalog conforms to the schema: decision 8, step 4, for each catalog that the operation
   assembles.
5. No empty array: `setObjects` of decision 4.
6. The same inputs give the same bytes: `internal/profile`, which iterates slices only.
7. The result shares no memory with `doc`: the decoder.

The cost of one read is linear in the size of the profile and its targets, plus the scan of
decision 7, item 5. The operation reads a target once for each import that names it ([Non-Goals](#goals--non-goals)
item 1), so the number of reads can double with each level of an import chain.
`internal/profile` makes the selection and the merge in a fixed number of walks of each body.

### 12. The conformance runner

1. `Case` reads `timestamp` as `Timestamp string`.
2. `operationFields` gets `resolve-profile` with `expected`, `expected-category` and
   `expected-requests`.
3. `Adapter` gets
   `ResolveProfile(text string, baseURI *string, resolve Resolve, timestamp string) (catalog []byte, err error)`.
4. `run` calls a new `resolveProfile` check: the category, or `canonical.JSON` of the result equal
   to `canonical.JSON` of `expected`. The list of requests must equal `expected-requests` in each
   case. It uses `resolverFor` of `resolve.go`.
5. `fakeAdapter` gets the method.

The adapter in `oscal/v1/conformance_test.go` parses the text with `ParseString`, maps a nil
`*string` to `""`, wraps `resolve` in a `Resolver` that ignores the context, calls
`ResolveProfile` with `context.Background()`, and returns `Serialize` of the catalog. It calls the
public API only.

### 13. Traceability

`openspec/traceability.json` gets the entry `ResolveProfile` with [PRR-001] to [PRR-050], [ERR-001]
and [ERR-016]. [PRR-001] to [PRR-050] get the status `implemented`. [ERR-001] and [ERR-016] are
`implemented` already. The install script of the pinned archive refreshes `badge`.

### 14. Tests

1. `internal/canonical`: the moved tests, and a test that `Tree` of `jsontree.Parse(data)` equals
   `JSON(data)` for each JSON document under `documents/` of the pinned corpus.
2. `internal/profile`, with trees from JSON text and a fake `Fetch` that records its requests:
   1. The glob of [PRR-007], also with `?` on a character of two UTF-8 bytes.
   2. The versions: the scenarios of [PRR-027] and [PRR-041], leading zeros, and a component of 30
      digits.
   3. The longest match and the insert marker of [PRR-038].
   4. The orders of decision 6, item 6, with [PRR-045.01] and [PRR-023.03].
   5. The chain: [PRR-042.01], [PRR-042.02], [PRR-040.01], [PRR-040.02] and [PRR-004.01], each with
      its list of requests, and the pop of the chain after an error of a nested import.
   6. [PRR-026.04]: the `uuid` `5baeecf4-8287-5d31-8cdf-cba771b23982`.
   7. Two resolutions of one input give the same bytes.
3. `internal/schemacheck`: `IsDateTimeWithTimezone` for `2026-01-02T00:00:00Z`, a value with a
   fraction and an offset, a value with no timezone, a date and `2026-02-30T00:00:00Z`.
4. `internal/oscalerr`: `NewResolutionError` in the table of `TestConstructorsGiveTheirCategory`.
5. `internal/conformance`, with `fakeAdapter`: a category that differs, a catalog that differs, and
   a list of requests that differs.
6. `oscal/v1/profile_test.go`: one test for each scenario of [PRO-001] to [PRO-004].
7. `ExampleResolveProfile` in `oscal/v1/example_test.go` resolves a profile with a resolver over a
   map.
8. The conformance run covers the 102 cases, so each scenario of [PRR-001] to [PRR-050] has a case.
   The unit tests of item 2 cover the logic that a failed case does not locate.

## Risks / Trade-offs

1. [The resolver gives an endless chain of new profiles] → Each profile has a new URI and a new
   `uuid`, so the chain does not end it. The resolver reads each one, and the caller's context can
   stop the resolver. The godoc states it. A limit is out of scope.
   The same holds for a profile that two imports name at each level of a chain: the reads double
   with each level, and the case `resolve-profile/two-imports` requires two reads of one target, so
   the operation cannot cache a target. The godoc and `docs/limits.md` say that the caller caps the
   number of calls of the resolver. The operation stops before a call when the context is done.
2. [Large catalogs] → The NIST SP 800-53 rev5 catalog has about 1,200 controls. The steps are
   linear except the scan of decision 7, item 5, which the distinct lengths of the identifiers
   bound.
3. [The meaning of whitespace in an insert marker] → The contract does not define it. The binding
   uses the ASCII whitespace of Go `\s`. The reference resolver uses JavaScript `\s`, which also
   matches other Unicode spaces. The corpus has no marker with such a space.
4. [The order of the steps differs from the reference resolver] → `expected-requests` and the
   expected category of each case fail the run.

[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-016-a-resolution-error-has-no-parent-category
[PRO-001]: specs/profile-operations/spec.md#requirement-pro-001-resolveprofile-resolves-a-profile-to-a-catalog
[PRO-002]: specs/profile-operations/spec.md#requirement-pro-002-a-missing-argument-is-an-error-with-no-category
[PRO-003]: specs/profile-operations/spec.md#requirement-pro-003-the-timestamp-is-the-text-of-last-modified
[PRO-004]: specs/profile-operations/spec.md#requirement-pro-004-an-import-gives-the-error-of-resolveimport
[PRR-001.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-00102-a-catalog-input
[PRR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-001-resolve-a-profile-to-a-catalog
[PRR-002.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-00202-a-set-parameter-that-gives-a-schema-invalid-param
[PRR-002.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-00203-an-invalid-object-that-the-import-excludes
[PRR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-002-the-resolved-catalog-is-schema-valid
[PRR-004.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-00401-a-chain-that-comes-back
[PRR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-004-a-circular-import-is-a-resolution-error
[PRR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-005-include-all-includes-each-control-and-group
[PRR-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-007-matching-selects-controls-by-glob
[PRR-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-010-the-selections-of-one-import-are-cumulative
[PRR-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-011-a-loose-param
[PRR-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-013-flat-structuring
[PRR-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-014-as-is-structuring
[PRR-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-015-custom-groups
[PRR-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-016-insert-controls
[PRR-019]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-019-set-parameter-changes-the-target
[PRR-023.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-02303-two-objects-with-one-id
[PRR-025]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-025-remove
[PRR-026.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-02604-the-uuid-of-a-small-catalog
[PRR-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-026-the-uuid-of-the-result
[PRR-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-027-the-oscal-version-of-the-result
[PRR-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-028-the-metadata-of-the-result
[PRR-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-029-back-matter
[PRR-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-030-pruning
[PRR-031.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-03101-one-catalog-in-two-imports
[PRR-031]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-031-cycle-identity
[PRR-032]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-032-a-custom-group-with-an-included-group
[PRR-033]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-033-the-order-of-insert-controls
[PRR-034]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-034-the-arrays-of-an-explicit-add
[PRR-037]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-037-an-emptied-array
[PRR-038]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-038-a-reference
[PRR-039]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-039-the-order-of-alters
[PRR-040.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04001-the-same-profile-from-another-uri
[PRR-040.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04002-an-embedded-profile
[PRR-040]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-040-a-profile-that-the-chain-already-holds
[PRR-041]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-041-a-major-version-that-differs
[PRR-042.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04201-a-profile-imports-itself
[PRR-042.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04202-a-tracked-uri-from-an-rlink
[PRR-042]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-042-a-tracked-uri-of-the-chain
[PRR-043]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-043-a-control-that-no-import-included
[PRR-045.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04501-a-loose-param-before-a-control-param
[PRR-045]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-045-document-order
[PRR-046]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-046-a-reference-that-counts
[PRR-047]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-047-a-selected-control-in-custom
[PRR-048]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-048-an-explicit-add-before-or-after-the-target
[PRR-050]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-050-the-objects-that-pruning-covers
[REF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-002-the-caller-gives-the-base-uri-of-a-document
[REF-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-004-each-import-reference-allows-document-types
[REF-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-010-resolve-an-import-reference
