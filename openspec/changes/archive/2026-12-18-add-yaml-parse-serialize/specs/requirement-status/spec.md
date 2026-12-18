# Spec Delta

## MODIFIED Requirements

### Requirement: RST-002 Three kinds of evidence count for a requirement

An item of evidence for a requirement SHALL be one of these:

1. A passing corpus case that cites the requirement or one of its scenarios. A case is passing when
   it is a case of the pinned corpus, its result is not skipped ([CFR-001]), and the member `corpus`
   of the traceability record ([CFR-003]) does not hold its id in `failed` or `expected`.
2. An operation entry of the traceability record that cites the requirement.
3. A test that registers a scenario of the requirement ([RST-001]).

#### Scenario: RST-002.01 A passing corpus case

- **WHEN** the case `parse/name-keyed-field` cites a scenario of PRS-005, and `corpus.failed` and
  `corpus.expected` do not hold the case
- **THEN** the case is an item of evidence for PRS-005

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

[CFR-001]: ../conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[CFR-003]: ../conformance-run/spec.md#requirement-cfr-003-go-test-checks-the-corpus-result-of-the-traceability-record
[RST-001]: #requirement-rst-001-a-test-registers-the-scenarios-that-it-proves-in-a-fixed-form
