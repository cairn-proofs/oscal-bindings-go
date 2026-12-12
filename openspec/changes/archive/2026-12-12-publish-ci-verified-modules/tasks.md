# Tasks

## 1. The release tool ([REL-001], [REL-003], [REL-005])

- [x] 1.1 Add the nested module `.github/release/` with `go.mod` (`module releasetool`,
  `go 1.26.0`, the latest `golang.org/x/mod`) and `go.sum`, as design decision 1 states. Check:
  `git diff --exit-code go.mod go.sum` in the root passes, and `! grep -q 'golang.org/x/mod'
  go.mod` passes.
- [x] 1.2 Add the command `version` of design decision 2, item 1, with its unit test table of
  design decision 10, item 1. Check: `go test ./...` in `.github/release` passes, and each
  failing case prints its message of decision 2.
- [x] 1.3 Add the command `zip` of design decision 2, item 2, with the unit test of design decision
  10, item 2. Check: `go test ./...` and `go vet ./...` in `.github/release` pass.
- [x] 1.4 Run the command `zip` on the repository at `HEAD` with the tag `v0.0.0`, extract the zip
  to a temporary directory outside the repository, and run `go vet ./...` and `go test ./...` there
  ([REL-003.01]). Check: both pass, and the zip has no file of `.github/release/`.

## 2. The workflows ([REL-001] to [REL-006])

- [x] 2.1 Add `workflow_call:` and the job `release-tool` to `.github/workflows/build.yml`, as
  design decision 5 states. Check: `actionlint` reports no error, and the names of the jobs `test`
  and `generated` do not change.
- [x] 2.2 Add `.github/workflows/release.yml` with the trigger, the permissions, the concurrency
  and the jobs `check`, `gate`, `zip` and `test-zip` of design decisions 3 and 4. Check:
  `actionlint` reports no error, and no `run` block contains `${{`.
- [x] 2.3 Add the jobs `tag`, `proxy` and `publish` of design decision 3, items 5 to 7, with the
  zip check of design decision 4 in `publish`. Check: `actionlint` reports no error. Only
  `publish` has a permission other than `contents: read`. Only `tag` uses the environment
  `release`. `GOPROXY` in `proxy` has no `direct`.
- [x] 2.4 Read the error table of design decision 8 against `release.yml`. Check: each row has a
  step that gives its result, and each `::error::` text in the workflow is in the table.

## 3. The documents ([REL-007])

- [x] 3.1 Add the sections "Versions" and "Check a release" to `README.md`, as design decision 7,
  item 1, states. Check: the sections state each item of [REL-007], and the commands use the asset
  names of design decision 3, item 7, and the `go.sum` command is a `diff` with the release notes.
- [x] 3.2 Add the section "Releases" to `DEVELOPING.md`, with the five parts of design decision 7,
  item 2. Check: the settings match design decision 6, and the release command names
  `release.yml` and the input `version`.
- [x] 3.3 Update item 4 and gotcha 6 of the section "Binding notes" of `AGENTS.md`, and the section
  "CI" of `.agents/summary/workflows.md`, as design decision 7, items 3 and 4, state. Check: each
  file names `release.yml` and `.github/release/`.

## 4. Integration checks

- [x] 4.1 Run `go vet ./...`, `go test ./...` and `go run ./internal/cmd/gen -check` in the root,
  `go vet ./...` and `go test ./...` in `.github/release`, `actionlint`, and
  `openspec validate --all --strict`. Check: all pass.

## Workflow follow-up

- Archive the change in the pull request that implements it. In the archive commit, add the prefix
  `REL` for the capability `module-release` to `openspec/spec-ids.yaml` with `next: 8`, and run
  the binding checker.
- After the merge, the maintainer applies the settings of design decision 6 and checks them, as
  the [Migration Plan](design.md#migration-plan) states.
- The maintainer dispatches the release with the version `0.1.0`. Check that each job passes,
  including `check the module on the proxy`, and that the commands (the `diff`, `sha256sum -c` and `gh attestation verify --signer-workflow`) of the README section "Check a
  release" pass. This closes issue #14.

[REL-001]: ../../specs/module-release/spec.md#requirement-rel-001-a-maintainer-starts-a-release-on-main-with-a-version
[REL-002]: ../../specs/module-release/spec.md#requirement-rel-002-the-release-runs-the-full-gate-on-the-commit
[REL-003]: ../../specs/module-release/spec.md#requirement-rel-003-the-release-tests-the-module-zip-that-it-publishes
[REL-004]: ../../specs/module-release/spec.md#requirement-rel-004-only-the-release-creates-a-release-tag-after-all-checks-pass
[REL-005]: ../../specs/module-release/spec.md#requirement-rel-005-the-release-checks-the-module-that-the-go-module-proxy-serves
[REL-006]: ../../specs/module-release/spec.md#requirement-rel-006-the-github-release-holds-the-tested-zip-and-its-hashes
[REL-007]: ../../specs/module-release/spec.md#requirement-rel-007-the-readme-states-the-version-policy-and-how-to-check-a-release
[REL-003.01]: ../../specs/module-release/spec.md#requirement-rel-003-the-release-tests-the-module-zip-that-it-publishes
