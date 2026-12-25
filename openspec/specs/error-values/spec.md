# error-values Specification

## Purpose
Defines the Go form of the error model of the contract: how a caller tests the category of an
error, how a caller reads the limit property and the failure entries, and how a failure entry
identifies its location.

## Requirements

### Requirement: ERM-001 The category test is errors.Is with a category value

The package SHALL export one value for each category of [ERR-001]. For an error of an error
situation of [ERR-001], `errors.Is` with a category value SHALL be the category test of [ERR-009].
When the caller wraps the error with `fmt.Errorf` and `%w`, the result of `errors.Is` SHALL not
change.

#### Scenario: ERM-001.01 A wrapped error keeps its categories

- **WHEN** the caller wraps a document-type mismatch with `fmt.Errorf` and `%w`
- **THEN** `errors.Is` on the wrapped error gives the same result as on the document-type mismatch,
  for each category value

### Requirement: ERM-002 errors.As gives the limit property and the failure entries

For an error of an error situation of [ERR-001], `errors.As` to the error type of the package SHALL
succeed. The error type SHALL give these values:

1. The limit property of [ERR-010], as the name of the limit. The empty string is no limit.
2. The structured entries of [PRS-006].
3. Whether the list of entries is incomplete ([PRS-012]).
4. The version property of [PRS-027], as the declared version and the active release. No value
   is no version property.

#### Scenario: ERM-002.01 An error without the limit property

- **WHEN** the package reports a parse error that carries no limit property
- **THEN** `errors.As` gives the error type, and its limit name is the empty string

#### Scenario: ERM-002.02 An error with the version property

- **WHEN** the active release is `1.2.3`, and the package reports a parse error for a catalog
  whose `oscal-version` is `2.0.0`
- **THEN** `errors.As` gives the error type, and its version property holds the declared version
  `2.0.0` and the active release `1.2.3`

#### Scenario: ERM-002.03 An error without the version property

- **WHEN** the package reports a parse error for an input that is not JSON
- **THEN** `errors.As` gives the error type, and it has no version property

### Requirement: ERM-003 A failure entry identifies its location with an RFC 9535 Normalized Path

Each failure entry of [ERM-002] SHALL give these values:

1. The location of the failure, as an RFC 9535 Normalized Path in the input. For a constraint
   failure, it is the location that [CNS-017] gives.
2. A message that describes the failure.
3. The `id` of the manifest entry, for a constraint failure of [PRS-015]. For each other failure,
   the empty string.

#### Scenario: ERM-003.01 Location of a member

- **WHEN** a failure entry identifies the `metadata` member of the `catalog` member of the document
  root
- **THEN** its location is `$['catalog']['metadata']`

#### Scenario: ERM-003.02 Location of an array item

- **WHEN** a failure entry identifies the first item of the `controls` array of that `catalog`
  member
- **THEN** its location is `$['catalog']['controls'][0]`

#### Scenario: ERM-003.03 A schema failure has no constraint id

- **WHEN** a failure entry is a schema failure
- **THEN** its constraint `id` is the empty string

[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-009-error-categories-form-a-tree
[ERR-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-010-an-error-can-carry-portable-properties
[PRS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-006-schema-validation-failures-carry-structured-error-detail
[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
[PRS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-015-a-constraint-failure-is-a-parse-failure-that-names-its-constraint
[PRS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-027-a-parse-error-carries-the-version-property-of-another-release
[CNS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-017-a-document-meets-the-manifest-when-no-entry-fails-for-it
[ERM-002]: #requirement-erm-002-errorsas-gives-the-limit-property-and-the-failure-entries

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
