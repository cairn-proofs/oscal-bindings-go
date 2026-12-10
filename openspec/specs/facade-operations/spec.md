# facade-operations Specification

## Purpose
Defines the Go form of the document facade. Covers the facade type, its constructors, the accessors
of the common fields, and the accessor of the assessment period with its errors.

## Requirements

### Requirement: FOP-001 NewFacade wraps a document

The package SHALL export the type `Facade` and `NewFacade(doc OscalDocument) (*Facade, error)` for
the facade of [FAC-001]:

1. For each of the eight document wrappers, `NewFacade` returns a facade and no error.
2. A nil `doc`, or a nil pointer to a wrapper, gives a nil facade and an error with no category.

The method `Wrapper() OscalDocument` of a facade SHALL return `doc`.

#### Scenario: FOP-001.01 Wrap a parsed catalog

- **WHEN** a caller gives the result of `Parse` on a valid catalog to `NewFacade`
- **THEN** the error is nil, and `Wrapper` returns the same `*CatalogDocument` pointer

#### Scenario: FOP-001.02 A nil pointer to a wrapper

- **WHEN** a caller gives a nil `*ProfileDocument` to `NewFacade`
- **THEN** the facade is nil, the error is not nil, and a test for each category is false

### Requirement: FOP-002 The facade reads the common fields of each document type

The package SHALL export the sealed interface `DocumentBody`, which only the eight body types, such
as `*Catalog`, implement. A facade that `NewFacade` returns SHALL have these methods, which read the
wrapper at each call and never fail ([FAC-002]):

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

### Requirement: FOP-003 Three parse functions build a facade

The package SHALL export `ParseFacade(data []byte)`, `ParseFacadeString(text string)` and
`ParseFacadeFile(path string)` for [FAC-003]. Each returns `(*Facade, error)`. Each SHALL run
`Parse`, `ParseString` or `ParseFile` on its argument ([OPS-001], [OPS-002]), and wrap the document
as [FOP-001] states. An error of the parse SHALL be returned with no change, with a nil facade.

#### Scenario: FOP-003.01 A facade from bytes

- **WHEN** `ParseFacade` receives the bytes of a valid profile
- **THEN** the error is nil, and `Wrapper` returns a `*ProfileDocument`

#### Scenario: FOP-003.02 A path that does not exist

- **WHEN** `ParseFacadeFile` receives a path that does not exist
- **THEN** the facade is nil, the error has the category `ErrNotFound`, and its message names the
  path

#### Scenario: FOP-003.03 Text that is not a document

- **WHEN** `ParseFacadeString` receives the text `{}`
- **THEN** the facade is nil, and the error has the category `ErrParse`

### Requirement: FOP-004 AssessmentPeriod gives the bounds as text

A `Facade` SHALL have `AssessmentPeriod() (start, end *string, err error)` for the period of
[FAC-004], [FAC-005] and [FAC-006]. A bound is nil when it is empty. Each other bound is a new
pointer to the datetime text of the document, with no change. For a wrapper that is not
`*AssessmentPlanDocument` or `*AssessmentResultsDocument`, the method SHALL return nil bounds and an
`*Error` in the category `ErrAccess` ([ERR-007]).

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

### Requirement: FOP-005 AssessmentPeriod compares each fraction digit

For the order of [FAC-007], `AssessmentPeriod` SHALL compare two datetimes first by the instant to
the second, and then by the fraction digits, with no limit on their count. It SHALL read each value
as `time.Parse` reads it with the layout `time.RFC3339`. The fraction is a `.` and one or more
digits, and no other text can be between the seconds and the offset. A value that it cannot read
SHALL give nil bounds and an error with no category, and the message names the value.

#### Scenario: FOP-005.01 The tenth fraction digit

- **WHEN** an Assessment Plan has two tasks with the on-dates `2026-03-01T10:00:00.1234567899Z` and
  `2026-03-01T10:00:00.1234567891Z`, in that order
- **THEN** the start is `2026-03-01T10:00:00.1234567891Z`, and the end is
  `2026-03-01T10:00:00.1234567899Z`

#### Scenario: FOP-005.02 Trailing zeros give an equal instant

- **WHEN** an Assessment Plan has two tasks with the on-dates `2026-03-01T10:00:00.50Z` and
  `2026-03-01T10:00:00.5Z`, in that order
- **THEN** the start and the end are both `2026-03-01T10:00:00.50Z`

#### Scenario: FOP-005.03 A value that is not a datetime

- **WHEN** a caller builds an Assessment Plan in Go with one task whose on-date is `tomorrow`, and
  requests its assessment period
- **THEN** both bounds are nil, the error is not nil, a test for each category is false, and the
  message holds `tomorrow`

#### Scenario: FOP-005.04 A comma before the fraction

- **WHEN** a caller builds an Assessment Plan in Go with one task whose on-date is
  `2026-03-01T10:00:00,5Z`, and requests its assessment period
- **THEN** both bounds are nil, the error is not nil, and a test for each category is false

### Requirement: FOP-006 A facade with no document panics

A zero `Facade`, or a nil `*Facade`, holds no document. Each method of [FOP-001], [FOP-002] and
[FOP-004] SHALL panic for it, with a message that names `NewFacade`.

#### Scenario: FOP-006.01 A zero facade

- **WHEN** a caller calls `UUID` on `oscal.Facade{}`
- **THEN** the call panics, and the message names `NewFacade`

#### Scenario: FOP-006.02 A nil facade

- **WHEN** a caller calls `AssessmentPeriod` on a nil `*Facade`
- **THEN** the call panics, and the message names `NewFacade`

[ERR-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-007-a-type-restricted-accessor-on-an-unsupported-document-type-is-an-access-error
[FAC-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-001-a-uniform-facade-wraps-any-document-type
[FAC-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-002-the-facade-reads-common-fields-without-type-branching
[FAC-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-003-the-facade-can-be-built-from-text-bytes-or-a-file
[FAC-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-004-the-assessment-period-accessor-is-restricted-to-assessment-plan-and-assessment-results
[FAC-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-005-the-assessment-period-of-an-assessment-plan-aggregates-task-timing
[FAC-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-006-the-assessment-period-of-assessment-results-aggregates-result-dates
[FAC-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-007-the-bounds-of-the-assessment-period-are-datetime-values-ordered-by-instant
[FOP-001]: #requirement-fop-001-newfacade-wraps-a-document
[FOP-002]: #requirement-fop-002-the-facade-reads-the-common-fields-of-each-document-type
[FOP-004]: #requirement-fop-004-assessmentperiod-gives-the-bounds-as-text
[OPS-001]: ../document-operations/spec.md#requirement-ops-001-parse-and-parsestring-read-a-document-from-bytes-or-text
[OPS-002]: ../document-operations/spec.md#requirement-ops-002-parsefile-reads-a-document-from-a-path
