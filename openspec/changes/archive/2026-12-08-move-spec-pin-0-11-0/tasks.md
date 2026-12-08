# Tasks

## 1. The pin and the archive copy ([PIN-001])

- [x] 1.1 Download `oscal-bindings-specs-0.11.0+oscal.1.2.3.tar.gz` from the release and save it as
  `spec-archive/oscal-bindings-specs-0.11.0+oscal.1.2.3.tar.gz`. Check that `sha256sum` of the file
  is `a6daf77513360edb80389f087bc2589fe82486b0e8ef20f901119b404cd7a268`, the hash of the release
  notes.
- [x] 1.2 Change `Version`, `SHA256` and `ArchiveURL` in `internal/specpin/specpin.go`, and the
  version in `DEVELOPING.md`. Check that `go run ./internal/cmd/specfetch` prints the cache path
  and exits 0. Delete `spec-pin.json` and `TestStickerFileNamesThePin`, because the record
  replaces them. Check that `go test ./internal/specpin` passes.
- [x] 1.3 Copy `schemas/1.2.3/oscal_complete_schema.json` and `manifest/1.2.3/names.json` of the new
  archive into `internal/schemacheck` without a change. Check that
  `go test ./internal/schemacheck` passes. If the generator checks fail, stop and report the
  failure. Do not edit the copies.
- [x] 1.4 Run `go generate ./oscal/v1` with the Go release of `mise.toml`. Check that
  `go run ./internal/cmd/gen -check` exits 0, and that `git diff --stat oscal/v1/models_gen.go`
  shows the change that the new manifest causes, or no change.

## 2. The templates and the record format ([PIN-003])

- [x] 2.1 Extract the new archive to a temporary directory, and run its
  `templates/binding/bin/install.sh` in the root of the repository with
  `--archive spec-archive/oscal-bindings-specs-0.11.0+oscal.1.2.3.tar.gz` and `--sha256` of
  task 1.1. Check that `openspec/traceability.json` has `format` 2, a `pin` and the old
  `operations`, that `.githooks/pre-commit` reads the record and has no `specfetch` line, and that
  the section "Binding notes" of `AGENTS.md` is unchanged, and that `git config core.hooksPath`
  prints `.githooks`. The script reports the missing statuses. Task 6.1 fixes them.
- [x] 2.2 Add `TestRecordRepeatsThePin` to
  `internal/specpin/specpin_test.go`. It reads `openspec/traceability.json` and checks scenarios
  PIN-003.01 to PIN-003.04. Check with the real record (passes), and with temporary records that
  have another `pin.sha256`, an archive file with other bytes and an archive file name of another
  version (each fails with the message that the scenario states).
- [x] 2.3 Update `TestTraceabilityRecord` in `oscal/v1/traceability_test.go` so that it reads a
  record of format 2. Check that `go test ./oscal/v1 -run TestTraceabilityRecord` passes, and that
  it fails when an exported identifier has no `operations` entry.
- [x] 2.4 Replace the two first badges of `README.md`, the spec version badge and the conformance
  workflow badge, with the sticker line of `docs/sticker.md` of the archive. Fill `<owner>`,
  `<repo>` and `<branch>`. Check that the line names `openspec%2Ftraceability.json` and
  `query=%24.badge`.
- [x] 2.5 Edit `.github/workflows/pin-move-check.yml`. Remove the input `pinned-version` and its
  comment lines. Set the `uses` reference to the commit of the tag `v0.11.0+oscal.1.2.3` of the
  contract store. The tag is annotated, so dereference it to its commit: the call
  `gh api repos/cairn-proofs/oscal-bindings-specs/git/ref/tags/...` gives the tag object, not the
  commit. Use `git rev-parse 'v0.11.0+oscal.1.2.3^{commit}'` in a clone of the contract store.
  Check that the hash is `43b3467c1bdb2c0872ad27ac008f555fd273f550`, and check with `actionlint`.

## 3. The error categories ([ERM-001])

- [x] 3.1 Add `ErrReference`, `ErrIntegrity` and `ErrResolution` to the constants of
  `internal/oscalerr/oscalerr.go` after `ErrBuilder`. Give them the texts `reference error`,
  `integrity error` and `resolution error`. Give them no parent. Check in
  `internal/oscalerr/oscalerr_test.go`: for an error of each new category, `errors.Is` is true for
  its own category and false for each of the ten others, also when the error is wrapped with `%w`.
- [x] 3.2 Export the three values from `oscal/v1/errors.go`. Add one `operations` entry for each to
  `openspec/traceability.json`: `ErrReference` cites `ERR-001` and `ERR-014`, `ErrIntegrity` cites
  `ERR-001` and `ERR-015`, and `ErrResolution` cites `ERR-001` and `ERR-016`. Change each text that
  counts eight categories (`oscalerr.go`, `README.md`, `docs`, `.agents/summary`). Check that
  `go test ./internal/oscalerr` passes, that `go test ./oscal/v1 -run TestTraceabilityRecord`
  passes, and that `grep -rn "eight categories"` finds nothing in the changed files. The full
  `go test ./oscal/v1` run fails until task 4.3, because the runner does not know the new category
  names and the new cases are not listed.

## 4. The conformance runner ([CFR-001], [CFR-002])

- [x] 4.1 Add `reference-error`, `integrity-error` and `resolution-error` to `categoryByName` in
  `internal/conformance/category.go`. Add no `parentOf` entry. Check with a unit test that
  `checkCategory` accepts the full category list of the 0.11.0 corpus, and that an error of each
  new category is in no other category.
- [x] 4.2 Read the `yaml` field of a case into `Case`. Return `Skipped` for a case with
  `"yaml": true`, as scenario CFR-001.04 states. Check with unit tests in `evaluate_test.go`: a
  case with `"yaml": true` is skipped, and a case with `"yaml": false` or no `yaml` field runs.
- [x] 4.3 Run `go test ./oscal/v1 -run Conformance`. Add each case that is not run or failed to
  `oscal/v1/testdata/conformance-expected-failures.txt`, and remove each listed case that now
  passes. Change the comment at the top of the file to match. Check that `go test ./...` passes,
  and that the run has 546 subtests. Change the expected case count of `TestLoadCorpus` in
  `internal/conformance/corpus_test.go` from 368 to 546.

## 5. The specs follow the 0.11.0 identifiers

- [x] 5.1 Replace `GEN-0` by `MGN-0` in `internal/`, `oscal/`, `.agents/summary` and `docs`. Do
  this before the specs change in task 5.2, and do not touch a citation that the new specs add.
  Check that `go vet ./...` and `go test ./...` pass, and that `grep -rn "GEN-0" internal oscal
  docs .agents` finds only the contract store citations `GEN-001` to `GEN-005` that task 5.2
  adds.
- [x] 5.2 Sync the five delta specs into `openspec/specs` with the `openspec-sync-specs` skill.
  Edit `openspec/spec-ids.yaml`: remove the prefix `GEN`, add `MGN` for `model-generation` with
  `next: 13`, and add a `retired` entry for each of `GEN-001` to `GEN-012` with `replaced_by` set
  to the matching `MGN-` identifier. Set `next` of `PIN` to 4 for `PIN-003`. The sync replaces
  requirement blocks only, so the old link definitions stay at the end of each main spec. Delete
  each definition that no requirement uses, such as `[MDL-008]`, `[MDL-012]`, `[NAM-020]`,
  `[MDL-002]` and `[VER-004]`, and keep one definition block at the end of each spec. Check with
  `openspec validate --all --strict`.
- [x] 5.3 Change the tag `v0.10.0%2Boscal.1.2.3` to `v0.11.0%2Boscal.1.2.3` in each link of
  `openspec/specs` and `docs`. Check that each link names a file and a heading that exists in
  the new archive, with the check of the planning step, and that the binding checker reports no
  `[citation]` failure.

## 6. The statuses and the badge ([SRF-016])

- [x] 6.1 Write `requirements` in `openspec/traceability.json`, one status for each of the 181
  requirements of `openspec/requirements.json`, with the rule of design decision 2. List the
  `implemented` requirements and the evidence for each in the commit message. Run `sh install.sh`
  of the new archive again so that it writes `badge`. Check that
  `node templates/binding/bin/check-binding.mjs --contract-store <extracted archive> --record
  openspec/traceability.json` exits 0.
- [x] 6.2 Stage all files and run `.githooks/pre-commit`. Check that it exits 0 without the
  `--no-verify` flag.

## 7. The follow-up issues

Create each issue in `cairn-proofs/oscal-bindings-go` with `gh issue create`. Each issue names the
contract requirements, the operations, the corpus cases that leave the expected-failures list, and
the record entries that it adds. Each has the line "Part of #1." and a "Depends on" list in the
style of issue #8. Create them after the pull request merges, so that the case identifiers and
requirement statuses match the merged record.

- [x] 7.1 Create "Add reference resolution (REF-001 to REF-016)". It adds the three operations of
  REF-010, REF-011 and REF-016, takes the resolver from the caller, and checks each `rlink` hash
  with SHA-256 at least. Its corpus cases are `resolve-import`, `resolve-link` and
  `resolve-document-link`. Depends on #8. Check that `gh issue view` shows the body and the link
  to #1.
- [x] 7.2 Create "Add profile resolution (PRR-001 to PRR-050)". Its corpus cases are
  `resolve-profile`. The `uuid` of a resolved catalog comes from `docs/resolved-catalog-uuid.md` of
  the archive. Depends on #8 and on the issue of task 7.1.
- [x] 7.3 Create "Add remote constraints (CNS-027 to CNS-030)". It adds the operation that checks
  the entries that read another document, and reads the `remote` member of the constraint
  manifest. Its corpus cases are `check-remote-constraints`. Depends on #9, #10 and the issue of
  task 7.1.
- [x] 7.4 Update issue #16: remove the `blocked` label and the word "Blocked" from the title,
  because the 0.11.0 archive ships `evaluator/go/`. State that the work is optional. State that
  the first step is an evaluation, and that nothing enters the parse path or the validity check
  until the evaluation passes. The evaluation measures the run time of the shipped evaluator on
  the largest corpus documents and on documents of 10 and 100 times that size, against the own
  evaluator of #9 and #10, and checks that the run time grows linearly, as `docs/evaluator.md`
  states. If the evaluation passes, the issue copies `evaluator/go/` without a change, adds
  `evaluator` to the record ([SRF-020]), and calls the six entry points. Issues #9 and #10 do not
  depend on #16.
- [x] 7.5 Add the three new issues to the task list of issue #1, and check that each issue number
  is in the "Depends on" list that the plan above gives.

## 8. The documentation and the final check

- [x] 8.1 Update the binding notes of `AGENTS.md` (the pin, the hook and the cache), the pin-move
  steps of `DEVELOPING.md`, `README.md`, and the files of `.agents/summary` that name
  `0.10.0+oscal.1.2.3`, `spec-pin.json` or the `specfetch` hook lines. Change the steps of
  `DEVELOPING.md` to: constants, then `pin` in the record, then the installer. The installed
  template of `AGENTS.md` says that `pin` is the only place of the pin. In the binding notes, state
  that the Go source is also a place, and that [PIN-003] keeps the two equal. Check that
  `grep -rn "0\.10\.0\|spec-pin.json" --include='*' -I . ` finds nothing outside `.git` and the
  archived changes.
- [x] 8.2 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check`,
  `openspec validate --all --strict` and the hook. Check that each exits 0.

## Workflow follow-up

- Check out the tag `v0.11.0+oscal.1.2.3` in the contract store clone that OpenSpec reads, before
  any later planning against this release.
- Archive this change in the pull request that implements it, with the `openspec-archive-change`
  skill.
- The pull request closes issue #26 when it merges.

[PIN-001]: ../../specs/spec-pin/spec.md#requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
[PIN-003]: specs/spec-pin/spec.md#requirement-pin-003-the-traceability-record-repeats-the-pin-and-names-a-copy-of-the-archive
[ERM-001]: ../../specs/error-values/spec.md#requirement-erm-001-the-category-test-is-errorsis-with-a-category-value
[CFR-001]: ../../specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[CFR-002]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[SRF-020]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-020-a-binding-that-runs-the-shipped-evaluator-keeps-its-files-unchanged-and-records-them
[SRF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
