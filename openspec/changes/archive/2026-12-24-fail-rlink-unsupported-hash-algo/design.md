# Design

## Context

See [proposal.md](proposal.md#why) for the motivation.

1. `resolveResource` in `internal/reference/resolve.go` reads the bytes of the first candidate
   `rlink` through `fetchTarget`, then calls `checkHashes`, then parses the bytes. Thus the
   resolver gets the URI of the `rlink` before the binding checks a hash, as [REF-008.04] requires.
2. `checkHashes` in `internal/reference/content.go` walks the hashes in document order. For a
   supported algorithm it compares the digest with the value, and it ignores the case of the
   hexadecimal digits. It returns `oscalerr.NewIntegrityError` for the first digest that differs.
   It skips a hash whose algorithm is not a key of `hashAlgorithms`.
3. `ResolveImport` and `ResolveDocumentLink` (`oscal/v1/resolve.go`), `CheckRemoteConstraints`
   (`oscal/v1/remote.go`) and `ResolveProfile` (through `reference.Import` in
   `internal/profile/resolve.go`) all reach `resolveResource`. One change in `checkHashes` applies
   the rule to all four.
4. In the corpus of the pin, `SHA-999` is the only unsupported algorithm in a resolution document
   (`documents/resolution/profile-fragments.json`, imports 15 and 16). `BLAKE3` is in
   `documents/valid/open-enum-off-list.json`, which only parse cases read. No other corpus case
   resolves an `rlink` with an unsupported algorithm, so no case that passes today can fail.

## Goals / Non-Goals

**Goals:**

1. A hash with an unsupported algorithm fails the `rlink` with the integrity-error category, and
   the message names the algorithm ([REF-008], [ROP-008](specs/reference-operations/spec.md)).
2. The two corpus cases of [#77] pass, and the records show it.

**Non-Goals:**

1. No change to the set of supported algorithms. It stays the eight constants of `HashAlgorithm`.
2. No change to `NewHash`. It accepts any algorithm text, and that is a builder rule, not a
   resolution rule.
3. No change to the order of the steps in `resolveResource`.

## Decisions

### 1. Fail in `checkHashes`, in document order

Source: [REF-008] and the existing structure of `checkHashes`. In the loop, a hash whose algorithm
is not a key of `hashAlgorithms` returns an integrity error in place of `continue`. The loop keeps
document order, so the first hash that fails decides the message. For a `SHA-256` hash that
matches and then a `SHA-999` hash ([REF-008.05]), the `SHA-256` hash passes and the `SHA-999`
hash fails the `rlink`.

An alternative is a first pass that rejects each unsupported algorithm before any digest. It
gives the same category for each input and saves a digest only on an input that fails. It adds a
second loop for no observable gain, so the design keeps one loop.

The check stays after `fetchTarget`. [REF-008.04] requires that the binding gives the URI of the
`rlink` to the resolver first, and the corpus case checks `expected-requests`.

### 2. The message

Source: [REF-008] requires that the message names the algorithm. The format follows the message
of a digest that differs, which names the algorithm and the URI with `%q`:

```go
oscalerr.NewIntegrityError(fmt.Sprintf(
	"the hash algorithm %q of %q is not one that this binding supports", hash.Algorithm, uri))
```

An `algorithm` member that is absent or not a string gives the empty text, because `rlinkOf`
reads it with `stringMember`. The empty text is not one of the eight names, so the hash fails the
`rlink`, and the message holds `""`.

### 3. ROP-008 changes in place

Source: [REF-008] defines the behavior, and the project rule "Specs MUST NOT change behavior
defined by the contract" requires that ROP-008 agrees with it. The heading of ROP-008.02, "An
algorithm that the binding does not support", still describes its condition. Thus the scenario
keeps its identifier and its heading, and only its outcome changes. The binding checker forbids a
rename or a removal of a scenario, not a change of its steps. The requirement text replaces "The
binding SHALL not check a hash with another algorithm" with a reference to [REF-008]. It does not
copy the rule of [REF-008].

### 4. Tests

1. Unit, `internal/reference`: `TestHashAlgorithmsAndChecks` today expects `nil` from
   `checkHashes` for a `SHA-999` hash. It changes to expect `oscalerr.ErrIntegrity` and a message
   that holds `"SHA-999"`. A new check in the same test gives a `SHA-256` hash that matches and
   then a `SHA-999` hash, and expects `oscalerr.ErrIntegrity` with `"SHA-999"` in the message. A
   third check gives a `SHA-999` hash and then a `SHA-256` hash that differs, and expects the
   message of the `SHA-999` hash, which proves document order.
2. Public API, `oscal/v1`: the subtest `ROP-008.02 an algorithm that the binding does not support`
   of `TestResolveHashAlgorithms` changes to expect `errors.Is(err, ErrIntegrity)` and
   `"SHA-999"` in `err.Error()`. It keeps its name, which holds the scenario identifier.
3. Corpus: `TestConformance` runs the two cases through the adapter, which calls the public API
   only. After the ids leave `conformance-expected-failures.txt`, a failure of either case fails
   the run.

### 5. Records

Source: the work list of [#77] and the section "The corpus result" of `DEVELOPING.md`.

1. Remove the comment line `# #77 Fail an rlink whose hash algorithm is not supported.` and the
   two ids from `oscal/v1/testdata/conformance-expected-failures.txt`. No other case cites #77.
2. Refresh `corpus`, `badge` and `docs/conformance.md` with the results file and the binding
   checker `--write`, as `DEVELOPING.md` states. The badge changes from `79 expected failures` to
   `77 expected failures`. No other file holds the count: a search of `README.md`, `docs/` and
   `.agents/summary/` finds it only in `docs/conformance.md`.
3. Run `go run ./internal/cmd/reqstatus`. REF-008 is `implemented` in the record today, from its
   other passing cases, so the issue's goal for REF-008 holds before and after. The run can still
   change other statuses after the `corpus` refresh, so the task runs it and commits what it
   writes.

### 6. Doc comments

The doc comments of `ResolveImport`, `ResolveDocumentLink` and `CheckRemoteConstraints` say
"[ErrIntegrity] when a hash of an rlink differs". They change to "[ErrIntegrity] when a hash of
an rlink differs or has an algorithm that the binding does not support". The doc comment of
`ErrIntegrity` in `oscal/v1/errors.go` says "a target whose bytes do not match the hash that the
reference states". It adds "or whose hash has an algorithm that the binding does not support".

## Error handling

| Condition | Category | Recoverable | Caller receives | Logged |
|---|---|---|---|---|
| A hash has an algorithm that is not one of the eight | `ErrIntegrity` | No, for this `rlink` | `Target{}` and the error from `ResolveImport`, `ResolveDocumentLink` or `ResolveProfile`. A strict `CheckRemoteConstraints` returns the error, and a non-strict call gives no error for the link, as today. | No. The package does not log. |
| A supported digest differs | `ErrIntegrity` | No change | No change | No |

The binding does not try the next candidate after an integrity error. [REF-006] selects one
candidate, and this change keeps that.

## Risks / Trade-offs

1. [A caller resolves documents whose `rlink` hashes use `SHA-1` or `MD5`, and today gets the
   target] → The proposal marks the change **BREAKING**. The contract requires the behavior
   ([REF-008]), so the binding cannot keep the old result.

[#77]: https://github.com/cairn-proofs/oscal-bindings-go/issues/77
[REF-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-006-the-binding-reads-the-first-candidate-of-a-resource
[REF-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-008-the-binding-checks-each-hash-of-an-rlink
[REF-008.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#scenario-ref-00804-a-hash-of-an-algorithm-that-the-binding-does-not-support
[REF-008.05]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#scenario-ref-00805-a-hash-that-matches-and-a-hash-that-the-binding-cannot-check
