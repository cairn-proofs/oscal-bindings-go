# Proposal

## Why

Issue #1 tracks the MVP of the Go binding of the OSCAL bindings contract at spec artifact `v0.9.0+oscal.1.2.3`. The
repository is empty. Each later operation needs two foundations: a checked source of the contract inputs, and the Go
types of the OSCAL models. The later operations are parse, serialize, constraints, facade, builders and element
validation. This change adds the two foundations.

## What Changes

1. The binding pins the spec artifact `v0.9.0+oscal.1.2.3` of `cairn-proofs/oscal-bindings-specs` by its `sha256`
   ([VER-005]). The OSCAL release `1.2.3` comes from the build metadata of the pinned version ([VER-004]). A fetch tool
   downloads the release archive to a local cache. The binding checks the hash of the archive at each use, and reads
   files only from the checked archive bytes.
2. A generator reads the complete schema and the naming manifest, and writes the Go model types. The generator checks
   the naming manifest before it writes a file ([NAM-022], [NAM-004], [NAM-013], [NAM-003], [NAM-012]). It takes each
   type name from the manifest ([MDL-009]). A check fails when the committed generated code is different from the
   generator output.
3. The public package is the OSCAL major-version namespace `github.com/cairn-proofs/oscal-bindings-go/oscal/v1`
   ([VER-001]). The package exports the OSCAL release of the pin ([VER-002]).
4. The binding keeps its traceability record `openspec/traceability.json` ([SRF-003]). A test checks the record against
   the JSON Schema and the requirement index of the pinned artifact ([SRF-004], [SRF-007]).
5. `DEVELOPING.md` documents the pin, the cache and the commands. A CI workflow runs the checks on each push and pull
   request.

This change adds no parse, serialize or validation operation. The generated types have JSON struct tags and no JSON
methods. Until the parse and serialize changes add those methods, `encoding/json` on these types does not conform to
the contract. The binding makes no release before then.

## Capabilities

### New Capabilities

- `spec-pin`: how the binding pins the spec artifact, takes the OSCAL release from the pin, and checks the archive
  before it reads a file of the archive.
- `model-generation`: how the binding maps each kind of naming-manifest entry to a Go type, how the generator guards
  its inputs, and how the binding keeps the generated code reproducible.

### Modified Capabilities

None. The repository has no specs.

## Impact

1. A new Go module `github.com/cairn-proofs/oscal-bindings-go`, with the public package `oscal/v1` and internal tools in
   `internal/`.
2. A new tool pin in `mise.toml`: Go.
3. A new dependency `github.com/santhosh-tekuri/jsonschema/v6`. In this change, only the generator and the tests use
   it, to check `names.json` and the traceability record against their JSON Schemas. The public package does not
   import it.
4. Development and CI need network access to GitHub to download the release archive. Consumers of the module download
   nothing.
5. The later changes use the generated types. The change that first reads an archive file at run time adds the
   committed copy of that file.

[VER-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-001-bindings-are-namespaced-by-oscal-major-version
[VER-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-002-a-binding-is-generated-from-exactly-one-active-oscal-release
[VER-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-004-the-oscal-release-is-recorded-as-semantic-versioning-build-metadata
[VER-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-005-spec-artifacts-are-distributed-pinned-and-hash-verified
[SRF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-003-a-binding-records-the-requirement-that-covers-each-public-operation
[SRF-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-004-contract-identifiers-in-a-traceability-record-resolve-in-the-requirement-index
[SRF-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-007-the-store-publishes-a-json-schema-for-the-traceability-record
[MDL-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/model-derivation/spec.md#requirement-mdl-009-the-naming-manifest-is-the-shared-source-of-truth-across-languages
[NAM-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-003-canonical-names-are-unique-pascalcase-identifiers
[NAM-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-004-the-store-publishes-a-json-schema-for-each-manifest-file
[NAM-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-012-the-manifest-matches-the-format-version-and-the-oscal-release-of-the-consumer
[NAM-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-013-the-json-schemas-of-the-manifest-files-constrain-every-string
[NAM-022]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-022-a-consumer-checks-the-format-version-before-the-other-checks-of-the-manifest
