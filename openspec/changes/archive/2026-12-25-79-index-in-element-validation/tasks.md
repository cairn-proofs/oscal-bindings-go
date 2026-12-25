# Tasks

## 1. The index entries in element validation

- [x] 1.1 In `buildElementEntries` of `internal/constraint/manifest.go`, change the condition
  `len(texts) == 0 || e.Kind == Index || e.Kind == IndexHasKey` to `len(texts) == 0`. In the doc
  comment of `ElementEntries`, replace "and its kind is not index or index-has-key [CNS-018]" with
  a statement that an entry of each kind applies, and that an index holds the keys of the target
  nodes in the element [CNS-018] ([design, decision 1](design.md#1-keep-the-index-entries-in-elemententries)).
  Verify that `go build ./...` succeeds and that
  `grep -n 'IndexHasKey' internal/constraint/manifest.go` shows no line in `buildElementEntries`.
- [x] 1.2 In `TestElementEntries` of `internal/constraint/manifest_test.go`, set the count of
  `catalog` to 76, remove the check that fails for an entry of the kind `Index` or `IndexHasKey`,
  check that `ElementEntries("catalog")` has 20 entries of those kinds, and add a loop over
  `schemacheck.ElementTypes()` that calls `ElementEntries` for each name and checks that the
  entries of those kinds sum to 365. Update the doc comment with the counts
  ([design, decision 4](design.md#4-tests-of-the-element-entries), item 1). Verify that
  `go test ./internal/constraint -run '^TestElementEntries$'` passes.
- [x] 1.3 In `internal/constraint/element_test.go`, change `TestElementIndexEntries` so that the
  `catalog` element gives exactly
  `oscal-metadata-link-reference-index-back-matter-resource $[0]['metadata']['links'][0]`, keep its
  check of the document, and change its doc comment to state the new CEV-010.04. Add
  `TestElementTwoComponentsWithOneIdentifier` for CEV-010.05. Rename `documentWithoutIndexes` to
  `documentWithoutPartialEntries`, make it keep the entries of `Entries()` whose `Partial` is
  false, and change the doc comments of both functions and of
  `TestElementDifferentialWithTheDocument` to match (design, decision 4, items 2 to 4). Verify that
  `go test ./internal/constraint -run '^TestElement'` passes.
- [x] 1.4 In `internal/constraint/scale_test.go`, add `TestWorkLimitCatalogElement`, which checks
  the value of the member `catalog` of the NIST SP 800-53 rev5 catalog with
  `CheckElement(Default, "catalog", value)` and expects no error, no failure and a time below
  `timeLimit` (design, decision 4, item 5). Verify that
  `go test ./internal/constraint -run '^TestWorkLimitCatalog'` passes.
- [x] 1.5 Change the doc comment of `ValidateElement` in `oscal/v1/element.go` as
  [design, decision 6](design.md#6-documentation) item 1 states. In `.agents/summary/workflows.md`
  and in item 2 of `.agents/summary/components.md`, replace the text that says the check leaves out
  `index` and `index-has-key` entries with the new rule (item 2). Verify that
  `grep -rn 'leaves out .index' .agents/summary oscal/v1/element.go internal/constraint` prints
  nothing, and that `go doc ./oscal/v1 ValidateElement` shows the new sentences.
- [x] 1.6 Run `go vet ./internal/constraint ./oscal/v1` and `go test ./internal/constraint`. Verify
  that both exit with code 0.

## 2. CNS-028.04

- [x] 2.1 In `internal/constraint/remote_test.go`, add `TestCheckRemoteTwoIndexNames` with the
  entries, the root and the resolver target of
  [design, decision 3](design.md#3-cns-02804-needs-only-a-test). Its doc comment ends with an empty
  comment line and `//spec:proves CNS-028.04`. Verify that
  `go test ./internal/constraint -run '^TestCheckRemoteTwoIndexNames$' -v` passes and that its
  failures are exactly `a-ref $['doc']['refs'][0]`.
- [x] 2.2 Run `go test ./internal/reqstatus -run '^TestRecordStatuses$'`. Verify that it passes, so
  the directive is accepted and the status of CNS-028 stays `implemented`.

## 3. BMB-002

- [x] 3.1 Run `go test ./oscal/v1 -run '^TestConformance$/^build-rlink$/^hash-wrong-length$' -v`.
  Verify that the output holds `--- PASS: TestConformance/build-rlink/hash-wrong-length`
  ([design, decision 5](design.md#5-bmb-002-needs-no-change)).

## 4. The records of the corpus

- [x] 4.1 In `oscal/v1/testdata/conformance-expected-failures.txt`, remove the line
  `# #79 Apply the index entries of the manifest in element validation.` and the ids
  `element/system-implementation-duplicate-component-uuid` and
  `element/system-implementation-dangling-depends-on`, and keep the three header comment lines.
  Verify that `grep -vc '^#' oscal/v1/testdata/conformance-expected-failures.txt` prints `0`.
- [x] 4.2 Refresh `corpus`, `badge` and `docs/conformance.md` with steps 1 to 3 of the section "The
  corpus result" of `DEVELOPING.md`: `rm -f .cache/corpus-results.json`, then
  `go test ./oscal/v1 -run '^TestConformance$' -corpus-results "$PWD/.cache/corpus-results.json" || test -s "$PWD/.cache/corpus-results.json"`,
  then `mise run archive`, extract `.cache/oscal-bindings-specs.tar.gz` to a new temporary
  directory, and run
  `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive> --write --results .cache/corpus-results.json`
  in the root of the repository. Verify that `corpus.expected` of `openspec/traceability.json` is
  `[]` and `corpus.cases` is 632, that `badge` is `0.14.0+oscal.1.2.3 | 96% implemented | 100% pass`,
  that `docs/conformance.md` has the line `3. Expected failures: 0`, and that
  `go test ./oscal/v1 -run '^TestConformance$'` passes.
- [x] 4.3 Run `go run ./internal/cmd/reqstatus`. Verify that `CNS-018`, `CNS-028` and `BMB-002` in
  `requirements` of `openspec/traceability.json` are `implemented`, that
  `git diff openspec/traceability.json` shows no change in `requirements`, and that
  `go test ./internal/reqstatus -run '^TestRecordStatuses$'` passes.

## 5. Checks

- [x] 5.1 Run `go vet ./...`, `go run ./internal/cmd/gen -check` and `mise run lint`. Verify that
  each exits with code 0.
- [x] 5.2 Run the binding checker of the extracted archive of task 4.2 with no `--write`:
  `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive>`
  in the root of the repository. Run `openspec validate --all --strict`. Verify that each exits
  with code 0.
