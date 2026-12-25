# Proposal

## Why

The pinned spec artifact `0.14.0+oscal.1.2.3` changes [FAC-006]: when one or more results of
Assessment Results have no `end`, the end of the assessment period is empty. Today
`Facade.AssessmentPeriod` gives the latest end of the results that have one. The corpus cases
`assessment-period/open-result` and `assessment-period/open-last-result` fail, and the record of
expected failures lists them for issue #78.

## What Changes

1. `Facade.AssessmentPeriod` in `oscal/v1/facade.go` gives a nil end for Assessment Results when one
   or more results have no end, at any position. The start stays the earliest start. When each
   result has an end, the end stays the latest end.
2. The binding-local requirement FOP-004 gets the scenario FOP-004.05 for an open result before a
   closed result. Its text does not change: it already gives the period of [FAC-006], with a nil
   bound for an empty bound.
3. `oscal/v1/testdata/conformance-expected-failures.txt` loses the two cases and their comment line.
4. The members `corpus` and `badge` of `openspec/traceability.json` and `docs/conformance.md` show
   19 expected failures in place of 21.
5. The doc comment of `AssessmentPeriod` and the summary in `.agents/summary/workflows.md` state the
   new rule.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `facade-operations`: FOP-004 adds the scenario FOP-004.05, an open result before a closed
   result gives a nil end.

## Impact

1. Public behavior: `AssessmentPeriod` on Assessment Results with an open result now returns a nil
   end. Before, it returned the latest end of the closed results. The signature does not change.
   This follows the pinned contract, so the change is not a defect of the API.
2. Code: `oscal/v1/facade.go` and `oscal/v1/facade_test.go`.
3. Records: `oscal/v1/testdata/conformance-expected-failures.txt`, `openspec/traceability.json`
   (`corpus`, `badge`) and `docs/conformance.md`. The status of FAC-006 is already `implemented`,
   because the operation entry `Facade` cites it.
4. No new dependency, and no change to the contract store.

[FAC-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-006-the-assessment-period-of-assessment-results-aggregates-result-dates
