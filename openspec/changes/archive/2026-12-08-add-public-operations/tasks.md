# Tasks

Each group that adds an exported name also adds its entry and the statuses of its requirements to
`openspec/traceability.json` in the same step, because `TestTraceabilityRecord` fails for a name
that has no entry. The entries are in
[design.md, decision 8](design.md#8-the-record-and-the-documents).

## 1. The status check of the traceability test ([SRF-016])

- [x] 1.1 Add `Requirements map[string]string` to the `record` type in
  `oscal/v1/traceability_test.go`. Add `checkStatuses(rec record) error`. It names each entry that
  cites a requirement whose status is not `implemented`, and each cited requirement that has no
  status. Call it in `TestTraceabilityRecord` after the check of the requirement index. Check with
  a unit test in the style of `TestCompareRecordReportsAnIdentifierWithoutAnEntry`: a
  `not-implemented` status gives an error that names the entry and the requirement, a missing
  status gives an error, and an `implemented` status gives none. Check that
  `go test ./oscal/v1 -run TestTraceabilityRecord` passes with the current record.

## 2. Parse operations and the validity check ([OPS-001], [OPS-002], [OPS-004])

- [x] 2.1 Split `parseDocument` in `oscal/v1/codec.go` into `checkDocument(data []byte)
  (jsontree.Value, error)` and `parseDocument`, as design decision 2 states. Check that
  `go test ./oscal/v1` passes with no change to an existing test, and add a unit test that
  `checkDocument` returns a tree for a valid document and a parse error for an invalid one.
- [x] 2.2 Add `Parse`, `ParseString` and `ParseFile` in a new file `oscal/v1/parse.go`, with a
  godoc comment for each. `ParseFile` calls `readFile`. Add `ExampleParse`, `ExampleParseString`
  and `ExampleParseFile` to `oscal/v1/example_test.go`. The file example writes a temporary file
  and removes it. Add the entries `Parse`, `ParseString` and `ParseFile` to the record, and the
  statuses `implemented` for PRS-001, PRS-002, PRS-020, PRS-021, PRS-022 and PRS-023. Check
  scenarios OPS-001.01 to OPS-001.04 and OPS-002.01 to OPS-002.04 with unit tests, and check that
  `go test ./oscal/v1` runs the examples and passes.
- [x] 2.3 Add `Valid` to `oscal/v1/parse.go`. It calls `checkDocument`. Add `ExampleValid`. Add the
  entry `Valid` to the record, and the status `implemented` for ERR-002. Check scenarios OPS-004.01
  to OPS-004.03 with unit tests. For scenario OPS-004.03, build a valid catalog with 600 nested
  groups, which has more than 1000 levels. Check with a test over each `.json` file in
  `documents/valid` and `documents/invalid` of the pinned corpus that `Valid(x)` is true exactly
  when `Parse(x)` reports no error. Add the same equality, and the absence of a panic, to
  `FuzzParseDocument`, and check that `go test ./oscal/v1` runs the seeds.
- [x] 2.4 Change the `Operations` line of the entry `json-depth` in `docs/limits.md`. It names
  `Parse`, `ParseString`, `ParseFile`, `Valid` and the `UnmarshalJSON` method of each document
  wrapper for the reader. Remove the sentence that says that no public operation calls the reader.
  Do not change the measure. Check with `grep -n "no public operation" docs/limits.md` that the
  sentence is gone, and that `go test ./internal/jsontree` passes.

## 3. Typed parsers ([OPS-003])

- [x] 3.1 Add `parseTyped` and the eight typed parsers in `oscal/v1/typed.go`, as design decision
  3 states, with a godoc comment for each. Add `ExampleParseCatalog`, which also shows the
  mismatch error. Add the eight entries to the record, and the status `implemented` for PRS-003.
  Check scenarios OPS-003.01 to OPS-003.04 with a test that gives a valid document of each of the
  eight types to each of the eight parsers, from the `documents/valid` directory of the pinned
  corpus. The parser of the same type returns its wrapper. Each other parser gives
  `ErrDocumentTypeMismatch` with a message that names its own root key. Add a test for scenario
  OPS-003.03. Add the typed parsers to the `Operations` line of the entry `json-depth` in
  `docs/limits.md`, because [PRS-010] requires that line to name each operation that the limit
  applies to. Check with `grep -n "typed parsers" docs/limits.md` that the line shows.
- [x] 3.2 Add the test of decision 3 that fails when `models_gen.go` has a wrapper type with no
  `Parse<T>` function. Check that it passes, and that it fails when the parse function of one type
  is hidden in a copy of the list of exported names.

## 4. Serialize ([OPS-005])

- [x] 4.1 Add `SerializeOption`, `Compact` and `Serialize` in `oscal/v1/serialize.go`, as design
  decision 4 states, with a godoc comment for each. Add `ExampleSerialize` and `ExampleCompact`.
  Add the entries `Serialize`, `SerializeOption` and `Compact` to the record, and the status
  `implemented` for SER-003 and SER-004. Check scenarios OPS-005.01 to OPS-005.04 with unit
  tests. Add a test over each `.json` file in `documents/valid` of the pinned corpus: `Parse`,
  then `Serialize`, then `Parse` gives an equal document. The default output and the `Compact()`
  output have the same canonical form, and that canonical form equals the canonical form of the
  input file (SER-004). Use `conformance.Canonical` for the canonical form. Add `Serialize` to the
  `Operations` line of the entry `json-depth` in `docs/limits.md`, because the encoder applies the
  same limit to the output. Check with `grep -n "Serialize" docs/limits.md` that the line shows.

## 5. The conformance adapter

- [x] 5.1 Give the methods `Parse`, `ParseTyped`, `ParseFile` and `RoundTrip` of the adapter in
  `oscal/v1/conformance_test.go` the bodies of design decision 6. Remove `oscal/v1/export_test.go`
  and the imports of `internal/jsontree` and `internal/schemacheck` from the test file. Remove
  `round-trip/catalog-path`, `parse-typed/wrong-document-type`, `parse-file/missing-file` and
  `parse-file/directory` from `oscal/v1/testdata/conformance-expected-failures.txt`. Change the
  comment of the adapter and the header of that file: they no longer say that the bodies are
  temporary, and they say that each parse case with `expected-constraints` stays listed until the
  constraint manifest is evaluated. Check that `go test ./oscal/v1 -run TestConformance` passes.
  The run fails when a listed case passes or an unlisted case fails, so a pass shows that the four
  cases pass and that no other case changed. Check with
  `grep -n "jsontree\|schemacheck\|ParseDocument" oscal/v1/conformance_test.go` that no line is
  found.

## 6. Documentation

- [x] 6.1 Add a section "Operations" to `oscal/v1/doc.go`. It lists the operations of design
  decision 1, says that one example stands for the eight typed parsers, and says that the parse
  path does not evaluate the constraint manifest yet, so `Parse`, `Valid` and the typed parsers
  accept a document that fails it. Change item 4 of the section "Use of encoding/json": the public
  parse operations report input that is not valid JSON, and nesting over 10000 levels, as a parse
  error. Check with `go doc ./oscal/v1` that the section shows, and with `go vet ./...` that each
  example names an exported identifier.
- [x] 6.2 Change `README.md`. Replace the sentence that says that the module has no operation to
  parse, serialize or validate. Remove item 1 of "Not yet available". Add a short example that
  parses a document and serializes it. Check that the example compiles, by copying it into a
  temporary test file and running `go test` on it, and by removing the file.
- [x] 6.3 Change the section "Binding notes" of `AGENTS.md`. Item 1 of the code map names the
  public operations and no longer says that the package has no parse, serialize or validity
  operation. Gotcha 4 says that the bodies of `Parse` and `RoundTrip` are temporary, so it
  changes: the adapter calls the public API. Do not change the text above that section. Check with
  `grep -n "temporary\|export_test" AGENTS.md` that no line is found.
- [x] 6.4 Change the files of `.agents/summary`. `interfaces.md` lists the new exported names in the
  table of the public API, and lists the rules for a caller. `codebase_info.md` and `components.md`
  drop the statement that no public operation exists and the entry for `export_test.go`.
  `workflows.md` describes the path of `Parse` and `Valid`, and replaces the diagram that starts
  at the adapter. `review_notes.md` drops items 2 and 4 of "Consistency" and recommendation 3.
  `index.md` lists the prefix `OPS`. Check with
  `grep -rn "no public\|temporary\|export_test\|do not exist yet" .agents/summary` that no line
  says that an operation is missing or that a body is temporary.

## 7. Specs and checks

- [x] 7.1 Sync the delta into `openspec/specs/document-operations/spec.md`. Add the prefix `OPS` to
  `openspec/spec-ids.yaml` with the capability `document-operations` and `next: 6`. Check that
  `openspec validate --all --strict` passes.
- [x] 7.2 Extract the pinned archive to a temporary directory. Run
  `node <archive>/templates/binding/bin/check-binding.mjs --contract-store <archive> --record
  openspec/traceability.json --write` to refresh `badge`. Run it again with no `--write`. Check
  that the second run reports no failure, that the ten statuses of design decision 8 are
  `implemented`, and that `badge` shows the new share.
- [x] 7.3 Run the checks of `AGENTS.md`: `go vet ./...`, `go test ./...` and
  `go run ./internal/cmd/gen -check`. Run
  `go test -fuzz=FuzzParseDocument -fuzztime=60s ./oscal/v1`. Check that each passes.

## Workflow follow-up

- Close issue #8 with the pull request. Archive the change in that pull request.
- The issues for the constraint manifest add a step to `checkDocument`. `Parse`, `ParseString`,
  `ParseFile`, `Valid` and the typed parsers then reject a document that fails the manifest. The
  parse cases with `expected-constraints` leave the record, and `doc.go` loses its statement that
  the parse path does not evaluate the manifest.

[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[SRF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
[OPS-001]: specs/document-operations/spec.md#requirement-ops-001-parse-and-parsestring-read-a-document-from-bytes-or-text
[OPS-002]: specs/document-operations/spec.md#requirement-ops-002-parsefile-reads-a-document-from-a-path
[OPS-003]: specs/document-operations/spec.md#requirement-ops-003-a-typed-parser-returns-its-document-wrapper
[OPS-004]: specs/document-operations/spec.md#requirement-ops-004-valid-is-the-validity-check
[OPS-005]: specs/document-operations/spec.md#requirement-ops-005-serialize-writes-a-document-in-the-pretty-or-the-compact-form
