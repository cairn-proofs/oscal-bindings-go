# Spec Delta

## MODIFIED Requirements

### Requirement: CEV-008 A parse error carries at most 1,000 entries

When the evaluator finds more than 1,000 failures, the parse error SHALL carry the first 1,000
entries in the order of [CEV-004]. It SHALL name the limit `constraint-failures`, and it SHALL
state that its list of entries is incomplete ([PRS-012]). The binding SHALL document the limit.

#### Scenario: CEV-008.01 More failures than the limit

- **WHEN** a catalog that conforms to the schema holds a control with 2,000 properties that
  `oscal-control-prop-name` rejects
- **THEN** the parse error carries 1,000 entries, the first 1,000 in the order of [CEV-004], and it
  names the limit `constraint-failures` and states that its list is incomplete

#### Scenario: CEV-008.02 Fewer failures than the limit

- **WHEN** a catalog that conforms to the schema holds a control with 3 properties that
  `oscal-control-prop-name` rejects
- **THEN** the parse error carries one entry for each failure, names no limit, and does not state
  that its list is incomplete

#### Scenario: CEV-008.03 Many failures in a deep document

- **WHEN** a catalog that conforms to the schema holds 60 nested controls, and the innermost
  control holds 200,000 parts that each have a `name` member that two entries reject
- **THEN** the evaluator returns 1,000 failures and states that its list is incomplete, and it
  ends in less than 30 seconds with a peak heap of less than 300 MB

