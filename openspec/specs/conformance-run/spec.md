# conformance-run Specification

## Purpose

Defines how `go test` runs the conformance corpus of the pinned spec artifact, and how the record of
expected conformance failures of this binding decides the result of the run.

## Requirements

### Requirement: CFR-001 go test runs each corpus case as a subtest

`go test ./...` SHALL run each case of the corpus of the pinned archive as one subtest, named with
the `id` of the case. The result of a case SHALL be one of these:

1. Passed: the binding meets each check of the case in the [corpus README].
2. Failed: the binding does not meet a check of the case.
3. Not run: the [corpus README] says that the case is not run.
4. Skipped: the operation of the case starts with `yaml-`, or the case has `"yaml": true`.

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

### Requirement: CFR-002 The expected-failure record decides the result of the run

The repository SHALL hold a record of the expected conformance failures of the binding, as a list of
case `id` values. The run SHALL fail when one of these conditions is true:

1. A listed case is passed.
2. A listed `id` is not the `id` of a case of the corpus.
3. A case that is not listed is failed or not run.

A listed case that is failed or not run SHALL not fail the run.

#### Scenario: CFR-002.01 A listed case that passes fails the run

- **WHEN** a case is listed, and its result is passed
- **THEN** the run fails, and the failure names the `id` of the case

#### Scenario: CFR-002.02 A stale id fails the run

- **WHEN** a listed `id` is not the `id` of a case of the corpus
- **THEN** the run fails, and the failure names the `id`

#### Scenario: CFR-002.03 A case that is not listed and does not pass fails the run

- **WHEN** a case is not listed, and its result is failed or not run
- **THEN** the run fails, and the failure names the `id` of the case

#### Scenario: CFR-002.04 A listed case that does not pass does not fail the run

- **WHEN** a case is listed, and its result is failed or not run
- **THEN** the run does not fail because of that case

[corpus README]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/corpus/1.2.3/README.md#operations
