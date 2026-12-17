# Spec Delta

## MODIFIED Requirements

### Requirement: RST-003 The status of a requirement derives from its evidence

The derived status of each requirement of the index of the pinned archive SHALL be `implemented`
when it has at least one item of evidence ([RST-002]), and `not-implemented` when it has none. A
`not-offered` status of the record for a conditional requirement of [SRF-016] is the only
exception. For each `not-implemented` requirement, the derivation SHALL give a reason: the kinds of
evidence that it does not have, and the ids of the skipped, failed and expected cases that cite it.

#### Scenario: RST-003.01 One item of evidence is sufficient

- **WHEN** one scenario of a requirement has a passing corpus case, and its other scenarios have no
  evidence
- **THEN** the derived status is `implemented`

#### Scenario: RST-003.02 A requirement with no evidence

- **WHEN** REF-012 has no passing corpus case, no operation entry and no registered test, and the
  record does not give REF-012 the status `not-offered`
- **THEN** the derived status is `not-implemented`, and the reason states the three kinds of
  evidence that REF-012 does not have

#### Scenario: RST-003.03 The reason names the skipped cases

- **WHEN** YML-002 has no evidence, skipped cases cite its scenarios, and the record does not give
  YML-002 the status `not-offered`
- **THEN** the reason names the ids of those skipped cases

## ADDED Requirements

### Requirement: RST-006 A not-offered status of the record stays for a conditional requirement with no evidence

A person can give `not-offered` to a requirement in the traceability record. The derived status of
that requirement SHALL be `not-offered` when its index entry has `conditional` `true` and it has no
item of evidence ([RST-002]). Otherwise the derived status SHALL be the status of [RST-003], and the
reason SHALL state why `not-offered` does not apply. The derivation SHALL NOT give `not-offered` to
a requirement that the record does not give `not-offered`.

#### Scenario: RST-006.01 A conditional requirement with no evidence

- **WHEN** the index entry of REF-012 has `conditional` `true`, REF-012 has no evidence, and the
  record gives REF-012 the status `not-offered`
- **THEN** the derived status is `not-offered`, and the check of [RST-004] does not fail the run

#### Scenario: RST-006.02 A requirement that is not conditional

- **WHEN** the index entry of PRS-001 has no `conditional`, and the record gives PRS-001 the status
  `not-offered`
- **THEN** `go test ./...` fails, and the failure names PRS-001, both statuses, and the reason that
  PRS-001 is not conditional

#### Scenario: RST-006.03 A conditional requirement with evidence

- **WHEN** the record gives REF-012 the status `not-offered`, and a registered test proves
  REF-012.01
- **THEN** the derived status is `implemented`, and `go test ./...` fails, and the failure names
  REF-012, both statuses and the test

#### Scenario: RST-006.04 The command keeps a not-offered status

- **WHEN** the record gives REF-012 the status `not-offered`, REF-012 is conditional and has no
  evidence, and the command of [RST-005] runs
- **THEN** the record still gives REF-012 the status `not-offered`

#### Scenario: RST-006.05 A conditional requirement that the record does not mark

- **WHEN** the index entry of YML-002 has `conditional` `true`, YML-002 has no evidence, and the
  record gives YML-002 the status `not-implemented`
- **THEN** the derived status is `not-implemented`

[RST-002]: #requirement-rst-002-three-kinds-of-evidence-count-for-a-requirement
[RST-003]: #requirement-rst-003-the-status-of-a-requirement-derives-from-its-evidence
[RST-004]: #requirement-rst-004-go-test-fails-when-a-status-of-the-record-differs-from-its-derived-status
[RST-005]: #requirement-rst-005-a-command-writes-the-derived-statuses-into-the-record
[SRF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
