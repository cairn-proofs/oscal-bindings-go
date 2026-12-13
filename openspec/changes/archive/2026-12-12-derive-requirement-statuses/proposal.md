# Proposal

## Why

A person writes each status in `requirements` of `openspec/traceability.json` by hand, and no check
compares a status with the behavior of the binding ([#53]). The record shows the result today.
PRS-005 and PRS-024 are `not-implemented`, but corpus cases that cite them pass. The badge shows
the implemented share, so the badge is wrong by at least two requirements.

## What Changes

1. A check derives the status of each requirement of the pinned index from evidence. No status is
   written by hand ([#53], section "Goal").
2. Three kinds of evidence count for `implemented` ([#53], decision comment, item 1):
   1. A corpus case that passes and cites a scenario of the requirement. A skipped case is not a
      passing case.
   2. An operation entry of the record that cites the requirement.
   3. A test of this binding that passes and registers a scenario of the requirement in a fixed form.
3. A requirement with no evidence derives to `not-implemented`. The same rule applies to REF-012
   ([#53], decision comment, items 2 and 3).
4. `go test ./...` fails when a committed status differs from the derived status. The failure
   names the requirement and its evidence. For each `not-implemented` requirement, the check gives
   the reason ([#53], section "Done when", items 2 and 3).
5. A command writes the derived statuses into the record, so that a person does not edit them. The
   binding checker then refreshes `badge`, which shows the derived implemented share.
6. The record gets the citations that it lacks for CNS-006 and PRS-010, when the code implements
   them. A requirement that defines a public operation and has no entry is a defect in the record
   ([#53], decision comment, item 4 and fact 2).
7. Tests of this binding register the scenarios of the requirements that only a test can prove, for example GEN-001
   to GEN-005, SRF-003 and VER-005 ([#53], decision comment, fact 3).
8. `DEVELOPING.md` describes the derivation. It no longer tells a person to give a status to each
   new requirement ([#53], section "Done when", item 4).

## Capabilities

### New Capabilities

1. `requirement-status`: the derivation of the status of each requirement of the pinned index from
   evidence, and the test that compares the derived statuses with the record.

### Modified Capabilities

None.

## Impact

1. `internal/conformance` (the field `Requirements`, `Skipped`, `ReadCases`), the new package
   `internal/reqstatus`, the new command `internal/cmd/reqstatus`, and `AGENTS.md` (the code map).
   `oscal/v1/conformance_test.go` and `oscal/v1/traceability_test.go` get directive lines only,
   when a test there proves a scenario.
2. Test files of the module: each test that proves a requirement registers it in the fixed form.
3. `openspec/traceability.json`: PRS-005 and PRS-024 become `implemented`. The entries get CNS-006
   and PRS-010. `badge` changes to the derived share.
4. `DEVELOPING.md`: the section "The spec pin" and a new section for the statuses.
5. No public API of `oscal/v1` changes.

[#53]: https://github.com/cairn-proofs/oscal-bindings-go/issues/53
