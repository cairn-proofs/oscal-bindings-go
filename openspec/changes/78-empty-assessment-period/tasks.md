# Tasks

## 1. The rule in AssessmentPeriod

- [x] 1.1 In `oscal/v1/facade.go`, add the field `open bool` to `periodWalk`. In the Assessment
  Results branch of `AssessmentPeriod`, set `w.open = true` for a result with a nil `End`, and keep
  the call `w.add(*r.End, false)` for a result with an end. After the error check, give a nil end
  when `w.open` is true ([design, decisions 1 and 2](design.md#decisions)). Verify that
  `go build ./...` succeeds.
- [x] 1.2 In the doc comment of `AssessmentPeriod`, change item 2 to state that the end is nil when
  one or more results have no end, and is the latest end when each result has one. Verify with
  `go doc ./oscal/v1 Facade.AssessmentPeriod` that the new text shows.
- [x] 1.3 In `oscal/v1/facade_test.go`, add `TestAssessmentPeriodOpenResultFirst` with the comment
  `// FOP-004.05` and `TestAssessmentPeriodBadEndAfterOpenResult` with the comment `// FOP-005`, as
  [design, decision 4](design.md#4-tests) states. Verify that
  `go test ./oscal/v1 -run '^TestAssessmentPeriod'` passes.
- [x] 1.4 In `.agents/summary/workflows.md`, change the sentence on `AssessmentPeriod` to state
  that the end is nil when a result of Assessment Results has no end. Verify with
  `grep -n 'has no end' .agents/summary/workflows.md`.

## 2. The records of the corpus

- [x] 2.1 In `oscal/v1/testdata/conformance-expected-failures.txt`, remove the comment line for #78
  and the ids `assessment-period/open-result` and `assessment-period/open-last-result`. Verify that
  `grep -c assessment-period oscal/v1/testdata/conformance-expected-failures.txt` prints `0`.
- [x] 2.2 Refresh `corpus`, `badge` and `docs/conformance.md` with steps 1 to 3 of the section "The
  corpus result" of `DEVELOPING.md`: `rm -f .cache/corpus-results.json`, then
  `go test ./oscal/v1 -run '^TestConformance$' -corpus-results "$PWD/.cache/corpus-results.json" || test -s "$PWD/.cache/corpus-results.json"`,
  then `mise run archive`, extract `.cache/oscal-bindings-specs.tar.gz` to a new temporary
  directory, and run
  `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive> --write --results .cache/corpus-results.json`.
  Verify that `corpus.expected` of `openspec/traceability.json` holds 19 ids and no
  `assessment-period/` id, that `badge` ends with `100% pass (19 expected failures)`, that
  `docs/conformance.md` has the line `3. Expected failures: 19`, and that
  `go test ./oscal/v1 -run '^TestConformance$'` passes.
- [x] 2.3 Run `go run ./internal/cmd/reqstatus`. Verify that `FAC-006` in `requirements` of
  `openspec/traceability.json` is `implemented`, and that `git diff openspec/traceability.json`
  shows no change in `requirements`. Verify that
  `go test ./internal/reqstatus -run '^TestRecordStatuses$'` passes.

## 3. Checks

- [ ] 3.1 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and
  `mise run lint`. Verify that
  each exits with code 0.
- [x] 3.2 Run the binding checker of the extracted archive of task 2.2 with no `--write`:
  `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive>`
  in the root of the repository. Run `openspec validate --all --strict`. Verify that each exits
  with code 0.
