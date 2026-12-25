# Spec Delta

## MODIFIED Requirements

### Requirement: FOP-002 The facade reads the common fields of each document type

The package SHALL export the sealed interface `DocumentBody`, which only the eight body types, such
as `*Catalog`, implement. A facade that `NewFacade` returns SHALL have these methods, which read the
wrapper at each call and never fail ([FAC-001]):

1. `Body() DocumentBody`: a pointer to the body in the wrapper.
2. `Metadata() *Metadata`: a pointer to the metadata of the body.
3. `OSCALVersion() string`: the `oscal-version` of the metadata.
4. `UUID() string`: the `uuid` of the body.

#### Scenario: FOP-002.01 The body and the metadata

- **WHEN** a caller wraps a parsed mapping collection `doc`, and calls `Body` and `Metadata`
- **THEN** `Body` gives the pointer `&doc.MappingCollection`, and `Metadata` gives the pointer
  `&doc.MappingCollection.Metadata`

#### Scenario: FOP-002.02 The version and the identifier

- **WHEN** a caller wraps a parsed Assessment Results document, and calls `OSCALVersion` and `UUID`
- **THEN** the results are the `oscal-version` of its metadata and the `uuid` of its body

#### Scenario: FOP-002.03 A change to the wrapper

- **WHEN** a caller wraps a catalog, then sets a new `Uuid` in the catalog, and then calls `UUID`
- **THEN** the result is the new value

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

