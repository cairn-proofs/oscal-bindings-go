# Tasks

## 1. The pin, the install run and the config (design decision 1)

- [x] 1.1 Download `oscal-bindings-specs-0.14.0+oscal.1.2.3.tar.gz` and `SHA256SUMS` of the release
  `v0.14.0+oscal.1.2.3` to a temporary directory. Run checks 1 to 3 of
  <https://github.com/cairn-proofs/oscal-bindings-specs#verify-a-release> with `<version>`
  `0.14.0+oscal.1.2.3`. Check that each exits 0, and that `shasum -a 256` of the archive prints
  `6903f31a95c724dd033cf9f805279e82dcdcb6379cd7364f7ac560e98b65c60c`. Stop and report if a check
  fails.
- [x] 1.2 In `internal/specpin/specpin.go`, set `Version` to `0.14.0+oscal.1.2.3`, `SHA256` to the
  hash of task 1.1, and `ArchiveURL` to
  `https://github.com/cairn-proofs/oscal-bindings-specs/releases/download/v0.14.0%2Boscal.1.2.3/oscal-bindings-specs-0.14.0%2Boscal.1.2.3.tar.gz`
  (keep the split into two string literals). Run `mise run archive`. Check that
  `mise exec -- sh -c 'shasum -a 256 "$OSCAL_SPECS_ARCHIVE"'` prints the hash of task 1.1.
- [x] 1.3 Set `pin.sha256` of `openspec/traceability.json` to the hash of task 1.1. Do not edit
  `pin.archive`. Check that `go test ./internal/specpin` fails only for `pin.archive`.
- [x] 1.4 Extract the archive of `.cache/oscal-bindings-specs.tar.gz` to a temporary directory
  `<extracted>`. In the root of the repository, run
  `mise exec -- sh <extracted>/templates/binding/bin/install.sh --openspec`, and note the store id
  that it prints. Then run
  `node <extracted>/templates/binding/bin/check-binding.mjs --contract-store <extracted>`. Check that
  each failure has the rule `record-contract`, `record-corpus` or `record-requirements`. Check that
  `pin.archive` is the URL of task 1.2, that `go test ./internal/specpin` passes, that
  `docs/conformance.md` exists, and that `git diff openspec/spec-ids.yaml` is empty.
- [x] 1.5 Check that `AGENTS.md` starts with `<!-- BEGIN oscal-bindings-specs -->`, that the block
  ends with `<!-- END oscal-bindings-specs -->`, and that `git diff AGENTS.md` shows no line below
  the end marker.
- [x] 1.6 In `openspec/config.yaml`, set the `id` of the `references` entry to the store id of
  task 1.4. Change no other line: the changed preset `sha` stays. Check that
  `git diff openspec/config.yaml` shows only the preset `sha` and the `id`, that
  `openspec validate --all --strict` exits 0, and that
  `openspec show binding-surface --type spec --store <store id>` shows SRF-023.

## 2. The byte copy and the counts (design decisions 2 and 8)

- [x] 2.1 Copy `manifest/1.2.3/constraints.json` of `<extracted>` to
  `internal/constraint/constraints.json` with no change. Run `go generate ./oscal/v1`. Check that
  `git diff --stat oscal/v1` is empty, that `go run ./internal/cmd/gen -check` exits 0, and that
  `go test ./internal/constraint ./internal/schemacheck -run 'Copies|Copy|Entries'` passes.
- [x] 2.2 Set the counts of design decision 8: 632 in `TestLoadCorpus` and `TestReadCases`, the
  `-file` suffix rule of the input check of `TestLoadCorpus`, 555 for `manifestQueryCount`, 51 and
  the message `want the 50 schema-failure cases and unknown-root` in `TestEntryCountsOfTheCorpus`,
  and 22 in `TestLoadReadsConditional`, which also checks `CLI-001` and `YML-012` and names them in
  its message. Check that `go test ./internal/conformance -run 'TestLoadCorpus|TestReadCases'`,
  `go test ./internal/query -run TestManifestQueriesCompile` and
  `go test ./internal/reqstatus -run TestLoadReadsConditional` pass.

## 3. The record entries (design decision 3)

- [x] 3.1 Edit `operations` of `openspec/traceability.json` as the table of design decision 3
  states, in place and with no repeated identifier. Give `SerializeOption` and `Compact` the form
  `{"name": "<name>", "binding-local": "OPS-005"}`. Check that the checker of task 1.4 reports no
  `[record-contract]` and no `[record-local]` failure, and that
  `jq -r '.operations[].requirements[]?' openspec/traceability.json | grep -E '^(BMB-005|ERR-00[3-8]|ERR-01[4-6]|FAC-002|GEN-00[1-4]|PRR-0(04|22|24|31|43|50|53)|PRS-0(05|11|24)|SER-00[23]|SRF-0(04|21))$'`
  prints nothing.

## 4. The registrations and the reqstatus tests (design decisions 4 and 5)

- [x] 4.1 Change the seven `//spec:proves` lines as the table of design decision 4 states. Add
  `//spec:proves GEN-005.01` as the last line of a new doc comment of `TestCollisionNamesExist` in
  `oscal/v1/models_test.go`, after an empty `//` line. Check that `gofmt -l internal oscal` prints
  nothing.
- [x] 4.2 In `internal/cmd/reqstatus/main_test.go`, make `copyRecord` stale PRS-004 in place of
  PRS-005, make `TestUpdateIsIdempotent` check PRS-004, and expect the stdout line
  `GEN-006: not-implemented It has no passing corpus case`. Update the comment of `copyRecord`.
  The test runs in task 8.3, after the statuses exist.

## 5. The corpus runner (design decision 6)

- [x] 5.1 Add `Departure` to `ExpectedConstraint`, `ExpectedDeparture` and
  `Case.ExpectedDepartures`, `expected-departures` in `operationFields["parse"]`,
  `sameDepartures`, and the triple comparison of `sameConstraints`, as items 1 and 2 of design
  decision 6 state. Add tests in `internal/conformance` for an absent, an empty and a filled
  `expected-departures`, for a `departure` in `expected-constraints` that the entries do not carry,
  and for a case with no departure that passes. Check that
  `go test ./internal/conformance -run 'Case|Parse|Constraint|Departure'` passes.
- [x] 5.2 Add `expected-version-property` to `operationFields["yaml-parse"]` and the check of item
  3 of design decision 6. Add tests in `internal/conformance/yaml_test.go` for `null`, for an
  object that matches, and for an object that does not match. Check that
  `go test ./internal/conformance -run YAML` passes.
- [x] 5.3 Add the six `Adapter` methods with doc comments, their entries in `operationFields` and
  `operationForms`, their branches in `run`, and `report`, as items 4 to 7 of design decision 6
  state. Add the six methods to `fakeAdapter`, and the six methods that return
  `nil, nil, conformance.ErrNotImplemented` to the adapter of `oscal/v1/conformance_test.go`. Add
  tests with `fakeAdapter` for a passing report, a category with a document, an entry with no
  constraint id, a typed report of another root key, a `-file` path that the error does not name,
  and `ErrNotImplemented`. Check that `go vet ./internal/conformance ./oscal/v1` passes and that
  `go test ./internal/conformance` passes.

## 6. The documents that wait for a follow-up issue (design decision 7)

- [x] 6.1 Add `internal/followup/followup.go` with the license header, the package comment and
  `Documents` with the 17 documents of design decision 7, each with 76. Add
  `internal/followup/followup_test.go` with `TestEachListedDocumentWaitsForItsIssue`. Check that
  `go test ./internal/followup` passes, and that it fails when one entry of `documents/valid/` is
  replaced for a moment by `documents/valid/catalog.json`.
- [x] 6.2 Use `followup.Documents` in the four places of design decision 7 items 1 to 3. Check that
  `go test ./internal/schemacheck ./oscal/v1/yaml` passes, and that
  `go test ./oscal/v1 -run 'TestValidCorpusDocuments|TestSerializeTheValidCorpus|TestTypedParsers'`
  passes.

## 7. The pattern of the record schema (design decision 9)

- [x] 7.1 Change `compileRecordSchema` in `oscal/v1/traceability_test.go` to remove
  `properties.report.pattern` before the compile, and make `TestTraceabilityRecord` fail when the
  record has a member `report`. Check that
  `go test ./oscal/v1 -run 'TestRecordSchemaChecksThePin'` passes. `TestTraceabilityRecord` runs in
  task 8.3.

## 8. The corpus result, the statuses and the report (design decisions 5 and 11)

- [x] 8.1 Run `rm -f .cache/corpus-results.json`, then
  `go test ./oscal/v1 -run '^TestConformance$' -corpus-results "$PWD/.cache/corpus-results.json" || test -s "$PWD/.cache/corpus-results.json"`.
  Write each case that fails or does not run to
  `oscal/v1/testdata/conformance-expected-failures.txt`, under the comment line of its issue, by
  the table of design decision 11, in the order #76, #77, #78, #79, #82. Fix each failing case
  that matches no row. Then run `rm -f .cache/corpus-results.json` and the `go test` command
  again, and repeat the write, the fix and the run until the results file has no unlisted failed
  case (`failed` is empty). The results file of the first run holds `expected: []`, so only the
  last run gives a file that matches the record. Then run
  `node <extracted>/templates/binding/bin/check-binding.mjs --contract-store <extracted> --write --results .cache/corpus-results.json`.
  Check that `go test ./oscal/v1 -run '^TestConformance$'` passes, and that `corpus.cases` is 632.
- [x] 8.2 Write `not-offered` by hand for CLI-001 to CLI-008, SRF-023 and SRF-024 in
  `requirements` of `openspec/traceability.json`. Run `go run ./internal/cmd/reqstatus`. Check that
  REF-012 and SRF-020 keep `not-offered`, that the record has no retired identifier in
  `requirements`, and that GEN-005, SRF-001 and SRF-015 are `implemented`. For each other
  requirement that was `implemented` and is now `not-implemented`, check that the line of
  `reqstatus` names only expected-failure cases.
- [x] 8.3 Run the install command of task 1.4 again, and then the checker of task 1.4. Check that
  the checker exits 0, which covers SRF-015.03, SRF-015.04, SRF-016.07 and SRF-016.08, that `badge`
  starts with `0.14.0+oscal.1.2.3 |`, and that `docs/conformance.md` names the pin of task 1.1.
  Check that `go test ./internal/reqstatus ./internal/cmd/reqstatus` passes, and that
  `go test ./oscal/v1 -run 'TestTraceabilityRecord'` passes.

## 9. The specs and the documentation (design decisions 10 and 12)

- [x] 9.1 Edit the link definitions of `openspec/specs/` and the links of `docs/limits.md`,
  `docs/regex.md` and `docs/yaml.md` as items 1 to 4 of design decision 10 state. Check that
  `grep -rn 'v0\.13\.0' openspec/specs docs/limits.md docs/regex.md docs/yaml.md` finds nothing,
  that each anchor of item 2 is the GitHub anchor of a heading of the spec of `<extracted>` that its
  link names, and that the checker of task 1.4 reports no `[citation]` and no `[link]` failure.
- [x] 9.2 Edit `DEVELOPING.md` as item 1 of design decision 12 states, and the example of the
  section "The requirement statuses" as design decision 10 states. Check that
  `grep -n '0\.13\.0\|GEN-00[1-4]' DEVELOPING.md` finds nothing.
- [x] 9.3 Edit `README.md`, the section "Binding notes" of `AGENTS.md`, and the two files of
  `.agents/summary/`, as items 2 to 4 of design decision 12 state. Check that
  `grep -n '572' README.md` and `grep -rn '0\.13\.0' .agents/summary` find nothing, and that the
  checker of task 1.4 exits 0 after the edit of `AGENTS.md`.

## 10. The integration checks

- [x] 10.1 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and
  `mise run lint`. Check that
  each exits 0.
- [x] 10.2 Stage the changed files with `git add -u` and each new file by its path (not `.kiro/`
  and not `.cache/`). Run `mise exec -- .githooks/pre-commit`. Check that it exits 0.

## Workflow follow-up

- The pull request closes issue #75 when it merges.
