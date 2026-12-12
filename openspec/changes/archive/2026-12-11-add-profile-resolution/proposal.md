# Proposal

## Why

Issue [#29], a part of [#1], adds the profile resolution of the contract ([PRR-001] to [PRR-050],
[ERR-001] and [ERR-016]). Today a caller with a profile cannot get the catalog that the profile
selects and changes. The package exports `ErrResolution`, but no operation reports it. The 102
corpus cases of the operation `resolve-profile` are in the record of expected failures.

Issue [#8] added the parse path, and issue [#28] added the resolution of one import reference.
Profile resolution resolves each import with that operation ([PRR-003]).

## What Changes

1. The package `oscal/v1` exports `ResolveProfile`. It takes a context, the profile, a base URI or
   none, a `Resolver` and a timestamp, and returns the resolved catalog as a `*CatalogDocument`
   ([PRR-001]). The same inputs give the same catalog.
2. The operation resolves each import with the steps of `ResolveImport` ([PRR-003]). It tracks the
   profiles of the import chain, and reports a circular import in the category `ErrResolution`
   ([PRR-004], [PRR-031], [PRR-040], [PRR-042]).
3. The operation applies the selection, merge, modify, metadata, back-matter and pruning rules of
   [PRR-005] to [PRR-050]. It checks the resolved catalog, and each catalog that an imported profile
   resolves to, against the schema. A catalog that does not conform gives `ErrResolution`
   ([PRR-002]).
4. The `uuid` of the resolved catalog is the UUID version 5 of its canonical form, with the
   namespace that `docs/resolved-catalog-uuid.md` of the pinned archive records ([PRR-026]). The
   binding does not derive the namespace again.
5. The conformance runner supports `resolve-profile`. The adapter calls `ResolveProfile`, and the
   record of expected failures loses the 102 case ids.
6. The record `openspec/traceability.json` gets an entry for `ResolveProfile`. [PRR-001] to
   [PRR-050] get the status `implemented`, and the install script refreshes `badge`.
7. Godoc, `README.md`, `docs/limits.md`, the knowledge base and the code map describe the
   operation.

## Capabilities

### New Capabilities

- `profile-operations`: the Go form of profile resolution. It covers the signature of
  `ResolveProfile`, the form of the timestamp, the errors for a missing argument, and the errors
  that an import gives.

### Modified Capabilities

None.

## Impact

1. A new file `oscal/v1/profile.go` holds `ResolveProfile`.
2. A new package `internal/profile` holds the steps of profile resolution on JSON trees. It reads
   each target only through `internal/reference`, and it has no reference to `oscal/v1`.
3. A new package `internal/canonical` holds the canonical form of `docs/canonical-json.md`. It
   moves from `internal/conformance/canonical.go`, because the `uuid` of [PRR-026] needs it outside
   the tests. `internal/conformance` calls it.
4. `internal/uuid` gets the namespace of the resolved catalog. `internal/oscalerr` gets
   `NewResolutionError`. `internal/schemacheck` gets a check of one
   `DateTimeWithTimezoneDatatype` value.
5. `internal/conformance` reads the case field `timestamp`, and its `Adapter` gets the method
   `ResolveProfile`. `oscal/v1/conformance_test.go` gets its body.
   `oscal/v1/testdata/conformance-expected-failures.txt` loses 102 ids.
6. `openspec/traceability.json`: one new entry, 50 statuses change to `implemented`, and the
   `badge` text is refreshed.
7. A new prefix `PRO` in `openspec/spec-ids.yaml`. No new external dependency.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#28]: https://github.com/cairn-proofs/oscal-bindings-go/issues/28
[#29]: https://github.com/cairn-proofs/oscal-bindings-go/issues/29
[#8]: https://github.com/cairn-proofs/oscal-bindings-go/issues/8
[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-016-a-resolution-error-has-no-parent-category
[PRR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-001-resolve-a-profile-to-a-catalog
[PRR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-002-the-resolved-catalog-is-schema-valid
[PRR-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-003-each-import-resolves-as-ref-010-states
[PRR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-004-a-circular-import-is-a-resolution-error
[PRR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-005-include-all-includes-each-control-and-group
[PRR-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-026-the-uuid-of-the-result
[PRR-031]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-031-cycle-identity
[PRR-040]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-040-a-profile-that-the-chain-already-holds
[PRR-042]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-042-a-tracked-uri-of-the-chain
[PRR-050]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-050-the-objects-that-pruning-covers
