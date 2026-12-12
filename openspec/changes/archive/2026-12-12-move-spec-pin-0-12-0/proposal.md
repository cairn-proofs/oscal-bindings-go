# Proposal

## Why

Issue [#38] moves the spec pin from `0.11.0+oscal.1.2.3` to `0.12.0+oscal.1.2.3`. The release is
breaking ([release notes]). The new requirement [SRF-021] makes `pin.archive` of the traceability
record an `https` URL, so the current record, which holds the path of a committed archive copy, does
not conform. The hook of the new archive reads the archive file from `OSCAL_SPECS_ARCHIVE` and has
no default path, so the hook fails until that variable names the file.

The corpus, the constraint manifest and the shipped evaluator do not change in this release. The
change of behavior is limited to the pin, the record and the hook.

## What Changes

1. The pin moves. `Version`, `SHA256` and `ArchiveURL` in `internal/specpin/specpin.go` name the
   0.12.0 archive, with the sha256 `1121a855…4f38` of the issue.
2. **BREAKING** for contributors: the archive copy in `spec-archive/` goes away. The release notes
   say that a binding does not need to commit the archive (decision 1 of the [decision comment]).
3. `OSCAL_SPECS_ARCHIVE` comes from an `[env]` entry of `mise.toml`. It names the fixed, git-ignored
   file `{{config_root}}/.cache/oscal-bindings-specs.tar.gz`. A new mise task `archive` copies the
   hash-checked cache file that `go run ./internal/cmd/specfetch` prints to that file. `.cache/` is
   added to `.gitignore` (decision 3).
4. [PIN-003] changes. `pin.archive` must equal `ArchiveURL` and must be an `https://` URL.
   `pin.sha256` must equal `SHA256`. Two new scenarios replace the two scenarios about the archive
   copy. `TestRecordRepeatsThePin` and its helper change to match (decision 2).
5. The installer of the 0.12.0 archive writes `pin.archive`, the pre-commit hook and `AGENTS.md`
   above "Binding notes". It also overwrites `openspec/config.yaml`, so the entries of this binding
   are restored after the run ([gotcha 1][decision comment], [second comment]).
6. The record gets a status for SRF-021, and the installer runs again so that `badge` counts 182
   requirements.
7. The three byte copies of the archive are copied again. The release notes say that they do not
   change, and the existing tests confirm it.
8. The documentation changes to match: the spec links in `openspec/specs/` move to the 0.12.0 tag,
   and the pin sections of `DEVELOPING.md` and `AGENTS.md` get the new pin-move steps (decision 4).
   The files of `.agents/summary` that name the old pin or `spec-archive/` change too, because they
   are otherwise false.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `spec-pin`: [PIN-003] gets a new heading and new text. The record names the archive by the URL of
   `ArchiveURL`, and the URL must be an `https://` URL. Two scenarios are added. The scenarios
   PIN-003.03 and PIN-003.04 are retired after the archive of this change.

## Impact

1. Code: `internal/specpin/specpin.go` and `internal/specpin/specpin_test.go`. No public API of
   `oscal/v1` changes.
2. Files: `spec-archive/` is deleted. `mise.toml`, `.gitignore`, `openspec/traceability.json`,
   `.githooks/pre-commit`, `AGENTS.md`, `DEVELOPING.md`, `.agents/summary`, the specs in
   `openspec/specs/` and `openspec/spec-ids.yaml` change. `openspec/config.yaml` keeps its content
   after the restore.
3. Contributors: the hook fails until `OSCAL_SPECS_ARCHIVE` names the archive file. Each clone and
   each worktree needs one run of `mise run archive`. A shell or an IDE that does not load the mise
   environment must set the variable itself.
4. CI: no change. The cache key hashes `specpin.go`, and `pin-move-check.yml` reads `pin.sha256`
   (decision 5). CI does not run the hook.

[#38]: https://github.com/cairn-proofs/oscal-bindings-go/issues/38
[decision comment]: https://github.com/cairn-proofs/oscal-bindings-go/issues/38#issuecomment-7653494651
[second comment]: https://github.com/cairn-proofs/oscal-bindings-go/issues/38#issuecomment-7653589738
[release notes]: https://github.com/cairn-proofs/oscal-bindings-specs/releases/tag/v0.12.0%2Boscal.1.2.3
[SRF-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-021-the-pin-names-the-archive-by-the-url-of-its-release-asset
[PIN-003]: ../../specs/spec-pin/spec.md#requirement-pin-003-the-traceability-record-repeats-the-pin-and-names-a-copy-of-the-archive
