# Design

## Context

1. The pin is in `internal/specpin/specpin.go`. The Go tools read the archive from a cache file of
   the user cache directory, and check its hash at each use ([PIN-002]).
2. The pre-commit hook of the 0.10.0 archive took the archive path and the hash as two shell
   variables. The binding filled them with `go run ./internal/cmd/specfetch` and a `sed` of
   `specpin.go`. The hook of the 0.11.0 archive reads `pin.archive` and `pin.sha256` from the staged
   record instead, and needs the file of `pin.archive` in the repository.
3. The 0.11.0 checker fails for each requirement without a status, for each citation of a
   requirement that the contract store implements, and for a prefix of the ledger that the contract
   store owns. A trial run of the installer in a copy of the repository gave 213 failures. They
   fall into three groups: 181 missing statuses, 31 citations, and the prefix `GEN`.
4. `internal/conformance` reads each case and returns not run for an operation that it does not
   know. [CFR-002] fails the run for a case that is not listed and does not pass.

## Goals / Non-Goals

**Goals:**

1. The pre-commit hook, the binding checker, `go test ./...`, `go vet ./...` and
   `go run ./internal/cmd/gen -check` all pass against the 0.11.0 archive.
2. The record states the truth: a requirement has the status `implemented` only when the binding
   implements it today.

**Non-Goals:**

1. A `corpus` member in the record. It is optional ([SRF-015]). Writing it needs a run result
   file, and no tool of this binding writes one. The badge then has no pass part.
2. A change to the contract. Issue [#200] of the contract store carries the question about the
   committed archive.

## Decisions

### 1. The pin stays in the Go source, and the record repeats it

The installer refuses a record whose archive is outside the repository. So the record needs a
copy in the repository. Three designs are possible:

1. The record is the one pin. `specpin.go` reads it at run time. This removes the duplicate, but
   every tool of `internal/` must then find the repository root. It also replaces the constants
   that [PIN-001] names.
2. The Go source stays the pin, and the record repeats the hash. A test links the two.
3. The cache stays the only copy, and the record names a file outside the repository. The
   installer rejects this.

This change takes design 2. It is the smallest change, and it keeps the tools as they are. The
cost is that two files hold the hash. [PIN-003] and its test remove the risk that they differ.
A pin move edits the constants, then `pin` in the record, then runs the installer.

The archive copy goes into `spec-archive/`, not `vendor/`. A `vendor/` directory in a Go module
makes `go` use vendored mode. It then fails because `vendor/modules.txt` is missing.

### 2. A status is `implemented` only with evidence

The record needs 181 statuses. The rule is conservative, because the badge shows the share:

1. A requirement is `implemented` when an operation entry of the record cites it, or when a
   binding spec or a test names it as a rule that the code meets.
2. Each other requirement is `not-implemented`.
3. A review of the list against the code decides each doubtful case. A doubtful case stays
   `not-implemented`.
4. [ERR-014] to [ERR-016] only state that a category has no parent. They are `implemented` when
   the binding exports the value of the category and gives it no parent. The binding has no
   operation that can give a reference, integrity or resolution error, so the rule holds for the
   binding without a case. The checker needs this status, because the operation entries of the
   three values cite them.

The checker already fails when an operation entry cites a requirement that is not `implemented`
([SRF-016]), so the first rule is checked by a tool.

### 3. The three new categories have no parent

[ERR-001] now lists eleven categories. The corpus README and the 0.11.0 release notes say that
reference error, integrity error and resolution error have no parent. `ErrReference`,
`ErrIntegrity` and `ErrResolution` are appended to the `Category` constants, so the existing values
keep their numbers. [ERM-001] covers them already: it asks for one value for each category of
[ERR-001]. So the capability `error-values` has no delta.

The runner maps the corpus names `reference-error`, `integrity-error` and `resolution-error` to the
new values, and adds no parent edge. No case of an operation that the binding runs reaches the
new categories, so no behavior test other than the unit tests of `oscalerr` can show them.

### 4. The runner skips a case with `"yaml": true`

The binding offers no YAML. [CFR-001] has the same skip for an operation that starts with `yaml-`,
so the runner extends that rule with one more condition. The five new operations stay without an
adapter method. The runner returns not run for them, and the expected-failures list holds their
cases. This is the recorded state until the reference-resolution and profile-resolution issues
exist.

### 5. The expected-failures list comes from a run

The list must hold each case that is not run or failed, and no case that passes ([CFR-002]). The
list is not written by hand. The apply step runs `go test ./oscal/v1 -run Conformance`, reads each
failing subtest name, and adds it. The two `round-trip` cases that the new corpus adds for
structures that no valid document used are checked the same way, because the temporary
`RoundTrip` body can pass or fail them.

### 6. The prefix `GEN` becomes `MGN`

The ledger allows one prefix for each capability, and the contract store owns `GEN` now.
OpenSpec cannot rename an identifier in place. So the delta of `model-generation` removes the twelve
`GEN-` requirements and adds twelve `MGN-` requirements with the same rules. The ledger removes the
prefix `GEN`, adds `MGN` with `next: 13`, and retires `GEN-001` to `GEN-012` with `replaced_by`
set to the matching `MGN-` identifier. A retired requirement covers its scenarios.

A mechanical replacement of `GEN-0` by `MGN-0` then updates the comments, the tests and the
knowledge base. The contract store ids `GEN-001` to `GEN-005` that the new spec cites come in
after that replacement, so the replacement must not touch them. The apply task runs the
replacement first, then the check of the ledger.

Where a retired citation has a replacement that a binding implements, the spec cites it:
`MDL-009` becomes `GEN-005`, `NAM-012` becomes `GEN-001`, `NAM-014` becomes `GEN-002`, `NAM-022`
becomes `GEN-003`, `NAM-003` becomes `GEN-004`, and `MDL-008` becomes `PRS-004`. Where the
replacement is a requirement of the contract store, the spec states the rule and drops the
citation.

### 7. The installer runs from the extracted archive

`install.sh` reads the archive from the repository and needs the record to exist. The apply steps
are:

1. Copy the archive into `spec-archive/`.
2. Run the installer. It writes the templates, moves the record to format 2, and reports the
   missing statuses.
3. Fill the statuses and the binding notes, then run the installer again so that `badge` is
   written.

The installer overwrites `AGENTS.md` above the binding notes, and the hook. The binding notes of
`AGENTS.md` about the pin and the hook change by hand, because they describe `specfetch` in the
hook.

## Risks / Trade-offs

1. [The two copies of the hash differ] → [PIN-003] and its test fail the build.
2. [The 700 KB archive grows the repository by that size at each pin move] → Accepted. Issue [#200]
   asks the contract store whether this is needed.
3. [The checker rejects a retired `GEN-` identifier because the prefix belongs to the contract
   store] → The apply task runs the checker after the ledger edit. If it fails, stop and open an
   issue in the contract store. Do not work around it.
4. [A link of a binding spec points at a heading that moved in 0.11.0] → The links are checked
   against the headings of the archive before the change is archived. The check of the planning
   step found none that fail.
5. [A requirement marked `implemented` that the code does not meet] → Rule 3 of decision 2 keeps
   doubtful cases `not-implemented`.

## Migration Plan

1. Land the change in one pull request. Archive it in the same pull request.
2. A reviewer or a later pin move can move the status of a requirement from `not-implemented` to
   `implemented` when the code lands. The badge text follows from the record.
3. Rollback is a revert of the pull request. The old pin and the old record return together.

[PIN-001]: ../../specs/spec-pin/spec.md#requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
[PIN-002]: ../../specs/spec-pin/spec.md#requirement-pin-002-the-binding-reads-a-file-of-the-archive-only-from-checked-archive-bytes
[CFR-002]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[CFR-001]: ../../specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[ERM-001]: ../../specs/error-values/spec.md#requirement-erm-001-the-category-test-is-errorsis-with-a-category-value
[PIN-003]: specs/spec-pin/spec.md#requirement-pin-003-the-traceability-record-repeats-the-pin-and-names-a-copy-of-the-archive
[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[SRF-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-015-the-traceability-record-holds-the-pin-the-statuses-the-badge-and-a-corpus-result
[SRF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
[#200]: https://github.com/cairn-proofs/oscal-bindings-specs/issues/200
[ERR-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-014-a-reference-error-has-no-parent-category
[ERR-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-015-an-integrity-error-has-no-parent-category
[ERR-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-016-a-resolution-error-has-no-parent-category
