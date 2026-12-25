# Spec Delta

## ADDED Requirements

### Requirement: ERM-004 A failure entry gives its departure

Each failure entry of [ERM-002] SHALL give the departure of [ERR-017] as a string. For an entry of
a parse error whose failure has a departure ([PRS-029], [PRS-030]), the string is `D-` and three
digits. For each other entry, the string is empty.

#### Scenario: ERM-004.01 A failure of the vendored schema

- **WHEN** the package reports a parse error for a catalog that holds a member that the schema does
  not define, and that has no other fault
- **THEN** the departure of its one entry is the empty string

#### Scenario: ERM-004.02 A failure with a departure

- **WHEN** the package reports a parse error for a catalog whose `last-modified` is
  `19-02-29T00:00:00Z`, and that has no other fault
- **THEN** the departure of its one entry is `D-` and three digits

[ERR-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-017-a-structured-entry-of-a-parse-error-can-carry-a-departure
[PRS-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-029-a-constraint-failure-carries-the-departure-of-its-manifest-entry
[PRS-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-030-a-schema-fault-of-a-rule-that-departs-from-oscal-carries-its-departure
[ERM-002]: #requirement-erm-002-errorsas-gives-the-limit-property-and-the-failure-entries
