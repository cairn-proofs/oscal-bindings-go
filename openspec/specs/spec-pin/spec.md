# spec-pin Specification

## Purpose

Defines how the Go binding pins the spec artifact of `cairn-proofs/oscal-bindings-specs`, and how the binding checks
the archive before it uses a file of the archive.

## Requirements

### Requirement: PIN-001 The binding pins one spec artifact version by its content hash

The repository SHALL name exactly one spec artifact version and the `sha256` of its release archive, in one place, as
[VER-005] requires. The OSCAL release that the binding uses SHALL be the build metadata of that version ([VER-004]).
This release selects the release directories of the archive that the binding reads.

#### Scenario: PIN-001.01 Release from the pinned version

- **WHEN** the pin names `0.10.0+oscal.1.2.3`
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

[VER-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-004-the-oscal-release-is-recorded-as-semantic-versioning-build-metadata
[VER-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-005-spec-artifacts-are-distributed-pinned-and-hash-verified
