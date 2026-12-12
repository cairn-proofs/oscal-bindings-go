# spec-pin Specification

## Purpose

Defines how the Go binding pins the spec artifact of `cairn-proofs/oscal-bindings-specs`, and how the binding checks
the archive before it uses a file of the archive.

## Requirements

### Requirement: PIN-001 The binding pins one spec artifact version by its content hash

The Go source of the binding SHALL name exactly one spec artifact version and the `sha256` of its
release archive, as [VER-005] requires. The Go tools read the pin from that source. The OSCAL
release that the binding uses SHALL be the build metadata of that version. This release selects the
release directories of the archive that the binding reads.

#### Scenario: PIN-001.01 Release from the pinned version

- **WHEN** the pin names a version with the build metadata `oscal.1.2.3`
- **THEN** the OSCAL release is `1.2.3`, and the binding reads `schemas/1.2.3/` and `manifest/1.2.3/` of the archive

### Requirement: PIN-002 The binding reads a file of the archive only from checked archive bytes

At each use, the binding SHALL calculate the `sha256` of the release archive and compare the result with the pinned
hash. It SHALL read a file of the archive only from the archive bytes that it checked. This rule applies to a
downloaded archive and to a cached archive. When the two hashes are different, the binding SHALL fail and name both
hashes.

#### Scenario: PIN-002.01 Matching archive

- **WHEN** the downloaded archive has the pinned hash
- **THEN** the generator and the tests can read the files of the archive

#### Scenario: PIN-002.02 Archive with another hash

- **WHEN** the downloaded archive, or a cached archive, has a hash that is not the pinned hash
- **THEN** the binding fails, names the expected hash and the actual hash, and reads no file of the archive

#### Scenario: PIN-002.03 Moved release tag

- **WHEN** the release tag of the pinned version points to an archive with different content
- **THEN** the binding fails the hash check and does not use the archive

### Requirement: PIN-003 The traceability record repeats the pin and the archive URL

The pre-commit hook reads the pin from the traceability record ([SRF-015]). The record SHALL meet
these conditions:

1. The member `pin.sha256` is the `sha256` of [PIN-001].
2. The member `pin.archive` is an `https://` URL ([SRF-021]).
3. The member `pin.archive` is the download URL of the release archive that the Go source names.

A test SHALL fail when one of these conditions is false.

#### Scenario: PIN-003.01 Record and source agree

- **WHEN** `pin.sha256` is the `sha256` of the Go source, and `pin.archive` is the download URL of
  the Go source
- **THEN** the test passes

#### Scenario: PIN-003.02 Record with another hash

- **WHEN** `pin.sha256` differs from the `sha256` of the Go source
- **THEN** the test fails, and the failure names both hashes

#### Scenario: PIN-003.03 Archive copy with other bytes

- **WHEN** the file of `pin.archive` has a hash that is not the pinned hash
- **THEN** the test fails, and the failure names both hashes

#### Scenario: PIN-003.04 Archive copy of another version

- **WHEN** the name of the file of `pin.archive` does not hold the pinned version
- **THEN** the test fails

#### Scenario: PIN-003.05 Record with another archive URL

- **WHEN** `pin.archive` is an `https://` URL that differs from the download URL of the Go source
- **THEN** the test fails, and the failure names both URLs

#### Scenario: PIN-003.06 Archive that is not an https URL

- **WHEN** `pin.archive` is the file path `spec-archive/oscal-bindings-specs-0.12.0+oscal.1.2.3.tar.gz`
- **THEN** the test fails, and the failure names the value of `pin.archive`

[VER-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-005-spec-artifacts-are-distributed-pinned-and-hash-verified
[SRF-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-015-the-traceability-record-holds-the-pin-the-statuses-the-badge-and-a-corpus-result
[SRF-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-021-the-pin-names-the-archive-by-the-url-of-its-release-asset
[PIN-001]: #requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
