# Tasks

## 1. The test of SER-001.04

- [x] 1.1 In `oscal/v1/yaml/serialize_test.go`, add the built document `absentFieldsCatalog` and
  the helpers `jsonNulls` and `yamlNulls`, as
  [design, decisions 2 and 4](design.md#decisions) state. Add the imports `encoding/json`,
  `internal/jsontree` and `goyaml "go.yaml.in/yaml/v4"` that they need. Verify that
  `go vet ./oscal/v1/yaml` exits with code 0.
- [x] 1.2 In the same file, add `TestNoSerializationPathWritesNull`. It runs one subtest for
  `built-catalog` and one for each document of `corpusDocuments`, and checks the four paths
  `pretty`, `compact`, `json.Marshal` and `yaml`, as
  [design, decisions 1 to 4](design.md#decisions) state. For `built-catalog`, it also checks that
  `oscal.Parse` of the compact output succeeds. The last lines of its doc comment are an empty
  comment line and `//spec:proves SER-001.04`. Verify that
  `grep -n 'spec:proves SER-001.04' oscal/v1/yaml/serialize_test.go` prints one line.
- [x] 1.3 Run `go test ./oscal/v1/yaml -run '^TestNoSerializationPathWritesNull$' -v`. If a subtest
  reports a null, fix the path as [design, decision 5](design.md#5-a-path-that-writes-null)
  states, run `go run ./internal/cmd/gen` when the fix is in `internal/gen`, and run the test
  again. Verify that the test passes, and that
  `go test ./oscal/v1/yaml -run '^TestNoSerializationPathWritesNull$' -v | grep -c -- '--- PASS: TestNoSerializationPathWritesNull/'`
  prints `40`: the subtest `built-catalog` and one subtest for each of the 39 valid JSON documents
  of the pinned corpus.
- [x] 1.4 In the same file, add `TestNullHelpersFindEachNull`, as
  [design, decision 4](design.md#4-the-null-check-reads-the-output-as-a-tree) states. Verify that
  `go test ./oscal/v1/yaml -run '^(TestNoSerializationPathWritesNull|TestNullHelpersFindEachNull)$'`
  passes, and that `git status --short oscal/v1/yaml` lists only
  `oscal/v1/yaml/serialize_test.go`.

## 2. The records

- [x] 2.1 Run `go run ./internal/cmd/reqstatus`. Verify that `SER-001` in `requirements` of
  `openspec/traceability.json` is `implemented`, that `git diff --exit-code
  openspec/traceability.json` exits with code 0, and that
  `go test ./internal/reqstatus -run '^TestRecordStatuses$'` passes.
- [x] 2.2 Refresh `corpus`, `badge` and `docs/conformance.md` with steps 1 to 3 of the section "The
  corpus result" of `DEVELOPING.md`: `rm -f .cache/corpus-results.json`, then
  `go test ./oscal/v1 -run '^TestConformance$' -corpus-results "$PWD/.cache/corpus-results.json" || test -s "$PWD/.cache/corpus-results.json"`,
  then `mise run archive`, extract `.cache/oscal-bindings-specs.tar.gz` to a new temporary
  directory, and run
  `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive> --write --results .cache/corpus-results.json`
  in the root of the repository. Verify that
  `git diff --exit-code openspec/traceability.json docs/conformance.md` exits with code 0, that
  `badge` is `0.14.0+oscal.1.2.3 | 96% implemented | 100% pass`, and that
  `go test ./oscal/v1 -run '^TestConformance$'` passes.

## 3. Checks

- [x] 3.1 Run `go vet ./...`, `go run ./internal/cmd/gen -check` and `mise run lint`. Verify that
  each exits with code 0.
- [x] 3.2 Run the binding checker of the extracted archive of task 2.2 with no `--write`:
  `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive>`
  in the root of the repository. Run `openspec validate --all --strict`. Verify that each exits
  with code 0.
