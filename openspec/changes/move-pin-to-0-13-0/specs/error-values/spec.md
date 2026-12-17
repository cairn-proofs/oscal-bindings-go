# Spec Delta

## MODIFIED Requirements

### Requirement: ERM-002 errors.As gives the limit property and the failure entries

For an error of an error situation of [ERR-001], `errors.As` to the error type of the package SHALL
succeed. The error type SHALL give these values:

1. The limit property of [ERR-010], as the name of the limit. The empty string is no limit.
2. The structured entries of [PRS-006].
3. Whether the list of entries is incomplete ([PRS-011], [PRS-012]).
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

[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-010-an-error-can-carry-portable-properties
[PRS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-006-schema-validation-failures-carry-structured-error-detail
[PRS-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-011-a-binding-can-limit-the-structured-entries-of-a-parse-error
[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
[PRS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-027-a-parse-error-carries-the-version-property-of-another-release
