# Spec Delta

## ADDED Requirements

### Requirement: EOP-006 No failure of an element carries a departure

No failure in the `Failures` of an `ElementResult` SHALL carry a departure. Its `Departure` SHALL
be the empty string, because a failure of an element is not an entry of a parse error.

#### Scenario: EOP-006.01 A failure of a rule with a departure

- **WHEN** a result is for a `parameter` element with a `label` and no `id`
- **THEN** `Failures` has one failure with the location `$[0]`, and its `Departure` is the empty
  string
