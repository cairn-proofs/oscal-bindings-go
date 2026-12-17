# Proposal

## Why

Issue [#56] moves the spec pin from `0.12.0+oscal.1.2.3` to `0.13.0+oscal.1.2.3`. The release is
breaking ([release notes]). A document of another OSCAL major version becomes a parse error, a
parse error gets a version property, profile resolution changes in eleven requirements, the
manifest gets one more entry, and the record gets the status `not-offered`. The corpus has 26 new
cases, and the cases of each changed rule fail against the current code.

One change covers the whole move, because the corpus cases of all items fail together against the
new pin (decision 1 of the [decision comment]).

## What Changes

1. The pin moves. `Version`, `SHA256` and `ArchiveURL` in `internal/specpin/specpin.go` name the
   0.13.0 archive, with the sha256 `753f001d…dfde` of the issue. `pin.sha256` of the record
   changes first, and then the install script of the new archive writes `pin.archive`, the
   pre-commit hook and the contract store block of `AGENTS.md`. The section "Binding notes" stays.
2. The byte copy `internal/constraint/constraints.json` takes the new manifest, with 320 entries.
   The manifest gives the key fields of three `index-has-key` constraints the prefix `#`, so a
   System Security Plan with `#<uuid>` links in `system-implementation` passes. The schema and
   `names.json` do not change.
3. **BREAKING** The parse path rejects a document whose declared version has another major number
   than the active release, with one schema entry at the `oscal-version` value ([PRS-025],
   [PRS-026]). `Valid` returns false for it ([ERR-002]).
4. The type `Error` gets the version property of [ERR-010], with the declared version and the
   active release ([PRS-027]). The conformance runner reads the new case field
   `expected-version-property`.
5. **BREAKING** `ResolveProfile` follows the changed rules: [PRR-027] skips an `oscal-version` that
   is not comparable, [PRR-041] reports the resolution error for a document of another major
   version, [PRR-051] applies the `set-parameters` before the `alters`, and [PRR-029], [PRR-032],
   [PRR-033], [PRR-038], [PRR-046], [PRR-052] and [PRR-053] change the merge, the order, the
   `add`, the references and the pruning. [PRR-003] already checks a target against the schema only.
6. The change checks [CNS-017] and [REF-009] against the code. Today `checkDocument` runs the
   manifest only after the schema check passes, and the content check skips a byte order mark
   before `{`.
7. PRS-025, PRS-026, PRS-027, PRR-051, PRR-052, PRR-053 and SRF-022 reach `implemented` (decision
   3). `go run ./internal/cmd/reqstatus` writes these statuses from the evidence. Each conditional
   requirement of an optional feature that this binding does not offer gets `not-offered`: REF-012,
   SRF-020 and YML-002 to YML-010 (decision 4). A person writes `not-offered` in the record, and
   `reqstatus` keeps it. The check fails when the requirement is not conditional or has evidence.
   A person writes the status because only a person knows that the binding does not offer the
   feature, and `Derive` checks that the claim is allowed. The install script then refreshes `badge`.
8. [SRF-022]: `release.yml` runs `go test ./...`, which runs the corpus, before it creates the tag,
   and it publishes an attestation of the zip. The README names `gh attestation verify`. The
   attestation does not cover `SHA256SUMS`, which `gh release create` also publishes. So the work
   is one `subject-path` with both files in `release.yml`, and a test that checks this order and
   the coverage in `release.yml` and registers SRF-022.02 and SRF-022.05 as the evidence for the
   status.
9. The binding plans against the OpenSpec store of the pinned archive, as step 5.1 of the upgrade
   notes states for a binding that uses OpenSpec. The 0.13.0 `AGENTS.md` template text "When this binding uses
   OpenSpec" gives this procedure. It replaces the checkout of a contract store clone, because the
   checkout sets the version by hand and the store id names the pinned release. The install script runs
   with `--openspec`. The `references` entry of `openspec/config.yaml` names the store id
   `oscal-bindings-specs-0-13-0-oscal-1-2-3` and no `remote`. The pin-move steps of
   `DEVELOPING.md` give `--openspec`, set the store id, and drop the restore of
   `openspec/config.yaml`, because the 0.13.0 script does not write that file.
10. Each link to the contract store tag in `docs/` and `openspec/specs/` moves to
   `v0.13.0%2Boscal.1.2.3`. The version in `DEVELOPING.md` and `.agents/summary/` changes.
   `docs/performance.md` keeps the version of its measurements.
11. Each case that passes after the change leaves `oscal/v1/testdata/conformance-expected-failures.txt`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `error-values`: [ERM-002] adds the version property to the values that `errors.As` gives.
2. `profile-operations`: [PRO-004] adds the exception of [PRR-041]. An imported document of another
   major version gives the resolution error, not the error of `ResolveImport`.
3. `requirement-status`: [RST-003] states that a `not-offered` status of the record is an
   exception. A new requirement RST-006 keeps a `not-offered` status of a conditional requirement
   with no evidence, and fails the check for each other `not-offered` status.

## Impact

1. Public API of `oscal/v1`: a new field of `Error` and its type, with entries in
   `openspec/traceability.json`. `Parse`, the typed parsers, `ParseFile`, `Valid`, the facade
   parsers, `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and `ResolveProfile`
   change their result for a document of another major version.
2. Code: `internal/specpin`, `internal/oscalerr`, `internal/schemacheck`, the parse path of
   `oscal/v1/codec.go` and `oscal/v1/typed.go`, the generator `internal/gen`, `internal/profile`, `internal/conformance`, `internal/reqstatus`,
   `internal/constraint` (the byte copy and the entry count of its test).
3. Files: `.github/workflows/release.yml`, `openspec/traceability.json`, `openspec/config.yaml`, `.githooks/pre-commit`,
   `AGENTS.md`, `DEVELOPING.md`, `.agents/summary/`, the links of `openspec/specs/` and `docs/`.
4. Contributors: OpenSpec reads the contract specs from the registered store
   `oscal-bindings-specs-0-13-0-oscal-1-2-3`, not from a clone. A machine without that store runs
   the install script with `--openspec` once.
5. Users: a document with another major version, which parsed before, is now a parse error. A
   profile that imports a document with a version such as `1.0.0-rc2` now resolves.

[#56]: https://github.com/cairn-proofs/oscal-bindings-go/issues/56
[decision comment]: https://github.com/cairn-proofs/oscal-bindings-go/issues/56#issuecomment-7792489754
[release notes]: https://github.com/cairn-proofs/oscal-bindings-specs/releases/tag/v0.13.0%2Boscal.1.2.3
[PRS-025]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-025-the-declared-version-and-its-major-number
[PRS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-026-a-document-of-another-oscal-major-version-is-a-parse-error
[PRS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-027-a-parse-error-carries-the-version-property-of-another-release
[ERR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-002-a-non-raising-validity-check-is-available
[ERR-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-010-an-error-can-carry-portable-properties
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
[SRF-022]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-022-a-binding-publishes-only-artifacts-that-its-own-release-pipeline-built-and-checked
[ERM-002]: ../../specs/error-values/spec.md#requirement-erm-002-errorsas-gives-the-limit-property-and-the-failure-entries
[PRO-004]: ../../specs/profile-operations/spec.md#requirement-pro-004-an-import-gives-the-error-of-resolveimport
[RST-003]: ../../specs/requirement-status/spec.md#requirement-rst-003-the-status-of-a-requirement-derives-from-its-evidence
