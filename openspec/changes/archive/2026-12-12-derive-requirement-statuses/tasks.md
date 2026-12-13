# Tasks

## 1. Corpus cases for the derivation

- [x] 1.1 Add `Requirements []string` to `conformance.Case`, decoded from `requirements`, and verify
  with a unit test that `round-trip/catalog` of the pinned corpus has PRS-001.01 in it
- [x] 1.2 Add `(Case) Skipped() bool` and call it from `Corpus.Evaluate` (design decision 10, item
  1). Verify with a unit test for the operation `yaml-parse` and for `"yaml": true`, and verify that
  `go test ./internal/conformance ./oscal/v1` passes
- [x] 1.3 Add `ReadCases(archive fs.FS) ([]Case, error)`, make `LoadCorpus` use it, and verify with a
  unit test that it gives 546 cases from the pinned archive and writes no file

## 2. The package `internal/reqstatus`

- [x] 2.1 Implement the scan of design decision 4 in `Load`, with each `Problem` of [RST-001].
  Verify with unit tests on files in `internal/reqstatus/testdata/` for scenarios RST-001.01 to
  RST-001.08, including a fixture with `//go:build race`
- [x] 2.2 Read the index, the scenario headings of the archive, the record entries and the member
  `corpus` in `Load`. Verify with a unit test that a record without `corpus` gives an error that
  names the member (design decision 9, item 2)
- [x] 2.3 Implement `Derive` (design decisions 1 and 2) with the evidence and the reason of each
  result. Verify with the unit tests of design decision 12, item 1, including RST-002.01 to
  RST-002.04 and RST-003.01 to RST-003.03
- [x] 2.4 Implement `Compare` with the failure text of design decision 9, item 5, and verify with
  unit tests for RST-004.01 to RST-004.04
- [x] 2.5 Implement `Rewrite` (design decision 6), and verify with unit tests that the other members
  keep their bytes, the keys are in id order, and a text without `requirements` gives an error

## 3. The command and the record test

- [x] 3.1 Add `internal/cmd/reqstatus` (design decision 5, item 4, and decision 9). Verify that it
  exits 1 and writes nothing for a directive problem, and that a second run does not change the
  record (RST-005.02)
- [x] 3.2 Add `TestRecordStatuses` in `internal/reqstatus/record_test.go`, and verify that it fails
  on the committed record and names PRS-005 and PRS-024 with their corpus cases

## 4. Evidence and record

- [x] 4.1 Add PRS-010 to the entries of `Parse`, `ParseString`, `ParseFile` and the eight typed
  parsers, and CNS-006 to the entry of `ValidateElement` (design decision 7). Verify that
  `TestTraceabilityRecord` passes
- [x] 4.2 For each row of the table of design decision 8, check that the named test proves the
  scenario, and add the line `//spec:proves <scenario>` to its doc comment. Write a test where the
  named test does not prove the scenario. Verify that `go test ./...` reports no directive problem
- [x] 4.3 Refresh the record in the order of design decision 11, item 2: the binding checker with
  `--write --results`, then `go run ./internal/cmd/reqstatus`, then the binding checker with
  `--write`. Verify that `badge` shows the derived share, that PRS-005 and PRS-024 are
  `implemented`, and that the command prints a reason for each `not-implemented` requirement

## 5. Documentation

- [x] 5.1 Update `DEVELOPING.md` as design decision 11, items 1 to 3, say. Verify that no step tells
  a person to give a status, and that the documented commands run as written
- [x] 5.2 Update the section "Binding notes" of `AGENTS.md` as design decision 11, item 4, says, and
  verify that the code map names `internal/reqstatus` and `internal/cmd/reqstatus`

## 6. Integration

- [x] 6.1 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check`, the binding
  checker and `openspec validate --all --strict`, and verify that each one passes
- [x] 6.2 Run `go test ./internal/reqstatus -run '^TestRecordStatuses$'` alone, and verify that it
  gives the same result as the complete run ([RST-004])

## Workflow follow-up

- In the archive commit, add the prefix `RST` for `requirement-status` with `next: 6` to
  `openspec/spec-ids.yaml`, and run the binding checker.

[RST-001]: specs/requirement-status/spec.md#requirement-rst-001-a-test-registers-the-scenarios-that-it-proves-in-a-fixed-form
[RST-004]: specs/requirement-status/spec.md#requirement-rst-004-go-test-fails-when-a-status-of-the-record-differs-from-its-derived-status
