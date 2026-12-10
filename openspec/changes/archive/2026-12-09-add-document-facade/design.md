# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. These facts of the current code and of the
pinned archive shape the design:

1. `OscalDocument` is a sealed interface in `models_gen.go`. The eight wrappers, such as
   `*CatalogDocument`, implement it. Each wrapper holds its body as a value field, such as
   `Catalog Catalog`. Each body has `Uuid string` and `Metadata Metadata`, and `Metadata` has
   `OscalVersion string`.
2. Each datetime of the model is a Go `string` that holds the text of the document. `Task.Timing` is
   the union `TaskTiming` with the three branches `*TaskTimingWithOnDate`,
   `*TaskTimingWithDateRange` and `*TaskTimingWithAtFrequency`. `Task.Tasks` holds the nested
   tasks. `Result.Start` is a `string`, and `Result.End` is a `*string`.
3. The schema pattern of `DateTimeWithTimezoneDatatype` allows seconds from 00 to 59 and any count
   of fraction digits. `time.Parse` keeps nine fraction digits and drops the others with no error.
4. `oscalerr.NewAccessError` and the alias `ErrAccess` exist. `Serialize` gives an error with no
   category for a nil document and for a value that no OSCAL JSON text can represent.
5. The adapter of the conformance runner has the methods `Facade(in Input) (FacadeResult, error)`
   and `AssessmentPeriod(text string) (start, end *string, err error)`. Both return
   `ErrNotImplemented` today. The runner already checks the results of both operations.

## Goals / Non-Goals

**Goals:**

1. One file in `oscal/v1` with no change to the generator, to `models_gen.go` or to an internal
   package.
2. An order of the bounds that is exact for each datetime that the parse path accepts.

**Non-Goals:**

1. A facade for YAML input. Issue [#15] owns the YAML operations.
2. A check of a document that a caller builds in Go, beyond what the order of the bounds needs.

## Decisions

### 1. One constructor takes an `OscalDocument`

`NewFacade(doc OscalDocument) (*Facade, error)` covers both inputs of [FAC-001]: a wrapper is an
`OscalDocument`, and the top-level value of `Parse` is an `OscalDocument`. A nil `doc`, or a nil
pointer to a wrapper, gives an error with no category, as `Serialize` does for a nil document. This
check is the only error of `NewFacade`, so the accessors never fail ([FOP-002]).

Alternative: return `*Facade` with no error and panic for nil. Rejected: the package returns errors
for a nil document, and a panic in a public constructor is a new pattern.

### 2. The facade keeps the wrapper and reads it at each call

`Facade` holds the `OscalDocument` only. Each method runs a type switch on the wrapper and returns a
pointer into it. A zero `Facade` or a nil `*Facade` holds no document, so each method panics with a
message that names `NewFacade` ([FOP-006]). The misuse then shows where it happens, as for the zero
value of a standard-library type that cannot be used. A facade that `NewFacade` returns always holds
one of the eight wrappers, so its accessors never fail. The cost is one switch, so a cache gives no
benefit, and a cache shows old values after the caller changes the wrapper ([FOP-002]).

### 3. `DocumentBody` is a sealed interface in `facade.go`

`DocumentBody` has the unexported method `isDocumentBody()`. `facade.go` declares the method on the
eight body types. Go allows a method in any file of the package of the type, so the generator does
not change. This follows the pattern of `OscalDocument`, and it tells the caller the eight types
that `Body` can give.

Alternative: return `any`. Rejected: the type tells the caller nothing, and a caller that switches
on it gets no help from the compiler.

### 4. The facade parsers call the parse functions

`ParseFacade`, `ParseFacadeString` and `ParseFacadeFile` call `Parse`, `ParseString` and
`ParseFile`, and then `NewFacade`. They return each parse error with no change, so `ErrNotFound`
and the path in its message come from `ParseFile` ([FAC-003]). The names follow the pattern of the
typed parsers, such as `ParseCatalog`.

### 5. `AssessmentPeriod` returns two pointers

`AssessmentPeriod() (start, end *string, err error)`. The corpus README says that a string with no
characters is not an empty bound, so a bound needs a nil value. The two bounds are independent: a
set of results can have a start and no end. The method returns new pointers, so a change through a
bound does not change the document.

Alternative: a struct `Period` with two `*string` fields. Rejected: it adds an exported type for two
values that the method already names.

### 6. The walk keeps document order

The method walks the values in document order and keeps the current start and end:

1. For an Assessment Plan, it walks `Tasks` in order. It reads the timing of a task before the
   nested tasks of that task. An on-date gives one value, which is a start and an end. A
   within-date-range gives its start and its end. At-frequency timing and no timing give no value
   ([FAC-005]).
2. For Assessment Results, it walks `Results` in order. Each result gives `Start` as a start, and
   `End` as an end when it is not nil ([FAC-006]).
3. The method reads each value as decision 7 states, also the first value and a value that it
   does not compare. A value that it cannot read stops the walk with the error of decision 7.
4. The first start and the first end become the current bounds. A new start replaces the current
   start only when its instant is earlier. A new end replaces the current end only when its instant
   is later. A tie keeps the first value ([FAC-007]).

The walk is recursive over `Task.Tasks`. The `json-depth` limit of the parse path limits the depth
of a parsed document.

### 7. The comparison reads the fraction as text

A value is cut into three parts: the first 19 characters (`YYYY-MM-DDThh:mm:ss`), the fraction
digits, and the offset. The fraction is a `.` at character 20 and the digits that follow it. A `.`
with no digit is an error. When there is no `.`, the offset starts at character 20. Thus a value
with any other text between the seconds and the offset is an error. This includes a `,` fraction,
which `time.Parse` accepts. The first 19 characters, joined to the offset, go to `time.Parse` with
the layout `time.RFC3339`. Two values compare first by the `time.Time` of that parse, and then by
the fraction digits, with zeros added at the right of the shorter one. A string compare of two digit
strings of equal length gives the order of their values ([FOP-005]).

A value that has another form, or that `time.Parse` rejects, gives an error with no category that
names the value. Only a document that a caller builds in Go can hold such a value, because the parse
path checks each datetime ([PRS-008]). This follows `Serialize`, which gives an error with no
category for a value that no OSCAL JSON text can represent.

Alternative: `time.Parse` of the whole value, as issue [#12] item 4 proposes. Rejected:
`time.Parse` drops the digits after the ninth, so two values that differ only in the tenth digit
compare as equal, and [FAC-007] item 1 uses all fraction digits.

### 8. The adapter calls the public API

`Facade` in `oscal/v1/conformance_test.go` builds the facade by the form of the input: `ParseString`
and `NewFacade` for no form, `ParseFacade` for `bytes`, and `ParseFacadeFile` for `path`. It then
gives `json.Marshal` of the wrapper, the body and the metadata, and the two strings. Each generated
type has `MarshalJSON`, so `json.Marshal` writes OSCAL JSON. `AssessmentPeriod` calls
`ParseFacadeString` and then the method.

### 9. Traceability

`Facade`, `DocumentBody`, `NewFacade`, `ParseFacade`, `ParseFacadeString` and `ParseFacadeFile` get
entries in `openspec/traceability.json`. `TestTraceabilityRecord` counts the exported functions and
types, and not the methods, and it fails for an entry that names a method. The entry of `Facade`
therefore covers its methods, and cites [FAC-001], [FAC-002], [FAC-004] to [FAC-007], [ERR-007] and
[PRS-008]. `NewFacade` cites [FAC-001]. `DocumentBody` cites [FAC-002]. The three parsers cite
[FAC-003]. [FAC-001] to [FAC-007] get the status `implemented`.

## Risks / Trade-offs

1. [A new OSCAL release adds a document type] → The type switches of the facade have no branch for
   it. `TestDocumentUnion` in `oscal/v1/models_test.go` already fails when `OscalDocument` gets a
   ninth type at a pin move. A new test checks that the body type of each of the eight wrappers
   implements `DocumentBody`, and that exactly eight types do.
2. [A caller changes the body through the pointer that `Body` gives] → This is the intended use.
   The godoc states that the pointers alias the wrapper.
3. [A caller builds a document with an invalid datetime] → `AssessmentPeriod` gives an error that
   names the value, not a wrong order.

[#12]: https://github.com/cairn-proofs/oscal-bindings-go/issues/12
[#15]: https://github.com/cairn-proofs/oscal-bindings-go/issues/15
[ERR-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-007-a-type-restricted-accessor-on-an-unsupported-document-type-is-an-access-error
[FAC-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-001-a-uniform-facade-wraps-any-document-type
[FAC-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-002-the-facade-reads-common-fields-without-type-branching
[FAC-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-003-the-facade-can-be-built-from-text-bytes-or-a-file
[FAC-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-004-the-assessment-period-accessor-is-restricted-to-assessment-plan-and-assessment-results
[FAC-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-005-the-assessment-period-of-an-assessment-plan-aggregates-task-timing
[FAC-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-006-the-assessment-period-of-assessment-results-aggregates-result-dates
[FAC-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-007-the-bounds-of-the-assessment-period-are-datetime-values-ordered-by-instant
[FOP-002]: specs/facade-operations/spec.md#requirement-fop-002-the-facade-reads-the-common-fields-of-each-document-type
[FOP-006]: specs/facade-operations/spec.md#requirement-fop-006-a-facade-with-no-document-panics
[FOP-005]: specs/facade-operations/spec.md#requirement-fop-005-assessmentperiod-compares-each-fraction-digit
[PRS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-timezone-aware-datetimes-are-enforced-where-oscal-requires-them
