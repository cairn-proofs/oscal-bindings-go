# Design

## Context

See [proposal.md](proposal.md#why) for the motivation. The facts below come from the 0.13.0
archive, which has the sha256 of the issue, and from the code of this binding.

1. Between the 0.12.0 and the 0.13.0 archives, `schemas/` and `manifest/1.2.3/names.json` do not
   change. `manifest/1.2.3/constraints.json` changes and has 320 entries. The test
   `TestEntriesOfThePinnedManifest` in `internal/constraint/manifest_test.go` expects 319.
2. The corpus has 572 cases, 26 more than the 546 of `corpus.cases`. Ten cases change. Seven
   `parse` cases get `expected-version-property`. `resolve-profile/version-bad` now expects a
   catalog, and `resolve-profile/major` cites PRR-041.02.
3. The corpus cites no scenario of PRS-025, PRR-053 or SRF-022. Each of these needs a test that
   registers a scenario, or `reqstatus` derives `not-implemented` (decision 3 of the
   [decision comment]).
4. `checkDocument` in `oscal/v1/codec.go` runs `jsontree.Parse`, `schemacheck.Check` and then the
   manifest. It stops at the first failed step. So a document that fails the schema gets no
   manifest result, as the changed [CNS-017] states. `hasJSONFirstByte` in
   `internal/reference/content.go` skips a byte order mark before it tests for `{`, as
   [REF-009.05][REF-009] states. Neither rule needs a code change.
5. `internal/profile/assemble.go` has `parseVersion`, which accepts a leading zero and reports a
   resolution error for each value that is not `MAJOR.MINOR.PATCH`. `parseProfileTarget` in
   `oscal/v1/profile.go` runs the JSON read and the schema check, and no manifest check. So
   [PRR-003] holds already.
6. `internal/reqstatus` derives only `implemented` and `not-implemented`, and `Derive` does not read
   the statuses of the record. The record has no `not-offered` status. REF-012, SRF-020 and
   YML-002 to YML-010 are `not-implemented` today, and each has no evidence.
7. `release.yml` runs the jobs `gate` (which calls `build.yml`, with `go test ./...`), `zip`,
   `test-zip` (with `go test ./...` on the extracted zip), `tag`, `proxy` and `publish`. `tag`
   needs `test-zip`, and `zip` needs `gate`. `publish` runs `actions/attest-build-provenance`, with a `subject-path` of the zip only, while
   `gh release create` publishes the zip and `SHA256SUMS`.
   The section "Check a release" of `README.md` gives `gh attestation verify`. `go test ./...`
   fails when a case that is not an expected failure fails or does not run ([CFR-002]).
8. The 0.13.0 install script does not write `openspec/config.yaml`. With `--openspec`, it keeps an
   existing `openspec/spec-ids.yaml` and `openspec/config.yaml`, extracts the archive to
   `~/openspec/<store id>`, and registers that directory as a store. The store
   `oscal-bindings-specs-0-13-0-oscal-1-2-3` is registered on this machine at that path. Without
   marker lines and with the line `## Binding notes`, the script replaces the text of `AGENTS.md`
   above that line with the contract store block.
9. The new hook runs `openspec validate --all --strict` when the staged tree holds
   `openspec/spec-ids.yaml`. This binding has that file, so the hook behaves as before.

## Goals / Non-Goals

**Goals:**

1. The 0.13.0 hook, the binding checker, `go vet ./...`, `go test ./...` and
   `go run ./internal/cmd/gen -check` pass, with an empty expected-failures list.
2. Each requirement that the pin adds or changes is `implemented` (decision 3).

**Non-Goals:**

1. No new optional feature (decision 4). No YAML, no resolver of the binding, no shipped
   evaluator.
2. No change to `build.yml`. The change to `release.yml` is the one `subject-path` of decision 7a,
   because scope item 6 adds work where a part of SRF-022 is missing.
3. No new limit and no change to `docs/limits.md` other than its links.

## Decisions

### 1. The pin and the install run

Source: scope item 1 and procedure notes 1 to 4 of the [decision comment]. The plan reads the
store of the pinned archive, as the 0.13.0 `AGENTS.md` template text "When this binding uses
OpenSpec" states. This departs from the checkout of a clone, because the checkout sets the version
by hand and the store id names the release.
The steps are those of [decision 9](#9-the-documentation-and-the-config), in that order. The install
command is `mise exec -- sh <extracted>/templates/binding/bin/install.sh --openspec`. It gives no
`--sha256`, no `--record` and no `--hooks-dir`, because the first install used the defaults.

The script exits 0 when its checker fails (procedure note 2). Each run is followed by
`node <extracted>/templates/binding/bin/check-binding.mjs --contract-store <extracted>`, and the
step needs exit 0. The first run fails for the seven new requirements with no status (procedure
note 3), for `[record-corpus]` because `corpus.cases` is 546 and the pinned corpus has 572, and
for `badge` if the script leaves it. These failures are expected and are not a stop. Task 7.1
refreshes `corpus`, and the second run refreshes `badge`.

### 2. The declared version and its major number live in `internal/schemacheck`

Source: [PRS-025], and the fact that `internal/profile` imports `internal/schemacheck` already. A
new file `internal/schemacheck/version.go` exports these functions:

1. `DeclaredVersion(root jsontree.Value) (body, version string, ok bool)`. It is true when the root
   object has exactly one member whose key is a document type of `documentKeys`, that member is an
   object with an object `metadata`, and `metadata` has a string `oscal-version`. `body` is the
   key. A `revisions` entry is never read.
2. `MajorNumber(text string) (int, bool)`. It reads the leading ASCII digits `0`-`9`. It is false
   when the first byte is not such a digit. A run of digits that overflows `int` gives the largest
   `int`, which is not the major number of a release, so the overflow is not an error.

`Check` adds one failure entry when `DeclaredVersion` is true, `MajorNumber` of the value is true,
and the number differs from `MajorNumber(specpin.Release())` ([PRS-026]). The entry has the
location `$['<body>']['metadata']['oscal-version']` and the message
`the oscal-version <v> has the major number <n>, and the active release <r> has the major number <m>`.
It joins the entries of the schema validation in the order of their locations, as the builder
orders them. `Check` returns early with `nil` when the schema validation has no error, so the change builds
the parse error from the version entry alone in that case. Otherwise it adds the entry to the
builder with the rank `rankValue`, so the dedupe of the builder at one location applies. A value
such as `"2.0.0 "` fails the string pattern of `oscal-version` and has the major number 2, and it
gives one entry at the location. A tree that only has this fault gives one entry. `CheckElement` does not apply the rule, because [PRS-026] covers only the parse
operations. `specpin.Release()` cannot fail for the pinned version, so a failure panics, as the
other uses of the pin do.

### 3. The version property is a field of `Error`, set at one place of the parse path

Source: [PRS-027] and [ERM-002][ERM-002-delta]. `internal/oscalerr` gets the type
`VersionProperty struct { Declared, Release string }`, and `Error` gets the field
`Version *VersionProperty`. `nil` means no version property. `oscal/v1/errors.go` exports
`VersionProperty` as an alias and documents the field as item 5 of the comment of `Error`.
`Error()` does not change.

A function `withVersion(err error, tree jsontree.Value) error` in `oscal/v1/codec.go` sets the
field. It sets it only when all of these are true, and else it returns `err` unchanged:

1. `errors.As(err, &e)` gives an `*oscalerr.Error`, and `errors.Is(err, ErrParse)` is true.
2. `e.Limit` is empty ([PRS-027] item 3).
3. `DeclaredVersion(tree)` is true, and the value is not equal to `specpin.Release()`.

`checkDocument` calls it for each error after `jsontree.Parse` succeeded. An error of
`jsontree.Parse` (not JSON, invalid UTF-8, a duplicate key, a lone surrogate, the `json-depth`
limit) has no tree and never gets the property ([PRS-027] item 1). `parseProfileTarget` calls it
for the error of `schemacheck.Check`, so `ResolveImport` and `ResolveProfile` give the same parse
error for a target ([PRO-004][PRO-004-delta]).

A document-type mismatch is a parse error, so it gets the property too. A new function
`documentTypeMismatch(doc OscalDocument, rootKey string) error` in `oscal/v1/typed.go` builds the
mismatch error and sets `Version` from `f.OSCALVersion()`, where `f, err := NewFacade(doc)`, when that value is not
`specpin.Release()`. When `NewFacade` returns an error (a nil document or a nil pointer wrapper),
or the version equals `specpin.Release()`, it builds the mismatch error with `Version == nil`. `parseTyped` calls it. The generator in `internal/gen/encode.go` emits
`return documentTypeMismatch(doc, "<root key>")` in each `UnmarshalJSON`. The generator drops the
`oscalerr` import from that method when no other code of the file needs it.

The record gets the entry `VersionProperty` with `ERR-010` and `PRS-027`, because
`TestTraceabilityRecord` needs an entry for each new exported identifier.

### 4. The conformance runner reads `expected-version-property`

Source: scope item 2 and the corpus README of 0.13.0. `conformance.Case` gets
`VersionProperty *VersionExpectation`, where `VersionExpectation` has `Null bool` and
`Declared, Release string`. A case without the field gives `nil`. `null` gives `Null` true. An
object gives the two strings. An object without both strings, or a value of another type, is an
error of `ReadCases` that names the case id, in the form
`conformance: case <id>: invalid expected-version-property: ...`. That error fails the run, because the corpus is the
pinned input.

`Case.UnmarshalJSON` in `internal/conformance/corpus.go` decodes through a local `raw` struct, and
it reads a `null` only through the `fields` map. So the change adds `ExpectedVersionProperty
json.RawMessage` to `raw`, and parses it there into `*VersionExpectation`. A key that is absent
gives `nil`, and a `null` value gives `Null == true`. The change also adds
`"expected-version-property"` to `operationFields["parse"]` in `internal/conformance/evaluate.go`.
Without that entry, `Evaluate` returns `NotRun` for the case, and CFR-002 fails the run.

For a `parse` case with `expected-category`, the runner checks the error of the adapter with
`errors.As` to `*oscalerr.Error`. `Null` needs `Version == nil`. An object needs `Version` with the
same two strings. A failure names the case id, the expected and the actual property. The adapter
does not change, because it returns the error of the public API.

### 5. Profile resolution

Source: scope item 3 and the changed requirements. Each rule has one owner function in
`internal/profile`. The corpus cases of the rule and a unit test of the owner show the result.

1. [PRR-041]: `parseProfileTarget` runs `jsontree.Parse` first. An error of that step returns
   unchanged, so a limit stops with the parse error (PRR-041.05). Next, when `DeclaredVersion`
   and `MajorNumber` give another major number than the active release, it returns
   `oscalerr.NewResolutionError` with the message
   `the oscal-version <v> of the target has another major version than the release <r>`. Only then
   does it run `schemacheck.Check`. So a target of major 2 with a schema fault gives the
   resolution error (PRR-041.04). `buildMetadata` reports the same error for the profile and for
   each collected `oscal-version` that has a major number of another value (PRR-041.03).
2. [PRR-027]: `parseVersion` accepts only three runs of ASCII digits, separated by `.`, where a run
   of more than one digit does not start with `0`. `buildMetadata` skips each other value with no
   error. The highest comparable value is the result. When no value is comparable, or the highest
   is above the active release, the result is the active release. `normalizeComponent` goes away.
3. [PRR-051]: `applyModify` builds the param map before the `alters` and applies all
   `set-parameters` first. A `set-parameter` for a param that only an `alter` adds finds no param
   and changes nothing.
4. [PRR-052]: `addToControl` applies the `title` of an `add` with a `by-id` only for `starting` and
   `ending`, only to the target, and only when the target is not a param.
5. [PRR-032]: `buildCustomGroup` copies the members of each included group with the `id`, in
   import order and then in document order. The last copied `title` and `class` win.
6. [PRR-033]: `runInsertControls` sorts with `sort.SliceStable` by code point, and sorts the
   selected nested controls of each selected control with the same order.
7. [PRR-029]: `mergeResources` replaces a resource at the index of the earlier resource of the same
   `uuid`.
8. [PRR-053] and [PRR-038]: an insert marker counts only in a string of a markup member. A new
   function `schemacheck.MarkupMembers() map[string]bool` gives each property name whose schema
   type resolves to `MarkupLine` or `MarkupMultiline`. In the 1.2.3 schema these are
   `adjustment-justification`, `caption`, `choice`, `description`, `mapping-description`, `prose`,
   `purpose`, `remarks`, `statement`, `text` and `title`. No property name of the schema is markup
   in one definition and not markup in another, so the member name decides the type. A test fails
   when a later schema breaks that fact. The scan of `insertMarker` in `prune` reads only the
   strings of these members. A `#` reference still counts in any string.
9. [PRR-046]: `prune` uses the controls and the groups of the result as roots. `stringsOf` already
   leaves the nested controls of a control and the `params`, `controls` and `groups` of a group
   out of the strings of the holder.

Today `mergeResources` and `applyModify` already appear to follow items 3 and 7, and `stringsOf`
item 9. The corpus run at the new pin is the test. A rule whose cases pass needs no code change.

### 6. `not-offered` is written by hand and checked by `reqstatus`

Source: decision 4 of the [decision comment], [SRF-016] and [RST-006][RST-006-delta]. A person
writes `not-offered`, because only a person knows that the binding does not offer the feature.
`Derive` checks that the claim is allowed.

1. `Load` reads `conditional` of each index entry into `Inputs.Conditional map[string]bool`.
2. `reqstatus` gets the constant `NotOffered = "not-offered"`. `Derive` reads `in.Recorded`. For a
   requirement with no evidence, the status is `NotOffered` when `in.Recorded[id]` is `NotOffered`
   and `in.Conditional[id]` is true. When the record has `NotOffered` and the requirement is not
   conditional, the status is `NotImplemented`, and the reason starts with
   `It is not conditional, so not-offered does not apply.` A requirement with evidence is
   `Implemented`, whatever the record holds.
3. `Detail` of a `NotOffered` result is `The record gives not-offered, and the requirement is
   conditional and has no evidence.`
4. `Compare` and `Rewrite` do not change. `Compare` names both statuses and `Detail`, so it gives
   the failures of RST-006.02 and RST-006.03. `Rewrite` writes `not-offered` back, so the command
   keeps it (RST-006.04).
5. The record gets `not-offered` for REF-012, SRF-020 and YML-002 to YML-010, by hand. This binding
   offers no resolver of its own, no shipped evaluator (the record has no `evaluator`), and no
   YAML.

A load error (no index, a record that is not JSON) stays fatal and returns the error, as today.

### 7. SRF-022 gets a test of `release.yml`

Source: scope item 6 and decision 3. A new test-only package `internal/releasegate` has
`release_test.go` with `TestReleasePublishesOnlyAfterTheConformanceRun`, which registers
`SRF-022.02` and `SRF-022.05`. It reads `../../.github/workflows/release.yml` and
`../../.github/workflows/build.yml` as text, with no YAML library, and checks these facts:

1. The job `tag` needs `test-zip`, and the job `zip` needs `gate`. The job `publish` needs `proxy`,
   and `proxy` needs `tag`. A `needs:` value is one job name or a flow list `[a, b]`.
2. `gate` has `uses: ./.github/workflows/build.yml`.
3. In `release.yml`, the job `test-zip` has a step whose `run` is `go test ./...`, with no `-run`,
   `-short` or `-skip` flag, no `if:`, and a `working-directory` that is the extracted module. In
   `build.yml`, the job `test` has a step whose `run` is `go test ./...` with no flag and no `if:`,
   in the `- run:` form or the `run:` form. The test reads the step of that one named job. The
   job `release-tool` of `build.yml` also runs `go test ./...` with a `working-directory`, and
   does not count.
4. Each asset that the `gh release create` command names is covered by the `subject-path` of the
   step `actions/attest-build-provenance` (see decision 7a).

Each failure names the file and the missing fact.

**7a. Provenance for each published asset.** [SRF-022] needs a signature or provenance statement
for each published artifact. `release.yml` publishes the zip and `SHA256SUMS`, and the step
`actions/attest-build-provenance` covers only the zip. Scope item 6 of the [decision comment] adds
work only where a part is missing, so the change gives `subject-path` of that step two lines: the
zip and `SHA256SUMS`. The alternative is to call `SHA256SUMS` a checksum list and not an artifact.
That reading is weaker and the contract does not state it, so the design does not use it. The
check of `README.md` (`sha256sum -c` for the list and `gh attestation verify` for the zip) stays
valid.

The module zip holds `.github/workflows/`, so the
test also passes in the job `test-zip`. `.github/release/` is a nested module and not in the zip,
and the test does not read it. A test-only directory is a package for `go test` and for the scan of
`reqstatus`.

### 8. The byte copies, the generated model and the expected failures

Source: scope items 4 and 8. The three byte copies are copied again from the archive. Only
`constraints.json` changes. `TestEntriesOfThePinnedManifest` gets 320. `go generate ./oscal/v1`
runs after the change of the generator. The diff of `models_gen.go` is only the mismatch call of
[decision 3](#3-the-version-property-is-a-field-of-error-set-at-one-place-of-the-parse-path).
`conformance-expected-failures.txt` is empty today and stays empty. A case that still fails after
the work of decisions 2 to 5 is a defect of this change, not an entry of the list.

### 9. The documentation and the config

Source: scope item 7, procedure note 4, and decisions 1 and 6 of this design.

1. `openspec/config.yaml`: the `references` entry becomes `- id: oscal-bindings-specs-0-13-0-oscal-1-2-3`
   with no `remote`. The header comment says that the binding owns the file, and that a pin move
   sets the id to the id that the install script prints. The old header names a template that the
   0.13.0 archive no longer holds, so it is false otherwise.
2. `DEVELOPING.md`, section "The spec pin": the version. The pin-move steps become:
   1. Change the three constants. 2. `mise run archive`. 3. Change `pin.sha256`. 4. Run
   `mise exec -- sh <extracted>/templates/binding/bin/install.sh --openspec`, and then the
   checker, which must exit 0 except for new requirements with no status. 5. Set the `references`
   id to the store id that the script prints. 6. Give `not-offered` by hand to each conditional
   requirement of a feature that the binding does not offer, also when the requirement is not
   new. 7. to 10. The current steps 7 to 10 (copies, tests, generate, corpus, statuses, links).
   11. The checks of "Commands". The restore of `openspec/config.yaml` goes away.
3. `DEVELOPING.md`, section "The requirement statuses": `not-offered` is the one status that a
   person writes, with the rule of [decision 6](#6-not-offered-is-written-by-hand-and-checked-by-reqstatus).
4. `AGENTS.md`, "Binding notes", gotcha 2: the same exception. The text above "Binding notes" comes
   from the script.
5. `.agents/summary/codebase_info.md` and `dependencies.md` name `0.13.0+oscal.1.2.3`.
   `architecture.md` says that OpenSpec reads the store of the pinned archive, not the `main`
   branch.
6. Each link with `v0.12.0%2Boscal.1.2.3` in `openspec/specs/`, `docs/regex.md` and
   `docs/limits.md` moves to `v0.13.0%2Boscal.1.2.3`. `docs/performance.md` stays. The binding
   checker fails for a citation that names no identifier of the new index.

### Error handling

| Operation | Failure | Kind | Caller gets | Logged |
|---|---|---|---|---|
| `Parse` and the other parse operations | Another major number | Recoverable, input | `*Error`, `ErrParse`, one entry at `oscal-version`, `Version` set | No |
| `Parse` | Schema or manifest failure with another declared version | Recoverable, input | `*Error`, `ErrParse`, entries as before, `Version` set | No |
| `Parse` | A limit, or a fault of `jsontree.Parse` | Recoverable, input | `*Error` as before, `Version` nil | No |
| Typed parsers, `UnmarshalJSON` | Another document type | Recoverable, input | `ErrDocumentTypeMismatch`, `Version` set when the declared version differs | No |
| `Valid` | Any of the above | Recoverable | `false` | No |
| `ResolveProfile` | A target or the profile of another major number | Recoverable, input | `*Error`, `ErrResolution`, message names the value and the release | No |
| `ResolveProfile` | A value that is not comparable | Not a failure | The value takes no part in [PRR-027] | No |
| `conformance.ReadCases` | Bad `expected-version-property` | Fatal for the run | Error that names the case id | Test failure |
| `reqstatus` derive and compare | `not-offered` on a requirement that is not conditional or has evidence | Fatal for `go test` | `TestRecordStatuses` failure with both statuses and the reason or the evidence | Test failure |
| `TestReleasePublishesOnlyAfterTheConformanceRun` | A missing fact of decision 7 | Fatal for `go test` | Failure that names the file and the fact | Test failure |

### Invariants and their owners

1. A parse result never holds a document of another major number. `schemacheck.Check` owns it,
   because each parse operation, `Valid` and the resolve operations call it.
2. Only a parse error with a tree, no limit and another declared version has `Version`.
   `withVersion` and `documentTypeMismatch` own it, because they are the only writers of the
   field.
3. A `not-offered` status is valid only for a conditional requirement with no evidence. `Derive`
   owns it for `go test`, and the binding checker of the archive owns the conditional part for the
   hook.

## Testability

1. Unit tests: `DeclaredVersion` and `MajorNumber` with the values of PRS-025.01 to PRS-025.03,
   registered with `//spec:proves PRS-025.01 PRS-025.02 PRS-025.03`. `Check` with major numbers
   0, 2 and 10, a revision of major 2, and a document with a version fault and another fault.
   `withVersion` for each condition of decision 3. `documentTypeMismatch` with and without another
   version. `parseVersion` and `buildMetadata` with PRR-027.04 to PRR-027.07 and PRR-041.03.
   `MarkupMembers` against the list of decision 5, and the test that no name is both markup and
   not markup, registered with `//spec:proves PRR-053.01`. `Derive` with the five scenarios of
   RST-006. `ReadCases` with an absent, a `null`, an object and a bad value.
2. Corpus: the 26 new and the 10 changed cases cover PRS-026, PRS-027, ERR-002, ERR-010, the PRR
   rules and the new manifest entries.
3. Repository tests: `TestRecordStatuses`, `TestTraceabilityRecord`, `TestCopyHasTheBytesOfTheArchive`
   and `TestReleasePublishesOnlyAfterTheConformanceRun`.
4. By hand: the hook exits 0 on the staged change, and `openspec list --specs` reads the contract
   specs from the store.

## Risks / Trade-offs

1. [A caller parsed documents of OSCAL major 0 or 2 before] → They now get `ErrParse` with the
   version property. The contract requires this. The release notes of the next module release
   state it.
2. [`not-offered` is written by hand] → `Derive` fails `go test` for a `not-offered` status that
   hides evidence or is on a requirement that is not conditional.
3. [The markup rule uses member names] → The test of decision 5 fails when a schema makes one name
   markup in one place and not in another.
4. [A machine has no registered store for 0.13.0] → OpenSpec cannot read the contract specs. The
   install command with `--openspec` registers it. `DEVELOPING.md` states the step.

## Migration Plan

1. Land the change in one pull request, and archive it in the same pull request.
2. Rollback is a revert of the pull request. The 0.12.0 record, hook and config return together.

[decision comment]: https://github.com/cairn-proofs/oscal-bindings-go/issues/56#issuecomment-7792489754
[CFR-002]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[ERM-002-delta]: specs/error-values/spec.md#requirement-erm-002-errorsas-gives-the-limit-property-and-the-failure-entries
[PRO-004-delta]: specs/profile-operations/spec.md#requirement-pro-004-an-import-gives-the-error-of-resolveimport
[RST-006-delta]: specs/requirement-status/spec.md#requirement-rst-006-a-not-offered-status-of-the-record-stays-for-a-conditional-requirement-with-no-evidence
[PRS-025]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-025-the-declared-version-and-its-major-number
[PRS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-026-a-document-of-another-oscal-major-version-is-a-parse-error
[PRS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-027-a-parse-error-carries-the-version-property-of-another-release
[PRR-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-003-each-import-resolves-as-ref-010-states
[PRR-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-027-the-oscal-version-of-the-result
[PRR-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-029-back-matter
[PRR-032]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-032-a-custom-group-with-an-included-group
[PRR-033]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-033-the-order-of-insert-controls
[PRR-038]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-038-a-reference
[PRR-041]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-041-a-major-version-that-differs
[PRR-046]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-046-a-reference-that-counts
[PRR-051]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-051-set-parameters-apply-before-alters
[PRR-052]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-052-the-title-of-an-explicit-add
[PRR-053]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-053-a-markup-value
[CNS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-017-a-document-meets-the-manifest-when-no-entry-fails-for-it
[REF-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-009-the-first-byte-selects-json-or-yaml
[SRF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
[SRF-022]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-022-a-binding-publishes-only-artifacts-that-its-own-release-pipeline-built-and-checked
