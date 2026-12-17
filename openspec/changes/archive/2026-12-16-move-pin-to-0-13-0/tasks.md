# Tasks

## 1. The pin, the install run and the config (design decisions 1 and 9)

- [x] 1.1 Verify the 0.13.0 archive with the steps of
  <https://github.com/cairn-proofs/oscal-bindings-specs#verify-a-release>. Check that its sha256 is
  `753f001dc6403294e017cae1d73bf0544cb7346fcd64e32a94968e688b89dfde`. Stop and report if a step
  fails.
- [x] 1.2 Change `Version` to `0.13.0+oscal.1.2.3`, `SHA256` to the hash of task 1.1, and
  `ArchiveURL` to
  `https://github.com/cairn-proofs/oscal-bindings-specs/releases/download/v0.13.0%2Boscal.1.2.3/oscal-bindings-specs-0.13.0%2Boscal.1.2.3.tar.gz`
  in `internal/specpin/specpin.go`. Run `mise run archive`. Check that
  `mise exec -- sh -c 'shasum -a 256 "$OSCAL_SPECS_ARCHIVE"'` prints the hash of task 1.1.
- [x] 1.3 Edit `pin.sha256` in `openspec/traceability.json` to the hash of task 1.1. Do not edit
  `pin.archive`. Check that `go test ./internal/specpin` fails only for `pin.archive`.
- [x] 1.4 Extract the archive to a temporary directory. In the root of the repository, run
  `mise exec -- sh <extracted>/templates/binding/bin/install.sh --openspec`. Then run
  `node <extracted>/templates/binding/bin/check-binding.mjs --contract-store <extracted>`. Check
  that its only failures are: the seven requirements PRS-025, PRS-026, PRS-027, PRR-051, PRR-052,
  PRR-053 and SRF-022 with no status, `[record-corpus]` (`corpus.cases` is 546, and the pinned
  corpus has 572), and the `badge` failure if the script leaves it. Task 7.1 refreshes `corpus`,
  and task 7.2 refreshes `badge`. Check that `pin.archive` is the URL of task 1.2, that
  `go test ./internal/specpin` passes, and that `git diff openspec/config.yaml openspec/spec-ids.yaml`
  is empty.
- [x] 1.5 Check that `AGENTS.md` starts with the line `<!-- BEGIN oscal-bindings-specs -->`, that its
  block ends with `<!-- END oscal-bindings-specs -->`, and that the section "Binding notes" has no
  change in `git diff AGENTS.md`.
- [x] 1.6 In `openspec/config.yaml`, set the `references` entry to
  `- id: oscal-bindings-specs-0-13-0-oscal-1-2-3` with no `remote`, and replace the header comment
  as design decision 9 item 1 states. Keep each other entry. Check that `openspec list --specs`
  and `openspec validate --all --strict` exit 0, and that
  `openspec show document-parsing --type spec --store oscal-bindings-specs-0-13-0-oscal-1-2-3`
  shows PRS-027.

## 2. The byte copies (design decision 8)

- [x] 2.1 Copy `schemas/1.2.3/oscal_complete_schema.json` and `manifest/1.2.3/names.json` of the
  archive into `internal/schemacheck/`, and `manifest/1.2.3/constraints.json` into
  `internal/constraint/`, with no change. Change the count of `TestEntriesOfThePinnedManifest` to
  320, and the case count of `TestLoadCorpus` and of the second test of
  `internal/conformance/corpus_test.go` that asserts 546 (lines 32-33 and 169-170) to 572. Check that `git diff --stat` shows a change only for `constraints.json` and these tests, and
  that `go test ./internal/schemacheck ./internal/constraint ./internal/conformance` passes.

## 3. The major-version rule and the version property (design decisions 2 and 3)

- [x] 3.1 Add `internal/schemacheck/version.go` with `DeclaredVersion` and `MajorNumber`, and the
  check of `Check`, as design decision 2 states. Add unit tests for PRS-025.01 to PRS-025.03 with
  `//spec:proves PRS-025.01 PRS-025.02 PRS-025.03`, and for major numbers 0, 2 and 10, a revision of
  major 2, a document with a version fault and another fault, and the values `2.0.0` and `"2.0.0 "`
  (one entry each). Check that
  `go test ./internal/schemacheck` passes.
- [x] 3.2 Add `VersionProperty` and the field `Version` to `internal/oscalerr`, and the alias and
  the doc item to `oscal/v1/errors.go`. Add the entry `VersionProperty` with `ERR-010` and
  `PRS-027` to `operations` of `openspec/traceability.json`. Check that
  `go test ./internal/oscalerr` passes, and that `go vet ./oscal/v1` passes.
- [x] 3.3 Add `withVersion` to `oscal/v1/codec.go`, and call it in `checkDocument` and
  `parseProfileTarget`. Add `documentTypeMismatch` to `oscal/v1/typed.go` and call it in
  `parseTyped`. Add unit tests for ERM-002.02, ERM-002.03 and each condition of design decision 3.
  Check that `go test ./oscal/v1 -run 'Error|Version|Typed'` passes.
- [x] 3.4 Change `internal/gen/encode.go` so that `UnmarshalJSON` returns
  `documentTypeMismatch(doc, "<root key>")`. Run `go generate ./oscal/v1`. Check that
  `go run ./internal/cmd/gen -check` exits 0, that `go test ./internal/gen` passes, and that the
  diff of `oscal/v1/models_gen.go` holds only these calls and the import change.

## 4. The conformance runner (design decision 4)

- [x] 4.1 Add `VersionExpectation` and the field `VersionProperty` to `conformance.Case`, read
  `expected-version-property` in `Case.UnmarshalJSON` (the `raw` struct, absent gives `nil`, `null`
  gives `Null`), add it to `operationFields["parse"]`, and check it in the run of a `parse` case. Add tests
  for an absent field, `null`, an object and a bad value in `internal/conformance`. Check that
  `go test ./internal/conformance` passes.

## 5. Profile resolution (design decision 5)

- [x] 5.1 Change `parseProfileTarget` and `buildMetadata` for PRR-041, and `parseVersion` for
  PRR-027, as items 1 and 2 of design decision 5 state. Add unit tests for PRR-027.04 to
  PRR-027.07, PRR-041.03, PRR-041.04 and PRO-004.06. Check that
  `go test ./internal/profile ./oscal/v1 -run 'Profile|Version'` passes, and that the corpus cases
  `resolve-profile/version-bad`, `resolve-profile/major` and `resolve-profile/major-schema-fault`
  pass with `go test ./oscal/v1 -run '^TestConformance$/resolve-profile/(version-bad|major)'`.
- [x] 5.2 Add `schemacheck.MarkupMembers` and its two tests, the second with
  `//spec:proves PRR-053.01`. Limit the insert-marker scan of `prune` to the strings of these
  members. Check that `go test ./internal/schemacheck ./internal/profile` passes and that the case
  `resolve-profile/marker-prop` passes.
- [x] 5.3 Run `go test ./oscal/v1 -run '^TestConformance$/resolve-profile/'`. For each failed case,
  change the owner function of its rule in items 3 to 9 of design decision 5, with a unit test of
  the scenario. Check that each `resolve-profile` case passes.

## 6. The statuses (design decision 6)

- [x] 6.1 Add `Inputs.Conditional`, the read of `conditional` in `Load`, `NotOffered`, and the
  derivation and `Detail` of design decision 6 to `internal/reqstatus`. Add tests for RST-006.01 to
  RST-006.05 with `//spec:proves` lines. Check that `go test ./internal/reqstatus ./internal/cmd/reqstatus`
  passes except for `TestRecordStatuses`.
- [x] 6.2 In `.github/workflows/release.yml`, give `subject-path` of the step
  `actions/attest-build-provenance` two lines: the zip and `SHA256SUMS`. Add the test package `internal/releasegate` with
  `TestReleasePublishesOnlyAfterTheConformanceRun` of design decision 7, with
  `//spec:proves SRF-022.02 SRF-022.05`. Check that `go test ./internal/releasegate` passes, and that
  it fails when the line `needs: [check, zip, test-zip]` of the job `tag` loses `test-zip` for a
  moment, when the `go test ./...` step of the job `test` of `build.yml` goes for a moment, and when
  `SHA256SUMS` goes from `subject-path` for a moment.

## 7. The record (design decision 6)

- [x] 7.1 Give `not-offered` to REF-012, SRF-020 and YML-002 to YML-010 in `requirements` of
  `openspec/traceability.json`, by hand. Refresh `corpus` with the steps of the section "The corpus
  result" of `DEVELOPING.md`. Run `go run ./internal/cmd/reqstatus`. Check that it prints no line
  for PRS-025, PRS-026, PRS-027, PRR-051, PRR-052, PRR-053 or SRF-022, that the eleven
  `not-offered` statuses stay, and that `go test ./internal/reqstatus` passes.
- [x] 7.2 Run the install command of task 1.4 again, and then the checker of task 1.4. Check that
  the checker exits 0, that `corpus.cases` is 572, and that `badge` starts with
  `0.13.0+oscal.1.2.3 |` and ends with `| 100% pass`. Check that `oscal/v1/testdata/conformance-expected-failures.txt` lists no
  case.

## 8. The documentation (design decision 9)

- [x] 8.1 Change the tag `v0.12.0%2Boscal.1.2.3` to `v0.13.0%2Boscal.1.2.3` in each link of
  `openspec/specs/`, `docs/regex.md` and `docs/limits.md`. Check that
  `grep -rn "v0.12.0" openspec/specs docs/regex.md docs/limits.md` finds nothing, and that the
  checker of task 1.4 reports no `[citation]` failure.
- [x] 8.2 Rewrite the section "The spec pin" of `DEVELOPING.md` with the version and the steps of
  design decision 9 item 2, and the section "The requirement statuses" with item 3. Check that
  `grep -n "0\.12\.0\|restore the entries" DEVELOPING.md` finds nothing.
- [x] 8.3 Change gotcha 2 of "Binding notes" in `AGENTS.md` as design decision 9 item 4 states.
  Update `.agents/summary/codebase_info.md`, `dependencies.md` and `architecture.md` as item 5
  states. Check that `grep -rn "0\.12\.0\|main. branch is read only for OpenSpec" .agents/summary`
  finds nothing.
- [x] 8.4 Update the doc comments of `Parse`, `Valid`, `ResolveProfile` and `Error` in `oscal/v1`
  for the major-version rule, the version property and PRO-004.06. Check that `go vet ./oscal/v1`
  passes.

## 9. The hook

- [x] 9.1 Stage the changed files with `git add -u` and the new files by explicit path (not
  `.kiro/`). Run `mise exec -- .githooks/pre-commit`. Check that it exits 0.

## Workflow follow-up

- In the commit that syncs this change into the main specs, set `next` of `RST` in
  `openspec/spec-ids.yaml` to 7. Add the link definitions `[PRR-003]` and `[PRR-041]` to
  `openspec/specs/profile-operations/spec.md`, `[PRS-027]` to
  `openspec/specs/error-values/spec.md`, and `[SRF-016]` and `[RST-005]` to
  `openspec/specs/requirement-status/spec.md` when the sync does not copy them. Then run the
  binding checker and `openspec validate --all --strict`.
- The pull request closes issue #56 when it merges.
