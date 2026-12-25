# Proposal

## Why

Issue [#77] is a follow-up of the pin move to `0.14.0+oscal.1.2.3` ([#75]). In that release,
[REF-008] fails an `rlink` when one of its `hash` objects has an algorithm that the binding does
not support. The integrity-error category applies, and the message names the algorithm. One hash
that the binding cannot check fails the `rlink` also when another hash of the `rlink` matches.

The binding skips such a hash today. `checkHashes` in `internal/reference/content.go` continues
to the next hash when the algorithm is not one of the eight that it supports. Thus two corpus
cases fail, and they are in `oscal/v1/testdata/conformance-expected-failures.txt` under the
comment of [#77]:

1. `resolve-import/hash-algorithm-unsupported` ([REF-008.04], [ERR-009.04]).
2. `resolve-import/hash-matches-and-unsupported` ([REF-008.05]).

## What Changes

1. A hash with an algorithm that the binding does not support fails the `rlink` with
   `ErrIntegrity`. The message names the algorithm. The binding checks the hashes in document
   order and reports the first hash that fails. This applies to `ResolveImport`,
   `ResolveDocumentLink`, `CheckRemoteConstraints` and `ResolveProfile`, because all four read an
   `rlink` through the same hash check in `internal/reference`.
2. The binding-local requirement ROP-008 of `reference-operations` agrees with [REF-008]. Today it
   states that the binding does not check a hash with another algorithm, and its scenario ROP-008.02
   expects the target. After the change, ROP-008.02 expects the integrity-error category.
3. The two corpus cases leave the record of expected failures. The member `corpus`, the `badge`
   of `openspec/traceability.json` and `docs/conformance.md` show 77 expected failures in place
   of 79.
4. The doc comments of `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and
   `ErrIntegrity` name the new cause of the integrity error.

**BREAKING** for a caller that resolves a document whose `rlink` has a hash with another
algorithm, for example `SHA-1` or `BLAKE3`. The resolution gives `ErrIntegrity` in place of the
target. The contract requires this behavior ([REF-008]).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `reference-operations`: ROP-008 states that the binding does not support an algorithm other
   than the eight constants of `HashAlgorithm`. Its scenario ROP-008.02 expects the
   integrity-error category.

## Impact

1. Code: `internal/reference/content.go` (`checkHashes`).
2. Tests: `TestHashAlgorithmsAndChecks` in `internal/reference/content_test.go` and the subtest
   ROP-008.02 of `TestResolveHashAlgorithms` in `oscal/v1/resolve_test.go`.
3. Doc comments: `oscal/v1/resolve.go`, `oscal/v1/remote.go` and `oscal/v1/errors.go`.
4. Records: `oscal/v1/testdata/conformance-expected-failures.txt`, `openspec/traceability.json`
   (`corpus`, `badge`) and `docs/conformance.md`.
5. Public API: no new or removed identifier. The behavior of the resolve operations changes as
   item 1 of [What Changes](#what-changes) states.

[#75]: https://github.com/cairn-proofs/oscal-bindings-go/issues/75
[#77]: https://github.com/cairn-proofs/oscal-bindings-go/issues/77
[REF-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-008-the-binding-checks-each-hash-of-an-rlink
[REF-008.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#scenario-ref-00804-a-hash-of-an-algorithm-that-the-binding-does-not-support
[REF-008.05]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#scenario-ref-00805-a-hash-that-matches-and-a-hash-that-the-binding-cannot-check
[ERR-009.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#scenario-err-00904-an-integrity-error-is-not-a-parse-error
