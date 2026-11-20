# Tasks

## 1. Canonical form

- [x] 1.1 Add the canonical-form helper of design decision 8 to `internal/conformance`. Check with
  unit tests these results: each example of `docs/canonical-json.md` of the pinned archive gives its
  canonical value, `0.50` gives `0.5`, a `start` that is an integer stays an integer, keys sort by
  UTF-16 code units, and a duplicate key gives an error.

## 2. Case model, adapter and checks

- [x] 2.1 Add the case model, the input value, the adapter interface of design decision 2 and
  `ErrNotImplemented` to `internal/conformance`. Check with a test that `cases.json` of the pinned
  archive reads with no error and gives 358 cases.
- [x] 2.2 Add `Evaluate` of design decision 6 with the checks of the README for the 11 operations,
  the checks of design decision 4, the not-run conditions of design decision 3, and the skip of each
  `yaml-*` operation. Check with fake-adapter tests these results:
  1. For each operation, each expected field and each check of design decision 4, a correct result
     passes and a wrong result fails. The wrong results include an error text without the path, a
     wrong validity check, a constraint list with a missing repeat, a generated `uuid` that does not
     match the pattern, and a `ValidateElement` error where `expected-valid` is `false`.
  2. A `parse` case with `expected-constraints` passes with a different list when the error carries
     a limit name.
  3. `ErrNotImplemented` gives not run (scenario CFR-001.02).
  4. An unknown operation, an unknown `expected` field and an `input-form` that the README does not
     permit give not run.
  5. A `yaml-*` case is skipped (scenario CFR-001.03).
- [x] 2.3 Add the category tree check of design decision 7. Check with tests on errors of the
  `oscalerr` constructors that a document-type mismatch passes for `document-type-mismatch`, that a
  parse error fails for `document-type-mismatch`, that a not-found error fails for `parse-error`, and
  that a category name with no map entry fails the case.

## 3. Expected-failure record and run ([CFR-002])

- [x] 3.1 Add the record reader of design decision 9, and `Verdict`, `Stale`, `Run` and the
  `*testing.T` wrapper of design decision 6. Check with tests that call `Run` with a fake `t`, a
  small corpus, a fake adapter and a record that each of the scenarios CFR-002.01 to CFR-002.04
  gives the stated result for the whole run.

## 4. Corpus test ([CFR-001])

- [x] 4.1 Add `oscal/v1/conformance_test.go` with the adapter of design decision 1, whose 11
  methods return `ErrNotImplemented`, and `TestConformance` with the temporary corpus directory of
  design decision 5. Add `oscal/v1/testdata/conformance-expected-failures.txt` with the 330 cases
  that are not `yaml-*`. Check that `go test ./oscal/v1 -run TestConformance -v` shows 358
  subtests named with the case ids (scenario CFR-001.01), 28 skipped as YAML and 330 skipped as
  expected failures, and that the test passes.

## 5. Integration and archive

- [x] 5.1 Check that `go test ./...`, `go vet ./...` and `go run ./internal/cmd/gen -check` pass.
- [x] 5.2 Archive the change. In the same commit, add the prefix `CFR` with the capability
  `conformance-run` and `next: 3` to `openspec/spec-ids.yaml`. Check that the checks of the section
  "Checks before each commit" of `AGENTS.md` pass.

## Workflow follow-up

- Close #3 after the merge.

[CFR-001]: specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[CFR-002]: specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
