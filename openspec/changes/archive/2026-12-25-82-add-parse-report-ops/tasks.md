# Tasks

Each new Go file starts with the license header of the other Go files of its package. Write each
new test of a binding scenario as a top-level `TestXxx` that names the scenario in a trailing
comment, for example `func TestReportOfConstraintFailures(t *testing.T) { // OPS-006.01`. Start
the name of each new test with `TestReport`. Write a contract scenario only in a `//spec:proves`
line, which ends the doc comment of the test after an empty comment line.

## 1. The JSON report forms

- [x] 1.1 In `oscal/v1/codec.go`, split `checkTree` into `checkTreeEntries` and `checkTree`, and
  add `reportDocument`, as
  [design decision 3](design.md#3-the-parse-path-has-one-constraint-step-for-the-parse-and-the-report)
  states. Give each function a doc comment. Verify: `go vet ./oscal/v1` passes, and
  `go test ./oscal/v1 -run 'Constraint|^TestParse|^TestValid|Departure'` passes.
- [x] 1.2 Add `oscal/v1/report.go` with `ParseReport`, `ParseReportString`, `ParseReportFile`, the
  generic `reportTyped`, and the eight typed report forms `ParseAssessmentPlanReport`,
  `ParseAssessmentResultsReport`, `ParseCatalogReport`, `ParseComponentDefinitionReport`,
  `ParseMappingCollectionReport`, `ParsePlanOfActionAndMilestonesReport`, `ParseProfileReport` and
  `ParseSystemSecurityPlanReport`
  ([design decisions 1, 2 and 5](design.md#decisions)). `ParseReportFile` reads the file with
  `oscalerr.ReadFile`. The doc comment of `ParseReport` cites [PRS-031], states the three rules of
  [design decision 2](design.md#2-a-report-form-returns-three-values), and states that the limits
  of `Parse` apply, with a reference to `docs/limits.md`. The doc comment of each other function
  names the parse function that it extends. Run `gofmt -w oscal/v1/report.go oscal/v1/codec.go`.
  Verify: `go vet ./oscal/v1` passes.
- [x] 1.3 In the doc comment of `Failure` in `oscal/v1/errors.go`, change item 4 to state that an
  entry of a parse error, and a failure that a report form returns, carries the departure of its
  failure. Make the same change in the doc comment of the field `Departure` in
  `internal/oscalerr/oscalerr.go`. In the section "Operations" of `oscal/v1/doc.go`, add an item
  after item 2. It names `ParseReport`, `ParseReportString`, `ParseReportFile` and the typed report
  forms such as `ParseCatalogReport`. It states that each returns the document and the constraint
  failures of a document that fails only the constraint manifest. Renumber the items after it.
  Verify: `go vet ./oscal/v1 ./internal/oscalerr` passes, and
  `grep -c 'ParseReport' oscal/v1/doc.go` prints at least 1.
- [x] 1.4 Add `oscal/v1/report_test.go` in the package `oscal` with one test for each scenario of
  [OPS-006 and OPS-007](specs/document-operations/spec.md), as
  [Testability](design.md#testability) item 1 states. For OPS-006.06, use
  `catalogWithControls(propsControl(2000))` of `constraint_test.go`. For OPS-006.07, use
  `replaceEvaluator(t, workLimitEvaluator{})`. For OPS-007.03, use a valid profile with a
  back-matter resource whose property `published` has the value `zz-invalid`, and first check that
  `Parse` gives a parse error with an entry of `oscal-back-matter-resource-prop-published-datatype`
  for it. For OPS-006.08, use 1001 nested arrays. Verify: `go test ./oscal/v1 -run '^TestReport'
  -v` passes and shows `PASS` for 12 tests.

## 2. The YAML report forms

- [x] 2.1 Add `oscal/v1/yaml/report.go` with `ParseReport`, `ParseReportString`, `ParseReportFile`,
  the helper `reportTyped`, and the eight typed YAML report forms with the names of task 1.2, as
  [design decision 6](design.md#6-the-yaml-report-forms-call-the-json-report-forms) states. The
  doc comment of `ParseReport` cites [YML-012] and states the limits `json-depth`,
  `yaml-alias-nodes` and `yaml-alias-bytes` with a reference to `docs/limits.md`. In the package
  doc comment of `oscal/v1/yaml/doc.go`, add the report forms to the list of operations. Run
  `gofmt -w oscal/v1/yaml/report.go`. Verify: `go vet ./oscal/v1/yaml` passes.
- [x] 2.2 Add `oscal/v1/yaml/report_test.go` in the package `yaml_test` with one test for each
  scenario of [YOP-009 and YOP-010](specs/yaml-operations/spec.md), as
  [Testability](design.md#testability) items 2 and 3 state. The test of YOP-010.02 ends its doc
  comment with the line `//spec:proves YML-012.08`. Verify: `go test ./oscal/v1/yaml` passes, and
  `go test ./oscal/v1/yaml -run '^TestReport' -v` shows `PASS` for 7 tests. For YOP-009.05, use the input of YOP-006.01 (seven levels of anchored
  sequences, ten aliases each).

## 3. The limits

- [x] 3.1 Change `docs/limits.md` as
  [design decision 4](design.md#4-the-limits-apply-to-the-report-forms) states. Add
  `ParseReport`, `ParseReportString`, `ParseReportFile` and the text "the typed report forms" to the
  operations of `json-depth`, `constraint-work` and `constraint-failures`. Add `yaml.ParseReport`,
  `yaml.ParseReportString`, `yaml.ParseReportFile` and the text "the eight typed YAML report forms"
  to the operations of `json-depth`, `constraint-work`, `constraint-failures` and
  `yaml-alias-nodes`. Keep the sentence "The number of entries of a parse error that name a
  constraint." of `constraint-failures`. Verify: `grep -c 'report form' docs/limits.md` prints at
  least 4.
- [x] 3.2 In `TestLimitsDocument` of `internal/constraint/limits_test.go`, require `ParseReport`
  and "the typed report forms" in the entries `constraint-work` and `constraint-failures`. In
  `TestLimitOperationsAreDocumented` of `internal/yamljson/convert_test.go`, add
  `yaml.ParseReport`, `yaml.ParseReportString`, `yaml.ParseReportFile` and "the eight typed YAML
  report forms" to `yamlOperations`. Verify: `go test ./internal/constraint ./internal/yamljson
  -run 'Limit'` passes.

## 4. The corpus run

- [x] 4.1 Give bodies to the six report methods of the adapter in `oscal/v1/conformance_test.go`,
  with the tables `typedReports` and `yamlTypedReports` and the helper `reportJSON`, as
  [design decision 8](design.md#8-the-adapter) states. Replace the comment "does not have an
  implementation yet" of each method with a comment that names the public operation that it calls.
  Add no import. Verify: `go vet ./oscal/v1` passes.
- [x] 4.2 Remove the comment line `# #82 Add the report forms of the JSON and YAML parse
  operations.` and the 17 ids under it from `oscal/v1/testdata/conformance-expected-failures.txt`.
  Verify: `grep -c 'report' oscal/v1/testdata/conformance-expected-failures.txt` prints `0`,
  `grep -cv '^#' oscal/v1/testdata/conformance-expected-failures.txt` prints `2`, and
  `go test ./oscal/v1 -run '^TestConformance$/^(yaml-)?parse-report(-file|-typed)?$' -v` passes and
  shows `PASS` for each of the 17 cases.

## 5. The records

- [x] 5.1 Add the 22 entries of [design decision 9](design.md#9-the-records), item 1, to
  `operations` of `openspec/traceability.json`. Verify: `jq '.operations | length'
  openspec/traceability.json` prints `96`, and `jq -c '.operations[] | select(.name ==
  "ParseCatalogReport" or .name == "yaml.ParseReportFile") | .requirements'
  openspec/traceability.json` prints `["PRS-031","PRS-003","PRS-010"]` and
  `["YML-012","YML-006","PRS-010"]`.
- [x] 5.2 Refresh `corpus`, `badge` and `docs/conformance.md` with steps 1 to 3 of the section
  "The corpus result" of `DEVELOPING.md`. Run `mise run archive` first, and extract
  `.cache/oscal-bindings-specs.tar.gz` to a temporary directory for the binding checker. Verify:
  `go test ./oscal/v1 -run '^TestConformance$'` passes, the `badge` of
  `openspec/traceability.json` ends with `(2 expected failures)`, and `docs/conformance.md` states
  `Expected failures: 2`.
- [x] 5.3 Run `go run ./internal/cmd/reqstatus`. Then run the binding checker with `--write` again,
  as task 5.2 does, with no `--results` option, to refresh `badge` and `docs/conformance.md`.
  Verify: `jq -r '.requirements["PRS-031"], .requirements["YML-012"]' openspec/traceability.json`
  prints `implemented` twice, `docs/conformance.md` states `### not-implemented (6)`, and
  `go test ./internal/reqstatus -run '^TestRecordStatuses$'` and
  `go test ./oscal/v1 -run '^TestTraceabilityRecord$'` pass.

## 6. The guides

- [x] 6.1 In `README.md`, add one sentence after the first sentence of the paragraph "Parse a
  document and write it again." that names `ParseReport`, `ParseReportString`, `ParseReportFile`
  and the typed report forms such as `ParseCatalogReport`, and states that they return the
  document and the constraint failures of a document that fails only the constraint manifest. In
  the section "YAML", add the report forms to the list of operations of the package `yaml`.
  Verify: `grep -c 'ParseReport' README.md` prints at least 2.
- [x] 6.2 In the binding notes of `AGENTS.md`, outside the marker lines: in item 1 of the code
  map, add the report forms in `oscal/v1/report.go` to the document operations, and the YAML report
  forms to the operations of `oscal/v1/yaml`. In item 6, replace the clause that the six report
  methods return `ErrNotImplemented` with a clause that they call the report forms. In
  `.agents/summary/interfaces.md`, add a table row for `ParseReport`, `ParseReportString` and
  `ParseReportFile`, and a row for the eight typed report forms, with their signatures and
  `PRS-031`. In `.agents/summary/components.md`, add `report.go` to item 6 of `oscal/v1` and to the
  list of `oscal/v1/yaml`, and change `YOP-008` to `YOP-010` in item 5 of `oscal/v1/yaml`. Verify:
  `grep -c 'until the report forms have an implementation' AGENTS.md` prints `0`, and
  `grep -c 'report.go' AGENTS.md .agents/summary/components.md` prints at least 1 for each file.

## 7. Checks

- [x] 7.1 Run the binding checker of the extracted archive without `--write`: `node <extracted
  archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive>` in the root
  of the repository. Verify: it exits 0.
- [x] 7.2 Run `go vet ./...`, `go run ./internal/cmd/gen -check`, `go run ./internal/cmd/headers`
  and `mise run lint`. Verify: each exits 0.
- [x] 7.3 Run `openspec validate 82-add-parse-report-ops --strict` and
  `openspec validate --all --strict`. Verify: both exit 0.

[PRS-031]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-031-a-report-form-of-a-parse-operation-returns-the-document-and-its-constraint-failures
[YML-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-012-each-yaml-parse-operation-has-a-report-form
