# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: PIN-003 The traceability record repeats the pin and names a copy of the archive`
- TO: `### Requirement: PIN-003 The traceability record repeats the pin and the archive URL`

## MODIFIED Requirements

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

[PIN-001]: #requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
[SRF-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-015-the-traceability-record-holds-the-pin-the-statuses-the-badge-and-a-corpus-result
[SRF-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-021-the-pin-names-the-archive-by-the-url-of-its-release-asset
