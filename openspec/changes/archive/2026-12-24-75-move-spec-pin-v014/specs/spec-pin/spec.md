# Spec Delta

## MODIFIED Requirements

### Requirement: PIN-003 The traceability record repeats the pin and the archive URL

The pre-commit hook reads the pin from the traceability record ([SRF-015]). The record SHALL meet
these conditions:

1. The member `pin.sha256` is the `sha256` of [PIN-001].
2. The member `pin.archive` is an `https://` URL ([SRF-015]).
3. The member `pin.archive` is the download URL of the release archive that the Go source names.

A test SHALL fail when one of these conditions is false.

#### Scenario: PIN-003.01 Record and source agree

- **WHEN** `pin.sha256` is the `sha256` of the Go source, and `pin.archive` is the download URL of
  the Go source
- **THEN** the test passes

#### Scenario: PIN-003.02 Record with another hash

- **WHEN** `pin.sha256` differs from the `sha256` of the Go source
- **THEN** the test fails, and the failure names both hashes

#### Scenario: PIN-003.05 Record with another archive URL

- **WHEN** `pin.archive` is an `https://` URL that differs from the download URL of the Go source
- **THEN** the test fails, and the failure names both URLs

#### Scenario: PIN-003.06 Archive that is not an https URL

- **WHEN** `pin.archive` is the file path `spec-archive/oscal-bindings-specs-0.12.0+oscal.1.2.3.tar.gz`
- **THEN** the test fails, and the failure names the value of `pin.archive`

