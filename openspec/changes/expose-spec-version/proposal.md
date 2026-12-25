# Proposal

## Why

Issue [#80] is part of the pin move to `0.14.0+oscal.1.2.3` ([#75]). In that release, [VER-009]
requires a binding to expose the spec artifact version that it pins. The value is in the same
module, type or namespace as the OSCAL release of [VER-002], and in the same form. The value is the
text of `VERSION` of the pinned archive, with no line end, no `v` prefix and no archive hash.

The binding does not expose the version today. The package `oscal/v1` exports only the OSCAL
release, in the constant `OSCALRelease`. The internal constant `internal/specpin.Version` holds the
text `0.14.0+oscal.1.2.3`, but a consumer cannot import an internal package. The record
`openspec/traceability.json` gives VER-009 the status `not-implemented`.

## What Changes

1. The package `oscal/v1` exports a new untyped string constant `SpecArtifactVersion` next to
   `OSCALRelease`. Its value is `0.14.0+oscal.1.2.3`, the text of `VERSION` of the pinned archive.
   The constant takes its value from `internal/specpin.Version`.
2. A test compares the constant with `VERSION` of the pinned archive, and checks that the record
   has an entry for the constant that cites VER-009. The test registers the scenarios VER-009.01,
   VER-009.03 and VER-009.04 with `//spec:proves`.
3. The record `openspec/traceability.json` gets an operation entry for the constant that cites
   VER-009. The status of VER-009 becomes `implemented`. The `badge` of the record and
   `docs/conformance.md` show the new share of implemented requirements.
4. The section "The spec pin" of `DEVELOPING.md` states that `SpecArtifactVersion` exports
   `Version`, so a pin move needs no extra step.

The change adds one identifier to the public API and changes no other behavior. It is not breaking.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change sets `skip_specs: true`. The contract requirement [VER-009] states the full rule,
and the record entry cites it directly. The issue lists no change to a binding-local spec, and a
binding-local requirement can add no contract behavior ([SRF-002]).

## Impact

1. Public API: one new exported constant in the new file `oscal/v1/version.go`, and one sentence in
   `oscal/v1/doc.go`.
2. Tests: one new test in the new file `oscal/v1/version_test.go`.
3. Records: `openspec/traceability.json` (`operations`, `requirements`, `badge`) and
   `docs/conformance.md`.
4. Documents: `DEVELOPING.md` (section "The spec pin"), `AGENTS.md` (code map item 1, outside the
   contract store block) and `.agents/summary/interfaces.md`.

[#75]: https://github.com/cairn-proofs/oscal-bindings-go/issues/75
[#80]: https://github.com/cairn-proofs/oscal-bindings-go/issues/80
[VER-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-002-a-binding-has-exactly-one-active-oscal-release
[VER-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-009-a-binding-exposes-the-spec-artifact-version-that-it-pins
[SRF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-002-a-binding-local-operation-adds-no-contract-behavior
