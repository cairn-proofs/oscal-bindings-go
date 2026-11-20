# Tasks

## 1. Module setup

- [x] 1.1 Create `go.mod` for `github.com/cairn-proofs/oscal-bindings-go` with `go 1.26.0`. Add Go `1.27.4` to
  `mise.toml`. Check that `mise install` and `go build ./...` succeed.
- [x] 1.2 Add a `.gitignore` for build output. Check that `git status` shows no build output after `go build ./...`.

## 2. Pin and checked archive ([PIN-001], [PIN-002])

- [x] 2.1 Add `internal/specpin` with the version `0.9.0+oscal.1.2.3`, the `sha256`, the archive URL, and the release
  from the build metadata. Check with a test that the release is `1.2.3`, and that a version without `+oscal.` build
  metadata fails (scenario PIN-001.01).
- [x] 2.2 Add `internal/specartifact` with the steps of design decision 3. Add tests that use a local test server.
  Check these results: a matching archive gives its files, a downloaded archive with a wrong hash fails, and a cached
  archive with a wrong hash fails. Check that each failure names both hashes and gives no file (scenarios PIN-002.01 to
  PIN-002.03).
- [x] 2.3 Add `internal/cmd/specfetch`. Check that `go run ./internal/cmd/specfetch` prints the cache path of the
  archive, and that a second run does not download the archive again.
- [x] 2.4 Write `DEVELOPING.md` with the pin, the cache and the commands. Check that each command in the file runs as
  written.

## 3. Generator checks ([GEN-007], [GEN-012], [GEN-008], [GEN-011])

- [x] 3.1 Add `internal/gen` with a JSON reader that keeps member order, and the manifest checks of design decision 4,
  items 1 to 4. Add table tests on changed copies of `names.json`. Check these results: a bad `format` stops the other
  checks, the generator reports an unknown member and a schema file name with `/` together, the generator reports both
  releases for a release that is not the pin release, and the generator reports both hashes for a wrong schema hash
  (scenarios GEN-007.01 to GEN-007.03, GEN-012.01).
- [x] 3.2 Add the site resolution and the schema walk of design decision 4, items 5 and 6. Check with tests that the
  generator reports two unresolved pointers together, that a schema place without an entry stops the generator, and
  that `NonNegativeIntegerDatatype` is not an enum (scenario GEN-012.02).
- [x] 3.3 Add the Go name rule of [GEN-011] with its guards for empty names, equal field names in one struct, and equal
  exported names in the package. Check with unit tests for `party-uuids`, `media-type`, `SHA3-256`, `$schema`, and the
  values `a-b` and `a_b` (scenarios GEN-011.01 to GEN-011.03).
- [x] 3.4 Add escaping of string literals for generated code. Check with a test that an enum value with `"` and `\`
  gives a constant whose value equals the enum value (scenario GEN-008.01).

## 4. Generated models ([GEN-001] to [GEN-006], [GEN-009], [GEN-010])

- [x] 4.1 Write the Go forms of design decision 5 for each kind, the JSON tags, and `OSCALRelease`, through a temporary
  file and a rename. Add `internal/cmd/gen` and the `go:generate` line in `oscal/v1`. Run the generator and commit
  `oscal/v1/models_gen.go`. Check that `go vet ./...` passes.
- [x] 4.2 Add tests on the generated package for scenarios GEN-001.01 to GEN-006.02 and GEN-010.01. Check these results
  with `reflect` and type assertions: the exported type names equal the manifest names, the collision names exist, the
  `media-type` field of `BackMatterResourceRlink` has the JSON key `media-type`, the optional `remarks` field is `*string`,
  `CatalogDocument` has its two fields, `ParameterSelectionHowMany` has its constants, a `HashAlgorithm` field holds
  `SHA-999`, only the pointer branch types implement `Merge` and `OscalDocument`, `MappingCollectionMappings` has its
  two fields, `Metadata.LastModified` is `string`, `PortRange.Start` is `json.Number`, and `OSCALRelease` equals the
  release of the pin.
- [x] 4.3 Add the `-check` mode to `internal/cmd/gen`. It runs the generator to memory and compares the output with the
  committed file. Check that it fails and names the file after a change by hand, and that two runs give the same bytes
  (scenario GEN-009.01).
- [x] 4.4 Write the package documentation of `oscal/v1`: the OSCAL release, the namespace rule, the Go name rule, and
  the statement that `encoding/json` on the types does not conform yet. Check that `go doc ./oscal/v1` shows it.

## 5. Traceability ([SRF-003], [SRF-004], [SRF-007])

- [x] 5.1 Add `openspec/traceability.json` with the entry `OSCALRelease` and [VER-002], and the test of design decision
  7. Check that the test passes, and that it fails when a new exported identifier has no entry.

## 6. CI

- [ ] 6.1 Add `.github/workflows/build.yml`. It runs `go vet` and `go test ./...` on Go 1.26 and Go 1.27 with the
  archive in the CI cache. It runs `go run ./internal/cmd/gen -check` on the Go of `mise.toml`. Check the file with
  `actionlint`, and check that the run on the pull request passes.

[PIN-001]: specs/spec-pin/spec.md#requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
[PIN-002]: specs/spec-pin/spec.md#requirement-pin-002-the-binding-reads-a-file-of-the-archive-only-from-checked-archive-bytes
[GEN-001]: specs/model-generation/spec.md#requirement-gen-001-each-manifest-entry-gives-one-exported-go-type-with-its-canonical-name
[GEN-006]: specs/model-generation/spec.md#requirement-gen-006-datetime-and-number-fields-can-hold-each-value-as-text
[GEN-007]: specs/model-generation/spec.md#requirement-gen-007-the-generator-stops-on-an-invalid-naming-manifest-and-writes-nothing
[GEN-012]: specs/model-generation/spec.md#requirement-gen-012-the-generator-stops-when-the-schema-does-not-match-the-manifest
[GEN-008]: specs/model-generation/spec.md#requirement-gen-008-a-manifest-string-goes-into-the-code-only-as-a-name-or-an-escaped-literal
[GEN-009]: specs/model-generation/spec.md#requirement-gen-009-the-committed-generated-code-equals-the-generator-output
[GEN-010]: specs/model-generation/spec.md#requirement-gen-010-the-package-exports-the-oscal-release
[GEN-011]: specs/model-generation/spec.md#requirement-gen-011-go-names-of-properties-and-enum-values-follow-one-fixed-rule
[SRF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-003-a-binding-records-the-requirement-that-covers-each-public-operation
[SRF-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-004-contract-identifiers-in-a-traceability-record-resolve-in-the-requirement-index
[SRF-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-007-the-store-publishes-a-json-schema-for-the-traceability-record
[VER-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-002-a-binding-is-generated-from-exactly-one-active-oscal-release
