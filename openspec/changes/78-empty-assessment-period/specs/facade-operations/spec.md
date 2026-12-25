# Spec Delta

## MODIFIED Requirements

### Requirement: FOP-004 AssessmentPeriod gives the bounds as text

A `Facade` SHALL have `AssessmentPeriod() (start, end *string, err error)` for the period of
[FAC-004], [FAC-005] and [FAC-006]. A bound is nil when it is empty. Each other bound is a new
pointer to the datetime text of the document, with no change. For a wrapper that is not
`*AssessmentPlanDocument` or `*AssessmentResultsDocument`, the method SHALL return nil bounds and an
`*Error` in the category `ErrAccess` ([FAC-004]).

#### Scenario: FOP-004.01 A catalog

- **WHEN** a caller requests the assessment period of a facade of a catalog
- **THEN** both bounds are nil, and the error has the category `ErrAccess`

#### Scenario: FOP-004.02 The offset stays as written

- **WHEN** an Assessment Plan has one task with the on-date `2026-05-04T10:30:00-04:00`
- **THEN** the start and the end are both `2026-05-04T10:30:00-04:00`, and the error is nil

#### Scenario: FOP-004.03 Only at-frequency timing

- **WHEN** an Assessment Plan has a task and a nested task, and each has only at-frequency timing
- **THEN** both bounds are nil, and the error is nil

#### Scenario: FOP-004.04 A result with no end

- **WHEN** Assessment Results has one result with the start `2026-03-01T10:00:00Z` and no end
- **THEN** the start is `2026-03-01T10:00:00Z`, and the end is nil

#### Scenario: FOP-004.05 A result with no end before a result with an end

- **WHEN** a caller builds Assessment Results in Go with a first result that has the start
  `2026-03-01T09:00:00Z` and no end, and a second result from `2026-03-01T10:00:00Z` to
  `2026-03-01T11:00:00Z`, and requests its assessment period
- **THEN** the start is `2026-03-01T09:00:00Z`, the end is nil, and the error is nil

[FAC-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-004-the-assessment-period-accessor-is-restricted-to-assessment-plan-and-assessment-results
[FAC-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-005-the-assessment-period-of-an-assessment-plan-aggregates-task-timing
[FAC-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-006-the-assessment-period-of-assessment-results-aggregates-result-dates
