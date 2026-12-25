# Design

## Context

See [proposal.md](proposal.md#why) for the motivation. The facts below come from the 0.14.0
archive, which has the sha256 `6903f31a95c724dd033cf9f805279e82dcdcb6379cd7364f7ac560e98b65c60c`
of issue [#75], from its [release notes], and from a trial of the pin move in a copy of this
repository.

1. Between the 0.13.0 and the 0.14.0 archives, `schemas/` and `manifest/1.2.3/names.json` do not
   change. `manifest/1.2.3/constraints.json` changes. It still has 320 entries, and 13 entries have
   the new member `departure`. `rawEntry` in `internal/constraint/manifest.go` decodes with
   `encoding/json` and no `DisallowUnknownFields`, so it ignores `departure`. With the new copy,
   `go test ./internal/constraint` passes and `go run ./internal/cmd/gen -check` exits 0.
2. The index has 179 requirements. 29 are retired and 19 are new. The new conditional requirements
   are CLI-001 to CLI-008, SRF-023, SRF-024 and YML-012. The index has 22 conditional requirements
   in total.
3. The corpus has 632 cases. The new case fields are `departure` in an object of
   `expected-constraints`, `expected-departures` on a `parse` case, and
   `expected-version-property` on a `yaml-parse` case. The new operations are `parse-report`,
   `parse-report-file`, `parse-report-typed`, `yaml-parse-report`, `yaml-parse-report-file` and
   `yaml-parse-report-typed`, with 17 cases. `Evaluate` in `internal/conformance/evaluate.go`
   reports a case as not run when it has an expected field that `operationFields` does not list
   for its operation, or an operation that `operationFields` does not hold.
4. With the new pin and no other change, the install script writes `.githooks/pre-commit`,
   `pin.archive`, the block of `AGENTS.md`, `badge` and `docs/conformance.md`, and exits 0. Its
   checker reports 45 `[record-contract]` failures and one `[record-corpus]` failure.
5. With the new pin and no other change, `go test ./...` fails in these tests outside the corpus
   run:
   1. `TestConformingDocumentsPass`, `TestPositiveElements` and `TestEntryCountsOfTheCorpus` of
      `internal/schemacheck`, `TestValidCorpusDocuments`, `TestSerializeTheValidCorpus` and
      `TestTypedParsersAcceptTheirOwnTypeAndRejectEachOther` of `oscal/v1`, and
      `TestEachTypedParserReadsItsOwnType` and `TestSerializeThenParseRoundTrips` of
      `oscal/v1/yaml`. Each fails for the eight new documents `leap-day-date.json`,
      `leap-day-date-1904.json`, `leap-day-date-time.json`, `leap-day-offset.json`,
      `offset-minus-0230.json`, `offset-minus-1400.json`, `offset-plus-1345-date.json` and
      `xsd-white-space.json` of `documents/valid/`, or for the nine new documents
      `date-two-digit-year.json`, `party-without-uuid.json`, `party-without-type.json`,
      `parameter-without-id.json`, `import-without-href.json`,
      `set-parameter-without-param-id.json`, `assessment-subject-without-type.json`,
      `base64-without-padding.json` and `base64-pad-bits.json` of `documents/invalid/`. Each of
      these results needs a rule of [#76] (PRS-007, PRS-028, PRS-032, PRS-033).
   2. `TestLoadCorpus` and `TestReadCases` (632 cases, and the input of the two report `-file`
      cases does not exist), `TestManifestQueriesCompile` (555 distinct queries),
      `TestEntryCountsOfTheCorpus` (51 checked cases), and `TestLoadReadsConditional` (22
      conditional requirements).
   3. `TestTraceabilityRecord` and `TestRecordSchemaChecksThePin`: the new
      `openspec/traceability.schema.json` has a `pattern` for `report` with `(?!`, and Go `regexp`
      rejects it.
   4. `TestRecordStatuses` and `TestUpdateIsIdempotent`, for the retired identifiers of the
      record, of the `//spec:proves` lines and of the fixture of `copyRecord`.
   5. `TestRecordRepeatsThePin` until `pin.sha256` changes.
6. Each test that reads every file of a corpus directory filters the names:
   `internal/canonical/tree_test.go`, `internal/query/corpus_test.go` and
   `oscal/v1/codec_corpus_test.go` keep names with the suffix `.json`, and
   `internal/schemacheck` and `oscal/v1/yaml` glob `*.json`. `LoadCorpus` copies each file of the
   corpus, and reads only `cases.json` and the schema. So `README.md` and
   `document-register.yaml` reach no reader, and step 8 of the issue needs no code.
7. The binding checker of 0.14.0 checks `[record-local]`: a `binding-local` identifier must name a
   requirement of the main specs. It ignores a link that starts with a scheme, so it does not check
   the anchors of the contract links.
8. The working tree has a change of `openspec/config.yaml` that this change did not make: the
   `sha` of the preset. The change keeps it.

## Goals / Non-Goals

**Goals:**

1. The 0.14.0 hook, the binding checker, `go vet ./...`, `go test ./...`,
   `go run ./internal/cmd/gen -check` and `mise run lint` pass.
2. Each case that fails or does not run is an expected failure under the follow-up issue that
   makes it pass, and no other test is skipped for a reason that a follow-up issue does not own.
3. No requirement that is `implemented` today becomes `not-implemented` because a remap drops its
   evidence. A requirement whose every case is an expected failure becomes `not-implemented` until
   its follow-up issue merges, as the derivation of [RST-003] states.

**Non-Goals:**

1. No new behavior of a public operation. [#76] to [#82] own it.
2. No new dependency. `README.md` states three dependencies.
3. No change to a Go doc comment, except the `//spec:proves` lines of decision 4. The pinned
   archive retires the identifiers of those lines, and [RST-001] makes `go test ./...` fail for a
   directive that names an identifier the archive does not have.

## Decisions

### 1. The pin and the install run

Source: tasks 1 and 2 of [#75], and the section "The spec pin" of `DEVELOPING.md`. The steps are in
that order: the three constants, `mise run archive`, `pin.sha256`, then
`mise exec -- sh <extracted>/templates/binding/bin/install.sh --openspec`. The command has no
`--sha256`, no `--record` and no `--hooks-dir`, because the first install used the defaults. The
script exits 0 when its checker fails, so each run is followed by
`node <extracted>/templates/binding/bin/check-binding.mjs --contract-store <extracted>`. In the
trial, the first run reported the 45 `[record-contract]` failures and the `[record-corpus]` failure.
A later run can report `[record-requirements]` failures for the new and the retired statuses. These
failures are expected. Decisions 3, 5 and 11 remove them.

The archive is verified with checks 1 to 3 of
<https://github.com/cairn-proofs/oscal-bindings-specs#verify-a-release>. Check 4 needs a clone of
the contract store, and `AGENTS.md` states that no step of a pin move needs a clone.

`openspec/config.yaml` gets the store id that the script prints in its `references` entry. The
edit changes only that line, and keeps the change of the preset `sha` (context item 8).

### 2. The byte copy

Source: task 3 of [#75]. `manifest/1.2.3/constraints.json` of the archive replaces
`internal/constraint/constraints.json` with no change. The other two copies stay, because their
bytes are equal (context item 1). `go generate ./oscal/v1` runs, and `git diff oscal/v1` must
stay empty.

### 3. The remap of the record

Source: task 4 of [#75], read with the `replaced_by` and the `reason` of each retired identifier in
`openspec/spec-ids.yaml` of the archive. A retired identifier is replaced in its place by the
requirement that holds its rule. A replacement that the entry already cites is not added again.
The entries change as follows:

| Entry | Removed | Added |
|---|---|---|
| `Error` | ERR-003, PRS-011 | PRS-022 |
| `Failure` | ERR-003 | PRS-022 |
| `ErrParse` | ERR-004 | PRS-001 |
| `ErrDocumentTypeMismatch` | ERR-005 | PRS-003 |
| `ErrNotFound` | ERR-006 | PRS-002 |
| `ErrAccess` | ERR-007 | FAC-004 |
| `ErrUnknownElementType` | ERR-008 | ELV-003 |
| `ErrReference`, `ErrIntegrity`, `ErrResolution` | ERR-014, ERR-015, ERR-016 | ERR-009 |
| `Parse`, `ParseString` | ERR-004 | none (PRS-001 stays) |
| `ParseFile` | ERR-006 | none (PRS-002 stays) |
| The eight typed parsers | ERR-005 | none (PRS-003 stays) |
| `Serialize` | SER-003 | none (SER-004 stays) |
| `SerializeOption`, `Compact` | `requirements` (SER-003 only) | `binding-local`: OPS-005 |
| `ValidateElement` | ERR-008 | none (ELV-003 stays) |
| `Facade` | FAC-002, ERR-007 | none (FAC-001 and FAC-004 stay) |
| `DocumentBody` | FAC-002 | FAC-001 |
| `NewHash`, `NewRlink`, `NewResource` | BMB-005 | none (BMB-001, BMB-002, BMB-003 stay) |
| `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` | ERR-014, ERR-015 | ERR-009 |
| `ResolveProfile` | PRR-004, PRR-022, PRR-024, PRR-031, PRR-043, PRR-050, ERR-016 | ERR-009 |

`SerializeOption` and `Compact` cite only SER-003, which has no successor, and the record schema
needs a requirement or `binding-local` for each entry. Each entry becomes
`{"name": "<name>", "binding-local": "OPS-005"}` with no member `requirements`. [OPS-005] already
defines `Serialize`, `SerializeOption` and `Compact()`, and its delta only drops [SER-003]. This
departs from task 5 of the issue, which adds a new requirement: a new OPS-006 would repeat the rule
of OPS-005, and the checker rule `[record-local]` would fail for it until the archive step syncs it
into the main specs (context item 7). The user chose to cite OPS-005.

ERR-004 has no `replaced_by`. Its reason names one requirement for each rule. `ErrParse` takes
PRS-001, as task 4.1 of the issue lists. Each requirement in the column "Added" is `implemented` in
the record today, so `TestTraceabilityRecord` accepts it.

### 4. The registrations of the evidence

Source: task 9 of [#75] and [RST-001]. `TestRecordStatuses` and `go run ./internal/cmd/reqstatus`
fail for each `//spec:proves` line that names a scenario that the archive does not have, and take
no evidence from that line. They also fail for a line that names no identifier. The lines change as
follows:

| File | Line now | Line after |
|---|---|---|
| `internal/gen/emit_test.go` | `//spec:proves GEN-002.01` | removed, with the empty `//` line above it |
| `internal/gen/manifest_test.go` | `//spec:proves GEN-001.01 GEN-003.02` | removed, with the empty `//` line above it |
| `internal/gen/manifest_test.go` | `//spec:proves GEN-004.01` | removed, with the empty `//` line above it |
| `internal/gen/names_test.go` | `//spec:proves GEN-005.02` | removed, with the empty `//` line above it |
| `internal/schemacheck/markup_test.go` | `//spec:proves PRR-053.01` | `//spec:proves PRR-038.05` |
| `oscal/v1/traceability_test.go` | `//spec:proves SRF-001.03 SRF-004.01` | `//spec:proves SRF-001.03` |
| `oscal/v1/traceability_test.go` | `//spec:proves SRF-015.01 SRF-021.01 SRF-021.02` | `//spec:proves SRF-015.01 SRF-015.03 SRF-015.04` |

The ledger gives PRR-053.01 the successor PRR-038.05, and SRF-021.01 and SRF-021.02 the
successors SRF-015.03 and SRF-015.04. GEN-001 to GEN-004 moved to the contract store, and GEN-002,
GEN-005.02 and SRF-004.01 have no successor.

GEN-005 then has no evidence. `TestCollisionNamesExist` in `oscal/v1/models_test.go` checks that
the package exports `ComponentDefinitionControlImplementation` and `SspControlImplementation`, the
two names that the manifest gives the colliding `control-implementation` definitions. That is the
Go half of GEN-005.01, so the test gets a doc comment that ends with `//spec:proves GEN-005.01`.
This keeps goal 3.

### 5. The statuses

Source: task 9 of [#75] and [SRF-016]. `not-offered` is written by hand for CLI-001 to CLI-008,
SRF-023 and SRF-024. REF-012 and SRF-020 keep `not-offered`. Then
`go run ./internal/cmd/reqstatus` writes the other statuses. It runs after the corpus refresh of
decision 11, because it reads `corpus`. The trial derivation gives `implemented` to ERR-017 and
PRS-028 to PRS-033 when one of their cases passes, `not-implemented` to VER-009, and removes the
29 retired statuses. YML-012 is derived, because the binding offers YAML.

`TestUpdateIsIdempotent` in `internal/cmd/reqstatus/main_test.go` uses PRS-005 as the stale
status, and expects a line for PRR-053. Both are retired. The test uses PRS-004 in place of
PRS-005, as the changed [RST-005] states, and expects the line
`GEN-006: not-implemented It has no passing corpus case`. GEN-006 has no evidence today and no
follow-up issue gives it some. `TestLoadReadsConditional` expects 22 conditional requirements, and
also checks CLI-001 and YML-012.

### 6. The corpus runner

Source: task 7 of [#75] and the corpus README of the archive. The changes are in
`internal/conformance`:

1. `ExpectedConstraint` gets `Departure string` with the tag `json:"departure"`. `sameConstraints`
   compares triples of the id, the location and the departure, as multisets. An entry of the
   binding has no departure, because `oscalerr.Failure` has no such field. So the triple of each
   entry has the empty departure. The message names the triples.
2. `Case` gets `ExpectedDepartures []ExpectedDeparture`, with `ExpectedDeparture` holding
   `Location` and `Departure` (tags `location` and `departure`). It is nil when the field is
   absent, and empty for `[]`, as `ExpectedConstraints` is. `operationFields["parse"]` lists
   `expected-departures`. In `parse`, after the check of the failures, the function
   `sameDepartures(want []ExpectedDeparture) error` fails when `want` is not empty, with the message
   `the structured entries carry no departure, want <list>`. A function with the entries as a
   parameter would always ignore them, and `unparam` reports that.
3. `operationFields["yaml-parse"]` lists `expected-version-property`. The `yaml-parse` branch of
   `run` calls `sameVersionProperty` with the `*oscalerr.Error` of the error, after the checks of
   the category and the entry counts.
4. `Adapter` gets six methods. Each returns the JSON that the serialization of the document gives,
   the structured entries, and the error:
   1. `ParseReport(in Input) ([]byte, []oscalerr.Failure, error)`, with the bytes for the form
      `bytes` and the text otherwise.
   2. `ParseReportFile(path string) ([]byte, []oscalerr.Failure, error)`.
   3. `ParseReportTyped(text, documentType string) ([]byte, []oscalerr.Failure, error)`.
   4. `YAMLParseReport`, `YAMLParseReportFile` and `YAMLParseReportTyped`, with the same forms.
5. `operationFields` lists `expected`, `expected-category` and `expected-constraints` for each of
   the six operations. `operationForms` gives `parse-report` and `yaml-parse-report` the form
   `bytes`.
6. A new function `report(cs Case, path string, document []byte, failures []oscalerr.Failure,
   err error) error` checks a report case. `path` is empty for the operations that read no file.
   It returns `err` when `errors.Is(err, ErrNotImplemented)`. With `expected-category`, it calls
   `expectErrorWithPath` for a `-file` operation and `expectError` otherwise, and fails when
   `document` is not nil. Else it fails for an error, fails for an entry with no `ConstraintID`,
   calls `sameConstraints`, and compares the canonical form of `document` with `expected`. For a
   `-typed` operation, it fails when the root key of `document` is not `document-type`.
7. `fakeAdapter` in `fake_test.go` gets the six methods, each with `ErrNotImplemented` for a nil
   function.

The adapter of `oscal/v1/conformance_test.go` gets the six methods. Each returns `nil, nil,
conformance.ErrNotImplemented`, so the cases are not run until [#82] gives them a body. The adapter
still calls the public API only (gotcha 4 of `AGENTS.md`).

Each check returns an error, and `Evaluate` turns it into the result failed with the error text as
the reason. A field of a case that does not decode makes `ReadCases` fail, and that fails the run,
because the corpus is the pinned input.

### 7. The documents that wait for a follow-up issue

Source: tasks 10 and 14 of [#75], read together. The issue puts each case that fails after the
move in the record of expected failures with its follow-up issue, and requires `go test ./...` to
pass. The tests of context item 5.1 read the same documents outside the corpus run, and the record
of expected failures holds case ids, not documents.

A new package `internal/followup` exports `Documents map[string]int`. A key is the path of a
document relative to `corpus/<release>/`, for example `documents/valid/leap-day-date.json`. The
value is the number of the issue of this repository that makes the binding give the expected
result. It holds the 17 documents of context item 5.1, each with 76. The package has the license
header of the other Go files and imports nothing of the module.

1. `TestConformingDocumentsPass` and the subtest "documents of the corpus" of
   `TestPositiveElements` skip a listed document with `t.Skipf("issue #%d", n)`.
2. `TestEntryCountsOfTheCorpus` skips the subtest of a case whose `input` is listed. It counts the
   case before the skip, so the count is 51 and does not change when [#76] removes the entries.
3. `validCorpusDocuments` in `oscal/v1/codec_corpus_test.go` and `corpusDocuments` in
   `oscal/v1/yaml/parse_test.go` leave out a listed document.
4. `TestEachListedDocumentWaitsForItsIssue` in `internal/followup/followup_test.go` (package
   `followup_test`) reads each listed document from the pinned archive and calls `oscal.Parse`.
   It fails when a document of `documents/valid/` parses, or a document of `documents/invalid/`
   gives an error. The message asks to remove the document from `Documents`. This is the rule of
   the record of expected failures: a listed item that passes fails the run.

The alternative was a skip list in each of the eight tests. One list gives each follow-up issue one
place to edit and one test that tells it to edit.

### 8. The counts of the archive

Source: task 14 of [#75]. The tests take the counts of the trial:

1. `TestLoadCorpus` and `TestReadCases` in `internal/conformance/corpus_test.go`: 632. The input
   check of `TestLoadCorpus` skips each operation whose name ends with `-file`, in place of the list
   `parse-file` and `yaml-parse-file`.
2. `manifestQueryCount` in `internal/query/manifest_test.go`: 555.
3. `TestEntryCountsOfTheCorpus`: 51, with the message `want the 50 schema-failure cases and
   unknown-root`.
4. `TestLoadReadsConditional`: 22.

### 9. The pattern of the record schema

Source: goal 1 and non-goal 2. `compileRecordSchema` in `oscal/v1/traceability_test.go` removes
the member `pattern` of `properties.report` from the decoded schema before it compiles it. The
record has no member `report`, so the removed rule cannot change the result. `TestTraceabilityRecord`
fails when the record has a member `report`, with a message that names the removed pattern. The
binding checker in the hook checks the full schema in Node.js.

The alternative was `github.com/dlclark/regexp2` through `UseRegexpEngine`. It adds a dependency
for one pattern of one test.

### 10. The local specs and the links

Source: tasks 4, 6 and 13 of [#75]. The delta specs change the requirement text (see
[proposal.md](proposal.md#modified-capabilities)). The link definitions at the end of each main
spec are not part of a requirement, so the build edits them in `openspec/specs/` directly:

1. Each contract link names the tag `v0.14.0%2Boscal.1.2.3`.
2. The links of these requirements, whose titles changed, name the new heading: CNS-006, CNS-007,
   CNS-023, GEN-005, PRS-004, PRS-007, PRS-008, PRS-009, SER-001, SRF-015, VER-002 and VER-005.
   PRS-007 (in `docs/regex.md`) and SER-001 (in `json-codec`) are not in the list of task 6, but
   their old headings do not exist at the new tag.
3. The definitions that the delta specs need are added: PRS-001, PRS-003 and PRS-015 in
   `json-codec`, ELV-003 in `element-operations`, PRS-012 in `constraint-evaluation`, and ERR-009
   in `profile-operations`.
4. The definitions of the retired identifiers are removed: ERR-004 (`json-tree`, `json-codec`),
   ERR-005 (`document-operations`, `json-codec`), ERR-006 and SER-003 (`document-operations`),
   SER-002 and SER-003 (`json-codec`), ERR-007 and FAC-002 (`facade-operations`), ERR-008
   (`element-operations`), PRS-011 (`error-values`, `constraint-evaluation`), ERR-016
   (`profile-operations`), GEN-001 to GEN-004 (`model-generation`) and SRF-021 (`spec-pin`).

Until the archive step syncs the deltas, the main text still cites the retired identifiers. The
binding checker accepts a retired identifier, and the sync replaces the text. The delta files hold
no link definitions, because a sync copies the text after the last scenario into the main spec.

`DEVELOPING.md` cites GEN-001.01 and GEN-003.02 in the example of the section "The requirement
statuses". The example names `TestCollisionNamesExist` and `//spec:proves GEN-005.01` (decision 4).

### 11. The corpus result and the expected failures

Source: task 10 of [#75] and its section "Steps that go to other issues". After decisions 2 to 9,
the build runs the corpus as the section "The corpus result" of `DEVELOPING.md` states. Each case
that fails or does not run goes to `oscal/v1/testdata/conformance-expected-failures.txt`, under a
comment line of its issue. `ReadRecord` ignores each line that starts with `#`, and it has no
comment after an id, so the issue is on a line of its own, for example
`# #82 Add the report forms of the JSON and YAML parse operations.` The issue of a case is the
first row that matches:

| Issue | A case of this issue |
|---|---|
| [#82] | Its operation starts with `parse-report` or `yaml-parse-report`. |
| [#77] | It cites REF-008 or a scenario of REF-008. |
| [#78] | It cites a scenario of FAC-006. |
| [#79] | It cites a scenario of CNS-018. |
| [#76] | Its reason names a departure, or it cites PRS-007, PRS-016 to PRS-019, PRS-026 to PRS-030, PRS-032, PRS-033, ERR-017, YML-005 or PRR-041. |

A failing case that matches no row is a defect of this change, and the build fixes it. The first
run of the corpus happens while the record lists nothing, so its results file has every failing
case in `failed` and `expected: []`. The build therefore loops: it writes the failing cases to the
record, fixes the cases that match no row, deletes the results file and runs the corpus again,
until the run has no unlisted failed case. Only then does the checker with `--write --results`
write `corpus`, `badge` and `docs/conformance.md` from the last results file. A second
`TestConformance` run passes.

### 12. The documentation

Source: tasks 11 and 13 of [#75].

1. `DEVELOPING.md`, section "The spec pin": item 1 names `0.14.0+oscal.1.2.3`. Step 4 states that
   the script also writes `docs/conformance.md`. Step 6 states that the binding offers no
   command-line validator. Step 9 states that the second run of the script refreshes `badge` and
   the report. Section "The corpus result", step 2, states that the checker also writes the
   report.
2. `README.md`: the note states that the tests run the 632 cases, and links
   `docs/conformance.md` for the result. The item "Conformance corpus" states the 632 cases and
   that the record names the issue of each case that does not pass. A literal swap of the count
   would state that all 632 cases pass, which the record of expected failures contradicts.
3. `AGENTS.md`, section "Binding notes": item 6 of the code map names the six YAML methods and the
   six report methods of `Adapter`. A new item names `internal/followup`. Gotcha 3 states that a
   follow-up issue also removes its documents from `followup.Documents`.
4. `.agents/summary/codebase_info.md` and `.agents/summary/dependencies.md` name
   `0.14.0+oscal.1.2.3`. `docs/performance.md` keeps the version of its measurements.

## Risks / Trade-offs

1. [The badge shows fewer passed cases until the follow-up issues merge] → The README links the
   report, and each expected failure names its issue.
2. [A follow-up issue fixes a document and forgets the list] →
   `TestEachListedDocumentWaitsForItsIssue` fails until the entry goes.
3. [The record schema test does not check the pattern of `report`] → The record has no `report`,
   the test fails when it gets one, and the hook runs the binding checker with the full schema.
4. [Main specs cite retired identifiers between the build and the archive step] → The checker
   accepts retired identifiers, and the archive step of this workflow syncs the deltas in the same
   pull request.

[#75]: https://github.com/cairn-proofs/oscal-bindings-go/issues/75
[#76]: https://github.com/cairn-proofs/oscal-bindings-go/issues/76
[#77]: https://github.com/cairn-proofs/oscal-bindings-go/issues/77
[#78]: https://github.com/cairn-proofs/oscal-bindings-go/issues/78
[#79]: https://github.com/cairn-proofs/oscal-bindings-go/issues/79
[#82]: https://github.com/cairn-proofs/oscal-bindings-go/issues/82
[release notes]: https://github.com/cairn-proofs/oscal-bindings-specs/releases/tag/v0.14.0%2Boscal.1.2.3
[OPS-005]: ../../specs/document-operations/spec.md#requirement-ops-005-serialize-writes-a-document-in-the-pretty-or-the-compact-form
[SER-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-003-pretty-output-by-default-compact-output-on-request
[RST-001]: ../../specs/requirement-status/spec.md#requirement-rst-001-a-test-registers-the-scenarios-that-it-proves-in-a-fixed-form
[RST-003]: ../../specs/requirement-status/spec.md#requirement-rst-003-the-status-of-a-requirement-derives-from-its-evidence
[RST-005]: ../../specs/requirement-status/spec.md#requirement-rst-005-a-command-writes-the-derived-statuses-into-the-record
[SRF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
