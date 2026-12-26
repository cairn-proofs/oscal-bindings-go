# Developing

## Tools

1. Install the tools of `mise.toml`: `mise install`. This installs Go `1.27.4`, `actionlint` and `golangci-lint`.
2. The module supports Go 1.26 and Go 1.27. `go.mod` declares `go 1.26.0`.

## The spec pin

The binding uses one version of the spec artifact of `cairn-proofs/oscal-bindings-specs`. The pin is in
`internal/specpin/specpin.go`. The member `pin` of `openspec/traceability.json` repeats the hash in `pin.sha256` and the
download URL in `pin.archive`. The test `TestRecordRepeatsThePin` fails when the record and the constants differ, or
when `pin.archive` is not an `https://` URL ([PIN-003](openspec/specs/spec-pin/spec.md)). The tools and the hook take the
pin only from these two places. The repository holds no copy of the archive.

1. `Version` is the pinned version of the spec artifact: `0.14.0+oscal.1.2.3`. The constant
   `oscal.SpecArtifactVersion` exports `Version`.
2. `SHA256` is the hash of the release archive of that version.
3. `ArchiveURL` is the download URL of the release archive.
4. The OSCAL release is the build metadata of `Version` after `+oscal.`. For this pin, the release is `1.2.3`.

The pre-commit hook reads the archive from the file that the environment variable `OSCAL_SPECS_ARCHIVE` names. It has
no default path, and it does not download the archive. `mise.toml` sets the variable to
`.cache/oscal-bindings-specs.tar.gz` in the root of the repository, which Git ignores. `mise run archive` copies the
checked archive from the cache of the Go tools to that file.

1. Run `mise run archive` once in each clone and in each worktree, and again after a switch to a branch that has
   another pin. The hook fails and names both hashes when the file has other bytes than the pin.
2. A shell or an IDE that does not load the mise environment must set `OSCAL_SPECS_ARCHIVE` itself. Set it to the
   absolute path of `.cache/oscal-bindings-specs.tar.gz` of the clone, because `mise run archive` writes only that file.
   The hook fails and names the variable and the `pin.archive` URL when the variable is not set or names no file.

To change the pin, do these steps in order:

1. Change the three constants together.
2. Run `mise run archive`. The task downloads the new archive into the cache, checks its hash, and copies it to the file
   of `OSCAL_SPECS_ARCHIVE`.
3. Change `sha256` in `pin` in `openspec/traceability.json`. `TestRecordRepeatsThePin` fails when the record differs
   from the constants.
4. Extract the new archive to a temporary directory. In the root of the repository, run
   `mise exec -- sh <extracted archive>/templates/binding/bin/install.sh --openspec` with no other argument. The script
   verifies the file of `OSCAL_SPECS_ARCHIVE` by `pin.sha256`. It writes `pin.archive`, `.githooks/pre-commit`, the
   contract store block of `AGENTS.md` between its two marker lines, `badge` in the record, and the conformance report
   `docs/conformance.md`. It registers the archive as an OpenSpec store, and it keeps `openspec/config.yaml` and
   `openspec/spec-ids.yaml`. It reports each requirement that has no status in the record. Then run
   `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive>`. It exits
   0, except for the requirements that have no status and for `[record-corpus]` when the new corpus has another number
   of cases than `corpus.cases`. Step 9 repairs both.
5. Set the `id` of the `references` entry of `openspec/config.yaml` to the store id that the script prints. The id names
   the release, so the plan reads the specs of the pinned archive and never the `main` branch. The entry has no
   `remote`. The script does not write this file after the first install, so the file keeps the other entries of this
   binding.
6. Give `not-offered` by hand to each conditional requirement of a feature that this binding does not offer, also when
   the requirement is not new. These are the requirements of the index with `conditional` `true`. The binding offers no
   resolver of its own, no evaluator of the archive and no command-line validator. It offers YAML in the package
   `oscal/v1/yaml`, so no YAML requirement gets `not-offered`. The section "The requirement statuses" states when
   `go test ./...` accepts the status.
7. Copy four files of the new archive into the binding without a change. Do not edit them.
   1. `schemas/<release>/oscal_complete_schema.json` to `internal/schemacheck/oscal_complete_schema.json`.
   2. `manifest/<release>/names.json` to `internal/schemacheck/names.json`.
   3. `manifest/<release>/constraints.json` to `internal/constraint/constraints.json`.
   4. `openspec/requirements.json` to `internal/schemacheck/requirements.json`.
8. Run `go test ./internal/schemacheck ./internal/constraint`. The test `TestCopiesHaveTheBytesOfTheArchive` fails
   and names each copy that has other bytes than its file in the archive. The test
   `TestCopiesAreTheCheckedInputsOfTheGenerator` fails when the manifest does not pass the checks of
   the generator, for example for a new format version. The test `TestCopyHasTheBytesOfTheArchive` of
   `internal/constraint` fails when `constraints.json` differs from the archive. The test
   `TestEntriesOfThePinnedManifest` fails when the new manifest has another number of entries or a kind that
   the code does not know.
9. Run `go generate ./oscal/v1`, and then refresh `corpus` with the steps of the section "The corpus result". The
   corpus run uses the generated model, so the model comes first. Until the refresh, the hook fails with
   `[record-corpus]` when the new corpus has another number of cases than `corpus.cases`. Then derive the statuses with
   the steps of the section "The requirement statuses". They read `corpus`, so they come after it. Last, run the command
   of step 4 again to refresh `badge` and write the report, and then the checker, which now exits 0.
10. Move the contract links in `openspec/specs/` and `docs/` to the tag of the new release. Change the version in item 1
   of this section and in `.agents/summary/`. `docs/performance.md` names the version of its measurements, so change it
   only with new measurements.
11. Run the checks of the section "Commands".

## The corpus result

The member `corpus` of `openspec/traceability.json` states one run of the pinned corpus: the number of cases, the ids
of the expected failures, and the ids of the failed cases [CFR-003]. `TestConformance` compares `corpus` with the run
that the same `go test` makes, so `go test ./...` fails when `corpus` is out of date. A run of only some subtests, for
example with a `-run` pattern for one case, skips the comparison.

Refresh `corpus` after a pin move, and after a change of `oscal/v1/testdata/conformance-expected-failures.txt`:

1. Run the corpus and write the results file. In the root of the repository, run
   `rm -f .cache/corpus-results.json`, and then
   `go test ./oscal/v1 -run '^TestConformance$' -corpus-results "$PWD/.cache/corpus-results.json"`. `.cache/` is not
   tracked by Git. The test writes the file before it compares `corpus`, so this command can fail when `corpus` is
   missing or out of date, and the file is still there. A script uses
   `go test ... || test -s "$PWD/.cache/corpus-results.json"`, after the `rm`, so that the file of an earlier run does
   not count. A `-run` pattern that selects only some cases makes the flag fail and write no file.
2. Extract the pinned archive, which `mise run archive` copies to `.cache/oscal-bindings-specs.tar.gz`, to a temporary
   directory. In the root of the repository, run
   `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive> --write --results .cache/corpus-results.json`.
   It writes `corpus`, `badge` and the conformance report `docs/conformance.md`. Do not edit them by hand.
3. Run `go test ./oscal/v1 -run '^TestConformance$'` again. It passes. It does not change the record.
4. Refresh the statuses with the steps of the section "The requirement statuses". A change of `corpus` can change the
   evidence of a requirement.

## The requirement statuses

The member `requirements` of `openspec/traceability.json` holds the status of each requirement of the pinned index. A
person does not write a status, with one exception: `not-offered`. The status comes from evidence
([RST-003](openspec/specs/requirement-status/spec.md)), and the package `internal/reqstatus` derives it from files only:
the pinned archive, the record and the Go sources.

A requirement is `implemented` when it has at least one item of evidence for the requirement or for one of its
scenarios. It is `not-implemented` when it has none, except for `not-offered`, which the paragraph after the list states. These
are the three kinds of evidence:

1. A corpus case that cites the requirement or one of its scenarios and passes. A case does not pass when this binding
   skips it (the case has `"yaml": false`, which is for a binding without YAML, because this binding offers YAML and runs
   each case whose operation starts with `yaml-` and each case with `"yaml": true`), or when `corpus.failed` or
   `corpus.expected` holds its id.
2. An operation entry of the record that cites the requirement.
3. A test that registers a scenario of the requirement with a directive line in its doc comment, as the next list says.

The status `not-offered` is the one status that a person writes. Give it by hand to a requirement whose index entry has
`conditional` `true`, when the binding does not offer the feature, also when the requirement is not new. `go test ./...`
accepts it only for such a requirement that has no evidence. `TestRecordStatuses` fails when the record gives
`not-offered` to a requirement that is not conditional, or to a requirement that has evidence. The failure names the
requirement, both statuses, and the reason or the evidence. The command of the steps below keeps `not-offered` under the
same rule, and it never writes the status itself.

Some requirements have no corpus case and no operation, for example the rules of the generator. A test proves them. To
register a scenario:

1. Find the scenario in the spec of the pinned archive, and write a test that proves it.
2. Write `//spec:proves` and one or more scenario identifiers, separated by spaces, as the last lines of the doc
   comment of the test function. `gofmt` puts the line after an empty comment line.
3. For example:

   ```go
   // TestCollisionNamesExist checks that the package exports both names of a collision.
   //
   //spec:proves GEN-005.01
   func TestCollisionNamesExist(t *testing.T) {
   ```
4. The function must be a top-level `TestXxx(t *testing.T)` in a `_test.go` file that `go test ./...` builds, and it
   must not call `Skip`, `Skipf` or `SkipNow`. The identifier must be a scenario, not a requirement. `TestRecordStatuses`
   reports each other use as `<file>:<line>: <problem>`.

`go test ./...` fails in `TestRecordStatuses` when a status of the record is not the derived status. The failure names
each requirement, both statuses, and the evidence or the reason. A run of this test alone gives the same result as a run
of all tests, because it reads files and does not run other tests.

Refresh the statuses after a change of the evidence, and after the corpus refresh. In the root of the repository:

1. Refresh `corpus` first, with the steps of the section "The corpus result", when the corpus or the expected failures
   changed. Step 2 of that section runs the binding checker with `--write --results`.
2. Run `go run ./internal/cmd/reqstatus`. It writes the statuses into `requirements`, changes no other member, and
   prints each `not-implemented` requirement with its reason. It exits with status 1 and writes nothing when a directive
   has a problem.
3. Run the binding checker with `--write`, as in step 2 of the section "The corpus result" but with no `--results`
   option. It writes `badge`, which shows the derived share.
4. Run `go test ./internal/reqstatus`. It passes.

## The archive cache

The tools read the contract files only from the release archive. They never read the `main` branch of the spec
repository.

1. The cache directory is `oscal-bindings-go` in the user cache directory of Go. On Linux, this is
   `~/.cache/oscal-bindings-go`. Set `XDG_CACHE_HOME` to change it.
2. The cache file is `<sha256>.tar.gz`.
3. If the cache file is missing, the tools download the archive. They check the hash before they write the cache file.
4. At each use, the tools calculate the hash of the cache file again. If it is not the pinned hash, they stop and
   print both hashes. They do not download the archive again. Delete the cache file to force a new download.
5. The tools read the archive into memory. They do not extract it to disk.

The first run of a command that needs the archive needs network access to GitHub.

## Commands

1. `go run ./internal/cmd/specfetch` downloads the archive if the cache has no copy, checks the hash, and prints the
   cache path.
2. `go vet ./...` checks the code. `mise run lint` runs `golangci-lint` with the configuration `.golangci.yml`, on the
   root module and on the release tool module `.github/release`. The workflow `.github/workflows/lint.yml` runs the
   same two checks. The release does not run `golangci-lint`.
3. `go test ./...` runs the tests. Tests that need the archive download it on the first run.
4. `go generate ./oscal/v1` runs the generator. The generator reads the checked archive and writes
   `oscal/v1/models_gen.go` and `oscal/v1/accessors_gen.go`. Do not edit those files by hand. A failed run does not
   change a file.
5. `go run ./internal/cmd/gen -check` runs the generator to memory and compares the output with the committed
   `oscal/v1/models_gen.go` and `oscal/v1/accessors_gen.go`. It fails and names each file that differs. It writes no
   file.
6. `actionlint` checks the files in `.github/workflows`.
7. `go test -run '^$' -bench . ./internal/query` runs the benchmarks of the query engine. CI does
   not run them. The command takes about 15 seconds. It needs the archive cache, as `go test ./...`
   does. The benchmarks also need the NIST catalog, which
   `internal/nistcatalog` downloads once.
   1. `BenchmarkManifest` runs the queries of the manifest on the NIST SP 800-53 rev5 catalog of 10 MB, in three
      steps: each document context query alone, the union of these queries, and the target,
      key-field and test queries of each entry on each node that its context selects. A step fails
      when one run takes longer than the constant `budget` in `internal/query/bench_test.go`.
   2. The budget is 10 times the time of the slowest step on one machine, rounded up to a whole
      second. A slow runner does not fail it. An engine that repeats work does fail it. A change
      that makes the engine slower by a constant factor can pass. Compare the times by hand for such
      a change.
   3. `BenchmarkScaling` runs one query on the first groups of the NIST catalog, in proportion 1/8, 1/4,
      1/2 and all. It fails when the time for each MB at the largest size is more than 4 times the
      time for each MB at the smallest size.
8. `go test -run '^$' -bench . ./internal/constraint` runs the benchmarks of the constraint evaluation. CI does not
   run them. The command takes about 15 seconds. It needs the archive cache.
   1. `BenchmarkNested` runs `Run` on a catalog with controls nested as deep as the JSON reader accepts. The run stops
      at the work limit. The benchmark fails when one run takes longer than the constant `nestedBudget`.
   2. `go test -v -run TestMeasureTheWork ./internal/constraint` prints the units of work, the units for each node and
      the time of five documents. Use it after a change to the evaluation, and compare with the table in the comment
      of `WorkPerNode`.

9. `go run ./internal/cmd/bench` measures the parse, the validity check and the serialization for time and memory. It
   reads the documents of the corpus of the pinned archive and the NIST SP 800-53 rev5 catalog, which it downloads
   once, checks by its sha256 and keeps in the user cache directory. `docs/performance.md` holds the numbers and the options
   (`-json`, `-baseline`, `-quick`). Timing is not a test. A pull request that changes a number updates
   `docs/performance.md`.
10. Build and check the API reference of `oscal/v1`. Run these commands from the root of the repository:

    ```sh
    export DOC2GO_VERSION=v0.12.2
    export LABEL='local build, not a release'
    go run "go.abhg.dev/doc2go@${DOC2GO_VERSION}" \
      -out _site \
      -home github.com/cairn-proofs/oscal-bindings-go/oscal/v1 \
      -pagefind=false \
      -pkg-version "$LABEL" \
      ./oscal/v1
    sh .github/scripts/check-api-reference.sh _site "$LABEL"
    ```

    The output is in `_site/`, and `.gitignore` excludes it. The value of `DOC2GO_VERSION` is the
    value in `.github/workflows/docs.yml`. Keep the two values equal.
11. `go vet ./...` and `go test ./...` in `.github/release` check the release tool. That directory is a
    nested module, so the commands in the root do not reach it. The job `release tool` of
    `.github/workflows/build.yml` runs them.

12. `go run ./internal/cmd/headers` checks that each owned source file starts with the license header, and
    `go run ./internal/cmd/headers -fix` inserts the header into each owned file that has none. `go test ./...` runs
    the same check as `TestRepositoryHeaders`.
13. `git blame` skips the commit that inserted the license headers when you set the ignore file once in each clone:
    ```sh
    git config blame.ignoreRevsFile .git-blame-ignore-revs
    ```
    GitHub reads `.git-blame-ignore-revs` without configuration.
Commit `oscal/v1/models_gen.go` and `oscal/v1/accessors_gen.go` together with each change to the pin or the generator.
Two Go releases can format code in different ways. Run the generator with the Go release of `mise.toml`.

## Releases

The workflow `.github/workflows/release.yml` makes a release. In Go, the tag is the release: after a
user fetches a tag through `proxy.golang.org`, the proxy keeps the module for good. So the workflow
creates the tag only after all checks pass. The release tool, which builds the module zip and checks
the version, is the nested module `.github/release/`.

### Settings

The maintainer applies these settings before the first release. They are not in a file.

1. A GitHub App `oscal-bindings-go-release`, owned by the organization `cairn-proofs`. Repository
   permissions: Contents read and write. Metadata read is automatic. No other permission, and no
   webhook. Install it on this repository only.
2. The environment `release`. Deployment branches: the selected branch `main` only. The variable
   `RELEASE_APP_ID` holds the App ID. The secret `RELEASE_APP_PRIVATE_KEY` holds a private key of
   the App. Only a job of a run on `main` can read the two values.
3. Two rulesets. A bypass actor of a ruleset bypasses each rule of that ruleset, so the App cannot
   be a bypass actor of the ruleset that forbids deletion.
   1. `release-tags`, target `refs/tags/v*`: the rules "Restrict updates" and "Restrict deletions".
      No bypass actor.
   2. `release-tag-creation`, target `refs/tags/v*`: the rule "Restrict creations". The only bypass
      actor is the App `oscal-bindings-go-release`, in the mode "Always".
4. Check the settings with `gh api repos/cairn-proofs/oscal-bindings-go/rulesets` and the page of
   each ruleset. Do not push a test tag: a tag that the rulesets do not block stays for good.

### Make a release

Run the workflow on `main` with the version and no leading `v`:

```sh
gh workflow run release.yml --ref main -f version=0.1.0
```

The jobs run in this order. Each job needs the jobs before it that its `needs` names.

1. `check the input`: the run is on `main`, the version is a semantic version, and the tag does not
   exist.
2. `gate`: the jobs of `build.yml` on the commit of the dispatch: vet and test on Go 1.26 and Go
   1.27, the generated code check, and the release tool.
3. `build the module zip`: the zip of the Git tree of the commit, with its hashes.
4. `test the module zip`: vet and test of the extracted zip on Go 1.26 and Go 1.27, with no other
   file of the repository.
5. `create the tag`: the GitHub App creates the tag `v` plus the version on the tested commit.
6. `check the module on the proxy`: `proxy.golang.org` serves the module with the hashes of the
   tested zip. The job tries for 10 minutes.
7. `publish the GitHub release`: the zip, `SHA256SUMS`, the attestation of the zip and of `SHA256SUMS`
   (each file that the release publishes) and the `go.sum` lines in the release notes.

The module version stays below `v1.0.0` until the maintainer decides to release `v1.0.0`. The
workflow has no check on the version number beyond the rules of a Go module version.

### Recovery

Use "Re-run failed jobs" only. "Re-run all jobs" fails in the job `check the input`, because the
tag exists. The job `create the tag` passes on a re-run when the tag is on the tested commit.

When `publish the GitHub release` fails after `gh release create` made a draft, delete the draft,
then re-run the job.

### Retract a release

Do not try to delete the tag: the ruleset forbids it, and the proxy keeps the module anyway. Add
`retract vX.Y.Z // <reason>` to `go.mod` in a pull request, merge it, and release the next patch
version. The retraction takes effect for users when that version is on the proxy.
`go list -m -retracted -versions github.com/cairn-proofs/oscal-bindings-go` shows it. A hash
mismatch in the job `check the module on the proxy` needs this step. Update `golang.org/x/mod` in
`.github/release/` before the next release.
