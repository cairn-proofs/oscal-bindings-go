# Proposal

## Why

Issue [#12], a part of [#1], adds the document facade and the assessment period. With the facade, a
caller reads the metadata, the OSCAL version and the body identifier of any document type with no
type switch. Today the package has no facade. The 16 corpus cases of the operations `facade` and
`assessment-period` are in the record of expected failures.

## What Changes

1. The package `oscal/v1` exports the type `Facade` and the function `NewFacade`. `NewFacade` wraps
   an `OscalDocument`, which is one of the eight document wrappers ([FAC-001]).
2. A `Facade` gives the wrapper, the body, the metadata, the OSCAL version and the body identifier
   ([FAC-002]). The body is a value of the new sealed interface `DocumentBody`, which the eight body
   types implement. These accessors return no error. A zero `Facade` holds no document, and its
   methods panic.
3. The package exports `ParseFacade`, `ParseFacadeString` and `ParseFacadeFile`. They build a
   facade from bytes, from text and from a file path. They return the errors of `Parse`,
   `ParseString` and `ParseFile`, which include `ErrNotFound` for a missing path ([FAC-003]).
4. The method `AssessmentPeriod` gives the start and the end of the assessment period of an
   Assessment Plan and of Assessment Results ([FAC-004] to [FAC-006]). Each bound is the text of a
   datetime of the document, or nil for an empty bound. A call on another document type gives an
   `ErrAccess` error ([ERR-007]).
5. `AssessmentPeriod` orders the datetimes by instant, with all fraction digits, and takes the first
   value in document order for a tie ([FAC-007], [PRS-008]). Issue [#12] item 4 proposes
   `time.Parse`. `time.Parse` keeps only nine fraction digits, and the parse path accepts more. The
   comparison therefore compares the fraction digits as text.
6. The adapter of the conformance runner calls the facade operations. The record of expected
   failures loses the 16 case ids.
7. Godoc, `README.md` and the knowledge base describe the facade. The record
   `openspec/traceability.json` gets an entry for each new exported identifier.

## Capabilities

### New Capabilities

- `facade-operations`: the Go form of `Facade`, `DocumentBody`, `NewFacade`, the three facade
  parsers and `AssessmentPeriod`, with the errors of each.

### Modified Capabilities

None.

## Impact

1. `oscal/v1` gets the new file `facade.go` and its tests. The generated file `models_gen.go` and
   the generator do not change.
2. `oscal/v1/conformance_test.go` gets the bodies of `Facade` and `AssessmentPeriod`.
   `oscal/v1/testdata/conformance-expected-failures.txt` loses 16 ids and the part of its comment
   that names the facade and the assessment period.
3. `openspec/traceability.json`: the requirements [FAC-001] to [FAC-007] get the status
   `implemented`. [ERR-007] and [PRS-008] are `implemented` already. The binding checker refreshes
   the `badge` text.
4. `README.md`, `.agents/summary/` and the section "Binding notes" of `AGENTS.md` lose the text
   that says the package has no facade. `oscal/v1/doc.go` lists the facade operations.
5. A new prefix `FOP` in `openspec/spec-ids.yaml`. No new dependency.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#12]: https://github.com/cairn-proofs/oscal-bindings-go/issues/12
[ERR-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-007-a-type-restricted-accessor-on-an-unsupported-document-type-is-an-access-error
[FAC-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-001-a-uniform-facade-wraps-any-document-type
[FAC-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-002-the-facade-reads-common-fields-without-type-branching
[FAC-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-003-the-facade-can-be-built-from-text-bytes-or-a-file
[FAC-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-004-the-assessment-period-accessor-is-restricted-to-assessment-plan-and-assessment-results
[FAC-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-006-the-assessment-period-of-assessment-results-aggregates-result-dates
[FAC-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-007-the-bounds-of-the-assessment-period-are-datetime-values-ordered-by-instant
[PRS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-timezone-aware-datetimes-are-enforced-where-oscal-requires-them
