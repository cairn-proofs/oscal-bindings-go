# Spec Delta

## ADDED Requirements

### Requirement: ROP-013 No failure of CheckRemoteConstraints carries a departure

No failure that `CheckRemoteConstraints` returns SHALL carry a departure. Its `Departure` SHALL be
the empty string, because the failure is not an entry of a parse error. A parse error that the
operation returns carries its departures as each parse error does.

#### Scenario: ROP-013.01 A failure of a remote index entry

- **WHEN** the result of [ROP-009.02] holds its one `Failure`
- **THEN** the `Departure` of that failure is the empty string

[ROP-009.02]: #scenario-rop-00902-a-reference-that-no-document-satisfies
