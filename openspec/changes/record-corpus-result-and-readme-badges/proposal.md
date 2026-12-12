# Proposal

## Why

The contract badge in the README is `0.12.0+oscal.1.2.3 | 88% implemented`. It has no pass share, because
`openspec/traceability.json` has no member `corpus`. The badge shows the pass share only when the record has `corpus`
([SRF-017]), and `corpus` is optional ([SRF-015], [SRF-019]), so this binding never recorded one. The pin move to
0.12.0 (PR [#50]) did not cause this. The record had no `corpus` before that pin move too.

Issue [#51] asks for a `corpus` member that states a real run of the pinned corpus. It also asks for a check on each
run of `go test`, so that CI finds a `corpus` member that does not agree with the run. The README also has no badge
for the latest release and no badge for the CI status.

## What Changes

1. `openspec/traceability.json` gets the member `corpus`. The binding checker writes it with
   `--write --results <file>`, by step 4 of `docs/sticker.md` of the pinned archive. It also writes `badge` again:
   1. `cases` is the number of cases of the pinned corpus. The 0.12.0 corpus has 546 cases.
   2. `expected` holds the ids of `oscal/v1/testdata/conformance-expected-failures.txt`. The file lists no id now.
   3. `failed` holds the ids of the cases that the run fails or does not run, and that the file does not list.
2. The results file comes from a real run. `TestConformance` gets a test flag that writes the arrays `failed` and
   `expected` of the run to a file.
3. `TestConformance` compares `corpus` with the run that the same `go test` makes, on each run of `go test ./...`,
   so CI checks it on each push to `main`. The test fails when `cases`, `expected` or `failed` differs, and the
   failure names the member and the ids that differ. The contract does not require this check, because the binding
   checker does not run the corpus.
4. The README badge row gets a badge for the latest GitHub release of `cairn-proofs/oscal-bindings-go`.
5. The README badge row gets a badge for the status of the workflow `build` (`.github/workflows/build.yml`) on
   `main`.
6. `DEVELOPING.md` gets the steps that refresh `corpus` on a pin move. Step 5 of the pin move refreshes only `badge`
   now.


7. The status of [SRF-019] in `requirements` of the record changes from `not-implemented` to `implemented`. The
   new `go test` check compares `corpus.cases` and the ids with the pinned corpus, and rejects an id twice or in both
   arrays. The statuses of [SRF-017] and SRF-018 do not change, because `go test` does not compute `badge` and does
   not run the binding checker. Reason: the repository precedent that a requirement is `implemented` when a `go test`
   of this binding checks its rule, as for SRF-015, SRF-016 and SRF-021. The planning chose this, and the user has been
   told. The implemented share of the badge thus moves from 88% (161 of 182) to 89% (162 of 182).

The pass share that the badge shows is the result of the run, whatever its value. The issue sets no target share. The
expected badge is `0.12.0+oscal.1.2.3 | 89% implemented | 100% pass`. [SRF-017] computes the pass share from `cases`,
`failed` and `expected`. With `failed` and `expected` empty it is 100%, because a skipped `yaml-` case is not failed
(section "Operations" of the corpus README of the pinned archive). The implemented share is 89% (see item 7).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `conformance-run`: a new requirement makes `go test ./...` fail when the member `corpus` of the traceability
   record differs from the run of the corpus.

## Impact

1. `internal/conformance/run.go`: `Run` gives the result of the run, and a new function compares it with `corpus`.
2. `oscal/v1/conformance_test.go`: `TestConformance` reads `corpus` of the record, calls the comparison, and writes
   the results file when the flag is set.
3. `openspec/traceability.json`: the new member `corpus`, the status `implemented` of SRF-019, and a new `badge`
   text.
4. `README.md`: two new badges in the badge row.
5. `DEVELOPING.md`: the pin move steps and the command that writes the results file.
6. No public API of `oscal/v1` changes. No new dependency.

[#50]: https://github.com/cairn-proofs/oscal-bindings-go/pull/50
[#51]: https://github.com/cairn-proofs/oscal-bindings-go/issues/51
[SRF-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-015-the-traceability-record-holds-the-pin-the-statuses-the-badge-and-a-corpus-result
[SRF-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-017-the-badge-text-states-the-version-the-implemented-share-and-the-pass-share
[SRF-019]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-019-the-corpus-result-names-only-cases-of-the-pinned-corpus
