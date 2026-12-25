# Tasks

Each new Go file starts with the license header of the other Go files of its package. Write each
new test of a contract scenario as a top-level `TestXxx` whose doc comment ends with an empty
comment line and the line `//spec:proves <scenario>`. Name a binding scenario, such as
`SCC-009.02`, in the doc comment text only, never in a directive.

## 1. The departure of a constraint failure

- [x] 1.1 Add the field `Departure string` after `ConstraintID` in `Failure` of
  `internal/oscalerr/oscalerr.go`, with a doc comment that states
  [design decision 1](design.md#1-failuredeparture-is-a-string). Add item 4 for `Departure` to the
  doc comment of `Failure` in `oscal/v1/errors.go`. Verify: `go build ./...` and
  `go test ./internal/oscalerr` pass.
- [x] 1.2 In `internal/constraint/manifest.go`, read the member `departure` into `rawEntry`, add
  `Departure string` to `Entry`, and make `buildEntry` panic for a departure that is not `D-` and
  three digits. In `internal/constraint/evaluator.go`, add `Departure string` to `Failure` and set
  it in `check` from the entry, next to `ID`. In `CheckList` of `internal/constraint/element.go`,
  copy `Departure` with `ID`
  ([design decision 3](design.md#3-a-constraint-failure-takes-the-departure-of-its-manifest-entry)).
  Add tests: the pinned manifest has 13 entries with a departure, `buildEntries` panics for the
  departure `X-1`, and a failure of `oscal-component-prop-name` carries the departure of its
  entry. Verify: `go test ./internal/constraint` passes.
- [x] 1.3 In `oscal/v1/codec.go`, make `entriesOf` copy `Departure`, and add `resultEntriesOf`,
  which gives the same entries with an empty `Departure`. Call `resultEntriesOf` in
  `validateElement` (`oscal/v1/element.go`) and in `CheckRemoteConstraints`
  (`oscal/v1/remote.go`), and state in the doc comments of `ElementResult` and
  `CheckRemoteConstraints` that no failure carries a departure
  ([design decision 2](design.md#2-only-an-entry-of-a-parse-error-carries-a-departure)). Run
  `gofmt -w` on the changed files. Verify: `go vet ./oscal/v1` passes.
- [x] 1.4 Add these tests in a new file `oscal/v1/departure_test.go`:
  1. `TestConstraintFailureCarriesTheDepartureOfItsEntry` for CEV-013.01.
  2. `TestConstraintFailureWithoutDeparture` for CEV-013.02, with `//spec:proves PRS-029.02`.
  3. `TestConstraintDepartureOfAValueThatThePatternRejects` with `//spec:proves PRS-029.03`. It
     compares the departure with the member `departure` of the entry in
     `internal/constraint/constraints.json`.
  4. `TestSchemaFailureWithoutDeparture` for ERM-004.01.

  In the subtest `ROP-009.02 a reference that no document satisfies` of `oscal/v1/remote_test.go`,
  check that the `Departure` of the failure is the empty string, with a comment that names
  ROP-013.01. Verify: `go test ./oscal/v1 -run 'Departure|^TestCheckRemote' -v` passes and shows
  `PASS` for each of the four new tests.
- [x] 1.5 In `internal/conformance/evaluate.go`, put `f.Departure` in the triples of
  `sameConstraints`, and make `sameDepartures` compare the expected list with the location and the
  departure of each failure that has no `ConstraintID` and a `Departure`, as multisets
  ([design decision 9](design.md#9-the-conformance-runner-compares-the-departures)). Change the
  comments of `ExpectedConstraint` and `ExpectedDeparture` in `corpus.go`. In `evaluate_test.go`,
  update the reasons of the two cases that expect a departure from an error without one, and add a
  case that matches a departure and a case with a departure that the case does not expect.
  Verify: `go test ./internal/conformance` passes.
- [x] 1.6 Remove the 19 ids that start with `parse/constraint/` from
  `oscal/v1/testdata/conformance-expected-failures.txt`. Verify:
  `grep -c '^parse/constraint/' oscal/v1/testdata/conformance-expected-failures.txt` prints `0`,
  and `go test ./oscal/v1 -run '^TestConformance$/^parse$/^constraint$'` passes.
- [x] 1.7 In `.agents/summary/data_models.md`, add `Departure` to the class `Failure` and to its
  list of fields. Verify: `grep -c 'Departure' .agents/summary/data_models.md` prints at least 2.

## 2. The XML Schema reading of the patterns

- [x] 2.1 Change `translate` and its constants in `internal/schemacheck/regex.go` as
  [design decision 4](design.md#4-the-patterns-of-the-schema-are-read-as-xml-schema-reads-them)
  states, and rename `ecmaRegexp` to `schemaRegexp`. In `regex_test.go`, replace
  `TestBackslashSMatchesAsECMA262` and `TestDotMatchesAsECMA262` with tests of the XML Schema
  sets, named `TestBackslashSMatchesAsXMLSchema` and `TestDotMatchesAsXMLSchema`: `\S` matches VT,
  FF, U+00A0, U+FEFF, U+2028, U+2029 and U+3000 and does not match TAB, LF, CR and SPACE, and the
  dot matches each character but LF and CR. Keep `TestDollarMatchesOnlyAtTheEnd` and change its
  comment to XML Schema. Add `TestEscapeThatTheMappingDoesNotKnow`, which checks that `\d`, `\w`
  and `\b` give an error. Verify:
  `go test ./internal/schemacheck -run 'AsXMLSchema|Dollar|EscapeThatTheMapping|Unicode' -v` passes
  and shows `PASS` for the three new tests.
- [x] 2.2 Rewrite the sections "Reference" and "The two rewrites" of `docs/regex.md` for XML Schema
  (`metaschema-datatypes.xsd`), with FF and CR as the affected characters. Change the items of the
  section "Other constructs" that name ECMA-262, and keep the table of the 10 patterns. Change
  `TestRegexDocumentNamesEachPatternAndEachAffectedCharacter` in `regexdoc_test.go` to require
  `metaschema-datatypes.xsd`, `FF` and `CR` in place of `ECMA-262` and the ECMA-262 characters. In
  `.agents/summary/architecture.md`, change pattern 6 to the XML Schema reading. Verify: `go test
  ./internal/schemacheck` passes, and `grep -c 'ECMA-262' docs/regex.md` prints `0`.
- [x] 2.3 Remove `documents/valid/xsd-white-space.json` from `followup.Documents` in
  `internal/followup/followup.go`, and `round-trip/xsd-white-space` from
  `oscal/v1/testdata/conformance-expected-failures.txt`. Verify: `go test ./internal/schemacheck`,
  `go test ./internal/followup` and
  `go test ./oscal/v1 -run '^TestConformance$/^(round-trip|parse)$'` pass.

## 3. The corrections of the schema

- [x] 3.1 Add `internal/schemacheck/corrections.go` with the three corrections of
  [design decision 5](design.md#5-the-corrections-apply-to-the-decoded-schema-tree), call them in
  `load` before `AddResource`, register the format `base64` with `checkBase64` in `formats.go`,
  and make the pattern engine give `correctedDate` for the two date patterns. Change the package
  doc comment of `schemacheck.go` to state that the check applies the corrections in memory
  ([SCC-001](specs/schema-conformance/spec.md)). Verify: `go vet ./internal/schemacheck` passes.
- [x] 3.2 Add `internal/schemacheck/corrections_test.go` with these tests:
  1. `correctedDate` for each value of the scenarios of PRS-028, and for `19-02-29Z` of
     `DateDatatype`, which the pattern keeps.
  2. `checkBase64` for `QQ==`, `QQ`, `QR==`, and `QQ==` with CR and LF.
  3. One test for each load error of decision 5.
  4. The embedded copy keeps the bytes of the archive after `loaded` runs.

  Fix each fixture of a test of `internal/schemacheck` that a correction now rejects by adding
  the member that it lacks. Verify: `go test ./internal/schemacheck` passes.
- [x] 3.3 Remove the 16 documents that remain in `followup.Documents` in
  `internal/followup/followup.go`, so the map is empty. Remove the ids
  `round-trip/leap-day-date-time`, `round-trip/leap-day-date`, `round-trip/leap-day-date-1904`,
  `round-trip/offset-minus-0230`, `round-trip/offset-plus-1345-date`,
  `round-trip/offset-minus-1400`, `round-trip/leap-day-offset` and `element/parameter-without-id`
  from `oscal/v1/testdata/conformance-expected-failures.txt`. Fix each fixture of a test of
  `internal/profile`, `internal/reference` or `oscal/v1` that a correction now rejects by adding the
  member that it lacks. Verify: `go test ./internal/followup ./internal/profile ./internal/reference
  ./oscal/v1/yaml`, `go test ./oscal/v1 -run '^TestConformance$/^(round-trip|element)$'` and `go
  test ./oscal/v1 -run 'Corpus'` pass.

## 4. The departure of a schema fault

- [x] 4.1 Copy `openspec/requirements.json` of the archive that `go run ./internal/cmd/specfetch`
  prints, after you extract it to a temporary directory, to
  `internal/schemacheck/requirements.json` with no change. Add the copy and the path to
  `TestCopiesHaveTheBytesOfTheArchive` and `TestCopyThatDiffersNamesTheCopy` in `copies_test.go`.
  Verify: `cmp` of the two files exits 0, and
  `go test ./internal/schemacheck -run '^TestCop'` passes.
- [x] 4.2 Add `internal/schemacheck/departures.go` with the reader of the copy of
  [design decision 6](design.md#6-the-departures-come-from-a-copy-of-the-requirement-index), the
  table, the NIST schemas and the departure of
  [design decision 7](design.md#7-the-departure-of-a-schema-fault). Give the fault of
  `entries.go` its row and its departure, make `failures` copy the departure, and make `Check`
  call `check(root, index)`. `CheckElement` computes no departure. Set the departure of the
  `versionFault` fault on both paths of `Check`, the walk path and the no-error path that builds its
  one `Failure` directly, through one helper. Verify:
  `go vet ./internal/schemacheck` passes.
- [x] 4.3 Add `internal/schemacheck/departures_test.go` with these tests:
  1. The reader of the index for a valid copy and for each fault of decision 6.
  2. One test for each row of the table.
  3. SCC-009.01, which fails for a requirement of the table that the copy does not hold.
  4. SCC-009.02 and SCC-009.03.
  5. A conforming catalog with `oscal-version` `2.0.0`: `check(root, index)` gives one failure with
     the departure `D-014`.
  6. PRS-030.03, PRS-030.06 and PRS-030.07, each with `//spec:proves`. Each gives `check` a map
     of the index with the `departures` that its scenario states.

  Verify: `go test ./internal/schemacheck` passes.
- [x] 4.4 Add to `oscal/v1/departure_test.go` the tests `TestSchemaFailureWithADeparture` for
  ERM-004.02 and `TestElementFailureCarriesNoDeparture` for EOP-006.01. Verify:
  `go test ./oscal/v1 -run 'Departure' -v` passes and shows `PASS` for both tests.
- [x] 4.5 Remove the 28 ids that remain under the comment `# #76` in
  `oscal/v1/testdata/conformance-expected-failures.txt`, and then the comment line itself.
  Verify: `grep -c '#76' oscal/v1/testdata/conformance-expected-failures.txt` prints `0`,
  `grep -cv '^#' oscal/v1/testdata/conformance-expected-failures.txt` prints `21`, and
  `go test ./oscal/v1 -run '^TestConformance$/^parse$'` passes.
- [x] 4.6 Change step 7 of the section "The spec pin" of `DEVELOPING.md` to four files, with
  `openspec/requirements.json` to `internal/schemacheck/requirements.json` as item 4. In the binding
  notes of `AGENTS.md`, add `internal/schemacheck/requirements.json` to gotcha 1 as the fourth byte
  copy, and add to item 4 of the code map that the package applies the corrections in
  `corrections.go` and gives the departures in `departures.go`. In `.agents/summary/`, add the copy
  to `codebase_info.md` (the table row of JSON and item 2 of its list) and to item 8 of the files of
  `internal/schemacheck` in `components.md`. Verify: `grep -c 'requirements.json' DEVELOPING.md
  AGENTS.md .agents/summary/codebase_info.md .agents/summary/components.md` prints at least 1 for
  each file.

## 5. A profile of another major version

- [x] 5.1 In `Resolve` of `internal/profile/resolve.go`, return the error of `CheckMajor` for the
  `oscal-version` of the `metadata` of the profile before `resolveBody` ([design decision
  8](design.md#8-a-profile-of-another-major-version-gives-the-resolution-error-before-the-first-import)).
  Add a test in `internal/profile` with a profile of `oscal-version` `2.0.0` and a fetch function
  that fails the test when it runs. Change the doc comment of `ResolveProfile` in
  `oscal/v1/profile.go`. Verify: `go test ./internal/profile` passes.
- [x] 5.2 Add tests in `oscal/v1/profile_test.go` with a `ProfileDocument` that the test parses
  with `oscal-version` `1.2.3` and then gives another `oscal-version`:
  1. `TestProfileOfAnotherMajorVersionCallsNoResolver` for PRO-005.01.
  2. `TestProfileAndImportOfAnotherMajorVersion` with `//spec:proves PRR-041.01`. The profile and
     its import have `2.0.0`.
  3. `TestProfileOfAnotherMajorPreRelease` with `//spec:proves PRR-041.03`. The profile has
     `2.0.0-rc1`.

  Verify: `go test ./oscal/v1 -run 'AnotherMajor' -v` passes and shows `PASS` for the three tests.
- [x] 5.3 Check the items of [#76] that need no code. Verify:
  `go test ./oscal/v1 -run '^TestConformance$/^(yaml-parse|resolve-profile)$' -v` passes, and its
  output shows `PASS` for `yaml-parse/oscal-version-major-2`, `resolve-profile/version-none`,
  `resolve-profile/version-leading-zero`, `resolve-profile/version-numeric`,
  `resolve-profile/major-rc`, `resolve-profile/major-yaml` and `resolve-profile/major-yaml-syntax`.

## 6. Records

- [x] 6.1 In `openspec/traceability.json`, add the citations of [design decision
  10](design.md#10-the-records), item 1, to the entries `Failure`, `Parse`, `ParseString`,
  `ParseFile`, the eight typed parsers and `ValidateElement`. Verify: `jq -c '.operations[] |
  select(.name == "Failure" or .name == "ValidateElement") | .requirements'
  openspec/traceability.json` shows `ERR-017`, `PRS-029` and `PRS-030` for `Failure`, and `PRS-032`
  for `ValidateElement`.
- [x] 6.2 Refresh `corpus`, `badge` and `docs/conformance.md` with steps 1 to 3 of the section
  "The corpus result" of `DEVELOPING.md`. Run `mise run archive` first, and extract
  `.cache/oscal-bindings-specs.tar.gz` to a temporary directory for the binding checker. Verify:
  `go test ./oscal/v1 -run '^TestConformance$'` passes, the `badge` of
  `openspec/traceability.json` ends with `(21 expected failures)`, and `docs/conformance.md`
  states `Expected failures: 21`.
- [x] 6.3 Run `go run ./internal/cmd/reqstatus`. Then run the binding checker with `--write` again,
  as task 6.2 does, to refresh `badge` and `docs/conformance.md`. Verify: `jq '.requirements |
  with_entries(select(.value != "implemented"))' openspec/traceability.json` holds none of ERR-017,
  PRS-007, PRS-016, PRS-017, PRS-018, PRS-019, PRS-026, PRS-027, PRS-028, PRS-029, PRS-030, PRS-032,
  PRS-033, YML-005, PRR-027 and PRR-041, and `go test ./internal/reqstatus -run
  '^TestRecordStatuses$'` and `go test ./oscal/v1 -run '^TestTraceabilityRecord$'` pass.

## 7. Checks

- [x] 7.1 Run the binding checker of the extracted archive without `--write`: `node <extracted
  archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive>` in the root
  of the repository. Verify: it exits 0.
- [x] 7.2 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check`, `go run ./internal/cmd/headers`
  and `mise run lint`. Verify: each exits 0.
- [x] 7.3 Run `openspec validate 76-add-prs-departures --strict` and
  `openspec validate --all --strict`. Verify: both exit 0.
