# Design

## Context

Issue [#14] asks for a release that publishes only a module that CI built, tested and verified.
See [proposal.md](proposal.md#why) for the motivation. The specs are in
[specs/module-release/spec.md](specs/module-release/spec.md). The [explore decisions] on the issue
fix the tag creator, the trigger, the order of the steps, the attestation, the release contents,
the version policy and the first release. This design follows them.

The current state:

1. The repository has no tag and no release. The module path is
   `github.com/cairn-proofs/oscal-bindings-go`, and `go.mod` has no major version suffix.
2. `.github/workflows/build.yml` has the jobs `test` (name `vet and test (Go ${{ matrix.go }})`,
   on Go 1.26 and Go 1.27) and `generated` (name `generated code is current`, on the Go version of
   `mise.toml`). It runs on push to `main` and on pull requests, with `contents: read`. It uploads
   no artifact.
3. The ruleset `main: require CI` requires the three checks of `build.yml`. The ruleset
   `release-tags` forbids the creation, the update and the deletion of each `v*` tag. Only the
   repository owner can bypass it.
4. `oscal/v1/testdata/conformance-expected-failures.txt` lists no case id.
5. The tests read files of the repository with relative paths, for example `../../docs/limits.md`
   and `openspec/traceability.json`. Git tracks each of these files, so the module zip holds them.
6. `README.md` names "two dependencies" as a feature. `go.mod` has two requirements.
7. The proxy builds its own zip from the tag. Its bytes can differ from the zip that CI built. Only
   the `h1:` hash is the same for both.

## Goals / Non-Goals

**Goals:**

1. Make each invariant of the specs hold through a GitHub mechanism (job dependencies, rulesets,
   environments), not through a convention that a person must remember.
2. Keep `go.mod` of the published module as it is.
3. Let a maintainer recover from each failure after the tag by a re-run of the failed jobs.

**Non-Goals:**

1. A check on the version number beyond the Go module rules, on the API, or on the expected-failure
   list. The version policy is a decision of the maintainer ([REL-007]).
2. A dry-run mode, or a release from a fork. The proxy rejects a fork (proposal,
   [Impact](proposal.md#impact), item 5).
3. A reference of the API for each release. The published API reference stays the reference of
   `main`.
4. The removal of the owner bypass of the ruleset `main: require CI`. A later change can remove it.
   The bypass lets the owner push to `main` in an emergency.
5. A signing rule of the contract. Store issue [cairn-proofs/oscal-bindings-specs#151] is open. The
   attestation of this design does not wait for it.

## Decisions

### 1. The release tool is a nested Go module in `.github/release/`

The workflow needs `golang.org/x/mod/zip` to build the zip, `golang.org/x/mod/sumdb/dirhash` to
compute the `h1:` hashes, and `golang.org/x/mod/semver` to check the version. A small Go program
calls these packages. It is in the directory `.github/release/`, with its own `go.mod`:

1. `module releasetool`, `go 1.26.0`, and one requirement: the latest release of
   `golang.org/x/mod` at implementation time. `go.sum` is committed.
2. The Go module zip rules exclude each directory that holds a `go.mod` file. Thus the program is
   not in the published zip, and `go test ./...` of the root module does not run it.

Other places that this design does not use:

1. A package `internal/cmd/release` in the root module. It adds `golang.org/x/mod` to `go.mod` of
   the published module. Each user then sees a third requirement, and the README statement "two
   dependencies" becomes false.
2. A shell script with `zip`. The Go module zip rules (file names, size limits, the exclusion of
   nested modules and of `vendor/`) are complex. A copy of them in a script can differ from the
   proxy, and the proxy check then fails after the tag.

The module path `releasetool` has no dot. Go accepts it for a module that nobody fetches. The
path `github.com/cairn-proofs/oscal-bindings-go/.github/release` is not a valid module path,
because a path element cannot start with a dot.

### 2. The commands of the release tool

The program has two subcommands. Each one writes errors to stderr, prefixed with `releasetool:`,
and exits with status 1 for a failure and 2 for a usage error.

1. `version TAG`. It checks the rules of [REL-001], item 2, on TAG:
   1. `semver.IsValid(TAG)` is true. Otherwise: `TAG is not a semantic version`.
   2. `semver.Build(TAG)` is empty. Otherwise: `TAG has build metadata, which a Go module version
      cannot have`.
   3. `semver.Canonical(TAG) == TAG`. This rejects a short form such as `v0.1`. Otherwise: `TAG is
      not canonical, use CANONICAL`.

   This is a Go module rule, not a version policy. With no check, the workflow creates a tag that
   the proxy rejects, and the tag then stays for good.
2. `zip -repo DIR -rev SHA -version TAG -out FILE`. It does these steps in order:
   1. It reads `go.mod` from the Git tree of SHA with `git show`, and takes the module path from it
      with `modfile.ModulePath`. The path therefore belongs to the same commit as the zip.
   2. It calls `zip.CreateFromVCS(w, module.Version{Path, TAG}, DIR, SHA, "")`. This function
      reads the files of the Git tree of SHA with `git archive`, so an untracked file or a file of
      `.gitignore` is not in the zip. The proxy also reads the Git tree of the tag.
   3. It computes the SHA-256 hash of FILE, the `h1:` hash of the zip with
      `dirhash.HashZip(FILE, dirhash.Hash1)`, and the `h1:` hash of `go.mod` with
      `dirhash.Hash1([]string{"go.mod"}, open)`. `open` gives the bytes of the entry
      `<path>@<TAG>/go.mod` of the zip. This is the computation that `cmd/go` does for a `go.sum`
      line.
   4. It writes three lines to stdout, in the form of `$GITHUB_OUTPUT`: `sha256=<hex>`,
      `h1=<hash>`, `gomod_h1=<hash>`.

   A failure of a step stops the command, and the command deletes FILE.

### 3. The workflow `.github/workflows/release.yml`

1. Trigger: `workflow_dispatch`, with one input `version` (type `string`, required). The
   description is `Module version with no leading v, for example 0.1.0`.
2. Permissions: `contents: read` at the top. Only the job `publish` adds more.
3. Concurrency: group `release`, with `cancel-in-progress: false`. A second dispatch waits for the
   first. Then its job `check` finds the tag of the first, if both have the same version.
4. A step never puts `${{ inputs.version }}` or another expression in the script text. Each value
   goes through `env`. This prevents script injection through the input.
5. The job `check` reads the Go version of `mise.toml` with the `sed` step of the job `generated`
   of `build.yml`, and gives it as the output `go`. Each later job with no matrix sets up that
   version. Each `actions/setup-go` step in a job with no checkout sets `cache: false`, because
   the job has no `go.sum` in the workspace.

The jobs, in the order of their `needs`:

1. `check` (name `check the input`). It needs nothing. Steps:
   1. When `GITHUB_REF` is not `refs/heads/main`, it prints
      `::error::start the release on main, not GITHUB_REF` and fails.
   2. It sets `TAG=v$VERSION`, checks out the commit, sets up Go and runs
      `go run . version "$TAG"` in `.github/release`.
   3. It runs `git ls-remote --exit-code --tags origin "refs/tags/$TAG"`. Exit status 2 (no match)
      passes. Exit status 0 fails with `::error::the tag TAG exists`. Another status fails with
      the output of git.
   4. Outputs: `tag` and `go`.
2. `gate`. It needs `check`. It is `uses: ./.github/workflows/build.yml`. The called jobs check out
   `github.sha`, which is the commit of the dispatch ([REL-002]).
3. `zip` (name `build the module zip`). It needs `check` and `gate`. It checks out the commit, sets
   up Go and runs the command `zip` of decision 2 with `-repo "$GITHUB_WORKSPACE"`,
   `-rev "$GITHUB_SHA"` and `-out "$RUNNER_TEMP/oscal-bindings-go-$TAG.zip"`. It appends the
   stdout to `$GITHUB_OUTPUT`. It uploads the zip as the artifact `module-zip` with
   `if-no-files-found: error`. Outputs: `sha256`, `h1`, `gomod_h1`.
4. `test-zip` (name `test the module zip (Go ${{ matrix.go }})`). It needs `check` and `zip`.
   Matrix `go: ["1.26", "1.27"]`, with `fail-fast: false`. It does not check out the repository
   ([REL-003]). Steps:
   1. Set up Go of the matrix, with `cache: false`.
   2. Download the artifact `module-zip`, and run the zip check of decision 4.
   3. Run `unzip -q` of the zip to `$RUNNER_TEMP/module`.
   4. In `$RUNNER_TEMP/module/github.com/cairn-proofs/oscal-bindings-go@$TAG`, run
      `go vet ./...` and `go test ./...`.

   The tests download the spec archive and the NIST catalog to the user cache directory, as on a
   developer machine. The job does not use the archive cache of `build.yml`. That cache is keyed
   on a file of the checkout, and this job has no checkout.
5. `tag` (name `create the tag`). It needs `check`, `zip` and `test-zip`. It uses the environment
   `release`. Steps:
   1. `actions/create-github-app-token` (the latest major version at implementation time), with
      `app-id: ${{ vars.RELEASE_APP_ID }}`, `private-key: ${{ secrets.RELEASE_APP_PRIVATE_KEY }}`
      and `permission-contents: write`.
   2. With `GH_TOKEN` set to the App token, it reads
      `gh api "repos/$GITHUB_REPOSITORY/git/ref/tags/$TAG" --jq .object.sha`.
      1. Status 404: it creates the tag with
         `gh api -X POST "repos/$GITHUB_REPOSITORY/git/refs" -f ref="refs/tags/$TAG" -f sha="$GITHUB_SHA"`.
         The tag is a lightweight tag.
      2. The tag points to `GITHUB_SHA`: it prints `::notice::the tag TAG exists on the tested
         commit` and passes. This case occurs only on a re-run of the job.
      3. The tag points to another commit: it fails with
         `::error::the tag TAG points to OTHER, not to GITHUB_SHA`.
6. `proxy` (name `check the module on the proxy`). It needs `check`, `zip` and `tag`. Steps:
   1. Set up the Go version of the output `go` of `check`, with `cache: false`.
   2. In `$RUNNER_TEMP`, with `GOPROXY=https://proxy.golang.org`, `GOSUMDB=sum.golang.org`,
      `GOFLAGS=-modcacherw`, `GOMODCACHE=$RUNNER_TEMP/modcache`, and `GOPRIVATE`, `GONOPROXY`
      and `GONOSUMDB` empty, it runs
      `go mod download -json "github.com/cairn-proofs/oscal-bindings-go@$TAG"`. `GOPROXY` has no
      `direct`, so Go never reads the Git repository ([REL-005]).
   3. When the command fails, it waits 30 seconds and runs it again, up to 20 runs (10 minutes).
      After the last failure, it prints `::error::the proxy did not serve TAG:` and the `Error` of
      the JSON, and fails.
   4. It reads `Sum` and `GoModSum` with `jq`. When `Sum` differs from the output `h1` of `zip`,
      or `GoModSum` differs from `gomod_h1`, it prints one `::error title=Proxy hash
      mismatch::` line with the name, the expected hash and the served hash. The line also names
      the part "Retract a release" of `DEVELOPING.md` ([decision 7](#7-the-documents), item 2.4).
      Then it fails.
7. `publish` (name `publish the GitHub release`). It needs `check`, `zip` and `proxy`.
   Permissions: `contents: write`, `id-token: write`, `attestations: write`. It does not check out
   the repository. Steps:
   1. Download the artifact `module-zip`, and run the zip check of decision 4.
   2. In the directory of the zip, run `sha256sum "oscal-bindings-go-$TAG.zip" > SHA256SUMS`.
   3. `actions/attest-build-provenance` (the latest major version at implementation time), with
      `subject-path` set to the zip.
   4. Write `notes.md` with the module path, the tag, the commit, a fenced block with the two
      `go.sum` lines, and a link to the section "Check a release" of `README.md`:

      ```text
      github.com/cairn-proofs/oscal-bindings-go v0.1.0 h1:<h1>
      github.com/cairn-proofs/oscal-bindings-go v0.1.0/go.mod h1:<gomod_h1>
      ```

   5. With `GH_TOKEN: ${{ github.token }}`, run `gh release create "$TAG" --repo
      "$GITHUB_REPOSITORY" --verify-tag --title "$TAG" --notes-file notes.md` with the zip and
      `SHA256SUMS`. Add `--prerelease` when TAG has a pre-release part (`semver.Prerelease` is
      not empty, which the shell tests as a `-` in TAG). `--verify-tag` makes the command fail
      when the tag does not exist, so the built-in token never creates a tag.

### 4. The zip check after each download

`test-zip` and `publish` each get the zip from the artifact. Each one runs
`echo "$SHA256  $FILE" | sha256sum -c -`, with `SHA256` from the output `sha256` of `zip`. A
difference fails the job with the output of `sha256sum`, which names the file ([REL-003.02]).
The artifact store of GitHub is reliable, so this check costs one line and catches the case that
a later edit of the workflow uploads or downloads another file.

### 5. `build.yml` gets `workflow_call` and a job for the release tool

1. The `on` block gets `workflow_call:` with no inputs. The push and pull request triggers stay.
   The names of the required checks of the ruleset `main: require CI` do not change.
2. A new job `release-tool` (name `release tool`) sets up the Go version of `mise.toml` and runs
   `go vet ./...` and `go test ./...` in `.github/release`. The root `go test ./...` does not reach
   the nested module (decision 1), so without this job no CI run tests the release tool. The job
   is not a required check. The maintainer can add it to the ruleset later.

The call from `release.yml` also runs `release-tool`. It adds about one minute to a release.

### 6. Repository settings that the maintainer applies

These settings are not in a file. `DEVELOPING.md` lists them (decision 7), and the maintainer
applies them before the first release.

1. A GitHub App `oscal-bindings-go-release`, owned by the organization `cairn-proofs`. Repository
   permissions: Contents read and write. Metadata read is automatic. No other permission, and no
   webhook. It is installed on this repository only.
2. The environment `release`. Deployment branches: the selected branch `main` only. The variable
   `RELEASE_APP_ID` holds the App ID. The secret `RELEASE_APP_PRIVATE_KEY` holds a private key of
   the App. Only a job of a run on `main` can read the two values.
3. The tag rulesets. A bypass actor of a ruleset bypasses each rule of that ruleset. Thus the App
   cannot be a bypass actor of `release-tags`, because it then can delete and move a tag. The
   maintainer splits the ruleset:
   1. `release-tags`, target `refs/tags/v*`: the rules "Restrict updates" and "Restrict
      deletions". No bypass actor. The owner bypass goes away.
   2. `release-tag-creation`, target `refs/tags/v*`: the rule "Restrict creations". The only
      bypass actor is the App `oscal-bindings-go-release`, in the mode "Always".

The split is a logical result of decision 1 of the explore session (the App is the only bypass of
the creation rule) and decision 7 (the ruleset forbids tag deletion).

### 7. The documents

1. `README.md`:
   1. The section "Installation" keeps the Go versions. The section "OSCAL versions" keeps the
      OSCAL release.
   2. A new section "Versions", after "OSCAL versions", states the version policy of [REL-007]:
      the module version stays below `v1.0.0` until the maintainer decides to release `v1.0.0`.
      Before `v1.0.0`, a minor version can change the API. The `v1` of the import path is the OSCAL
      major version, not the module version.
   3. A new section "Check a release", after "Versions", gives these commands for a version, with
      `v0.1.0` as the example:

      ```sh
      go get github.com/cairn-proofs/oscal-bindings-go/oscal/v1@v0.1.0
      M=github.com/cairn-proofs/oscal-bindings-go
      diff <(grep -F "$M v0.1.0" go.sum | sort) \
           <(gh release view v0.1.0 --repo cairn-proofs/oscal-bindings-go --json body --jq .body \
             | grep -F "$M v0.1.0" | sort)
      gh release download v0.1.0 --repo cairn-proofs/oscal-bindings-go
      sha256sum -c SHA256SUMS
      gh attestation verify oscal-bindings-go-v0.1.0.zip --repo cairn-proofs/oscal-bindings-go \
        --signer-workflow cairn-proofs/oscal-bindings-go/.github/workflows/release.yml
      ```

      The `diff` exits 0 only when the two `go.sum` lines are equal to the two lines of the release notes. The text states this,
      and that `go get` also checks them against `sum.golang.org`. It states that `SHA256SUMS`
      covers the zip of the release page, not the download of `go get`, because the proxy builds
      its own zip. The `h1:` lines are the check that a `go get` download can repeat.
2. `DEVELOPING.md`, a new section "Releases" with these parts:
   1. The settings of decision 6.
   2. How to release: `gh workflow run release.yml --ref main -f version=0.1.0`, the jobs in order,
      and the version policy.
   3. Recovery: use "Re-run failed jobs" only. "Re-run all jobs" fails in the job `check`, because
      the tag exists. When `publish` fails after `gh release create` made a draft, delete the
      draft, then re-run the job.
   4. "Retract a release": do not try to delete the tag. Add `retract vX.Y.Z // <reason>` to
      `go.mod` in a pull request, merge it, and release the next patch version. The retraction
      takes effect for users when that version is on the proxy. `go list -m -retracted -versions
      github.com/cairn-proofs/oscal-bindings-go` shows it.
   5. In the section "Commands": `go vet ./...` and `go test ./...` in `.github/release`.
3. `AGENTS.md`, section "Binding notes": item 4 and gotcha 6 add that `release.yml` makes a release
   by manual dispatch, and that the release tool is the nested module `.github/release/`.
4. `.agents/summary/workflows.md`, section "CI": a new item for `release.yml` and the job
   `release-tool` of `build.yml`.

### 8. Error handling

Each failure stops its job and the jobs that need it. GitHub shows each `::error::` line as an
annotation of the run, and sends its default notice of a failed run to the maintainer who started
it. No step logs a secret: the App token is masked by the action.

| Job | Failure condition | Recoverable? | Result |
|---|---|---|---|
| `check` | Dispatch not on `main`. | Yes: dispatch on `main`. | `::error::`, no tag. |
| `check` | The tag fails a rule of the command `version`. | Yes: dispatch with a valid version. | The message of decision 2, no tag. |
| `check` | The tag exists. | Yes: choose another version. | `::error::the tag TAG exists`, no tag. |
| `check` | `git ls-remote` fails for another reason. | Yes: re-run. | The git output, no tag. |
| `gate` | Vet, a test, the corpus or the generated-code check fails. | Yes: fix on `main`, dispatch again. | The output of the check, no tag. |
| `zip` | `git archive` fails, or a file breaks a Go module zip rule. | Yes: fix on `main`. | `releasetool:` message, no tag. |
| `test-zip` | The zip check of decision 4 fails. | Yes: re-run. | `sha256sum` output, no tag. |
| `test-zip` | Vet or a test fails on the extracted zip. | Yes: fix on `main`. | The output of the check, no tag. |
| `tag` | The environment rule blocks the job, or the App values are missing. | Yes: fix the settings, re-run. | The action error, no tag. |
| `tag` | The API rejects the creation (ruleset, permission). | Yes: fix the settings, re-run. | The `gh` error, no tag. |
| `tag` | The tag exists on another commit. | No for this version. | `::error::`, the tag does not change. |
| `proxy` | The proxy does not serve the version in 10 minutes. | Yes: re-run the job later. | `::error::` with the last proxy error. |
| `proxy` | A served hash differs from the CI hash. | No: retract the version. | `::error::` with both hashes, no GitHub release. |
| `publish` | The zip check fails. | Yes: re-run. | `sha256sum` output, no GitHub release. |
| `publish` | The attestation fails. | Yes: re-run. | The action error, no GitHub release. |
| `publish` | `gh release create` fails. | Yes: delete a draft, re-run. | The `gh` error. |

After the tag exists, the tag stays for each failure. The maintainer re-runs the failed job, or
retracts the version.

### 9. The owner of each invariant

1. Only the release creates a `v*` tag ([REL-004]): the ruleset `release-tag-creation`. GitHub
   enforces it on push and on the API. The App token exists only in the job `tag`, and only the
   environment `release` holds the key.
2. Only a run on `main` gets the App token ([REL-001]): the deployment branch rule of the
   environment `release`. GitHub enforces it. The first step of `check` gives a clear message
   earlier, but it is not the enforcement.
3. The tag comes after all checks ([REL-004]): the `needs` of the job `tag`. GitHub runs no job
   whose `needs` failed.
4. The tag is on the tested commit ([REL-004.01]): each job of a run has the same `GITHUB_SHA`.
   The job `tag` sends that value, not a branch name.
5. The published zip is the tested zip ([REL-003]): the artifact `module-zip`, with the zip check
   of decision 4 in each job that downloads it.
6. No tag moves or goes away ([REL-004.03]): the ruleset `release-tags`, with no bypass actor.
7. The version is a valid Go module version for this path ([REL-001]): the command `version` of
   the release tool, in the job `check`.

### 10. Tests

Unit tests in `.github/release` (the job `release-tool` runs them on each pull request):

1. The command `version`: a table with `v0.1.0`, `v1.2.3`, `v0.1.0-rc.1` (pass), and `0.1.0`,
   `vv0.1.0`, `v0.1`, `v0.1.0+x` (fail, with the message of decision 2).
2. The command `zip` on a temporary Git repository that the test makes with `git init`. The
   repository has `go.mod`, a tracked file, an untracked file, a file of `.gitignore`, and a
   nested module directory. The test checks that the zip holds the tracked file and `go.mod` only,
   that `h1` is equal to `dirhash.HashDir` of the zip after `zip.Unzip`, and that `gomod_h1` is
   equal to `dirhash.Hash1` of the bytes of `go.mod`.

Checks with no Go test:

1. `actionlint` checks `release.yml` and `build.yml`.
2. A local run of the command `zip` on the repository, then `go test ./...` on the extracted zip,
   shows that the tests pass with no file outside the zip.
3. The first release `v0.1.0` is the integration test. It runs each job, and the job `proxy`
   passes. This is the condition "Done when" of issue [#14].

The workflow logic that GitHub enforces (rulesets, environments, `needs`) has no automated test.
The first release and the settings check of the migration plan cover it.

## Risks / Trade-offs

1. [A user or a tool requests `@v0.1.0` from the proxy before the tag exists. The proxy can then
   keep the "not found" answer for some minutes, and the job `proxy` fails after 10 minutes] →
   Re-run the job `proxy`. The tag and the zip do not change.
2. [The proxy zip and the CI zip differ in content, for example through a change of the Go zip
   rules between `golang.org/x/mod` and the proxy] → The job `proxy` fails and publishes no
   GitHub release. The maintainer retracts the version with the steps of `DEVELOPING.md`, and
   updates `golang.org/x/mod` in `.github/release`.
3. [A failure after the tag leaves a tag with no GitHub release] → Each job after `tag` can run
   again with "Re-run failed jobs". The job `tag` passes on a re-run when the tag points to the
   tested commit.
4. [The tests of `test-zip` download the spec archive and the NIST catalog with no cache] → This
   costs some seconds for each release. A cache keyed on a file of the zip adds steps for a
   workflow that runs a few times in a year.
5. [The App private key leaks] → The key is only in the environment `release`, which only `main`
   can use. The App can only write contents of this repository. The ruleset `release-tags` still
   blocks a move or a deletion of a tag. The maintainer revokes the key in the App settings.
6. [A person with write access dispatches a release] → That is the intended trigger. The release
   then creates a tag only on a commit of `main` that passes all checks.

## Migration Plan

1. Merge the change. Nothing runs, because `release.yml` has only a manual trigger.
2. The maintainer applies the settings of decision 6: the App, the environment `release`, and the
   split of the tag rulesets.
3. The maintainer checks the settings with `gh api repos/cairn-proofs/oscal-bindings-go/rulesets`
   and the page of each ruleset: `release-tags` has no bypass actor, and `release-tag-creation`
   has the App as its only bypass actor. Do not push a test tag. A tag that the rulesets do not
   block then stays for good.
4. The maintainer dispatches the release with the version `0.1.0`, and checks that each job
   passes, that the release page has the zip, `SHA256SUMS` and the `go.sum` lines, and that the
   commands of the README section "Check a release" pass.

Rollback before the first release: delete `release.yml`, and put the rulesets back. After the first
release, the tag `v0.1.0` stays. Retract it if necessary.

[#14]: https://github.com/cairn-proofs/oscal-bindings-go/issues/14
[explore decisions]: https://github.com/cairn-proofs/oscal-bindings-go/issues/14#issuecomment-7654141267
[cairn-proofs/oscal-bindings-specs#151]: https://github.com/cairn-proofs/oscal-bindings-specs/issues/151

[REL-001]: ../../specs/module-release/spec.md#requirement-rel-001-a-maintainer-starts-a-release-on-main-with-a-version
[REL-002]: ../../specs/module-release/spec.md#requirement-rel-002-the-release-runs-the-full-gate-on-the-commit
[REL-003]: ../../specs/module-release/spec.md#requirement-rel-003-the-release-tests-the-module-zip-that-it-publishes
[REL-004]: ../../specs/module-release/spec.md#requirement-rel-004-only-the-release-creates-a-release-tag-after-all-checks-pass
[REL-005]: ../../specs/module-release/spec.md#requirement-rel-005-the-release-checks-the-module-that-the-go-module-proxy-serves
[REL-006]: ../../specs/module-release/spec.md#requirement-rel-006-the-github-release-holds-the-tested-zip-and-its-hashes
[REL-007]: ../../specs/module-release/spec.md#requirement-rel-007-the-readme-states-the-version-policy-and-how-to-check-a-release
