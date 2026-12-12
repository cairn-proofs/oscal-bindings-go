# Design

## Context

See [proposal.md](proposal.md#why) for the motivation. The current state:

1. `internal/specpin/specpin.go` holds `Version`, `SHA256` and `ArchiveURL`. The Go tools read only
   these constants. They read the archive from the hash-checked cache file `<sha256>.tar.gz` in the
   user cache directory of Go ([PIN-002]). `go run ./internal/cmd/specfetch` fills the cache and
   prints the path of the cache file.
2. The record `openspec/traceability.json` repeats the pin in `pin`. Today `pin.archive` is the
   path `spec-archive/oscal-bindings-specs-0.11.0+oscal.1.2.3.tar.gz`, and the 0.11.0 hook reads
   that file. `TestRecordRepeatsThePin` in `internal/specpin/specpin_test.go` checks the hash and
   the name of that file ([PIN-003]).
3. The 0.12.0 install script reads the archive from `--archive` or `OSCAL_SPECS_ARCHIVE`. It reads
   `pin.sha256` from the record, takes no `--sha256`, and writes `pin.archive` as the release URL
   with each `+` written as `%2B`. That is the same text as `ArchiveURL`. The 0.12.0 hook reads the
   archive only from `OSCAL_SPECS_ARCHIVE`, and fails when the variable is not set or names no file.
4. Between the tags `v0.11.0+oscal.1.2.3` and `v0.12.0+oscal.1.2.3` of the contract store, no file
   in `schemas/` or `manifest/` changes. The template `openspec/config.yaml` of 0.12.0 differs from
   the file of this binding only in the entry `operations.apply` of this binding.
5. `mise.toml` has only `[tools]`. The workflows read the Go version from it with the pattern
   `^go = "..."$`, so a new `[env]` or `[tasks]` table does not change what they read.

## Goals / Non-Goals

**Goals:**

1. The 0.12.0 hook and the binding checker pass on the record, with no archive in the repository.
2. A pin move does not edit `mise.toml`. In the record, it edits only `pin.sha256` and
   `requirements` by hand.

**Non-Goals:**

1. No change to the Go tools, the cache or [PIN-002]. The Go tools do not read
   `OSCAL_SPECS_ARCHIVE`.
2. No change to CI (decision 5 of the [decision comment]).
3. No change to the links in `docs/regex.md` and `docs/limits.md`. Item 5 of the work list of the
   issue names only `openspec/specs/`, the cited requirements do not change in 0.12.0, and the
   0.11.0 links still resolve. `docs/performance.md` names the version of its measurements and
   stays.

## Decisions

### 1. The Go source stays the pin, and the record repeats the hash and the URL

Source: decision 2 of the [decision comment], and [PIN-001], which this change does not touch.
`pin.archive` must equal `ArchiveURL`, so the test compares two strings and reads no archive file.
The test also checks the `https://` prefix of `pin.archive`, as [SRF-021] requires. The binding
checker validates the same prefix with the record schema, but the Go test gives the failure in
`go test ./...`, which CI runs. The checker runs only in the hook.

The helper `checkRecord` in `internal/specpin/specpin_test.go` gets the signature
`checkRecord(root, sha256Hex, archiveURL string) error`. It runs these checks in this order and
returns at the first failure:

| Step | Failure condition | Returned error |
|---|---|---|
| 1 | The record file does not exist or cannot be read | The `os.ReadFile` error |
| 2 | The record is not JSON, or `pin` is not an object of strings | `openspec/traceability.json: <decode error>` |
| 3 | `pin.sha256` differs from `sha256Hex` (also when it is empty) | `pin.sha256 of the record is <a>, the sha256 of the Go source is <b>` |
| 4 | `pin.archive` does not start with `https://` (also when it is empty) | `pin.archive of the record is <v>, not an https:// URL` |
| 5 | `pin.archive` differs from `archiveURL` | `pin.archive of the record is <a>, the archive URL of the Go source is <b>` |

The comparison in step 5 is an exact string comparison. Each failure is a test failure. Nothing
logs, and nothing is recoverable at run time, because the helper runs only in tests. Step 3 stays
before step 4, so a record with a wrong hash and a path still names both hashes, as
[PIN-003.02][PIN-003] states.

`writeRecord(t, pinSHA256, pinArchive string) string` writes only the record to a temporary root.
It writes no archive file and creates no `spec-archive/` directory. `TestRecordRepeatsThePin` calls
`checkRecord("../..", SHA256, ArchiveURL)`.

### 2. The spec delta keeps PIN-003.03 and PIN-003.04 until a step after the archive

Source: the rule of `openspec/config.yaml` that a scenario cannot be removed in place, and that the
removal is a manual step after the archive. The `openspec archive` command also refuses a MODIFIED
block that omits a scenario of the main spec. So the delta renames [PIN-003], gives it the new text,
keeps PIN-003.03 and PIN-003.04 without a change, and adds PIN-003.05 and PIN-003.06. The test
cites PIN-003.01, PIN-003.02, PIN-003.05 and PIN-003.06. No test cites PIN-003.03 or PIN-003.04.

The step after the archive, in the same pull request, deletes the two scenarios from
`openspec/specs/spec-pin/spec.md` and adds one `retired` entry for each to `openspec/spec-ids.yaml`,
with the reason "The record names the archive by URL, not by a file of the repository". `next` of
`PIN` stays 4, because the change adds no requirement.

The new heading drops "names a copy of the archive", because no copy exists after this change.

### 3. `OSCAL_SPECS_ARCHIVE` comes from mise, and a mise task fills the file

Source: decision 3 of the [decision comment]. `mise.toml` gets these entries:

```toml
# The pre-commit hook reads the pinned spec artifact archive from this file. It has no default
# path. `mise run archive` writes the file. The name holds no version, so a pin move does not
# edit this line. The path is git-ignored (.cache/).
[env]
OSCAL_SPECS_ARCHIVE = "{{config_root}}/.cache/oscal-bindings-specs.tar.gz"

[tasks.archive]
description = "Copy the pinned, hash-checked spec artifact archive to the file of OSCAL_SPECS_ARCHIVE"
run = 'set -e; src=$(go run ./internal/cmd/specfetch); mkdir -p "$(dirname "$OSCAL_SPECS_ARCHIVE")"; cp "$src" "$OSCAL_SPECS_ARCHIVE"'
```

`.gitignore` gets the line `.cache/`. The task copies the file. A symbolic link to the Go cache
would break when the cache is cleared.

Failures of the task:

1. `specfetch` cannot download the archive, or the cache file has another hash. `specfetch`
   prints the error with both hashes to stderr and exits 1 ([PIN-002]). `set -e` stops the task
   with exit 1, and the task writes no file. The user fixes the cause, or deletes the cache file,
   and runs the task again.
2. `mkdir` or `cp` fails, for example for a full disk. The task exits with the error of the
   command. A partial file can stay. The hook verifies the file by `pin.sha256` and fails on it, so
   a partial file is never used.

Failures of the hook that this design causes, all fatal for the commit and printed to stderr by the
hook template:

1. `OSCAL_SPECS_ARCHIVE` is not set, because the shell or the IDE does not load mise. The message
   names the variable and the `pin.archive` URL. The user loads mise or sets the variable.
2. The file is missing, because the clone or the worktree is new. The user runs
   `mise run archive`.
3. The file has another hash, because a branch has another pin. The hook names both hashes. The
   user runs `mise run archive` again.

### 4. The pin-move order

Source: decision 4 and gotcha 2 of the [decision comment], and the order in the current
`DEVELOPING.md`. The steps of this change, which `DEVELOPING.md` then states as the general steps:

1. Change the three constants together.
2. Run `mise run archive`. `specfetch` downloads the new archive into the Go cache and checks its
   hash. The task copies it to the file of `OSCAL_SPECS_ARCHIVE`.
3. Edit `pin.sha256` in the record.
4. Extract the new archive to a temporary directory. In the root of the repository, run its
   `templates/binding/bin/install.sh` with no argument. The script verifies the file by
   `pin.sha256`, writes `pin.archive`, the hook, `AGENTS.md` above "Binding notes" and
   `openspec/config.yaml`. Its checker run fails for each new requirement with no status. For this
   move, the failure names SRF-021.
5. Give each new requirement a status, and run the script again so that `badge` counts it.
6. Compare `openspec/config.yaml` with `git diff`, and restore the entries of this binding. Do this
   after the last run of the script, because each run overwrites the file. For this move, the entry
   is `operations.apply`.
7. Copy the three byte copies of the archive, and run the tests of section "Commands".

For this move, step 4 also changes `pin.archive` from the path to the URL. Then `spec-archive/` is
deleted, and `DEVELOPING.md` loses the step that copies the archive there.

### 5. SRF-021 is `implemented`

Source: rule 1 of decision 2 of `2026-12-08-move-spec-pin-0-11-0`: a requirement is `implemented`
when a binding spec or a test names it as a rule that the code meets. [PIN-003] cites [SRF-021],
and its test checks the `https://` prefix of the record.

### 6. The byte copies and the generated model

The three files are copied again from the 0.12.0 archive, as item 4 of the work list states.
`TestCopiesHaveTheBytesOfTheArchive`, `TestCopyHasTheBytesOfTheArchive` and
`go run ./internal/cmd/gen -check` show any change. The tag diff of the contract store shows none,
so `git diff --stat` must be empty for the copies and `oscal/v1/models_gen.go`. A non-empty diff
stops the work, because it contradicts the release notes and goes to the contract store tracker.
The corpus has the same 556 cases, so `conformance-expected-failures.txt` does not change.

### 7. The documentation

1. Each link of `openspec/specs/` with the tag `v0.11.0%2Boscal.1.2.3` moves to
   `v0.12.0%2Boscal.1.2.3`. The release notes say that no binding requirement except SRF-021
   changed, so each anchor stays valid. The binding checker fails for a citation that names no
   identifier of the new index.
2. `DEVELOPING.md`, section "The spec pin": the version, the text about the record, which now
   repeats the hash and the URL, and the steps of decision 4. A new paragraph states the
   `OSCAL_SPECS_ARCHIVE` facts: `mise run archive`, one run for each clone and each worktree, a
   new run after a branch switch to another pin, and the variable for a shell or an IDE without
   mise.
3. `AGENTS.md`, "Binding notes" item 2 names the URL instead of `spec-archive/`. Item 3 drops
   "They do not read `spec-archive/`." Item 4 adds `OSCAL_SPECS_ARCHIVE` to the needs of the hook.
4. `.agents/summary/codebase_info.md` and `dependencies.md` name the new version, drop
   `spec-archive/`, and point to the pin-move steps of `DEVELOPING.md`. These texts are false
   otherwise.

### 8. The contract store clone

The checkout of `v0.12.0+oscal.1.2.3` in the registered clone is item 6 of the work list. The clone
has untracked files only, so `git checkout` keeps them. This step changes no file of this
repository.

## Testability

1. Unit tests: `TestRecordCheckFailures` covers the steps 3 to 5 of decision 1 with temporary
   records: another hash (PIN-003.02), another `https://` URL (PIN-003.05) and a file path
   (PIN-003.06). Each subtest checks that the error names the values that its scenario states.
2. The repository test: `TestRecordRepeatsThePin` (PIN-003.01) on the real record.
3. Integration checks by hand: `mise run archive` exits 0 and writes a file with the pinned hash.
   The hook exits 0 on the staged change. The hook fails with the message of the template when
   `OSCAL_SPECS_ARCHIVE` is not set.

## Risks / Trade-offs

1. [A contributor without mise cannot commit] → `DEVELOPING.md` states the variable and the file.
   The hook message names the variable.
2. [The file of `OSCAL_SPECS_ARCHIVE` is stale after a branch switch] → The hook verifies the hash
   and names both hashes. `mise run archive` fixes it.
3. [The install script drops the entries of this binding in `openspec/config.yaml`] → Step 6 of
   decision 4 restores them, and `git diff` shows the result. Issue
   [cairn-proofs/oscal-bindings-specs#222] tracks the contract side ([second comment]).
4. [The delta holds two scenarios that the new rule does not meet] → Decision 2 removes them in the
   same pull request, after the archive.

## Migration Plan

1. Land the change in one pull request, and archive it in the same pull request.
2. After the merge, each contributor runs `mise run archive` once in each clone and each worktree.
3. Rollback is a revert of the pull request. The old record and the old `spec-archive/` file return
   together. The 0.11.0 hook then reads `pin.archive` again.

[decision comment]: https://github.com/cairn-proofs/oscal-bindings-go/issues/38#issuecomment-7653494651
[second comment]: https://github.com/cairn-proofs/oscal-bindings-go/issues/38#issuecomment-7653589738
[cairn-proofs/oscal-bindings-specs#222]: https://github.com/cairn-proofs/oscal-bindings-specs/issues/222
[PIN-001]: ../../specs/spec-pin/spec.md#requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
[PIN-002]: ../../specs/spec-pin/spec.md#requirement-pin-002-the-binding-reads-a-file-of-the-archive-only-from-checked-archive-bytes
[PIN-003]: specs/spec-pin/spec.md#requirement-pin-003-the-traceability-record-repeats-the-pin-and-the-archive-url
[SRF-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-021-the-pin-names-the-archive-by-the-url-of-its-release-asset
