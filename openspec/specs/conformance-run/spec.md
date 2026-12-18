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

### Requirement: CFR-003 go test checks the corpus result of the traceability record

The traceability record `openspec/traceability.json` SHALL have the member `corpus`. When the run of [CFR-001] has
the result of each case, `go test ./...` SHALL fail when one of these members differs from the run:

1. `cases`: the number of cases of the corpus of the pinned archive.
2. `expected`: the ids of the expected-failure record of [CFR-002].
3. `failed`: the ids of the failed or not run cases that the expected-failure record does not list.

The order of the ids SHALL not matter.

#### Scenario: CFR-003.01 A corpus result that agrees with the run

- **WHEN** `corpus` has the number of cases of the pinned corpus and the ids of the expected-failure record
- **AND** `corpus.failed` holds the ids of the failed and not run cases that the record does not list
- **THEN** this check does not fail the run

#### Scenario: CFR-003.02 A count of another corpus

- **WHEN** `corpus.cases` is not the number of cases of the pinned corpus
- **THEN** the run fails, and the failure names `corpus.cases`, its value and the number of cases of the pinned corpus

#### Scenario: CFR-003.03 An expected failure that the corpus result does not state

- **WHEN** the expected-failure record lists an id, and `corpus.expected` does not hold it
- **THEN** the run fails, and the failure names `corpus.expected` and the id

#### Scenario: CFR-003.04 An id that the run does not give

- **WHEN** `corpus.failed` holds an id that is not the id of a failed or not run case that the expected-failure record
  does not list
- **THEN** the run fails, and the failure names `corpus.failed` and the id

#### Scenario: CFR-003.05 A record without a corpus result

- **WHEN** the traceability record has no member `corpus`
- **THEN** the run fails, and the failure names the member `corpus`

#### Scenario: CFR-003.06 A skipped case is not a failed case

- **WHEN** the result of a case is skipped
- **THEN** `corpus.failed` does not hold the id of the case, and `corpus.cases` counts the case

#### Scenario: CFR-003.07 A run of part of the corpus

- **WHEN** `go test` runs only some of the subtests of the corpus
- **THEN** this check does not run, because the run does not have the result of each case

[corpus README]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/corpus/1.2.3/README.md#operations
