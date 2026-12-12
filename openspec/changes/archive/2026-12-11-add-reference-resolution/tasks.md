# Tasks

## 1. The URI package ([REF-002], [REF-003])

- [x] 1.1 Move the grammar of `internal/schemacheck/uri.go` and its tests to the new package
  `internal/uri`, with the exported names `IsURI` and `IsReference`, as design decision 7 states.
  `internal/schemacheck/formats.go` calls them and keeps its own `isDigit`. The package comment
  states that the package has no reference to `oscal/v1`. Check with
  `go test ./internal/uri ./internal/schemacheck`, which must pass with no change to an expected
  value of a moved test.
- [x] 1.2 Add `Resolve(base, ref string) string` to `internal/uri`, as design decision 7, items 1
  to 4, state. Add the unit tests of design decision 14, item 1: the normal and the abnormal
  examples of RFC 3986, Section 5.4, with no fragment in the expected values, the scenarios
  REF-003.01 to REF-003.08 and REF-002.03, `Resolve("", abs)` with a fragment and dot segments,
  and the panic for a base that is not a URI and not empty, and for an empty base with a relative ref. Check with
  `go test ./internal/uri`.

## 2. The error constructors and the link targets ([ERR-014], [ERR-015], [REF-011])

- [x] 2.1 Add `NewReferenceError` and `NewIntegrityError` to `internal/oscalerr/new.go`, and add
  both to the tables of `TestConstructorsGiveTheirCategory`. Check with
  `go test ./internal/oscalerr`.
- [x] 2.2 Add `KeyTargets(root jsontree.Value, index string) []jsontree.Path` to
  `internal/constraint`, as design decision 6 states. Add a test on the input documents of the
  five `resolve-link` cases of the pinned corpus: the location of each case with an
  `expected-element` is in the result, and the location of each case with `access-error` is not.
  Check with `go test ./internal/constraint`.

## 3. The steps of the resolution ([REF-001] to [REF-016], [ROP-007], [ROP-008])

- [x] 3.1 Add the package `internal/reference` with the types `Fetch`, `Parse` and `Target`, the
  two tables of design decision 5, and the location check of design decision 3. The package
  comment states that it has no reference to `oscal/v1` and reads a target only through `Fetch`.
  Add the test of design decision 5 against the manifest of the pinned archive, and tests of the
  location check: `$.profile`, `$["profile"]`, a location with no node, and the import object in
  place of its `href`. Check with `go test ./internal/reference`.
- [x] 3.2 Add the media types (REF-014), the candidates for a binding without YAML (REF-006), the
  bytes of a `base64` object (REF-007), the hash check with the map of design decision 10 and
  `HashAlgorithms`, and the first-byte check (REF-009), as design decision 8, steps 8 to 11,
  states. Add the unit tests of design decision 14, item 2, for each of them, with the errors of
  design decision 9. Check with `go test ./internal/reference`.
- [x] 3.3 Add `Import`, `DocumentLink` and `Link`, which run the steps of design decision 8 with
  the fragment search and the map of REF-013. Add unit tests with trees from JSON text and a fake
  `Fetch` that records its requests: the scenarios REF-005.01 to REF-005.05, REF-013.01 to
  REF-013.04, REF-010.01 to REF-010.03, REF-016.05 for the order of the checks, and ROP-007.01.
  Check with `go test ./internal/reference`.

## 4. The public operations ([ROP-001] to [ROP-008])

- [x] 4.1 Add `oscal/v1/resolve.go` with `Resolver`, `ResolveImport`, `ResolveDocumentLink` and
  `ResolveLink`, as design decisions 2, 4 and 8 state. Write the godoc of each identifier: the
  form of a location with an example, the empty base URI, the categories of design decision 9,
  the limits of the parse of a target, the URI schemes (the caller's resolver decides, and the
  package offers no resolver), and safe use from several goroutines when the resolver is safe.
  Update the godoc of `ErrReference` and `ErrIntegrity` in `oscal/v1/errors.go`, as design
  decision 9 states. Run `go vet ./oscal/v1`.
- [x] 4.2 Add `oscal/v1/resolve_test.go` (package `oscal`) with one test for each scenario of
  ROP-001 to ROP-008, and the test of design decision 10 that `reference.HashAlgorithms` equals
  the eight constants of `HashAlgorithm`. Add
  tests for an absolute import `href`, document-link `href` and `rlink` `href` with no base URI, each
  with a fragment and dot segments, and a test with an invalid base URI and a document that
  `Serialize` rejects: the reference category, and no resolver call. Check with `go test ./oscal/v1 -run 'Resolve|Hash'`.
- [x] 4.3 Add `ExampleResolveImport` to `oscal/v1/example_test.go`, as design decision 14, item 7,
  states, with an `// Output:` line. Check with `go test ./oscal/v1 -run ExampleResolveImport`.

## 5. The conformance run ([CFR-001], [CFR-002])

- [x] 5.1 Extend `internal/conformance` as design decision 12, items 1 to 5, state: the case
  fields, `operationFields`, the type `Resolve`, the resolver from the table with the list of
  requests, the three `Adapter` methods and their checks. Give `fakeAdapter` the three methods,
  and add the unit tests of design decision 14, item 5. Check with
  `go test ./internal/conformance`.
- [x] 5.2 Add the bodies of `ResolveImport`, `ResolveDocumentLink` and `ResolveLink` to the
  adapter in `oscal/v1/conformance_test.go`, as design decision 12 states. Remove the 60 ids of
  `resolve-import/`, `resolve-link/` and `resolve-document-link/` from
  `oscal/v1/testdata/conformance-expected-failures.txt`, and change its header so that it names
  only `resolve-profile` and `check-remote-constraints`. Check with
  `go test ./oscal/v1 -run TestConformance`, which must pass with no listed case that passes, and
  with the 3 cases with `"yaml": true` skipped.

## 6. The record and the documents

- [x] 6.1 Add the four entries of design decision 13 to `openspec/traceability.json`. Set the
  status `implemented` for REF-001 to REF-011 and REF-013 to REF-016. Keep REF-012 at
  `not-implemented`. Check with `go test ./oscal/v1 -run TestTraceabilityRecord`.
- [x] 6.2 Update `docs/limits.md`: add `ResolveImport`, `ResolveDocumentLink` and `ResolveLink` to
  the operations of `json-depth`, for the write and the read of the document, and add
  `ResolveImport` and `ResolveDocumentLink` to `constraint-work` and `constraint-failures`, for
  the parse of each target. State that the error is the parse error of the target. Check that
  `Input size` also names the bytes that a resolver gives.
- [x] 6.3 Update `README.md` (the sentence on the last three categories names only
  `ErrResolution`, and a short section shows `ResolveImport` with a resolver), `oscal/v1/doc.go`
  (a new item for the resolve operations), `.agents/summary/` (the interfaces, the components, the
  codebase info and the index) and the section "Binding notes" of `AGENTS.md` (code map item 1,
  item 4 for the move of the URI grammar, and new items for `internal/uri` and
  `internal/reference`). Check with
  `grep -rn "last three yet\|reports them yet\|no operation to resolve a reference" README.md oscal .agents AGENTS.md`.
  The check passes when no line that it prints says that reference resolution is missing.

## 7. The full checks

- [x] 7.1 Run `go vet ./...`, `go test ./...`, `go test -race ./internal/...`,
  `go run ./internal/cmd/gen -check` and `openspec validate --all --strict`. Each must pass.
- [x] 7.2 Archive the change in this pull request. Add the prefix `ROP` for
  `reference-operations` with `next` 9 to `openspec/spec-ids.yaml`. Refresh the `badge` with the
  binding checker of the pinned archive and `--write`. Check with the pre-commit hook on the staged
  files.

## Workflow follow-up

- Close issue #28 when the pull request merges.
- Update the status of the parent issue #1 after the merge.

[CFR-001]: ../../specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[CFR-002]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[ERR-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-014-a-reference-error-has-no-parent-category
[ERR-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-015-an-integrity-error-has-no-parent-category
[REF-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-001-a-resolver-from-the-caller-reads-each-target
[REF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-002-the-caller-gives-the-base-uri-of-a-document
[REF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-003-an-href-resolves-against-the-base-uri
[REF-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-011-resolve-a-link-to-a-back-matter-resource
[REF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-016-resolve-a-document-link
[ROP-001]: specs/reference-operations/spec.md#requirement-rop-001-a-resolver-function-reads-each-target
[ROP-007]: specs/reference-operations/spec.md#requirement-rop-007-an-href-that-is-not-a-uri-reference-is-a-reference-error
[ROP-008]: specs/reference-operations/spec.md#requirement-rop-008-the-binding-checks-the-eight-algorithms-of-hashalgorithm
