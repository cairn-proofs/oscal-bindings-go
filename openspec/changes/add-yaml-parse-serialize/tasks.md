# Tasks

## 1. Dependency and file read

- [x] 1.1 Run `go get go.yaml.in/yaml/v4@v4.0.0` now, and run `go mod tidy` after task 3.1 adds the
  first import of the library. Verify that `go.mod` adds only `go.yaml.in/yaml/v4 v4.0.0`, and update
  `.agents/summary/dependencies.md` with the module and its license (Apache-2.0).
- [x] 1.2 Move `readFile` of `oscal/v1/readfile.go` to `internal/oscalerr/readfile.go` as
  `ReadFile`, with its test, and call it from `ParseFile`
  ([design decision 9](design.md#9-the-file-read-moves-to-internaloscalerr)). Verify with
  `go test ./internal/oscalerr ./oscal/v1 -run 'ReadFile|ParseFile|Facade'`.

## 2. Schema type lookup

- [x] 2.1 Add `internal/schemacheck/types.go` with `Cursor`, `ScalarTypes`, `Root`, `Member`,
  `Item` and `Types`, built once from the embedded schema
  ([design decision 2](design.md#2-the-schema-type-lookup-is-a-cursor-over-sets-of-schema-nodes-in-internalschemacheck)).
  Add `types_test.go` with the cases of item 1 of the unit tests in
  [Testability](design.md#testability), and verify with `go test ./internal/schemacheck`.

## 3. YAML to JSON conversion and its limits

- [x] 3.1 Add `internal/yamljson` with `Convert`, the steps of
  [design decision 3](design.md#3-a-new-package-internalyamljson-converts-yaml-to-json-text), the
  faults of [design decision 5](design.md#5-a-fault-of-the-yaml-reader-is-a-parse-error-with-no-entry)
  and the limits of [design decision 4](design.md#4-the-limits-of-the-yaml-parse). Add
  `convert_test.go` with the cases of item 2 of the unit tests in
  [Testability](design.md#testability), including a NUL byte and the boundaries of both alias limits, and verify with
  `go test ./internal/yamljson`.
- [x] 3.2 Add the entries `yaml-alias-nodes` and `yaml-alias-bytes` to `docs/limits.md`. Each entry names
  the operations `yaml.Parse`, `yaml.ParseString`, `yaml.ParseFile`, the eight typed YAML parsers
  and, when the program imports `oscal/v1/yaml`, `ResolveImport`, `ResolveDocumentLink`,
  `CheckRemoteConstraints` and `ResolveProfile`, and states that the budget is for each input or
  target. Add the YAML parse operations to the
  lists of `json-depth`, `constraint-work` and `constraint-failures`, and add the YAML item to
  "Input size". Verify that each limit that `internal/yamljson` names is in the file.

## 4. The package oscal/v1/yaml

- [x] 4.1 Add `oscal/v1/yaml` with `doc.go`, `parse.go` (`Parse`, `ParseString`, `ParseFile` and
  the eight typed parsers) and `serialize.go`
  ([design decision 1](design.md#1-the-public-package-is-oscalv1yaml-with-the-package-name-yaml) and
  [design decision 6](design.md#6-serialize-writes-the-compact-json-as-a-node-tree)). Each new file
  has the license header. Verify with `go vet ./oscal/v1/yaml`.
- [x] 4.2 Add tests for the scenarios of [YOP-001] to [YOP-008], each named in a trailing comment or in the subtest name (`//spec:proves` accepts only a
  scenario of the pinned archive, for example YML-004.01), and an example of `Parse` and `Serialize`. Verify with `go test ./oscal/v1/yaml`.
- [x] 4.3 Add the test of scenario ROP-012.06 that runs `go list -deps` on `oscal/v1` and fails
  for a module path that starts with `go.yaml.in/`. Verify that it passes, and that it fails when a temporary import of
  `internal/yamljson` is added to a file of `oscal/v1`.

## 5. YAML targets of the resolve operations

- [x] 5.1 Add `internal/reference/yaml.go` with `SetYAML`, and change `candidates` and
  `parseTarget` as
  [design decision 7](design.md#7-the-resolve-operations-read-yaml-through-a-hook-that-oscalv1yaml-sets)
  states. Add tests for both modes, with ROP-012.04 and ROP-012.05 in the mode without YAML, each named in a trailing comment or a
  subtest name. Verify
  with `go test ./internal/reference ./internal/profile`.
- [x] 5.2 Add `register.go` to `oscal/v1/yaml`, which calls `reference.SetYAML(yamljson.Convert)`,
  and add tests for ROP-012.01 to ROP-012.03 with `oscal.ResolveImport`, named as in task 5.1, and
  a test of `yaml-alias-nodes` on a YAML resolver target. Then run `go test ./oscal/v1`. The hook
  is set in that test binary through `conformance_test.go`, so change each test that gives a
  non-JSON target and expects the JSON error (start with `profile_test.go:169`,
  `TestResolveProfileImportNotJSON`) to bytes that neither JSON nor YAML accepts, such as `[`.
  Verify with `go test ./oscal/v1/yaml ./oscal/v1`.
- [x] 5.3 Update the godoc of `Resolver`, `ResolveImport`, `ResolveDocumentLink`,
  `CheckRemoteConstraints` and `ResolveProfile` to state that a YAML target is read only when the
  program imports `oscal/v1/yaml`. Verify with `go doc ./oscal/v1 ResolveImport`.

## 6. Conformance runner

- [x] 6.1 Change `Case.YAML` to `*bool` and `Case.Skipped` to skip only `"yaml": false`, with the
  new reason, and update the comments that cite [CFR-001]
  ([design decision 8](design.md#8-the-conformance-runner-offers-yaml)). Change `oscal/v1/constraint_test.go:349` to `c.YAML != nil`, because the test wants the cases
  with no `yaml` field. Update the tests of `internal/conformance` and `internal/reqstatus` that
  use YAML cases as skipped fixtures. Verify with `go vet ./...` and
  `go test ./internal/conformance ./internal/reqstatus -run 'Skip|Corpus|Evaluate|Derive'`.
- [x] 6.2 Add the four YAML methods to the `Adapter`, the YAML operations to `operationFields` and
  `operationForms`, and the YAML steps of the runner, with the generic YAML read for
  `expected-absent-keys`. Add unit tests with a fake adapter for each YAML operation. Verify with
  `go test ./internal/conformance`.
- [x] 6.3 Add the bodies of the YAML methods to `oscal/v1/conformance_test.go`, with calls of
  `oscal/v1/yaml` and `oscal/v1` only. Verify with
  `go test ./oscal/v1 -run 'TestConformance/(yaml-|resolve-import/)'`: the 31 YAML cases pass, and
  the 5 cases with `"yaml": false` are skipped.

- [x] 6.4 Run the YAML test suite cases that `go.yaml.in/yaml/v4@v4.0.0/yts/known-failing-tests`
  lists as load failures, and classify each as valid or invalid YAML 1.2. List the valid inputs
  that the binding rejects in `README.md` and `docs/`, and state in the godoc of `oscal/v1/yaml`
  that they give `ErrParse`. Record the gap against [YML-002] in a new issue of the
  [contract store issue tracker](https://github.com/cairn-proofs/oscal-bindings-specs/issues),
  as the rule "Where a change goes" of `AGENTS.md` directs, and do not work around it in this
  binding.

## 7. Traceability and documentation

- [x] 7.1 Extend `exportedOperations` in `oscal/v1/traceability_test.go` to read `oscal/v1/yaml`
  with the prefix `yaml.`, and add the entries of
  [design decision 10](design.md#10-the-traceability-record-names-the-new-identifiers-with-the-prefix-yaml)
  to `openspec/traceability.json`. Verify with `go test ./oscal/v1 -run TestTraceability`.
- [x] 7.2 Run `go run ./internal/cmd/reqstatus` to write the derived statuses. Verify that YML-001 to YML-010 are `implemented`, and
  that `go test ./internal/reqstatus -run TestRecordStatuses` passes.
- [x] 7.3 Update `README.md` (YAML is offered, and the import of `oscal/v1/yaml` enables YAML
  targets), `DEVELOPING.md` (the YAML skip rule and the evaluator note), the code map of
  `AGENTS.md` outside the markers, and `.agents/summary/` (components, interfaces, workflows).
  Verify that `grep -rn -i "deferred" README.md` finds no line about YAML.
- [ ] 7.4 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and
  `openspec validate add-yaml-parse-serialize --strict`. Verify that each command passes, and that
  `corpus.failed` and `corpus.expected` stay empty. Then run the binding checker with `--write`
  (with `OSCAL_SPECS_ARCHIVE` set, as `DEVELOPING.md` shows) as the last command, to refresh
  `badge`.

## Workflow follow-up

- Archive the change in the pull request that implements it.
- In the archive commit, update `openspec/spec-ids.yaml`: add the prefix `YOP` for
  `yaml-operations` with `next: 9`, set `next` of `ROP` to 13, and run the binding checker.
- [ ] After the archive, in the same pull request: delete the scenarios CFR-001.03 and CFR-001.04
  from `openspec/specs/conformance-run/spec.md`, because `openspec validate` rejects a MODIFIED
  block that omits them. Add a `retired` entry for each to `openspec/spec-ids.yaml` with the reason
  "A binding that offers YAML runs the YAML cases", and run the binding checker. No test cites
  these two scenarios.
- After the merge, set the status of issue [#15] and close it.

[YML-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-002-a-yaml-input-is-one-yaml-12-document-in-utf-8
[#15]: https://github.com/cairn-proofs/oscal-bindings-go/issues/15
[CFR-001]: specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[YOP-001]: specs/yaml-operations/spec.md#requirement-yop-001-parse-and-parsestring-read-a-document-from-yaml
[YOP-007]: specs/yaml-operations/spec.md#requirement-yop-007-the-limit-json-depth-applies-to-a-yaml-input
