# Design

## Context

See [proposal.md, Why](proposal.md#why) for the motivation. The work is issue #78.

1. `Facade.AssessmentPeriod` in `oscal/v1/facade.go` walks the results of Assessment Results in
   document order. For each result it calls `periodWalk.add(r.Start, true)`, and it calls
   `periodWalk.add(*r.End, false)` only when `r.End` is not nil. So a result with no end gives no
   value to the end, and the end is the latest end of the closed results.
2. `periodWalk.add` parses each value with `parseDatetime`. A value that it cannot read stops the
   walk with an error that has no category ([FOP-005](../../specs/facade-operations/spec.md#requirement-fop-005-assessmentperiod-compares-each-fraction-digit)).
   Only a document that a caller builds in Go can hold such a value, because the parse path checks
   the datetime format.
3. The corpus of the pinned archive has the cases `assessment-period/open-result` (the first result
   is open) and `assessment-period/open-last-result` (the last result is open). Each expects the
   start `2026-03-01T09:00:00Z` and an empty end. The conformance adapter in
   `oscal/v1/conformance_test.go` already calls `ParseFacadeString` and `AssessmentPeriod`, so it
   needs no change.
4. The status of FAC-006 in `openspec/traceability.json` is already `implemented`, because the
   operation entry `Facade` cites FAC-006. That is evidence of the second kind in the section "The
   requirement statuses" of `DEVELOPING.md`. The run of `go run ./internal/cmd/reqstatus` that the
   issue asks for keeps the status.
5. The change name is `78-empty-assessment-period`. The issue body names
   `fix-open-assessment-period`. The workflow request names `78-empty-assessment-period`, and the
   request is the authority for the name. The name changes no behavior.

## Goals / Non-Goals

**Goals:**

1. `AssessmentPeriod` meets FAC-006 of the pinned archive for Assessment Results, with the open
   result at any position.
2. The record, the report and the list of expected failures agree with the run of the corpus.

**Non-Goals:**

1. No change to the period of an Assessment Plan. FAC-005 does not change.
2. No change to the signature or to the error model of `AssessmentPeriod`.

## Decisions

### 1. A flag in the walk marks an open result

`periodWalk` gets a field `open bool`. In the Assessment Results branch, a result with a nil `End`
sets `w.open = true`. A result with an end still calls `w.add(*r.End, false)`. After the walk, and
after the error check, the method gives a nil end when `w.open` is true. Otherwise it copies
`w.end.text` as it does now. The start does not change.

Alternative: return at the first open result with the start of the walk so far. This is wrong,
because a later result can have an earlier start ([FAC-006] gives the earliest start of all
results). Alternative: a second loop over the results before the walk that only looks for a nil
`End`. This reads the results twice for no gain. The flag is the smallest change.

The field is in `periodWalk` and not a local variable, so that the method keeps one place for the
state of the walk. The Assessment Plan branch never sets it, because a task timing always has an
end ([FAC-005]).

### 2. The walk still reads each end after an open result

Each end of a closed result still goes through `parseDatetime`, also when an earlier result is
open. So a Go-built document with an open result and a bad end still gets nil bounds and the error
of [FOP-005](../../specs/facade-operations/spec.md#requirement-fop-005-assessmentperiod-compares-each-fraction-digit).
Reason: FOP-005 states that a value that the method cannot read gives an error, and it makes no
exception for an end that does not decide the bound. Keeping the current reads is also the smallest
change.

### 3. Errors

The change adds no failure condition. The method keeps these results:

1. A wrapper that is not an Assessment Plan or Assessment Results: nil bounds, an `*Error` in the
   category `ErrAccess`. Not logged. The caller can recover.
2. A value that `parseDatetime` cannot read: nil bounds, an error with no category whose message
   names the value. Not logged. The caller can recover.
3. Assessment Results with no results, which only a Go-built document can hold: both bounds nil, no
   error. `w.open` stays false, and `w.start` and `w.end` stay nil.

The package logs nothing, as before.

### 4. Tests

1. Unit test `TestAssessmentPeriodOpenResultFirst` in `oscal/v1/facade_test.go`, with the trailing
   comment `// FOP-004.05`, as the other facade tests have. It builds the document of
   [FOP-004.05](specs/facade-operations/spec.md) in Go and calls `periodOf`. Before the change, this
   test gets the end `2026-03-01T11:00:00Z`, so it fails without the fix.
2. Unit test `TestAssessmentPeriodBadEndAfterOpenResult` with the comment `// FOP-005`. It builds
   Assessment Results with an open first result and a second result whose end is `tomorrow`, and
   expects nil bounds and an error whose message holds `tomorrow`. It guards decision 2.
3. Integration: `TestConformance` runs the two corpus cases through the adapter. They fail the run
   while the list of expected failures holds them, so the list loses them in the same task group.
4. `TestAssessmentPeriodResultWithNoEnd` (FOP-004.04) and
   `TestAssessmentPeriodSeventhFractionDigit` (FAC-007.03, each result closed) keep passing, and
   show that the rule for one result and for closed results does not change.

### 5. The records

1. `oscal/v1/testdata/conformance-expected-failures.txt` loses the lines
   `# #78 Return an empty end of the assessment period for an open result.`,
   `assessment-period/open-result` and `assessment-period/open-last-result`. The list goes from 21
   ids to 19.
2. `corpus`, `badge` and `docs/conformance.md` come from the binding checker with `--write`, as
   the section "The corpus result" of `DEVELOPING.md` states. Nobody edits them by hand. The badge
   goes from `100% pass (21 expected failures)` to `100% pass (19 expected failures)`. The share
   `95% implemented` does not change, because no status changes.
3. `internal/followup` lists no document for issue #78, so it does not change.

### 6. Documentation

1. The doc comment of `AssessmentPeriod`, item 2, states that the end is nil when one or more
   results have no end.
2. `.agents/summary/workflows.md`, the paragraph on `AssessmentPeriod`, states the same rule.
3. The package doc in `oscal/v1/doc.go` already says that an empty bound is nil, so it does not
   change.

## Risks / Trade-offs

1. [A caller that used the end of the closed results now gets nil] → The pinned contract requires
   the new value, and the doc comment states it. The signature already allows a nil end.

[FAC-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-005-the-assessment-period-of-an-assessment-plan-aggregates-task-timing
[FAC-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-facade/spec.md#requirement-fac-006-the-assessment-period-of-assessment-results-aggregates-result-dates
