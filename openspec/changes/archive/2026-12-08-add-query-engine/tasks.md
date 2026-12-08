# Tasks

## 1. The I-Regexp mapping ([IRX-001] to [IRX-005])

- [x] 1.1 Add `internal/iregexp` with `Compile(pattern string) (*regexp.Regexp, error)`, as design
  decision 6 states. The error type holds the byte offset. Check with unit tests for scenarios
  IRX-001.01 to IRX-001.03, IRX-002.01 to IRX-002.03, IRX-003.01, IRX-003.02, IRX-004.01 to
  IRX-004.04, IRX-005.01 to IRX-005.04. Add a test that `\p{X}` compiles for each
  category in the ABNF of RFC 9485. Add a test that `(a{100}){10}` compiles and `(a{100}){11}` gives
  an error, and a test that an error for a reversed range or a reversed count has an offset.
- [x] 1.2 Add a test for scenario IRX-005.05. It opens the pinned archive with
  `specartifact.Pinned`, reads `manifest/<release>/constraints.json`, and maps the `pattern` of
  each `matches` entry. Check that each pattern maps, and that the hash patterns accept 64 hex
  digits and reject 63.
- [x] 1.3 Add a section "I-Regexp" to `docs/regex.md`. State the checking implementation, the five
  rules of design decision 6, the limit of 1000 for a count, and the source of the Unicode tables.
  Add a test, in the style of `internal/schemacheck/regexdoc_test.go`, that fails when the
  document does not name the rules. Check with `go test ./internal/iregexp ./internal/schemacheck`.

## 2. The order of locations ([QRY-007])

- [x] 2.1 Add `ComparePaths` to `internal/query`, as design decision 5 states. Check with unit
  tests for scenarios QRY-007.01 to QRY-007.04, for the names `a` and `B`, for an empty path
  against a longer path, and for a panic when two segments at one position have different kinds.
  Add a test that sorts 1000 random locations of a generated tree, and checks that the result is
  the same for each input order.

## 3. The compiler ([QRY-001], [QRY-002], [QRY-003])

- [x] 3.1 Add the compiler of the segments and the selectors to `internal/query`: the type
  `Query`, the function `Compile`, the error type with the byte offset, and the decoder of the
  escapes of a quoted string. Check with unit tests for scenarios QRY-001.01 and QRY-001.02, for
  each escape of RFC 9535, for a pair of `\u` escapes, and for a lone surrogate.
- [x] 3.2 Add the compiler of the filter expressions: the existence test, the comparison, `match`,
  `!`, `&&`, `||` and parentheses, with the precedence of [QRY-002]. Check with unit tests for
  scenarios QRY-001.03 and QRY-002.01 to QRY-002.04, and for the nesting of a filter in a filter
  and an existence test with `*`.
- [x] 3.3 Add the tests of [QRY-003]. Check scenarios QRY-003.01 to QRY-003.03, and add a case
  for each construct that the manifest does not use: a union, a slice, a negative index, a
  shorthand, `!=`, `<`, a number, a boolean and a null literal, and each function of RFC 9535 but
  `match`. Check scenarios QRY-003.05 and QRY-003.06. Add scenario QRY-003.04: a test opens the
  pinned archive and reads each query string in these members of each entry of `constraints.json`:
  `context.document`, each list of `context.elements`, `target`, `key-fields[].target`, `test`,
  `remote.link` and `remote.target`. It compiles each distinct query. Check that the test finds 557
  distinct queries, so a walk that leaves out a member fails.
- [x] 3.4 Add `FuzzCompile`. Check that no text makes `Compile` panic, and that each query that
  compiles also selects from a small fixed tree with no panic. The seed corpus holds the distinct
  queries of the manifest and the texts of the unit tests.

## 4. The evaluator ([QRY-004], [QRY-005], [QRY-006], [QRY-008])

- [x] 4.1 Add `Select` to `internal/query` with the automaton of design decision 2, for the
  segments and the selectors, with no filter. Check with unit tests for scenarios QRY-004.01 to
  QRY-004.05, QRY-005.01 and QRY-005.02, and QRY-006.01. Sort each result with `ComparePaths`
  before the comparison. Check that a query that holds only name and index selectors does not
  enumerate the children of an array: a test selects `$[999999]` from an array of 1,000,000 items,
  and the count of children that the evaluator read is a small constant. Check scenarios QRY-004.11
  to QRY-004.13.
- [x] 4.2 Add the filters to the evaluator, as design decision 3 states. Check with unit tests for
  scenarios QRY-004.06 to QRY-004.10, and for a filter whose test is true for a node that is also
  the input of a descendant segment.
- [x] 4.3 Add the union of several texts in `Compile`. Check scenarios QRY-006.02 and QRY-006.03,
  and a test that the union of N queries gives the same nodes as the union of the results of the N
  queries run one by one.
- [x] 4.4 Add the test of scenario QRY-008.01: 300 nested members named `a`, six descendant
  segments, 295 nodes, and a limit of one second. Also check that the count of children that the
  evaluator read is at most the number of nodes times the number of segments. Add the same test
  with the tree of 1000 levels, which is the limit of [JTR-009]. Add a test for a filter with a
  nested filter and `*`, with the same count check.
- [x] 4.5 Add tests with the examples of RFC 9535 that the supported syntax can state: the
  bookstore document of section 1.5 and the queries of that section that use names, indexes,
  wildcards, descendant segments, existence tests and comparisons with a string. Write each query
  in the bracket form. Check that each result equals the nodes that the RFC lists, after sorting.
- [x] 4.6 Add a differential test. A reference evaluator in the test file selects segment by
  segment and removes duplicates by the text of the location. A seeded generator makes 2,000
  trees, and queries and unions of two or three queries, of the supported syntax. A union mixes a
query of names and indexes with a query that has a wildcard, a filter or a descendant segment. Check
  that the automaton and the reference give the same set of locations for each pair. The generator
  uses names from a small set, so that descendant segments often reach one node by several ways.
- [x] 4.7 Run each query of the manifest on the valid documents of the corpus in the pinned
  archive, and on the generated catalog. Check that no query panics, and that the union of all
  the queries of one entry selects the same locations as the union of its separate selections.

## 5. The benchmark ([QRY-008])

- [x] 5.1 Move `catalogDocument` and `writeGroup` from `internal/jsontree/bench_test.go` to the new
  package `internal/benchdoc`, with one exported function `Catalog(size int) []byte`. Change
  `internal/jsontree/bench_test.go` to call it. Before the move, save the output of the old
  function for 1.25 MB and 10 MB. After the move, check by hand that `Catalog` gives the same
  bytes, and keep no test for it. Check that `go test ./internal/jsontree` passes.
- [x] 5.2 Add `internal/query/bench_test.go`, as design decision 7 states. Run it with
  `go test -run '^$' -bench . ./internal/query`. It has the three steps of design decision 7, so
  it runs filters and `match()`. Set the budget constant to 10 times the measured time, rounded up
  to a whole second, and write the measured time in a comment next to it. Check that the benchmark
  fails when the budget is set to 1 ms, and passes with the real budget.
- [x] 5.3 Add the command of the benchmark and the meaning of its budget to `DEVELOPING.md`, in
  the section "Commands". Check that the command runs as written.

## 6. Specs, documents and checks

- [x] 6.1 Sync the deltas into `openspec/specs/query-engine/spec.md` and
  `openspec/specs/iregexp-mapping/spec.md`. In `openspec/spec-ids.yaml`, add the prefix `QRY` with
  the capability `query-engine` and `next: 9`, and the prefix `IRX` with the capability
  `iregexp-mapping` and `next: 6`. Check that `openspec validate --all --strict` passes.
- [x] 6.2 Change the section "Binding notes" of `AGENTS.md`: add `internal/query`,
  `internal/iregexp` and `internal/benchdoc` to the code map. Do not change the text above that
  section. Change `.agents/summary/components.md` and `.agents/summary/index.md` to list the three
  packages and the two specs. Check with `grep -rn "internal/query" AGENTS.md .agents/summary` that
  each file names the package.
- [x] 6.3 Run the checks of `AGENTS.md`: `go vet ./...`, `go test ./...`,
  `go run ./internal/cmd/gen -check` and the binding checker. Check that each passes, that
  `TestTraceabilityRecord` needs no new entry, and that the checker accepts the prefixes `QRY` and
  `IRX`.

## Workflow follow-up

- Close issue #9 with the pull request. Archive the change in that pull request.
- Issue #10 adds the constraint kinds. It calls `query.Compile`, `Query.Select`,
  `query.ComparePaths` and `iregexp.Compile`. It compares only locations of one document with
  `ComparePaths`. It sets the status of [CNS-006], [CNS-007], [CNS-010],
  [CNS-024] and [CNS-026] when it adds the public operation.

[CNS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-006-a-binding-evaluates-the-queries-of-the-manifest-as-rfc-9535-defines
[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[CNS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-010-a-matches-entry-checks-the-full-value-against-its-pattern
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order
[JTR-009]: ../../specs/json-tree/spec.md#requirement-jtr-009-nesting-over-1000-levels-is-a-parse-error-that-carries-the-limit-property
[IRX-001]: specs/iregexp-mapping/spec.md#requirement-irx-001-a-pattern-matches-only-the-full-string
[IRX-002]: specs/iregexp-mapping/spec.md#requirement-irx-002-the-dot-does-not-match-a-line-feed-or-a-carriage-return
[IRX-003]: specs/iregexp-mapping/spec.md#requirement-irx-003-the-characters--and--match-only-themselves
[IRX-004]: specs/iregexp-mapping/spec.md#requirement-irx-004-escapes-classes-and-categories-have-the-meaning-of-rfc-9485
[IRX-005]: specs/iregexp-mapping/spec.md#requirement-irx-005-a-text-that-is-not-an-i-regexp-gives-an-error
[QRY-001]: specs/query-engine/spec.md#requirement-qry-001-the-engine-compiles-the-segments-and-selectors-that-the-manifest-uses
[QRY-002]: specs/query-engine/spec.md#requirement-qry-002-the-engine-compiles-the-filter-expressions-that-the-manifest-uses
[QRY-003]: specs/query-engine/spec.md#requirement-qry-003-the-engine-gives-a-compile-error-for-other-text
[QRY-004]: specs/query-engine/spec.md#requirement-qry-004-a-query-selects-the-nodes-that-rfc-9535-defines
[QRY-005]: specs/query-engine/spec.md#requirement-qry-005-each-selected-node-carries-its-location
[QRY-006]: specs/query-engine/spec.md#requirement-qry-006-each-node-is-selected-once
[QRY-007]: specs/query-engine/spec.md#requirement-qry-007-one-function-orders-two-locations
[QRY-008]: specs/query-engine/spec.md#requirement-qry-008-the-work-of-a-query-is-linear-in-the-nodes-that-it-reaches
