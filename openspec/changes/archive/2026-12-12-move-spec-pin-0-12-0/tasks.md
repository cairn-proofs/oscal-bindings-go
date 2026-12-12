# Tasks

## 1. The pin and the archive file ([PIN-001], design decision 3)

- [x] 1.1 Verify the 0.12.0 archive with the steps of
  <https://github.com/cairn-proofs/oscal-bindings-specs#verify-a-release>. Check that its sha256 is
  `1121a8555f14edf57bf565aff01e0d8e172b6578ec15c57c9bc20d515fca4f38`. Stop and report if a step
  fails.
- [x] 1.2 Change `Version` to `0.12.0+oscal.1.2.3`, `SHA256` to the hash of task 1.1, and
  `ArchiveURL` to
  `https://github.com/cairn-proofs/oscal-bindings-specs/releases/download/v0.12.0%2Boscal.1.2.3/oscal-bindings-specs-0.12.0%2Boscal.1.2.3.tar.gz`
  in `internal/specpin/specpin.go`. Check that `go run ./internal/cmd/specfetch` prints the cache
  path and exits 0.
- [x] 1.3 Add the `[env]` entry and the task `archive` of design decision 3 to `mise.toml`, with
  the comment of the design. Add the line `.cache/` to `.gitignore`. Check that `mise run archive`
  exits 0, that `mise exec -- sh -c 'shasum -a 256 "$OSCAL_SPECS_ARCHIVE"'` prints the hash of task
  1.1, and that `git status --short` shows no file in `.cache/`. Check that
  `sed -n 's/^go = "\(.*\)"$/\1/p' mise.toml` still prints `1.27.4`.

## 2. The record, the templates and the test ([PIN-003], [SRF-021])

- [x] 2.1 Edit `pin.sha256` in `openspec/traceability.json` to the hash of task 1.1. Do not edit
  `pin.archive`.
- [x] 2.2 Extract the 0.12.0 archive to a temporary directory. In the root of the repository, run
  `mise exec -- sh <extracted>/templates/binding/bin/install.sh` with no other argument, so that mise
  sets `OSCAL_SPECS_ARCHIVE`. The run is expected to end with the line `The binding checker reported
  failures` and a checker failure that names SRF-021. The script exits 0 after a checker failure, so
  check the output, not the exit code.
  Check that `pin.archive` is the URL of task 1.2, that `.githooks/pre-commit` reads
  `OSCAL_SPECS_ARCHIVE`, and that the section "Binding notes" of `AGENTS.md` has no change.
- [x] 2.3 Compare `openspec/config.yaml` with `git diff`. Restore the entries of this binding. The
  expected loss is the entry `operations.apply`. Check that `git diff openspec/config.yaml` shows
  no change from the original file.
- [x] 2.4 Rewrite `checkRecord`, `writeRecord`, `TestRecordRepeatsThePin` and
  `TestRecordCheckFailures` in `internal/specpin/specpin_test.go` as design decision 1 states.
  Cite PIN-003.01, PIN-003.02, PIN-003.05 and PIN-003.06 in the comments. Remove the subtests of
  PIN-003.03 and PIN-003.04. Check that `go test ./internal/specpin` passes. Check that each
  subtest fails when its check in `checkRecord` is removed for a moment.
- [x] 2.5 Delete `spec-archive/` with `git rm -r spec-archive`. Check that
  `go test ./internal/specpin` still passes.
- [x] 2.6 Add `"SRF-021": "implemented"` to `requirements` in `openspec/traceability.json`, at the
  position of the order of the index (design decision 5). Run the install command of task 2.2
  again. Check that its output has no line `The binding checker reported failures`, and that `badge` starts with `0.12.0+oscal.1.2.3`.

## 3. The byte copies (design decision 6)

- [x] 3.1 Copy `schemas/1.2.3/oscal_complete_schema.json` and `manifest/1.2.3/names.json` of the
  0.12.0 archive into `internal/schemacheck/`, and `manifest/1.2.3/constraints.json` into
  `internal/constraint/`, without a change. Run `go generate ./oscal/v1`. Check that
  `go test ./internal/schemacheck ./internal/constraint` passes, that
  `go run ./internal/cmd/gen -check` exits 0, and that `git diff --stat` shows no change for the
  three copies and `oscal/v1/models_gen.go`. If a diff exists, stop and report it.

## 4. The specs and the documentation (design decision 7)

- [x] 4.1 Change the tag `v0.11.0%2Boscal.1.2.3` to `v0.12.0%2Boscal.1.2.3` in each link of
  `openspec/specs/`. Check that `grep -rn "v0.11.0" openspec/specs` finds nothing, and that the
  binding checker of the 0.12.0 archive reports no `[citation]` failure.
- [x] 4.2 Rewrite the section "The spec pin" of `DEVELOPING.md` with the version, the record text
  and the steps of design decision 4, and the paragraph about `OSCAL_SPECS_ARCHIVE` of design
  decision 7. Remove the step that copies the archive into `spec-archive/`. Check that
  `grep -n "spec-archive\|0\.11\.0" DEVELOPING.md` finds nothing.
- [x] 4.3 Update the items 2, 3 and 4 of "Binding notes" in `AGENTS.md` as design decision 7
  states. Check that `grep -n "spec-archive" AGENTS.md` finds nothing.
- [x] 4.4 Update `.agents/summary/codebase_info.md` and `dependencies.md` as design
  decision 7 states. Check that `grep -rn "spec-archive\|0\.11\.0" .agents/summary` finds nothing.

## 5. The final checks

- [x] 5.1 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and
  `openspec validate --all --strict`. Check that each exits 0, and that the conformance run has
  the same expected failures as before.
- [x] 5.2 Stage the changed files with `git add -u` and the new files by explicit path (not
  `.kiro/settings/`). Run `mise exec -- .githooks/pre-commit`. Check that it exits 0. Run
  `env -u OSCAL_SPECS_ARCHIVE .githooks/pre-commit` with no `mise exec`, and check that it fails with a message that
  names `OSCAL_SPECS_ARCHIVE` and the `pin.archive` URL.
- [x] 5.3 Run `git -C <clone> fetch --tags` and `git -C <clone> checkout v0.12.0+oscal.1.2.3` in the
  contract store clone that OpenSpec reads. Check that `git -C <clone> describe --tags` prints
  `v0.12.0+oscal.1.2.3`.

## Workflow follow-up

- Archive this change in the pull request that implements it, with the `openspec-archive-change`
  skill. `next` of `PIN` in `openspec/spec-ids.yaml` stays 4.
- After the archive, in the same pull request: delete the scenarios PIN-003.03 and PIN-003.04 from
  `openspec/specs/spec-pin/spec.md`, and add a `retired` entry for each to `openspec/spec-ids.yaml`
  with the reason of design decision 2. Then run the binding checker and
  `openspec validate --all --strict`.
- The pull request closes issue #38 when it merges.

[PIN-001]: ../../specs/spec-pin/spec.md#requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
[PIN-003]: specs/spec-pin/spec.md#requirement-pin-003-the-traceability-record-repeats-the-pin-and-the-archive-url
[SRF-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-021-the-pin-names-the-archive-by-the-url-of-its-release-asset
