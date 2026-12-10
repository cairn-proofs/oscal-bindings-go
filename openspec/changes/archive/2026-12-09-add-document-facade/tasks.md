# Tasks

## 1. The facade and its common fields ([FOP-001] to [FOP-003])

- [x] 1.1 Add `oscal/v1/facade.go` with `Facade`, `DocumentBody`, the method `isDocumentBody` on the
  eight body types, `NewFacade`, `Wrapper`, `Body`, `Metadata`, `OSCALVersion` and `UUID`, as design
  decisions 1 to 3 state. Each method panics for a zero `Facade` and a nil `*Facade`. Write the
  godoc of each identifier. The godoc states that the pointers of `Body` and `Metadata` alias the
  wrapper. Run `go vet ./oscal/v1`.
- [x] 1.2 Add `ParseFacade`, `ParseFacadeString` and `ParseFacadeFile` to `facade.go`, as design
  decision 4 states, with godoc that names the errors of each.
- [x] 1.3 Add `oscal/v1/facade_test.go` with one test for each scenario of FOP-001 to FOP-003 and
  FOP-006. Add a
  table test that wraps a valid document of each of the eight types from the corpus of the pinned
  archive and checks the five accessors against the JSON of the document. Add a test, in the form of
  `TestDocumentUnion`, that the body type of each of the eight wrappers implements `DocumentBody`,
  and that exactly eight types have `isDocumentBody` (design, risk 1). Check with `go test
  ./oscal/v1 -run Facade`.

## 2. The assessment period ([FOP-004], [FOP-005])

- [x] 2.1 Add the comparison of two datetimes to `facade.go`, as design decision 7 states. Add unit
  tests for: a tenth fraction digit, trailing zeros, values with no fraction, two offsets with one
  instant, a `.` with no digit, a `,` fraction, and a value that `time.Parse` rejects. Check with
  `go test ./oscal/v1 -run Datetime`.
- [x] 2.2 Add the method `AssessmentPeriod`, as design decisions 5 and 6 state, with godoc that
  states the empty bound, the error of each wrong type and the order of a tie. Add one test for each
  scenario of FOP-004 and FOP-005, and one test for each scenario of FAC-007 of the pinned archive
  (FAC-007.01 to FAC-007.03). Add a test that a change through a returned bound does not change the
  document. Check with `go test ./oscal/v1 -run AssessmentPeriod`.

## 3. The conformance run

- [x] 3.1 Replace the bodies of `Facade` and `AssessmentPeriod` of the adapter in
  `oscal/v1/conformance_test.go`, as design decision 8 states. The adapter calls the public API
  only. Remove the 16 case ids of `facade/` and `assessment-period/` from
  `oscal/v1/testdata/conformance-expected-failures.txt`, and remove the facade and the assessment
  period from its header comment. The comment keeps the builders. Check with
  `go test ./oscal/v1 -run TestConformance`, which must pass with no listed case that passes.

## 4. The record, the documents and the archive

- [x] 4.1 Add the entries of `Facade`, `DocumentBody`, `NewFacade`, `ParseFacade`,
  `ParseFacadeString` and `ParseFacadeFile` to `openspec/traceability.json`, as design decision 9
  states. Set the status `implemented` for FAC-001 to FAC-007. Check with
  `go test ./oscal/v1 -run TestTraceabilityRecord`.
- [x] 4.2 Update `README.md` ("Not yet available" item 1 keeps the builders only),
  `oscal/v1/doc.go`, `.agents/summary/` (codebase info, components, interfaces, workflows and the
  index) and the section "Binding notes" of `AGENTS.md`, item 1. Item 1 names the facade operations
  and the file `oscal/v1/facade.go`, and it says that the package has no builder operation yet.
  The sentences of `.agents/summary/codebase_info.md` lines 16 to 17 and
  `.agents/summary/interfaces.md` lines 6 to 7 wrap over two lines, and keep the builders only.
  Check with `grep -rn -i -A1 "facade" README.md oscal/v1/doc.go .agents AGENTS.md`. The check
  passes when no text that it prints says that the facade is missing.
- [x] 4.3 Archive the change in this pull request. Add the prefix `FOP` for `facade-operations`
  with `next` 7 to `openspec/spec-ids.yaml`. Refresh the `badge` with the binding checker of the
  pinned archive and `--write`.
- [x] 4.4 Run the full checks after the archive: `go vet ./...`, `go test ./...`,
  `go run ./internal/cmd/gen -check` and `openspec validate --all --strict`. Then run the pre-commit
  hook on the staged files.

## Workflow follow-up

- Close issue #12 when the pull request merges.
- Update the status of the parent issue #1 after the merge.

[FOP-001]: specs/facade-operations/spec.md#requirement-fop-001-newfacade-wraps-a-document
[FOP-003]: specs/facade-operations/spec.md#requirement-fop-003-three-parse-functions-build-a-facade
[FOP-004]: specs/facade-operations/spec.md#requirement-fop-004-assessmentperiod-gives-the-bounds-as-text
[FOP-005]: specs/facade-operations/spec.md#requirement-fop-005-assessmentperiod-compares-each-fraction-digit
