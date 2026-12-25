# Spec Delta

## MODIFIED Requirements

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

