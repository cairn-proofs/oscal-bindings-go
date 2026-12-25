# Proposal

## Why

Issue [#75] moves the spec pin from `0.13.0+oscal.1.2.3` to `0.14.0+oscal.1.2.3`. The release is
breaking ([release notes]). It retires 29 requirements, adds 19, adds 60 corpus cases (632 in
place of 572), and makes the binding checker require a conformance report. The binding checker
of the new archive fails on the current record with 45 `[record-contract]` failures and one
`[record-corpus]` failure.

This change does the steps of the upgrade notes that need no new behavior. The follow-up issues
[#76] to [#82] add the new behavior. Until each of them merges, its corpus cases are in
`oscal/v1/testdata/conformance-expected-failures.txt` with a comment that names the issue.

## What Changes

1. The pin moves. `Version`, `SHA256` and `ArchiveURL` in `internal/specpin/specpin.go` name the
   0.14.0 archive with the sha256 `6903f31a…c60c` of the issue. `pin.sha256` of the record changes
   first. Then the install script of the new archive, with `--openspec`, writes `pin.archive`,
   `.githooks/pre-commit`, the contract store block of `AGENTS.md`, `badge` and the new
   conformance report `docs/conformance.md`. The `references` entry of `openspec/config.yaml`
   names the new store id.
2. The byte copy `internal/constraint/constraints.json` takes the new manifest. It still has 320
   entries, and 13 of them have the new member `departure`. The reader of the manifest ignores
   that member. The schema and `names.json` do not change.
3. Each record entry that cites a retired requirement cites the requirement that holds its rule.
   The record cites no retired identifier after the change. `SerializeOption` and `Compact` cite
   only SER-003, which has no successor. Each gets the binding-local requirement [OPS-005], which
   already defines `Serialize`, `SerializeOption` and `Compact()`.
4. Each new requirement gets a status. CLI-001 to CLI-008, SRF-023 and SRF-024 get
   `not-offered`, written by hand. `go run ./internal/cmd/reqstatus` derives the other statuses.
   Each `//spec:proves` line that names a retired scenario names its successor, or loses that
   identifier. `TestCollisionNamesExist` registers GEN-005.01, because GEN-005.02 is retired and
   that test proves the Go half of GEN-005.01.
5. The corpus runner reads `departure` in `expected-constraints`, `expected-departures`, and
   `expected-version-property` on a `yaml-parse` case. It runs the six report operations of the
   corpus. The adapter of `oscal/v1` gives each report operation `ErrNotImplemented`, so its cases
   are not run.
6. The corpus result of the record states the run of the 632 cases. Each case that fails or does
   not run is an expected failure, grouped under the follow-up issue that makes it pass.
7. The tests that read the documents of the corpus outside the corpus run skip the 17 documents
   whose expected result needs [#76]. A new package `internal/followup` lists them, and its test
   fails when a listed document gives its expected result.
8. The tests with counts of the pinned archive take the new counts: 632 cases, 555 distinct
   queries, 51 checked parse cases and 22 conditional requirements. The record schema test drops
   the one pattern of the new record schema that Go `regexp` cannot compile.
9. The local specs cite the requirements that hold the rules of the retired requirements, and
   the specs of the generator state the rules that moved to the contract store. Each contract link
   of `openspec/specs/` and `docs/` names the tag `v0.14.0%2Boscal.1.2.3` and the new heading.
10. `DEVELOPING.md`, `README.md`, `AGENTS.md` (the section "Binding notes") and
    `.agents/summary/` state the new version, the conformance report, the new case count and the
    new test package.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

Each modification changes citations, examples or the statement of a rule. No behavior of the
binding changes.

1. `json-tree`: [JTR-009] cites no retired requirement.
2. `json-codec`: [JCD-001], [JCD-003], [JCD-004] and [JCD-006] cite the requirements that hold the
   rules of ERR-004, ERR-005 and SER-002, and no SER-003.
3. `document-operations`: [OPS-002], [OPS-003] and [OPS-005] cite the requirements that hold the
   rules of ERR-005 and ERR-006, and no SER-003.
4. `element-operations`: [EOP-004] cites ELV-003 in place of ERR-008.
5. `facade-operations`: [FOP-002] and [FOP-004] cite FAC-001 and FAC-004 in place of FAC-002 and
   ERR-007.
6. `error-values`: [ERM-002] cites PRS-012 only.
7. `constraint-evaluation`: [CEV-008] cites PRS-012 in place of PRS-011.
8. `model-generation`: [MGN-007] and [MGN-008] state the manifest checks and the name pattern,
   because GEN-001 to GEN-004 left the capabilities that a binding implements.
9. `profile-operations`: [PRO-003] cites ERR-009 in place of ERR-016.
10. `requirement-status`: the examples of [RST-001], [RST-002], [RST-004] and [RST-005] name
    identifiers of the 0.14.0 archive.
11. `spec-pin`: [PIN-003] cites SRF-015 in place of SRF-021.

## Impact

1. Public API of `oscal/v1`: no change.
2. Code: `internal/specpin`, `internal/conformance`, the byte copy of `internal/constraint`, the
   new package `internal/followup`, and tests in `internal/gen`, `internal/schemacheck`,
   `internal/query`, `internal/reqstatus`, `internal/cmd/reqstatus`, `oscal/v1` and
   `oscal/v1/yaml`.
3. Files: `openspec/traceability.json`, `openspec/config.yaml`, `.githooks/pre-commit`,
   `AGENTS.md`, `docs/conformance.md` (new), `oscal/v1/testdata/conformance-expected-failures.txt`,
   the links of `openspec/specs/` and `docs/`, `DEVELOPING.md`, `README.md`, `.agents/summary/`.
4. Users: the badge shows a lower share of passed cases until the follow-up issues merge. A
   program that uses the module sees no change.

[#75]: https://github.com/cairn-proofs/oscal-bindings-go/issues/75
[#76]: https://github.com/cairn-proofs/oscal-bindings-go/issues/76
[#82]: https://github.com/cairn-proofs/oscal-bindings-go/issues/82
[release notes]: https://github.com/cairn-proofs/oscal-bindings-specs/releases/tag/v0.14.0%2Boscal.1.2.3
[JTR-009]: ../../specs/json-tree/spec.md#requirement-jtr-009-nesting-over-1000-levels-is-a-parse-error-that-carries-the-limit-property
[JCD-001]: ../../specs/json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[JCD-003]: ../../specs/json-codec/spec.md#requirement-jcd-003-the-encoder-writes-the-forms-that-the-contract-requires
[JCD-004]: ../../specs/json-codec/spec.md#requirement-jcd-004-the-encoder-has-a-pretty-form-and-a-compact-form
[JCD-006]: ../../specs/json-codec/spec.md#requirement-jcd-006-a-document-wrapper-reads-json-through-the-parse-path
[OPS-002]: ../../specs/document-operations/spec.md#requirement-ops-002-parsefile-reads-a-document-from-a-path
[OPS-003]: ../../specs/document-operations/spec.md#requirement-ops-003-a-typed-parser-returns-its-document-wrapper
[OPS-005]: ../../specs/document-operations/spec.md#requirement-ops-005-serialize-writes-a-document-in-the-pretty-or-the-compact-form
[EOP-004]: ../../specs/element-operations/spec.md#requirement-eop-004-an-unknown-type-and-bytes-that-are-not-json-are-errors
[FOP-002]: ../../specs/facade-operations/spec.md#requirement-fop-002-the-facade-reads-the-common-fields-of-each-document-type
[FOP-004]: ../../specs/facade-operations/spec.md#requirement-fop-004-assessmentperiod-gives-the-bounds-as-text
[ERM-002]: ../../specs/error-values/spec.md#requirement-erm-002-errorsas-gives-the-limit-property-and-the-failure-entries
[CEV-008]: ../../specs/constraint-evaluation/spec.md#requirement-cev-008-a-parse-error-carries-at-most-1000-entries
[MGN-007]: ../../specs/model-generation/spec.md#requirement-mgn-007-the-generator-stops-on-an-invalid-naming-manifest-and-writes-nothing
[MGN-008]: ../../specs/model-generation/spec.md#requirement-mgn-008-a-manifest-string-goes-into-the-code-only-as-a-name-or-an-escaped-literal
[PRO-003]: ../../specs/profile-operations/spec.md#requirement-pro-003-the-timestamp-is-the-text-of-last-modified
[RST-001]: ../../specs/requirement-status/spec.md#requirement-rst-001-a-test-registers-the-scenarios-that-it-proves-in-a-fixed-form
[RST-002]: ../../specs/requirement-status/spec.md#requirement-rst-002-three-kinds-of-evidence-count-for-a-requirement
[RST-004]: ../../specs/requirement-status/spec.md#requirement-rst-004-go-test-fails-when-a-status-of-the-record-differs-from-its-derived-status
[RST-005]: ../../specs/requirement-status/spec.md#requirement-rst-005-a-command-writes-the-derived-statuses-into-the-record
[PIN-003]: ../../specs/spec-pin/spec.md#requirement-pin-003-the-traceability-record-repeats-the-pin-and-the-archive-url
