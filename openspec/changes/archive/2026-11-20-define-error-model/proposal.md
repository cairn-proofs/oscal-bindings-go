# Proposal

## Why

Issue #4, a part of #1, adds the error model of the contract to the Go binding. Each later operation
reports its failures with this model: the JSON reader (#5), schema validation (#6), the public parse
operations (#8), element validation (#11) and the builders (#13). The corpus runner (#3) tests the
categories of [ERR-009]. Thus the error model comes before those issues.

## What Changes

1. The package `oscal/v1` exports one error type, one failure entry type and one category type. The
   category type has a constant for each of the eight categories of [ERR-001].
2. A caller tests the category of an error with `errors.Is`, also on a wrapped error. This is the
   category test of [ERR-009].
3. A caller reads the limit property of [ERR-010] with `errors.As`.
4. A parse error carries a list of structured failure entries ([ERR-003], [PRS-006]). Each entry has
   the location of the failure as an RFC 9535 Normalized Path, a message, and an optional constraint
   `id` ([PRS-015]). The parse error states when the list is incomplete, as [PRS-011] and [PRS-012]
   permit.
5. The message of a document-type mismatch names the expected document type ([ERR-005]).
6. An internal file read maps a missing path to the not-found category ([ERR-006]) and each other
   read failure to the read-error category ([ERR-012]). The message of both errors names the path.
   The file-path parse operation of #8 uses this read.
7. The traceability record gets an entry for each new exported name ([SRF-003]).

This change adds no parse operation and no limit. The issues #5 to #13 make the errors that this
change defines.

## Capabilities

### New Capabilities

- `error-values`: the Go form of the category test, the limit property, the failure entries and the
  location of a failure entry.

### Modified Capabilities

None.

## Impact

1. New exported names in `oscal/v1`: the error type, the failure entry type, the category type and
   its eight constants. Each name gets an entry in `openspec/traceability.json`.
2. A new internal package `internal/oscalerr` holds these types and the constructors that the
   later issues call. `oscal/v1` gives the types again as aliases.
3. A new prefix `ERM` in `openspec/spec-ids.yaml`.
4. The package documentation gets a section on errors.
5. No new dependency.

[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-003-parse-errors-expose-structured-validation-detail
[ERR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-005-a-document-of-another-type-is-a-document-type-mismatch
[ERR-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-006-a-missing-file-is-a-not-found-error
[ERR-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-009-error-categories-form-a-tree
[ERR-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-010-an-error-can-carry-portable-properties
[ERR-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-012-a-path-that-cannot-be-read-is-a-read-error
[PRS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-006-schema-validation-failures-carry-structured-error-detail
[PRS-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-011-a-binding-can-limit-the-structured-entries-of-a-parse-error
[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
[PRS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-015-a-constraint-failure-is-a-parse-failure-that-names-its-constraint
[SRF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-003-a-binding-records-the-requirement-that-covers-each-public-operation
