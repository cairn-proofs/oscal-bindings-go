# Tasks

## 1. The corpus result of the run ([CFR-003], design decisions 1 and 2)

- [x] 1.1 Add the type `CorpusResult` to `internal/conformance/run.go`, and change `Run` to return
  `(CorpusResult, bool)` as design decision 1 states. Update the callers in `run_test.go` and
  `oscal/v1/conformance_test.go` so that they build. Add the tests 1.1 to 1.4 of the section "Testing" of the design
  to `run_test.go`. Check that `go test ./internal/conformance` passes.
- [x] 1.2 Add `CompareCorpus` to `internal/conformance/run.go`, with the lines of the table of design decision 2,
  sorted. Add one test for each row of the table, and one test for ids in another order that gives `nil`. Each test
  checks that the error names the member and the id. Check that `go test ./internal/conformance` passes, and that
  each test fails when its condition is removed from `CompareCorpus` for a moment.

## 2. The check in `TestConformance` (design decisions 3 and 4)

- [x] 2.1 Change `TestConformance` in `oscal/v1/conformance_test.go` as design decision 3 states: the partial-run
  log, the read of `corpus` from `../../openspec/traceability.json`, and the call of `CompareCorpus` with the message
  that names the section "The corpus result" of `DEVELOPING.md`. Cite CFR-003 in the comment of the test. Check that
  `go test ./oscal/v1 -run '^TestConformance$'` fails with the line `the traceability record has no member corpus`.
  Check that `go test ./oscal/v1 -run '^TestConformance$/^parse-'` logs the partial-run line and passes.
- [x] 2.2 Add the flag `-corpus-results` as design decision 4 states. Run
  `go test ./oscal/v1 -run '^TestConformance$' -corpus-results "$PWD/.cache/corpus-results.json"` in the root of the
  repository. Check that the file holds `{"failed": [], "expected": []}` with two-space indent, and that
  `git status --short` shows no file in `.cache/`. Check that the flag with a partial `-run` pattern fails with
  `-corpus-results needs a run of each case of the corpus` and writes no file.

## 3. The record (design decisions 7 and 8)

- [x] 3.1 Change `"SRF-019": "not-implemented"` to `"SRF-019": "implemented"` in `requirements` of
  `openspec/traceability.json`. Do not change SRF-017 or SRF-018.
- [x] 3.2 Extract the pinned archive (`mise run archive`, then `.cache/oscal-bindings-specs.tar.gz`) to a temporary
  directory. Run
  `node <extracted>/templates/binding/bin/check-binding.mjs --contract-store <extracted> --write --results .cache/corpus-results.json`
  in the root of the repository. Check that it prints `binding check: ok`, that `corpus.cases` is 546, that `failed`
  and `expected` are `[]`, and that `badge` is `0.12.0+oscal.1.2.3 | 89% implemented | 100% pass` (the value that
  [SRF-017] computes for 162 of 182 implemented and empty `failed` and `expected`). Do not edit `corpus` or `badge` by hand.
- [x] 3.3 Check that `go test ./oscal/v1` passes, with `TestConformance` and `TestTraceabilityRecord`.

## 4. The documentation (design decisions 5 and 6)

- [x] 4.1 Add the section "The corpus result" to `DEVELOPING.md` after "The spec pin", with the three steps of design
  decision 5. Add the pin move step of design decision 5 after the step that runs
  `go test ./internal/schemacheck ./internal/constraint`, and number the later steps again. Check that the commands
  of the new section run as written. Step 1 may fail before `corpus` is fresh, and the results file must exist then.
  Record `shasum openspec/traceability.json` before step 3 of the section and check that the later unflagged
  `go test` leaves it unchanged.
- [x] 4.2 Add the CI badge and the release badge of design decision 6 to the badge row of `README.md`, after the
  contract badge. Check that each image URL returns an SVG with
  `curl -sfI <url>` (HTTP 200, `content-type: image/svg+xml`), that the SVG text does not hold `not found` or
  `invalid`, and that each link URL ends in HTTP 200 after redirects:
  `curl -fsSIL -o /dev/null -w '%{http_code}\n' <url> | tail -n 1`.
- [x] 4.3 Update the section "Conformance run" of `.agents/summary/workflows.md`: add the comparison of `corpus` to
  the diagram, and add the refresh of `corpus` to the steps for an operation that gets an implementation. Check that
  the text names the section "The corpus result" of `DEVELOPING.md`.

## 5. The final checks

- [x] 5.1 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and
  `openspec validate --all --strict`. Check that each exits 0.
- [x] 5.2 Add a case id to `oscal/v1/testdata/conformance-expected-failures.txt` for a moment, and check that
  `go test ./oscal/v1 -run '^TestConformance$'` fails with a line that names `corpus.expected` and the id. Restore the
  file, and check that `git diff oscal/v1/testdata` is empty.
- [x] 5.3 Stage the changed files by explicit path. Run `mise exec -- .githooks/pre-commit`, and check that it exits 0.

## Workflow follow-up

- Archive this change in the pull request that implements it, with the `openspec-archive-change` skill. In the same
  commit, set `next` of `CFR` in `openspec/spec-ids.yaml` to 4, and run the binding checker.
- The pull request closes issue #51 when it merges.
- After the merge, check that the CI badge and the release badge in the README on `main` resolve.

[CFR-003]: specs/conformance-run/spec.md#requirement-cfr-003-go-test-checks-the-corpus-result-of-the-traceability-record
