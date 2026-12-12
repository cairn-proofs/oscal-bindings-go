# Tasks

## 1. The building blocks ([PRR-002], [PRR-026], [ERR-016], [PRO-003])

- [x] 1.1 Move `internal/conformance/canonical.go` and its tests to the new package
  `internal/canonical`, with the exported names `JSON` and `NormalizeDateTime`, as design decision
  9 states. `internal/conformance` calls them. The package comment states that the package has no
  reference to `oscal/v1`. Check with `go test ./internal/canonical ./internal/conformance`, which
  must pass with no change to an expected value of a moved test.
- [x] 1.2 Add `Tree(v jsontree.Value) ([]byte, error)` to `internal/canonical`, as design decision 9
  states. Add the test of design decision 14, item 1, and a test for a number with no IEEE 754
  double. Check with `go test ./internal/canonical`.
- [x] 1.3 Add `ResolvedCatalogNamespace` to `internal/uuid` with the value of
  `docs/resolved-catalog-uuid.md`, and a test that its `String()` is
  `97163b2a-fc30-5474-beff-01068438979c`. The test does not derive the namespace from the URL.
  Check with `go test ./internal/uuid`.
- [x] 1.4 Add `NewResolutionError` to `internal/oscalerr/new.go`, and add it to the table of
  `TestConstructorsGiveTheirCategory`. Check with `go test ./internal/oscalerr`.
- [x] 1.5 Add `IsDateTimeWithTimezone` to `internal/schemacheck`, as design decision 3 states, with
  the tests of design decision 14, item 3. Check with `go test ./internal/schemacheck`.

## 2. The steps of profile resolution ([PRR-001] to [PRR-050])

- [x] 2.1 Add the package `internal/profile` with the tree of design decision 4: `object`,
  `fromTree`, `toTree`, the methods, `clone` and `cloneExcept`. The package comment states that it
  has no reference to `oscal/v1` and reads a target only through `internal/reference`. Add tests for
  a round trip of a corpus document through `fromTree` and `toTree`, and for `setObjects` with an
  empty slice. Check with `go test ./internal/profile`.
- [x] 2.2 Add the index, the selection and the glob of design decision 6, items 1 and 2, and the
  three merges of items 3 to 5 ([PRR-005] to [PRR-017], [PRR-032], [PRR-033], [PRR-043],
  [PRR-044], [PRR-047]). Add the glob tests of design decision 14, item 2.1, and unit tests on JSON
  text for [PRR-009.02], [PRR-010.03], [PRR-011.03], [PRR-014.02], [PRR-014.06], [PRR-016.02] and
  [PRR-033.04]. Check with `go test ./internal/profile`.
- [x] 2.3 Add the modify phase of design decision 6, items 6 to 8 ([PRR-018] to [PRR-025],
  [PRR-034], [PRR-039], [PRR-045], [PRR-048], [PRR-049]). Add the tests of design decision 14,
  item 2.4, and unit tests for [PRR-019.02], [PRR-025.03], [PRR-048.01] and [PRR-049.01]. Check
  with `go test ./internal/profile`.
- [x] 2.4 Add the metadata, the back-matter and the pruning of design decision 7 ([PRR-027] to
  [PRR-030], [PRR-035] to [PRR-038], [PRR-041], [PRR-046], [PRR-050]). Add the tests of design
  decision 14, items 2.2 and 2.3, and unit tests for [PRR-029.03], [PRR-046.01] and [PRR-046.02].
  Check with `go test ./internal/profile`.
- [x] 2.5 Add `Resolve`, the chain and the import phase of design decision 5, and the assembly of
  design decision 8 ([PRR-001] to [PRR-004], [PRR-026], [PRR-031], [PRR-040], [PRR-042]), with the
  errors of design decision 10. Add the tests of design decision 14, items 2.5 to 2.7. The tests
  use a parse function that calls `jsontree.Parse` and `schemacheck.Check`, because `checkDocument`
  is in `oscal/v1`. Check with `go test ./internal/profile` and `go vet ./internal/profile`.

## 3. The public operation ([PRO-001] to [PRO-004])

- [x] 3.1 Add `oscal/v1/profile.go` with `ResolveProfile`, as design decision 2 states. Write its
  godoc: the steps, the empty base URI, the timestamp text, the categories of design decision 10,
  the limits of the parse of each target, the cost of design decision 11, the endless chain of
  risk 1, and safe use from several goroutines when the resolver is safe. Update the godoc of
  `ErrResolution` in `oscal/v1/errors.go`, as design decision 10 states. Run `go vet ./oscal/v1`.
- [x] 3.2 Add `oscal/v1/profile_test.go` (package `oscal`) with one test for each scenario of
  [PRO-001] to [PRO-004]. Check with `go test ./oscal/v1 -run ResolveProfile`.
- [x] 3.3 Add `ExampleResolveProfile` to `oscal/v1/example_test.go`, as design decision 14, item 7,
  states, with an `// Output:` line. Check with `go test ./oscal/v1 -run ExampleResolveProfile`.
- [x] 3.4 Update `docs/limits.md`: add `ResolveProfile` to the operations of `json-depth`, for the
  write and the read of the document and the read of each target. State that a target gets the JSON
  read and the schema check, so `constraint-work` and `constraint-failures` do not apply to it, that
  the error is the parse error of the target, and that the resolved catalog gets the schema check
  only. State that the operation has no limit on the number of imports or on the length of the
  chain, and that the caller caps the calls of the resolver. Update `README.md` (the
  sentence on `ErrResolution`, and a short section that shows `ResolveProfile` with a resolver) and
  `oscal/v1/doc.go` (an item for `ResolveProfile`). Check with
  `grep -nE "reports yet|reports it yet" README.md` and
  `grep -n "No operation of this package" oscal/v1/errors.go`. Each must print no line.

## 4. The conformance run ([CFR-001], [CFR-002])

- [x] 4.1 Extend `internal/conformance` as design decision 12, items 1 to 5, state. Add the unit
  tests of design decision 14, item 5. Check with `go test ./internal/conformance`.
- [x] 4.2 Add the body of `ResolveProfile` to the adapter in `oscal/v1/conformance_test.go`, as
  design decision 12 states. Remove the 102 ids of `resolve-profile/` from
  `oscal/v1/testdata/conformance-expected-failures.txt`, and change its header so that it names
  only `check-remote-constraints`. Check with `go test ./oscal/v1 -run TestConformance`, which must
  pass with no listed case that passes and no `resolve-profile` case that fails.

## 5. The record and the knowledge base

- [x] 5.1 Add the entry of design decision 13 to `openspec/traceability.json`, and set the status
  `implemented` for [PRR-001] to [PRR-050]. Check with
  `go test ./oscal/v1 -run TestTraceabilityRecord`.
- [x] 5.2 Update `.agents/summary/` (the interfaces, the components, the codebase info and the
  index) and the section "Binding notes" of `AGENTS.md`: code map item 1 for `ResolveProfile` in
  `oscal/v1/profile.go`, item 6 for the move of the canonical form, and new items for
  `internal/profile` and `internal/canonical`. Check with
  `grep -n "internal/profile\|internal/canonical" AGENTS.md`, which must print the new items.

## 6. The full checks

- [x] 6.1 Run `go vet ./...`, `go test ./...`, `go test -race ./internal/...`,
  `go run ./internal/cmd/gen -check` and `openspec validate --all --strict`. Each must pass.

## Workflow follow-up

- The archive step archives the change, then runs the pre-commit hook on the staged files.
- Close issue #29 when the pull request merges.
- Update the status of the parent issue #1 after the merge.

[CFR-001]: ../../specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[CFR-002]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[ERR-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-016-a-resolution-error-has-no-parent-category
[PRO-001]: specs/profile-operations/spec.md#requirement-pro-001-resolveprofile-resolves-a-profile-to-a-catalog
[PRO-003]: specs/profile-operations/spec.md#requirement-pro-003-the-timestamp-is-the-text-of-last-modified
[PRO-004]: specs/profile-operations/spec.md#requirement-pro-004-an-import-gives-the-error-of-resolveimport
[PRR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-001-resolve-a-profile-to-a-catalog
[PRR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-002-the-resolved-catalog-is-schema-valid
[PRR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-004-a-circular-import-is-a-resolution-error
[PRR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-005-include-all-includes-each-control-and-group
[PRR-009.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-00902-an-excluded-child-keeps-its-parent
[PRR-010.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-01003-an-ancestor-of-an-included-control
[PRR-011.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-01103-a-param-of-a-group
[PRR-014.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-01402-a-control-moves-up
[PRR-014.06]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-01406-a-subgroup-that-is-kept
[PRR-016.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-01602-a-selected-child-has-no-ancestor
[PRR-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-017-no-merge-directive-gives-keep-and-flat
[PRR-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-018-set-parameter-finds-its-target
[PRR-019.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-01902-a-prop-with-the-same-uuid
[PRR-025.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-02503-a-nested-control
[PRR-025]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-025-remove
[PRR-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-026-the-uuid-of-the-result
[PRR-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-027-the-oscal-version-of-the-result
[PRR-029.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-02903-a-resource-with-keep-always
[PRR-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-030-pruning
[PRR-031]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-031-cycle-identity
[PRR-032]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-032-a-custom-group-with-an-included-group
[PRR-033.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-03304-a-character-above-uffff
[PRR-033]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-033-the-order-of-insert-controls
[PRR-034]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-034-the-arrays-of-an-explicit-add
[PRR-035]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-035-the-source-profile-link-and-prop
[PRR-038]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-038-a-reference
[PRR-039]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-039-the-order-of-alters
[PRR-040]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-040-a-profile-that-the-chain-already-holds
[PRR-041]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-041-a-major-version-that-differs
[PRR-042]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-042-a-tracked-uri-of-the-chain
[PRR-043]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-043-a-control-that-no-import-included
[PRR-044]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-044-two-groups-with-one-id
[PRR-045]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-045-document-order
[PRR-046.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04601-two-unused-objects-that-reference-each-other
[PRR-046.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04602-a-param-that-a-custom-group-copies
[PRR-046]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-046-a-reference-that-counts
[PRR-047]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-047-a-selected-control-in-custom
[PRR-048.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04801-after-the-target
[PRR-048]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-048-an-explicit-add-before-or-after-the-target
[PRR-049.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#scenario-prr-04901-the-default-namespace
[PRR-049]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-049-the-criteria-of-a-remove
[PRR-050]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-050-the-objects-that-pruning-covers
