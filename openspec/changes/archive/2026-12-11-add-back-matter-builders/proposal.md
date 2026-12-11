# Proposal

## Why

Issue [#13], a part of [#1], adds the three back-matter builders of the contract: a hash, an
rlink and a resource ([BMB-001] to [BMB-005], [ERR-013]). Today a caller fills each field of these
elements by hand, with no default and no check. The package has no builder, and the 17 corpus
cases of the operations `build-hash`, `build-rlink` and `build-resource` are in the record of
expected failures.

Issue [#11] added element validation. The builders use it to check each result against the
schema and the constraint manifest ([BMB-005], [CNS-018]).

## What Changes

1. The package `oscal/v1` exports `NewHash`. It takes the digest value and an optional algorithm.
   The default algorithm is SHA-256. Each algorithm that the schema accepts is accepted, also one
   that is not a constant of `HashAlgorithm` ([BMB-001]).
2. The package exports `NewRlink`. It takes the target reference, and optionally a media type and
   a list of hashes. An omitted input is absent from the result ([BMB-002]).
3. The package exports `NewResource`. It takes an optional title, description, list of rlinks,
   identifier, key and list of document identifiers. With no identifier and no key, it generates
   a random identifier ([BMB-003]).
4. A key gives the identifier as a UUID version 5 (RFC 9562, Section 5.5). The namespace is
   `3942257f-e1cf-5e06-9c6f-eeb97ecabe77`, and the name is the UTF-8 bytes of the key. An empty
   key, or a key with an identifier, is an error ([BMB-004], [Back-matter resource keys]). Go 1.27 adds the standard
   package `uuid`, with `NewV4` and no version 5 function. The module also supports Go 1.26,
   which has no UUID package. A new internal package makes the UUIDs from
   `crypto/sha1` and `crypto/rand`.
5. Each builder checks its result as `ValidateElement` checks an element of its type, with the
   schema and the constraint manifest ([BMB-005]). Each error for invalid input has the category
   `ErrBuilder` ([ERR-013]). It is not a parse error.
6. The optional inputs are functional options, as `SerializeOption` is for `Serialize`.
7. The adapter of the conformance runner calls the three builders. The record of expected
   failures loses the 17 case ids.
8. Godoc, `README.md`, `docs/limits.md` and the code map describe the builders. The record
   `openspec/traceability.json` gets an entry for each new exported identifier.

## Capabilities

### New Capabilities

- `builder-operations`: the Go form of `NewHash`, `NewRlink` and `NewResource`, their options,
  the identifier of a resource, the check of each result and the errors of the builders.

### Modified Capabilities

None.

## Impact

1. A new file `oscal/v1/backmatter.go` holds the builders and their options. `oscal/v1/element.go`
   gets an unexported function that `ValidateElement` and the builders share.
2. A new package `internal/uuid` makes a UUID version 5 and a UUID version 4. It has no reference
   to `oscal/v1`.
3. `oscal/v1/conformance_test.go` gets the bodies of `BuildHash`, `BuildRlink` and
   `BuildResource`. `oscal/v1/testdata/conformance-expected-failures.txt` loses 17 ids and the part
   of its comment that names them.
4. `openspec/traceability.json`: [BMB-001] to [BMB-005] get the status `implemented`. The `badge`
   text is refreshed. [ERR-013] and [PRS-017] already have the status `implemented`.
5. `docs/limits.md` adds the builders to the operations of `constraint-work` and
   `constraint-failures`. `README.md`, `oscal/v1/doc.go`, `.agents/summary/` and the section
   "Binding notes" of `AGENTS.md` lose the sentences that say the package has no builder.
6. A new prefix `BOP` in `openspec/spec-ids.yaml`. No new external dependency.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#11]: https://github.com/cairn-proofs/oscal-bindings-go/issues/11
[#13]: https://github.com/cairn-proofs/oscal-bindings-go/issues/13
[Back-matter resource keys]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/docs/back-matter-keys.md
[BMB-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-001-build-a-back-matter-hash-value
[BMB-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-002-build-a-back-matter-rlink-value
[BMB-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-003-build-a-back-matter-resource-value
[BMB-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-004-a-key-gives-the-resource-identifier
[BMB-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-005-a-builder-input-is-invalid-when-its-element-fails-the-constraint-manifest
[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[ERR-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-013-invalid-input-to-a-back-matter-builder-is-a-builder-error
[PRS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
