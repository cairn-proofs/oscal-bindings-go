# Spec Delta

## MODIFIED Requirements

### Requirement: PRO-003 The timestamp is the text of last-modified

The `last-modified` of the result SHALL be `timestamp`, with no change. A `timestamp` that does not
conform to the definition `DateTimeWithTimezoneDatatype` of the vendored schema gives a catalog
that does not conform. After the checks of [PRR-001], the operation SHALL then report the
resolution-error category of [ERR-009], as [PRR-002] states, and SHALL NOT call the resolver.

#### Scenario: PRO-003.01 A timestamp with no timezone

- **WHEN** the timestamp is `2026-01-02T00:00:00`
- **THEN** the operation reports the resolution-error category, and does not call the resolver

#### Scenario: PRO-003.02 The text of the timestamp

- **WHEN** the timestamp is `2026-01-02T00:00:00.500+00:00`
- **THEN** the `LastModified` of the metadata of the result is `2026-01-02T00:00:00.500+00:00`

#### Scenario: PRO-003.03 The check of the base URI comes first

- **WHEN** the base URI is `p/profile.json`, and the timestamp is `2026-01-02`
- **THEN** the operation reports the reference-error category

