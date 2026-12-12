# Design

## Context

See [proposal.md](proposal.md#why) for the motivation. The current state:

1. `TestConformance` in `oscal/v1/conformance_test.go` loads the corpus of the pinned archive, reads the
   expected-failure record `oscal/v1/testdata/conformance-expected-failures.txt`, and calls `conformance.Run`. `Run`
   in `internal/conformance/run.go` runs each case as a subtest, applies [CFR-002], and returns nothing.
2. The expected-failure record lists no id. A run of `go test ./...` that passes thus has no failed and no not run
   case. 31 of the 546 cases of the 0.12.0 corpus are skipped: 28 have an operation that starts with `yaml-`, and 3
   have `"yaml": true`.
3. The binding checker `templates/binding/bin/check-binding.mjs` of the pinned archive writes `corpus` and `badge`
   with `--write --results <file>`. It reads the arrays `failed` and `expected` of the file, and rejects an id that
   is not a case of the pinned corpus, an id that occurs twice, and an id that is in both arrays. It sets `cases` to
   the number of cases of the pinned corpus. Without `--results`, `--write` keeps `corpus` and writes `badge` again.
4. The checker runs only in the pre-commit hook. CI runs `go vet`, `go test` and `gen -check`.
5. `.cache/` is git-ignored. `mise.toml` already keeps the archive file there.

## Goals / Non-Goals

**Goals:**

1. `corpus` states a real run of the pinned corpus, and `go test ./...` fails when it does not ([CFR-003]).
2. The results file for the checker comes from the same code that runs the corpus in `go test`.

**Non-Goals:**

1. No change to the binding checker, the hook or the install script. They are files of the pinned archive.
2. No change to [CFR-001] or [CFR-002], and no change to the public API of `oscal/v1`.
3. No change to CI. `go test ./...` already runs in the job `test` of `build.yml` on each push to `main`.

## Decisions

### 1. `Run` returns the corpus result of the run

`Run` gets the signature `func Run(t T, corpus *Corpus, adapter Adapter, rec *Record) (CorpusResult, bool)`. The new
type in `internal/conformance/run.go` has the members of the record:

```go
// CorpusResult is the member corpus of the traceability record.
type CorpusResult struct {
	Cases    int      `json:"cases"`
	Failed   []string `json:"failed"`
	Expected []string `json:"expected"`
}
```

`Run` fills it in this way:

1. `Cases` is `len(corpus.Cases)`. A skipped case counts. Source: [SRF-019] sets `cases` to the number of cases of
   the pinned corpus.
2. `Expected` holds the ids of `rec` in the order of the record. Source: item 2.2 of issue [#51].
3. `Failed` holds, in corpus order, the id of each case whose result is failed or not run and that `rec` does not
   list. A skipped case is not failed. Source: item 2.3 of issue [#51], [CFR-001] item 4, and the section
   "Operations" of the corpus README of the pinned archive, which says that a binding with no YAML skips each
   `yaml-` operation.
4. `Failed` and `Expected` are never `nil`. An empty array then encodes as `[]`, and the checker rejects `null`.

The second return value is true only when each case of the corpus got a result in this run. `Run` counts the
subtests that ran their function. A `-run` pattern that selects only some subtests makes `t.Run` return without a
call of the function, so the count is lower than `len(corpus.Cases)`.

Alternative: evaluate each case a second time outside the subtests. That doubles the time of the corpus run, and the
second result can differ from the result that the subtest reported. Rejected.

### 2. `CompareCorpus` gives the differences, and the test reports them

A new function in `internal/conformance/run.go`:

```go
// CompareCorpus compares the member corpus of the traceability record with the result of a run [CFR-003].
func CompareCorpus(recorded *CorpusResult, run CorpusResult) error
```

It compares the ids as sets, because [CFR-003] says that the order does not matter. Before the set comparison it checks each array of `recorded` for an id that occurs twice, and the two arrays for a common id, as [SRF-019] requires. It returns `nil` when the members
agree. Otherwise it returns one error whose text has one line for each difference, sorted:

| Condition | Line |
|---|---|
| `recorded` is `nil` | `the traceability record has no member corpus` (the only line) |
| `Cases` differ | `corpus.cases is <recorded>, and the pinned corpus has <run> cases` |
| An id of `run.Expected` is not in `recorded.Expected` | `corpus.expected does not hold <id>, which the expected-failure record lists` |
| An id of `recorded.Expected` is not in `run.Expected` | `corpus.expected holds <id>, which the expected-failure record does not list` |
| An id of `run.Failed` is not in `recorded.Failed` | `corpus.failed does not hold <id>, which the run failed or did not run` |
| An id of `recorded.Expected` or `recorded.Failed` occurs twice, or is in both arrays | `corpus.<member> holds <id> more than once` (or `corpus holds <id> in expected and in failed`) |
| An id of `recorded.Failed` is not in `run.Failed` | `corpus.failed holds <id>, which is not a failed or not run case of the run` |

`internal/conformance` holds the function because it has no reference to `oscal/v1`, and the fake `T` of
`run_test.go` tests it with no corpus file.

### 3. `TestConformance` reads the record and calls `CompareCorpus`

After `Run`, `TestConformance` does these steps:

1. When the flag `-corpus-results` is set and the second return value of `Run` is false, it stops the test with
   `t.Fatal` and `-corpus-results needs a run of each case of the corpus`, so that no partial file comes out.
2. When the flag is not set and the second return value is false, it logs
   `the run has no result for each case, so the corpus result of the record is not compared` with `t.Log`, and
   returns. A `-run` pattern for one case then stays usable ([CFR-003.07]).
3. When the flag is set, it writes the results file (decision 4).
4. It reads `../../openspec/traceability.json`, and decodes only the member `corpus` into a `*CorpusResult`. A read
   error or a decode error stops the test with `t.Fatal` and the error. This is fatal, because the comparison has no
   input.
5. It calls `CompareCorpus`. An error fails the test with `t.Error`. The message is the error text, then the line
   `Refresh corpus with the steps in DEVELOPING.md, section "The corpus result".`

The path constant is local to `conformance_test.go`. `traceability_test.go` is in the package `oscal`, and
`conformance_test.go` is in `oscal_test`, so they cannot share an unexported constant. The test imports no new
internal package.

### 4. A test flag writes the results file

`conformance_test.go` declares `var corpusResults = flag.String("corpus-results", "", ...)`. When it is set, and
each case got a result, the test writes the JSON object `{"failed": [...], "expected": [...]}` with two-space indent
and a final newline to that path, with mode `0o644`. The file has no `cases` member, because `docs/sticker.md` of the
pinned archive names only the two arrays, and the checker computes `cases`. It writes the file before the comparison,
so the refresh works when the record is out of date. A write error stops the test with `t.Fatal`. The partial-run case of the flag is step 1 of decision 3.

`go test` runs a test in the directory of its package, so a relative path resolves against `oscal/v1`. The documented
command gives an absolute path.

Alternative: a command in `internal/cmd/`. The adapter is in a `_test.go` file and calls only the public API, and
a command cannot import it. A second adapter would be a copy. Rejected.

Alternative: an environment variable. A test flag is the Go convention for a test that writes a file, and an unknown
flag fails loudly. Rejected.

### 5. `DEVELOPING.md` gets the section "The corpus result"

The new section, after "The spec pin", gives the refresh steps. Two workflows need them: a pin move, and a change of
the expected-failure record.

1. Run `go test ./oscal/v1 -run '^TestConformance$' -corpus-results "$PWD/.cache/corpus-results.json"` in the root
   of the repository. The path is in `.cache/`, which Git ignores. This command is expected to fail when `corpus` is
   missing or stale, because the file is written before the comparison. The failure is fatal only when the results
   file is missing or empty. A script uses `... || test -s "$PWD/.cache/corpus-results.json"`.
2. Extract the pinned archive to a temporary directory, and run
   `node <extracted>/templates/binding/bin/check-binding.mjs --contract-store <extracted> --write --results .cache/corpus-results.json`.
   It writes `corpus` and `badge`.
3. Run `go test ./oscal/v1 -run '^TestConformance$'` again. It passes.

The pin move gets a new step after the step that runs `go test ./internal/schemacheck ./internal/constraint`. The step
says: refresh `corpus` with the steps of "The corpus result". Until this step, the hook fails with `[record-corpus]`
when the new corpus has another number of cases. The later steps get new numbers.

### 6. Two badges in the README badge row

The badge row is the `<p align="center">` block of `README.md`, with one `<a><img></a>` for each badge, and Shields
images. The two new badges use the same form, after the contract badge:

1. CI: image `https://img.shields.io/github/actions/workflow/status/cairn-proofs/oscal-bindings-go/build.yml?branch=main&label=build`,
   link `https://github.com/cairn-proofs/oscal-bindings-go/actions/workflows/build.yml?query=branch%3Amain`, alt
   text `build`.
2. Release: image `https://img.shields.io/github/v/release/cairn-proofs/oscal-bindings-go`, link
   `https://github.com/cairn-proofs/oscal-bindings-go/releases/latest`, alt text `Latest release`. `releases/latest` answers with a redirect to the tag page. Shields leaves out
   a pre-release by default, as the GitHub "Latest" release does. The repository has the releases `v0.1.0` and
   `v0.2.0`, so the badge resolves.

Shields over the GitHub workflow badge: the other badges of the row are Shields images, so the row keeps one style.

### 7. The record gets `corpus` only through the checker

The implementation writes `corpus` and `badge` with the steps of decision 5 and does not edit them by hand. Source:
step 4 of `docs/sticker.md` of the pinned archive, and item 1.4 of issue [#51]. The badge is the text that the checker
computes, whatever the pass share is. With `failed: []` and `expected: []` the checker gives
`0.12.0+oscal.1.2.3 | 89% implemented | 100% pass`, with the status change of decision 8. [SRF-017] computes the whole text. The 100% follows from [SRF-017] and from the rule that a skipped
`yaml-` case is not failed (decision 1, item 3), and the 31 skipped cases stay in `cases`. The record states the run as
it is, so the value is accurate by the rule of the contract.

### 8. SRF-019 becomes `implemented`, and SRF-017 and SRF-018 keep their status

In `requirements` of the record, the status of [SRF-019] changes from `not-implemented` to `implemented`. The check of
decision 2 compares `corpus.cases` with the number of cases of the pinned corpus, and the ids of `corpus` with the
ids of the run, which are ids of cases of that corpus. It also rejects an id that occurs twice or is in both arrays.
That is the rule of SRF-019, checked in `go test`. The status of [SRF-017] stays `not-implemented`, because `go test`
does not compute `badge`. The status of SRF-018 stays `not-implemented`, because condition 1 of SRF-018 needs the
binding checker, which `go test` does not run.

Reason: the repository precedent. A requirement is `implemented` when a `go test` of this binding checks its rule, as
for SRF-015, SRF-016 and SRF-021. The planning chose this, and the user has been told.

The edit of the status comes before the run of the checker of decision 5, so the checker writes a `badge` that counts
it. The implemented share then moves from 88% (161 of 182) to 89% (162 of 182). `TestTraceabilityRecord` needs no
change, because no operation entry cites SRF-019.

## Testing

1. Unit tests in `internal/conformance/run_test.go` with `smallRunCorpus` and the fake `T`:
   1. `Run` gives `Cases` 4, `Failed` `["wrong", "open"]`, `Expected` `[]`, and true. The case `yaml` is skipped
      and is not in `Failed`.
   2. With `NewRecord("wrong")`, `Failed` is `["open"]` and `Expected` is `["wrong"]`.
   3. A fake `T` whose `Run` does not call the function for one name gives false.
   4. An empty corpus result encodes as `{"cases":0,"failed":[],"expected":[]}`.
2. Unit tests of `CompareCorpus`, one for each row of the table of decision 2, and one for ids in another order that
   gives `nil`. Each test checks that the error names the member and the id.
3. Integration: `TestConformance` compares the committed record with the real run on each `go test ./...`.
4. The flag: run the command of decision 5, step 1, and check the file by hand. The binding checker then accepts it.
   No automated test covers the flag, because a test would run the corpus twice.

## Risks / Trade-offs

1. [A pin move or a change of the expected-failure record makes `go test` fail until `corpus` is refreshed] →
   That is the purpose of the check. The failure message names the section of `DEVELOPING.md` with the steps.
2. [`corpus.failed` is always empty on a commit where `go test` passes, because [CFR-002] fails the run for each failed
   or not run case that the record does not list] → The member stays in the comparison, so a hand edit of
   `failed` fails the test.

[#51]: https://github.com/cairn-proofs/oscal-bindings-go/issues/51
[CFR-001]: ../../../specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[CFR-002]: ../../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[CFR-003]: specs/conformance-run/spec.md#requirement-cfr-003-go-test-checks-the-corpus-result-of-the-traceability-record
[CFR-003.07]: specs/conformance-run/spec.md#scenario-cfr-00307-a-run-of-part-of-the-corpus
[SRF-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-017-the-badge-text-states-the-version-the-implemented-share-and-the-pass-share
[SRF-019]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-019-the-corpus-result-names-only-cases-of-the-pinned-corpus
