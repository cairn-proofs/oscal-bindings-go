# Spec Delta

## MODIFIED Requirements

### Requirement: CFR-001 go test runs each corpus case as a subtest

`go test ./...` SHALL run each case of the corpus of the pinned archive as one subtest, named with
the `id` of the case. The result of a case SHALL be one of these:

1. Passed: the binding meets each check of the case in the [corpus README].
2. Failed: the binding does not meet a check of the case.
3. Not run: the [corpus README] says that the case is not run.
4. Skipped: the case has `"yaml": false`.

#### Scenario: CFR-001.01 Each case has a subtest

- **WHEN** `go test ./...` runs
- **THEN** each case of the corpus of the pinned archive has one subtest, named with the `id` of the
  case

#### Scenario: CFR-001.02 An operation with no implementation does not pass

- **WHEN** the binding has no implementation of the operation of a case
- **THEN** the result of the case is not run, and not passed

#### Scenario: CFR-001.03 A YAML case is skipped

- **WHEN** the operation of a case starts with `yaml-`
- **THEN** the result of the case is skipped

#### Scenario: CFR-001.04 A case for a binding with YAML is skipped

- **WHEN** a case has `"yaml": true`, and the binding offers no YAML
- **THEN** the result of the case is skipped

#### Scenario: CFR-001.05 A YAML operation runs

- **WHEN** the operation of a case starts with `yaml-`
- **THEN** the result of the case is passed, failed or not run, and not skipped

#### Scenario: CFR-001.06 A case for a binding with YAML runs

- **WHEN** a case has `"yaml": true`
- **THEN** the result of the case is passed, failed or not run, and not skipped

#### Scenario: CFR-001.07 A case for a binding without YAML is skipped

- **WHEN** a case has `"yaml": false`
- **THEN** the result of the case is skipped

[corpus README]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/corpus/1.2.3/README.md#operations
