# Proposal

## Why

In Go, the tag is the release. After a user fetches a tag through `proxy.golang.org`, the proxy
keeps the module for good, and only a `retract` directive can warn users. Thus the tag must come
after the tests, never before them. Issue [#14] asks for a release that publishes only a module that
CI built, tested and verified. Store issue [cairn-proofs/oscal-bindings-specs#151] proposes the same
rule for each binding. The repository has no release and no tag now.

The [explore decisions] on issue [#14] fix the main choices. This proposal follows them.

## What Changes

1. A new workflow `.github/workflows/release.yml` makes a release. A maintainer starts it by a
   manual dispatch on `main`, with the version as input. The workflow does these steps in order:
   1. It checks the version input and stops when the tag `v<version>` cannot be a release tag.
   2. It runs the full gate of `build.yml` on the commit: `go vet`, `go test` with the conformance
      corpus, and the generated-code check. It calls `build.yml` through `workflow_call`.
   3. It builds the module zip of the commit with `golang.org/x/mod/zip`.
   4. It extracts the zip and runs `go vet` and `go test` on the extracted files, on Go 1.26 and Go
      1.27. No file outside the zip can then make a test pass.
   5. It creates the tag `v<version>` on the tested commit, with the token of a GitHub App.
   6. It downloads the module through `proxy.golang.org` and compares the `h1:` hashes with the
      hashes of the tested zip. A difference fails the run.
   7. It attests the zip, and publishes a GitHub release with the zip, `SHA256SUMS` and the two
      `go.sum` lines of the module version.
2. `build.yml` gets the trigger `workflow_call`, so that the release reuses its jobs. Its push and
   pull request runs do not change.
3. A small Go program in a nested module, `.github/release/`, checks the version, builds the zip
   and computes the hashes. It is a separate module, so `golang.org/x/mod` does not become a
   dependency of the published module.
4. Nobody pushes a release tag by hand. The maintainer changes the tag rulesets so that the GitHub
   App is the only actor that can create a `v*` tag, and nobody can move or delete one. The
   built-in `GITHUB_TOKEN` creates no tag.
5. `README.md` states the supported Go versions, the OSCAL release, the version policy and the
   commands that check a release. The version policy: the module stays at `v0.x` until the
   maintainer decides to release `v1.0.0`.
6. `DEVELOPING.md` gives the setup of the GitHub App, the ruleset change, the release procedure and
   the `retract` steps.

## Capabilities

### New Capabilities

1. `module-release`: how the repository makes a release of the Go module. It covers the start of a
   release, the checks before the tag, the tag, the proxy check, the GitHub release, and the
   README statements that let a user check a release.

### Modified Capabilities

None.

## Impact

1. New files: `.github/workflows/release.yml`, and the nested module `.github/release/` with its
   `go.mod`, `go.sum`, program and tests. The nested module requires `golang.org/x/mod`.
2. Changed files: `.github/workflows/build.yml` (the trigger `workflow_call` and a job that tests
   the nested module), `README.md`, `DEVELOPING.md`, the section "Binding notes" of `AGENTS.md`,
   and `.agents/summary/workflows.md`.
3. The `go.mod` of the published module does not change. The public API of `oscal/v1` does not
   change, so `openspec/traceability.json` gets no entry.
4. Repository settings that the maintainer applies once: a GitHub App with the contents write
   permission, the environment `release` that only `main` can use, and the change of the tag
   rulesets. The ruleset `main: require CI` keeps its owner bypass.
5. The first release is `v0.1.0` on this repository. The proxy keeps it for good, and the ruleset
   forbids the deletion of the tag. A fork cannot test the proxy check, because the proxy rejects
   a module whose `go.mod` path differs from the path of the request.
6. The pin of this binding ([VER-005]) does not change.

[#14]: https://github.com/cairn-proofs/oscal-bindings-go/issues/14
[explore decisions]: https://github.com/cairn-proofs/oscal-bindings-go/issues/14#issuecomment-7654141267
[cairn-proofs/oscal-bindings-specs#151]: https://github.com/cairn-proofs/oscal-bindings-specs/issues/151
[VER-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-005-spec-artifacts-are-distributed-pinned-and-hash-verified
