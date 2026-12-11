# Proposal

## Why

Issue [#28], a part of [#1], adds the reference resolution of the contract ([REF-001] to
[REF-016], [ERR-001], [ERR-014] and [ERR-015]). Today a caller that has a profile, a system
security plan or another document with an import or a link must find and read the target itself,
with no rule for the base URI, the candidates of a resource or the hash of an `rlink`. The package
exports `ErrReference` and `ErrIntegrity`, but no operation reports them. The 60 corpus cases of
the operations `resolve-import`, `resolve-link` and `resolve-document-link` that this binding runs
are in the record of expected failures.

Issue [#8] added the parse path. Each operation parses a target with it ([REF-009]).

## What Changes

1. The package `oscal/v1` exports the function type `Resolver`. The caller gives a resolver, and
   an operation reads a target only through it ([REF-001]). The binding offers no resolver of its
   own, which [REF-012] permits.
2. The package exports `ResolveImport` for one import reference ([REF-010]),
   `ResolveDocumentLink` for one document link ([REF-016]) and `ResolveLink` for one link to a
   back-matter resource ([REF-011]). A caller names the import reference or the link by its
   location, an RFC 9535 Normalized Path, as a failure entry names its location.
3. The operations follow the rules of the contract for the base URI, the `href`, the fragment
   reference, the candidates, the bytes, the hash, the first byte and the document types
   ([REF-002] to [REF-009], [REF-013] to [REF-015]). The binding offers no YAML, so a YAML
   candidate is not a candidate, and bytes that are not JSON give a parse error.
4. Each `rlink` hash with one of the eight algorithms of `HashAlgorithm` is checked before the
   parse. A digest that differs gives `ErrIntegrity` ([REF-008], [ERR-015]). A reference that
   cannot be followed gives `ErrReference` ([ERR-014]).
5. The conformance runner supports the three operations. It builds the resolver from the
   `resolver` table of a case and compares the requests. The adapter calls the new operations, and
   the record of expected failures loses the 60 case ids.
6. The record `openspec/traceability.json` gets an entry for each new exported identifier.
   [REF-001] to [REF-011] and [REF-013] to [REF-016] get the status `implemented`.
7. Godoc, `README.md`, `docs/limits.md`, the knowledge base and the code map describe the
   operations.

## Capabilities

### New Capabilities

- `reference-operations`: the Go form of the resolver and of `ResolveImport`,
  `ResolveDocumentLink` and `ResolveLink`, the location of a reference, the errors for a bad
  argument, and the hash algorithms that the binding checks.

### Modified Capabilities

None.

## Impact

1. A new file `oscal/v1/resolve.go` holds `Resolver` and the three operations.
2. A new package `internal/reference` holds the steps of the resolution on the JSON tree. It has no
   reference to `oscal/v1`.
3. A new package `internal/uri` holds the RFC 3986 grammar, which moves from
   `internal/schemacheck/uri.go`, and the resolution of a reference against a base URI.
   `internal/schemacheck` calls it.
4. `internal/constraint` gets a function that gives the target locations of the `index-has-key`
   entries of one index. `internal/oscalerr` gets `NewReferenceError` and `NewIntegrityError`.
5. `internal/conformance` reads the fields `reference`, `base-uri`, `resolver`,
   `expected-base-uri` and `expected-requests`, and its `Adapter` gets three methods.
   `oscal/v1/conformance_test.go` gets their bodies.
   `oscal/v1/testdata/conformance-expected-failures.txt` loses 60 ids.
6. `openspec/traceability.json`: four new entries, 15 statuses change to `implemented`, and the
   `badge` text is refreshed. [REF-012] stays `not-implemented`, because the binding offers no
   resolver.
7. A new prefix `ROP` in `openspec/spec-ids.yaml`. No new external dependency. The hash check uses
   `crypto/sha256`, `crypto/sha512` and `crypto/sha3` of the standard library.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#8]: https://github.com/cairn-proofs/oscal-bindings-go/issues/8
[#28]: https://github.com/cairn-proofs/oscal-bindings-go/issues/28
[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-014-a-reference-error-has-no-parent-category
[ERR-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-015-an-integrity-error-has-no-parent-category
[REF-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-001-a-resolver-from-the-caller-reads-each-target
[REF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-002-the-caller-gives-the-base-uri-of-a-document
[REF-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-008-the-binding-checks-each-hash-of-an-rlink
[REF-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-009-the-first-byte-selects-json-or-yaml
[REF-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-010-resolve-an-import-reference
[REF-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-011-resolve-a-link-to-a-back-matter-resource
[REF-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-012-a-resolver-that-a-binding-offers-reports-a-refused-uri-as-a-read-error
[REF-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-013-an-earlier-component-definition-import-resolves-when-the-search-reaches-it
[REF-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-015-a-document-link-allows-the-document-type-that-its-doc-call-names
[REF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-016-resolve-a-document-link
