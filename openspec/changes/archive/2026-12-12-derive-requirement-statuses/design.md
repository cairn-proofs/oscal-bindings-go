# Design

## Context

See [proposal.md, section "Why"](proposal.md#why) for the motivation, and the spec
[requirement-status](specs/requirement-status/spec.md) for the rules. The decisions come from issue
[#53] and its [decision comment][#53-decisions].

The current state:

1. `oscal/v1/traceability_test.go` checks the record against the schema, the index and the
   exported identifiers. Its function `checkStatuses` checks [SRF-016.03]. No code derives a
   status.
2. `TestConformance` in `oscal/v1/conformance_test.go` compares the member `corpus` with a complete
   corpus run ([CFR-003]). A partial run skips that comparison ([CFR-003.07]).
3. `internal/conformance.Case` does not decode the member `requirements` of a case. The skip rule
   of [CFR-001] is an inline condition in `Corpus.Evaluate`.
4. The binding checker writes the record with `JSON.stringify(record, null, 2)` and a final newline.
   It writes `badge` and `corpus`, and it does not write statuses.
5. With the corpus and the operation entries as the only evidence, 147 of 182 requirements derive to
   `implemented`. The 17 requirements that lose the status are CNS-006, PRS-010 and the 15 that the
   decision comment lists in fact 3. PRS-005 and PRS-024 gain the status.

The technology stack is Go, the standard library (`go/parser`, `go/ast`, `encoding/json`,
`io/fs`) and the existing packages `internal/specartifact` and `internal/conformance`. The change
adds no dependency.

## Goals / Non-Goals

**Goals:**

1. One function derives the statuses. The test and the command call the same function.
2. The check reads only files: the pinned archive, the committed record and the Go sources. It does
   not need the results of the test run, so a partial run gives the same result ([RST-004]).

**Non-Goals:**

1. The binding checker and the contract store do not change.
2. The test comments that cite requirements in no fixed form stay as they are. A test gets a
   directive only when it is the evidence for a requirement that has no other evidence.

## Decisions

### 1. Rule: one item of evidence is sufficient

A requirement derives to `implemented` when at least one item of evidence covers the requirement or
one of its scenarios ([RST-003]). Source: the decision of issue #53, which follows the recommendation in
item 1 of the "Open" list of the [decision comment][#53-decisions].

The alternative, evidence for each scenario, needs an exception for the operation entries, because
an entry cites a requirement and not a scenario, and [SRF-016.03] makes a cited requirement
`implemented`.

### 2. The evidence of the corpus comes from the committed member `corpus`

A case is passing when it is in the pinned corpus, it is not skipped, and `corpus.failed` and
`corpus.expected` do not hold its id ([RST-002]). Source: [CFR-003] makes `go test ./...` fail when
`corpus` differs from a complete run, so `corpus` is the checked result of the run. A case that is
"not run" is in `failed` or `expected` by [CFR-002], so it is not passing.

The alternative is to derive the statuses inside `TestConformance` from the live results. That
alternative needs a complete run, so a partial run could not check statuses. It also puts the
derivation into a package that cannot see the tests of other packages.

### 3. A test registers a scenario with a directive line, and the check reads the sources

The form is the line `//spec:proves <scenario id> ...` in the doc comment of a test function
([RST-001]). Go treats a `//word:` line as a directive, so `go doc` does not show it and `gofmt`
keeps it. Source: the decision comment, item 1.3, asks for "a fixed form", and the "Open" item 2
asks for a check that does not break a partial run.

The check does not see the result of a registered test. It does not need to: a registered test that
fails also fails `go test ./...`, and CI runs `go test ./...`. A test that skips passes with no
proof, so [RST-001] rejects a registered function that calls `Skip`, `Skipf` or `SkipNow`. This is
a syntactic check of the body of the function, subtests included.

The alternatives are a call such as `spec.Proves(t, "PRS-024.01")` in the body, or a JSON log of
`go test -json`. A call records the result only at run time, and each package runs in its own
process, so the results need a shared file and a complete run. That breaks [CFR-003.07] in the same
way as decision 2.

A directive names scenario identifiers only. A requirement identifier fails the check
([RST-001.05]). Source: decision 1 counts scenarios, and a scenario identifier is more precise than
the requirement identifier.

### 4. The scan follows the package rules of `./...`

The scanner walks the module root. It skips each directory whose name starts with `.` or `_`, each
directory named `testdata`, and each directory below the root that holds a `go.mod`. These are the
directories that the pattern `./...` leaves out, so `.github/release/` is not scanned.

For each remaining directory, the scanner calls `build.Default.ImportDir(dir, 0)` of `go/build`. It
scans the files of `TestGoFiles` and `XTestGoFiles` with `go/parser` and `parser.ParseComments`. A
`_test.go` file in `IgnoredGoFiles` is a file that `go test ./...` does not build (a `//go:build`
line that is false, or a file name suffix for another platform). The scanner parses it, and each
directive in it is a `Problem` ([RST-001.06]). A directory with no Go file (`*build.NoGoError`) is
skipped. The standard library does this with no subprocess. It does not apply a tag that the caller
of `go test` sets, such as `-race`, so a file with `//go:build race` is always a `Problem`. The
alternative, `go list -json ./...`, matches the Go tool exactly, but the test would then need the
`go` binary and a subprocess.

For each comment line that starts with `//spec:proves`, the directive is valid only when all of
these are true:

1. The comment group is the `Doc` of a top-level `*ast.FuncDecl` with no receiver.
2. The name is `Test`, or `Test` followed by a character that is not a lowercase letter.
3. The function has one parameter of the type `*testing.T`, as a selector of the package name
   `testing` ([RST-001.08]).
4. The line holds at least one identifier ([RST-001.07]), and each identifier is a scenario of the
   pinned archive.

The scenarios of the pinned archive are the headings `#### Scenario: <id> ` of
`openspec/specs/*/spec.md` of the archive, for the requirements of `openspec/requirements.json`.

### 5. Package layout

1. `internal/conformance`:
   1. `Case` gets the field `Requirements []string`, decoded from `requirements`.
   2. New method `(Case) Skipped() bool`. `Corpus.Evaluate` calls it, so [CFR-001] keeps one owner.
   3. New function `ReadCases(archive fs.FS) ([]Case, error)`. It reads `cases.json` of the corpus
      of the pinned release from the archive, and writes no file. `LoadCorpus` uses it.
2. New package `internal/reqstatus`, with no reference to `oscal/v1`:
   1. `Inputs`: the requirement ids of the index, the scenario ids, the cases, the members `failed`
      and `expected` of `corpus`, the operation entries and the registrations.
   2. `Load(archive fs.FS, root string) (Inputs, []Problem, error)`. It reads the archive, the
      record `openspec/traceability.json` below `root`, and the test sources below `root`. A
      `Problem` is a violation of [RST-001], with the file, the line and the text.
   3. `Derive(Inputs) []Result`. A `Result` holds the requirement id, the derived status, the
      evidence (case ids, operation names, test names with file and line) and, for
      `not-implemented`, the reason. The order is the order of the ids.
   4. `Compare(record map[string]string, results []Result) error`. The error lists each requirement
      that differs, in id order ([RST-004]).
   5. `Rewrite(recordText []byte, statuses map[string]string) ([]byte, error)`. It replaces the
      value of the top-level member `requirements` and keeps the other bytes ([RST-005]).
3. New test `TestRecordStatuses` in `internal/reqstatus/record_test.go`. It calls `Load` with the
   root `../..` and the pinned archive, then `Derive` and `Compare`.
4. New command `internal/cmd/reqstatus`. `go run ./internal/cmd/reqstatus` finds the module root as
   `internal/cmd/gen` does, writes the statuses, and prints each `not-implemented` requirement and
   its reason.

The test is in `internal/reqstatus` and not in `oscal/v1`, because the derivation reads all packages
of the module and needs no public API. Gotcha 4 of `AGENTS.md` keeps internal imports out of the
conformance adapter, and this keeps them out of `oscal/v1` as well.

### 6. `Rewrite` replaces only the member `requirements`

`Rewrite` reads the top-level tokens with `json.Decoder`, and finds the byte range of the value of
`requirements` with `InputOffset`. It writes the new value as an object with keys in id order, with
the indent of depth 1 of `JSON.stringify(record, null, 2)`. The other bytes stay as the checker
wrote them. Source: the binding checker writes the file with `JSON.stringify`, so a full rewrite
with `encoding/json` could change the escapes of other members ([RST-005.01]).

The keys are in id order because the committed record has them in that order today, and
`JSON.stringify` keeps the order of insertion.

### 7. The record defects: CNS-006 and PRS-010

A requirement that defines a public operation and has no entry is a defect of the record. Source:
item 4 of the decision comment. The fix adds the citation to the entries:

1. PRS-010 goes to the entries of the 11 parse operations of document-parsing: `Parse`,
   `ParseString`, `ParseFile` and the eight typed parsers. Source: item 1 of [PRS-010] defines a
   parse operation as an operation of that capability, and `docs/limits.md` documents each limit
   for these operations.
2. CNS-006 goes to the entry of `ValidateElement`. Source: that entry is the one that cites the
   constraint requirements of the query evaluation (CNS-007, CNS-018). `internal/query` selects
   each node of a union once ([QRY-006]).

### 8. The 15 requirements that only tests prove

Each of these gets a directive in a test that proves one of its scenarios. The table names the test
to check first. If that test does not prove the scenario, the task writes a test that does. If no
test can prove a scenario, the requirement derives to `not-implemented`, and the command prints the
reason. Source: decision 2 of the decision comment.

| Requirement | Scenario | Test to check first |
|---|---|---|
| GEN-001, GEN-003, GEN-004 | GEN-001.01, GEN-003.02, GEN-004.01 | `TestManifestChecks`, `internal/gen` |
| GEN-002 | GEN-002.01 | `TestEnumValueWithQuoteAndBackslash`, `internal/gen` |
| GEN-005 | GEN-005.02 | the generator test in `internal/gen` that checks that each canonical name comes from the manifest. Task 4.2 picks it, or writes it |
| SRF-001, SRF-003, SRF-004, SRF-015 | SRF-001.03, SRF-003.04, SRF-004.01, SRF-015.01 | `TestTraceabilityRecord`, `TestCompareRecordReportsAnIdentifierWithoutAnEntry` |
| SRF-016 | SRF-016.01 | `TestRecordStatuses` |
| SRF-019 | SRF-019.02 | the `CFR-003.04` table of `internal/conformance/run_test.go` |
| SRF-021 | SRF-021.01 | `TestTraceabilityRecord`, `oscal/v1`. SRF-021.02 needs a test that runs the JSON Schema on a record with `pin.archive` = `vendor/specs.tar.gz`, and `TestRecordCheckFailures` does not do that |
| VER-001 | VER-001.01 | a new test that asserts that the package path of `OSCALRelease` ends in `/oscal/v1` |
| VER-005 | VER-005.02 | `TestDownloadedArchiveWithWrongHashFails`, `internal/specartifact` |
| VER-007 | VER-007.01 | `TestConformance` |

With these, the derived share is the share that task 4.3 records. The estimate of 164 of 182
(`90% implemented`) holds only if each row proves its scenario.

### 9. Error handling

1. The pinned archive cannot be read, or its hash differs: fatal. The test calls `t.Fatal` with the
   error of `internal/specartifact`. The command prints `reqstatus: <error>` to stderr and exits 1.
2. The record cannot be read, is not JSON, or has no member `corpus`: fatal, with the same
   behavior. The message names the path, and for a missing `corpus` it names the member. The
   derivation cannot decide the corpus evidence without `corpus`.
3. A `_test.go` file does not parse: fatal. The message names the file and the parser error.
4. A violation of [RST-001]: recoverable for the report. `Load` collects each `Problem`. The test
   reports each one with `t.Errorf` as `<file>:<line>: <problem>`, in file and line order. The
   command prints each one, writes nothing, and exits 1, so a wrong directive does not change a
   status.
5. A status that differs ([RST-004]): the test reports one `t.Error` with a line for each
   requirement: `<id>: the record has <status>, the derived status is <status>. <evidence or
   reason>.` The last line is the hint `Run "go run ./internal/cmd/reqstatus", then the binding
   checker with --write. If corpus is out of date, refresh it first (DEVELOPING.md, section "The
   corpus result").` The line of a differing requirement cuts its evidence list after five items.
   The reason of a `not-implemented` status names every required case id and is never cut.
6. `Rewrite` finds no top-level member `requirements`: fatal, and the command writes nothing.
7. The command writes the record with `os.WriteFile` and the mode `0o644`. Git holds the earlier
   version, so a failed write is recoverable with `git checkout`.

No step logs at a level. The test reports through `testing.T`, and the command reports through
stderr and stdout.

### 10. Invariants and their owners

1. The skip rule of [CFR-001] has one owner, `Case.Skipped`. The corpus run and the derivation call
   it, so they cannot disagree.
2. The equality of the record and the derivation is owned by `TestRecordStatuses`, because CI runs
   `go test` and does not run the binding checker (gotcha 6 of `AGENTS.md`).
3. [SRF-016.03] stays in `checkStatuses`. The derivation also gives it, because an entry is an item
   of evidence.
4. The badge stays with the binding checker ([SRF-017]). The command does not compute it.

### 11. Documentation

1. `DEVELOPING.md`, section "The spec pin": step 5 no longer gives statuses by hand. The statuses
   come after the refresh of `corpus` in step 9, because the derivation reads `corpus`.
2. `DEVELOPING.md`, new section "The requirement statuses": the three kinds of evidence, the rule,
   the directive, and the order of the refresh: the checker with `--write --results`, then
   `go run ./internal/cmd/reqstatus`, then the checker with `--write` for `badge`.
3. `DEVELOPING.md`, section "The corpus result": after the refresh of `corpus`, refresh the
   statuses.
4. `AGENTS.md`, section "Binding notes": the code map gets `internal/reqstatus` and the command, and
   gotcha 2 states that the statuses come from the command.

### 12. Tests

1. Unit tests of `Derive`: a passing case, a skipped case, a failed case, an expected case, an
   entry, a registration, a requirement with no evidence and its reason, and one item of evidence
   for one of several scenarios.
2. Unit tests of `Load` on files in `internal/reqstatus/testdata/`: each condition of [RST-001]. The
   directory `testdata` keeps these files out of the scan of the real module.
3. Unit tests of `Compare`: each scenario of [RST-004].
4. Unit tests of `Rewrite`: the other members keep their bytes, the keys are in id order, and a text
   with no member `requirements` gives an error.
5. A unit test of `Case.Skipped` for the operation `yaml-` and for `"yaml": true`.
6. Integration: `TestRecordStatuses` on the real record and the real module.

## Risks / Trade-offs

1. [A registered test can pass without proof of its scenario] → The directive is in the review of
   the pull request, next to the test. This risk is the same for a corpus case.
2. [A run of only some packages does not run a registered test] → CI runs `go test ./...`, and the
   check of statuses gives the same result in each run.
3. [`corpus` is stale after a change of behavior] → `TestConformance` fails in a complete run, and
   the hint of the status check names the corpus refresh.

## Migration Plan

1. Add the code, the directives and the entries in one pull request.
2. Run the refresh of [decision 11](#11-documentation): the command writes PRS-005 and PRS-024 as
   `implemented`, and the checker writes `badge`.
3. Rollback: revert the commit. The record then has the statuses of the earlier commit.

[#53]: https://github.com/cairn-proofs/oscal-bindings-go/issues/53
[#53-decisions]: https://github.com/cairn-proofs/oscal-bindings-go/issues/53#issuecomment-7661782208
[RST-001]: specs/requirement-status/spec.md#requirement-rst-001-a-test-registers-the-scenarios-that-it-proves-in-a-fixed-form
[RST-001.05]: specs/requirement-status/spec.md#scenario-rst-00105-a-requirement-identifier-in-a-directive
[RST-001.06]: specs/requirement-status/spec.md#scenario-rst-00106-a-directive-in-a-file-that-go-test-does-not-build
[RST-001.07]: specs/requirement-status/spec.md#scenario-rst-00107-a-directive-with-no-identifier
[RST-001.08]: specs/requirement-status/spec.md#scenario-rst-00108-a-function-that-is-not-a-test-signature
[RST-002]: specs/requirement-status/spec.md#requirement-rst-002-three-kinds-of-evidence-count-for-a-requirement
[RST-003]: specs/requirement-status/spec.md#requirement-rst-003-the-status-of-a-requirement-derives-from-its-evidence
[RST-004]: specs/requirement-status/spec.md#requirement-rst-004-go-test-fails-when-a-status-of-the-record-differs-from-its-derived-status
[RST-005]: specs/requirement-status/spec.md#requirement-rst-005-a-command-writes-the-derived-statuses-into-the-record
[RST-005.01]: specs/requirement-status/spec.md#scenario-rst-00501-the-command-refreshes-the-statuses
[CFR-001]: ../../specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[CFR-002]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[CFR-002.02]: ../../specs/conformance-run/spec.md#scenario-cfr-00202-a-stale-id-fails-the-run
[CFR-003]: ../../specs/conformance-run/spec.md#requirement-cfr-003-go-test-checks-the-corpus-result-of-the-traceability-record
[CFR-003.07]: ../../specs/conformance-run/spec.md#scenario-cfr-00307-a-run-of-part-of-the-corpus
[QRY-006]: ../../specs/query-engine/spec.md#requirement-qry-006-each-node-is-selected-once
[SRF-016.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
[SRF-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-017-the-badge-text-states-the-version-the-implemented-share-and-the-pass-share
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.12.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
