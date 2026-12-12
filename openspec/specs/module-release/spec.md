# module-release Specification

## Purpose

Defines how the repository makes a release of the Go module: the start of a release, the checks
before the tag, the tag, the check of the module that the Go module proxy serves, the GitHub
release, and the README statements that let a user check a release.

## Requirements

### Requirement: REL-001 A maintainer starts a release on main with a version

A release SHALL start only by a manual dispatch of the release workflow on the branch `main`, with
a version as input. The tag of the release is `v` followed by the version. The release SHALL stop
before its first check, and create no tag, when one of these conditions is true:

1. The dispatch is not on `main`.
2. The tag is not a canonical semantic version with no build metadata.
3. The tag exists.

#### Scenario: REL-001.01 A valid version gives the tag

- **WHEN** a maintainer dispatches the release on `main` with the version `0.1.0`, and the tag
  `v0.1.0` does not exist
- **THEN** the release uses the tag `v0.1.0` and starts its checks

#### Scenario: REL-001.02 A dispatch on another branch stops

- **WHEN** a maintainer dispatches the release on a branch that is not `main`
- **THEN** the release stops before its first check, and creates no tag

#### Scenario: REL-001.03 A version with a leading v stops

- **WHEN** the version input is `v0.1.0`
- **THEN** the tag `vv0.1.0` is not a semantic version, and the release stops and names the tag

#### Scenario: REL-001.04 An existing tag stops

- **WHEN** the tag `v0.1.0` exists, and a maintainer dispatches the release with the version `0.1.0`
- **THEN** the release stops, names the tag, and does not change it

### Requirement: REL-002 The release runs the full gate on the commit

The release SHALL run these checks on the commit of the dispatch. It SHALL stop when a check
fails:

1. `go vet ./...` and `go test ./...`, on Go 1.26 and on Go 1.27. `go test ./...` runs the
   conformance corpus.
2. The check that the committed generated code is equal to the output of the generator.

#### Scenario: REL-002.01 A failed test stops the release

- **WHEN** a test of `go test ./...` fails on Go 1.27 for the commit of the dispatch
- **THEN** the release stops, and creates no tag

#### Scenario: REL-002.02 Stale generated code stops the release

- **WHEN** the committed generated code differs from the output of the generator
- **THEN** the release stops, and creates no tag

### Requirement: REL-003 The release tests the module zip that it publishes

The release SHALL build the module zip of the commit from its Git tree, with the Go module zip
rules. It SHALL extract the zip to a directory that holds no other file of the repository, and run
`go vet ./...` and `go test ./...` there, on Go 1.26 and on Go 1.27. It SHALL stop when a check
fails. Each zip that a later step of the release uses SHALL have the SHA-256 hash of the tested zip.

#### Scenario: REL-003.01 A test that needs a file outside the zip stops the release

- **WHEN** a test reads a file that is not in the module zip, such as a file that Git does not
  track
- **THEN** the test fails on the extracted zip, and the release stops and creates no tag

#### Scenario: REL-003.02 A changed zip stops the release

- **WHEN** a later step of the release gets a zip with another SHA-256 hash than the tested zip
- **THEN** the release stops, and names both hashes

### Requirement: REL-004 Only the release creates a release tag, after all checks pass

The release SHALL create the tag only after each check of [REL-002] and [REL-003] passes. It SHALL
put the tag on the commit of the dispatch. Only the release SHALL create a tag that matches `v*`.
Nobody SHALL move or delete such a tag.

#### Scenario: REL-004.01 The tag is on the tested commit

- **WHEN** a new commit gets to `main` while the release runs
- **THEN** the tag points to the commit of the dispatch, not to the new commit

#### Scenario: REL-004.02 A tag pushed by hand is rejected

- **WHEN** a person pushes the tag `v0.2.0` to the repository
- **THEN** the repository rejects the push

#### Scenario: REL-004.03 A release tag cannot be deleted

- **WHEN** a person or a workflow deletes or moves the tag `v0.1.0`
- **THEN** the repository rejects the change

### Requirement: REL-005 The release checks the module that the Go module proxy serves

After the release creates the tag, it SHALL download the module version from `proxy.golang.org`,
with no fallback to the Git repository. The `h1:` hash of the module and the `h1:` hash of its
`go.mod` SHALL be equal to the hashes of the zip of [REL-003]. The release SHALL fail when a hash
differs, and when the proxy does not serve the version within 10 minutes. The tag stays.

#### Scenario: REL-005.01 Equal hashes pass

- **WHEN** the proxy serves the module version with the two hashes of the tested zip
- **THEN** the check passes

#### Scenario: REL-005.02 A different hash fails the release

- **WHEN** the `h1:` hash that the proxy serves differs from the hash of the tested zip
- **THEN** the release fails, names both hashes, and publishes no GitHub release

#### Scenario: REL-005.03 The proxy does not serve the version

- **WHEN** the proxy gives an error for the module version for 10 minutes
- **THEN** the release fails, shows the last error of the proxy, and publishes no GitHub release

### Requirement: REL-006 The GitHub release holds the tested zip and its hashes

After the check of [REL-005] passes, the release SHALL publish a GitHub release for the tag with
these items:

1. The zip of [REL-003].
2. A file `SHA256SUMS` with the SHA-256 hash of the zip.
3. The two `go.sum` lines of the module version, in the release notes.
4. A GitHub artifact attestation of the zip by the release workflow.

#### Scenario: REL-006.01 SHA256SUMS checks the zip

- **WHEN** a user downloads the zip and `SHA256SUMS` of a release, and runs `sha256sum -c
  SHA256SUMS`
- **THEN** the check passes

#### Scenario: REL-006.02 The attestation checks the zip

- **WHEN** a user runs `gh attestation verify` on the zip of a release, with the repository
  `cairn-proofs/oscal-bindings-go` and the signer workflow `release.yml` of that repository
- **THEN** the check passes

#### Scenario: REL-006.03 The go.sum lines are the lines that go get writes

- **WHEN** a user runs `go get` for the module version of a release
- **THEN** the `go.sum` of the user holds the two lines of the release notes

### Requirement: REL-007 The README states the version policy and how to check a release

`README.md` SHALL state:

1. The supported Go versions and the OSCAL release of the module.
2. The version policy: the module version stays below `v1.0.0` until the maintainer decides to
   release `v1.0.0`.
3. That the `v1` of the import path is the OSCAL major version, not the module version.
4. The commands that check the `go.sum` lines, the `SHA256SUMS` file and the attestation of a
   release of [REL-006].

#### Scenario: REL-007.01 A user checks a release with the README

- **WHEN** a user runs the check commands of `README.md` on the release `v0.1.0`
- **THEN** each check passes

[REL-001]: #requirement-rel-001-a-maintainer-starts-a-release-on-main-with-a-version
[REL-002]: #requirement-rel-002-the-release-runs-the-full-gate-on-the-commit
[REL-003]: #requirement-rel-003-the-release-tests-the-module-zip-that-it-publishes
[REL-004]: #requirement-rel-004-only-the-release-creates-a-release-tag-after-all-checks-pass
[REL-005]: #requirement-rel-005-the-release-checks-the-module-that-the-go-module-proxy-serves
[REL-006]: #requirement-rel-006-the-github-release-holds-the-tested-zip-and-its-hashes
[REL-007]: #requirement-rel-007-the-readme-states-the-version-policy-and-how-to-check-a-release
