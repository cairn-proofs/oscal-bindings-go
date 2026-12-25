# Spec Delta

## MODIFIED Requirements

### Requirement: RST-001 A test registers the scenarios that it proves in a fixed form

A test SHALL register a scenario with the line `//spec:proves` and one or more scenario
identifiers, in the doc comment of a top-level function `TestXxx` of a `_test.go` file that
`go test ./...` runs. `go test ./...` SHALL fail when one of these conditions is true:

1. A directive is not in the doc comment of such a function.
2. A directive names an identifier that is not a scenario of the pinned archive.
3. The function of a directive calls `Skip`, `Skipf` or `SkipNow`.

#### Scenario: RST-001.01 A registered scenario

- **WHEN** the doc comment of `TestRecordSchemaChecksThePin` holds the line
  `//spec:proves SRF-015.03`, and the pinned archive has the scenario SRF-015.03
- **THEN** the test registers SRF-015.03, and the check does not fail

#### Scenario: RST-001.02 A directive outside the doc comment of a test

- **WHEN** a directive line is in the doc comment of a function that is not a test function
- **THEN** `go test ./...` fails, and the failure names the file and the line of the directive

#### Scenario: RST-001.03 An identifier that is not a scenario

- **WHEN** a directive names `PRS-014.99`, and the pinned archive has no such scenario
- **THEN** `go test ./...` fails, and the failure names the identifier, the file and the line

#### Scenario: RST-001.04 A registered test that can skip

- **WHEN** a function with a directive calls `t.Skip`
- **THEN** `go test ./...` fails, and the failure names the function

#### Scenario: RST-001.05 A requirement identifier in a directive

- **WHEN** a directive names `PRS-014`, which is a requirement and not a scenario
- **THEN** `go test ./...` fails, and the failure names the identifier

#### Scenario: RST-001.06 A directive in a file that go test does not build

- **WHEN** a directive is in a `_test.go` file with the line `//go:build race`, and `go test ./...`
  runs without the tag `race`
- **THEN** `go test ./...` fails, and the failure names the file and the line of the directive

#### Scenario: RST-001.07 A directive with no identifier

- **WHEN** a directive line holds no scenario identifier
- **THEN** `go test ./...` fails, and the failure names the file and the line of the directive

#### Scenario: RST-001.08 A function that is not a test signature

- **WHEN** a directive is in the doc comment of a function `TestXxx` that does not have the single
  parameter `*testing.T`
- **THEN** `go test ./...` fails, and the failure names the function

### Requirement: RST-002 Three kinds of evidence count for a requirement

An item of evidence for a requirement SHALL be one of these:

1. A passing corpus case that cites the requirement or one of its scenarios. A case is passing when
   it is a case of the pinned corpus, its result is not skipped ([CFR-001]), and the member `corpus`
   of the traceability record ([CFR-003]) does not hold its id in `failed` or `expected`.
2. An operation entry of the traceability record that cites the requirement.
3. A test that registers a scenario of the requirement ([RST-001]).

#### Scenario: RST-002.01 A passing corpus case

- **WHEN** the case `parse/name-keyed-field` cites a scenario of PRS-013, and `corpus.failed` and
  `corpus.expected` do not hold the case
- **THEN** the case is an item of evidence for PRS-013

#### Scenario: RST-002.02 A skipped case

- **WHEN** the case `resolve-import/yaml-rlink-without-yaml` has `"yaml": false`, and cites the
  scenario REF-006.06
- **THEN** the case is not an item of evidence for REF-006

#### Scenario: RST-002.03 A failed or expected case

- **WHEN** `corpus.failed` or `corpus.expected` holds the id of a case
- **THEN** the case is not an item of evidence

#### Scenario: RST-002.04 An operation entry

- **WHEN** the entry `ParseFile` cites PRS-002
- **THEN** the entry is an item of evidence for PRS-002

### Requirement: RST-004 go test fails when a status of the record differs from its derived status

`go test ./...` SHALL fail when the member `requirements` of the traceability record differs from
the derived statuses of [RST-003]. The failure SHALL name each requirement that differs, its status
in the record, its derived status, and its evidence or the reason of [RST-003]. The check SHALL give
the same result for a run of all tests and for a run of part of them.

#### Scenario: RST-004.01 A stale not-implemented status

- **WHEN** the record gives PRS-014 the status `not-implemented`, and a passing corpus case cites a
  scenario of PRS-014
- **THEN** `go test ./...` fails, and the failure names PRS-014, both statuses and the id of the case

#### Scenario: RST-004.02 A stale implemented status

- **WHEN** the record gives a requirement the status `implemented`, and the requirement has no
  evidence
- **THEN** `go test ./...` fails, and the failure names the requirement, both statuses and the reason

#### Scenario: RST-004.03 A record without a status for a requirement

- **WHEN** the record has no status for a requirement of the index
- **THEN** `go test ./...` fails, and the failure names the requirement and its derived status

#### Scenario: RST-004.04 A record that agrees with the derivation

- **WHEN** each status of the record is the derived status
- **THEN** this check does not fail the run

### Requirement: RST-005 A command writes the derived statuses into the record

The binding SHALL have a command that writes the derived statuses of [RST-003] into the member
`requirements` of the traceability record, and prints each `not-implemented` requirement with its
reason. The command SHALL change no other member of the record.

#### Scenario: RST-005.01 The command refreshes the statuses

- **WHEN** the record gives PRS-004 the status `not-implemented`, and the command runs
- **THEN** the record gives PRS-004 the status `implemented`, and the members other than
  `requirements` keep their values and their text

#### Scenario: RST-005.02 The record after the command passes the check

- **WHEN** the command wrote the record, and no evidence changed
- **THEN** the check of [RST-004] does not fail the run

