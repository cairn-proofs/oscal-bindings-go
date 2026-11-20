# Tasks

## 1. Types and categories ([ERM-001], [ERM-002])

- [x] 1.1 Add `internal/oscalerr` with `Category`, its eight constants, its `Error` method and the
  parent function of design decision 1, and the `Error` and `Failure` types of design decision 2.
  Add `oscal/v1/errors.go` with the aliases and constants of design decision 4. Check with a table
  test on values `&Error{Category: c}` that `errors.Is` gives the category tree of [ERR-009] for
  each pair of category and target, and the same results after `fmt.Errorf` with `%w` (scenarios
  ERM-001.01, ERR-009.01, ERR-009.02, ERR-006.02, ERR-011.02, ERR-012.03, ERR-013.02).
- [x] 1.2 Add the 11 traceability entries of design decision 8. Check that
  `go test ./oscal/v1 -run TestTraceabilityRecord` passes. Check with a test in `oscal/v1` that
  `errors.As` to `*oscal.Error` succeeds on a wrapped `&oscalerr.Error{...}` literal.

## 2. Constructors ([ERM-002], [ERM-003])

- [x] 2.1 Add the constructors of design decision 5 to `internal/oscalerr`. Check with unit tests
  these results: each constructor gives its category, the message of
  `NewDocumentTypeMismatch("catalog")` names `catalog` (scenario ERR-005.01), `NewLimitExceeded`
  carries the limit (scenario ERR-011.01), and a validation error has an empty limit name and is not
  incomplete (scenarios ERM-002.01, ERR-010.02).
- [x] 2.2 Check with unit tests the rules of [PRS-011], [PRS-012] and [PRS-006] in the constructors:
  a limit error with 100 entries is incomplete and carries the limit name (scenarios PRS-011.01,
  ERR-010.01), a limit error with no entries
  is not incomplete (scenario PRS-012.03), and these calls panic: a limit error with 1 or 99
  entries, a limit error with an empty limit, a validation error with no entries, and an entry with
  an empty location. Check that a constraint entry keeps its `id`, and a schema entry has an empty
  `id` (scenario ERM-003.03).

## 3. File read ([ERR-006], [ERR-012])

- [x] 3.1 Add `readFile` of design decision 6 to `oscal/v1`. Check with tests in a temporary
  directory these results: a missing path gives `ErrNotFound`, not `ErrParse`, and a message that
  names the path (scenarios ERR-006.01, ERR-006.02). A directory, a file without read permission and
  a loop of symbolic links give `ErrRead`, neither `ErrParse` nor `ErrNotFound`, and a message that
  names the path (scenarios ERR-012.01 to ERR-012.03). The permission test skips when the effective
  user id is 0.

## 4. Documentation

- [x] 4.1 Add the section "Errors" to `oscal/v1/doc.go`, and the doc comments of the aliases of
  design decision 4, and an `Example` test that tests a category
  with `errors.Is` and reads the entries with `errors.As`. Check that
  `go test ./oscal/v1 -run Example` passes and `go vet ./...` shows no problem.

## 5. Integration and archive

- [x] 5.1 Check that `go test ./...`, `go vet ./...` and `go run ./internal/cmd/gen -check` pass.
- [x] 5.2 Archive the change. In the same commit, add the prefix `ERM` with the capability
  `error-values` and `next: 4` to `openspec/spec-ids.yaml`. Check that the checks of the section
  "Checks before each commit" of `AGENTS.md` pass.

## Workflow follow-up

- Close #4 after the merge.

[ERM-001]: specs/error-values/spec.md#requirement-erm-001-the-category-test-is-errorsis-with-a-category-value
[ERM-002]: specs/error-values/spec.md#requirement-erm-002-errorsas-gives-the-limit-property-and-the-failure-entries
[ERM-003]: specs/error-values/spec.md#requirement-erm-003-a-failure-entry-identifies-its-location-with-an-rfc-9535-normalized-path
[ERR-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-006-a-missing-file-is-a-not-found-error
[ERR-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-009-error-categories-form-a-tree
[ERR-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-012-a-path-that-cannot-be-read-is-a-read-error
[PRS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-006-schema-validation-failures-carry-structured-error-detail
[PRS-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-011-a-binding-can-limit-the-structured-entries-of-a-parse-error
[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
