# Proposal

## Why

Issue #6, a part of #1, adds the schema check of the Go binding. Most `parse` cases of the
conformance corpus fail in this step, and the contract fixes how many entries a failure gives and
where ([PRS-013], [PRS-014], [PRS-009]). The JSON Schema library gives other entry counts than the
contract for these constructs:

1. A `required` keyword with two missing properties gives one error. The contract gives two entries.
2. The 13 object unions and the 27 open enums of the schema are `anyOf`. A failure inside one gives
   the failures of every branch.
3. A value that fails several keywords gives several errors. The contract gives one entry.

Issue #6 therefore starts with a spike. The spike decides whether the library, with filtering,
can meet [PRS-013.01], or whether the generator must write a validator from the schema.

## What Changes

1. The spike runs the library on the 28 `parse` cases of the corpus that have no
   `expected-constraints`, and counts the entries for each fault. The design records the result. If
   the library cannot meet [PRS-013.01], the tasks that follow the spike change to the alternative.
2. A new internal package holds the checker. It takes a tree of `internal/jsontree` and returns the
   structured entries of [PRS-006], or a parse error that has no entries.
3. The package holds committed copies of `oscal_complete_schema.json` and of `names.json` from the
   pinned archive. A test checks that each copy has the bytes of its archive file.
4. The checker validates a tree against the one wrapper that its root key names ([PRS-013]). An
   input with no root key is a parse error with no entries. An input with root keys of two document
   types is a parse error with one entry at the root.
5. The checker gives one entry for each fault. A missing required property and an unknown property
   each give one entry, at the object. Any other failing value gives one entry, at the value.
6. The checker applies the branch rules for the three kinds of `anyOf`: a union uses the branch that
   the distinguishing property selects ([PRS-014], [NAM-020]), an open enum reports only its base
   datatype ([PRS-009]), and a single-or-many property uses the branch of its instance kind.
7. The checker applies the datatype rules of [PRS-016] to [PRS-019] and [PRS-008]. The `format`
   keyword of the schema decides nothing.
8. The checker compiles each pattern of the schema with a mapping to the regular expression engine
   of Go. `docs/regex.md` documents the mapping, as [PRS-007] requires. The mapping covers `\S` and
   `.`.
9. The adapter method `Parse` of the conformance test calls the internal reader and the checker.
   The issue #8 replaces that call with the public operation. The 28 cases leave the record of
   expected failures.

This change adds no public operation and no entry limit. `docs/limits.md` stays as it is
([PRS-010.04]).

## Capabilities

### New Capabilities

- `schema-conformance`: how the checker selects the wrapper for a root key, what one entry
  represents and where it is located, and how a union, an open enum and a single-or-many property
  select the failures that the checker reports.

### Modified Capabilities

None.

## Impact

1. A new internal package `internal/schemacheck`, with the two committed copies of contract files.
2. A new file `docs/regex.md`. The file `DEVELOPING.md` gets the steps for a pin move that copy the
   two contract files again.
3. The test `oscal/v1/conformance_test.go` gets a body for `adapter.Parse`. The file
   `oscal/v1/testdata/conformance-expected-failures.txt` loses the 28 cases.
4. A new prefix `SCC` in `openspec/spec-ids.yaml`.
5. No new dependency. The module already requires `github.com/santhosh-tekuri/jsonschema/v6`.
6. No public operation, so `openspec/traceability.json` needs no new entry ([SRF-003]).

[NAM-020]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-020-a-distinguishing-property-identifies-a-branch-only-when-an-object-holds-it
[PRS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-006-schema-validation-failures-carry-structured-error-detail
[PRS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-007-regex-patterns-follow-a-defined-portability-rule
[PRS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-timezone-aware-datetimes-are-enforced-where-oscal-requires-them
[PRS-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-009-enum-values-are-checked-by-the-kind-of-the-enum
[PRS-010.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-013.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-014-a-distinguishing-property-selects-the-nested-union-branch-of-parse-failures
[PRS-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-016-the-patterns-of-the-schema-decide-a-value-not-its-format-keyword
[PRS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-018-an-email-address-holds-no-control-character
[PRS-019]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-019-a-date-time-value-matches-the-grammar-of-rfc-3339
[SRF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-003-a-binding-records-the-requirement-that-covers-each-public-operation
