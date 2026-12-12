# Spec Delta

## ADDED Requirements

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
