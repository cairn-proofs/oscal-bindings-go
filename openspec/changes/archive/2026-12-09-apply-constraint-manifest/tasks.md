# Tasks

## 0. The keyed selection of `internal/query` ([QRY-009], [QRY-010], [QRY-011])

- [x] 0.1 Add `Table`, `Key`, `Ref`, `(*Table).Intern`, `(*Table).Path`, `(*Table).Compare`,
  `(*Table).Reads` and the method `SelectKeys` of `Query` as design decision 9 states. `Select`
  and its callers do not change. Write the keyed run as a second mode of the evaluator in
  `internal/query/eval.go`, so that the two modes share the walk. In the keyed mode, the evaluator
  keeps a stack of keys and copies no path. Add the run from a start node. Run
  `go vet ./internal/query`.
- [x] 0.2 Add tests for scenarios QRY-009.01 to QRY-009.03, QRY-010.01 to QRY-010.03 and
  QRY-011.01 to QRY-011.02. Add a differential test: for each query of the manifest (the helper
  of `manifest_test.go`) and the generated catalog of `internal/benchdoc`, the locations that the
  keyed run gives equal the locations that `Select` gives. Check with
  `go test ./internal/query -run 'Keys|Compare'`.
- [x] 0.3 Run `go test ./internal/query` and the benchmarks of that package. The time of `Select`
  must not change beyond the noise of the run.

## 1. The copy of the manifest and the entries ([CEV-001], [CEV-003])

- [x] 1.1 Add `internal/constraint/constraints.json` as a byte copy of
  `manifest/1.2.3/constraints.json` of the pinned archive. Embed it with `go:embed`. Add a test
  that opens the archive with `specartifact.Pinned` and compares the bytes, as
  `TestCopiesHaveTheBytesOfTheArchive` does in `internal/schemacheck`. Add a test of the compare
  function with one changed byte. Check scenarios CEV-001.01 and CEV-001.02 with
  `go test ./internal/constraint -run Copy`.
- [x] 1.2 Add the type `Entry` and the function `Entries()` as design decision 1 states. `Entries`
  reads the copy, builds each entry, compiles the queries with `query.Compile`, and compiles each
  `matches` pattern with `iregexp.Compile`. It gives no context query to an entry with an empty
  list of document context queries. It panics for a kind that it does not know. Add a test
  that checks the number of entries of each kind (194, 47, 24, 22, 20, 7 and 5), the nine entries
  with no `id`, the one entry with no document context query, and the two entries with `partial`
  true (one `index` entry and one `index-has-key` entry). Check that `Entries()` does not panic.
  Check with `go test ./internal/constraint -run Entries`.

## 2. The steps of the specification ([CNS-007], [CNS-012], [CNS-024])

- [x] 2.1 Add `contextNodes`, `targetNodes` and the set of seen node keys as design decision 2
  states. A list of document context queries that is empty gives no node. Add unit tests for the
  location of a target node of a context node ([CNS-024.01]), for two context nodes that select one
  target node, and for an empty list of context queries ([CEV-003.03]). Check with
  `go test ./internal/constraint -run Nodes`.
- [x] 2.2 Add the key of a node as design decision 4 states: the values of the key fields, the
  prefix, null for no value, no key when all values are null, one key for each combination of
  values, and a text that no other list gives. Add unit tests for scenarios CNS-012.01 and
  CNS-012.02, for a key field that selects a node with no string, for a prefix that the value does
  not have, and for two lists that a naive join would give the same text. Check with `go test
  ./internal/constraint -run Key`.

## 3. The six groups of kinds ([CNS-008] to [CNS-016], [CNS-025], [CEV-003])

- [x] 3.1 Add the `allowed-values` group. Add unit tests for scenarios CNS-008.01, CNS-008.02,
  CNS-025.01, CEV-003.01 and CEV-003.02, for a node that holds no string, and for one node that
  two context nodes select. Check with `go test ./internal/constraint -run Allowed`.
- [x] 3.2 Add the `has-cardinality` group. Add unit tests for scenario CNS-011.01, for a count
  above the maximum, for an entry that omits one bound, and for the location of the failure at the
  context node. Check with `go test ./internal/constraint -run Cardinality`.
- [x] 3.3 Add the `matches` group and the `expect` group. Add unit tests for scenarios CNS-010.01
  and CNS-016.01, for a target node that holds a number, a boolean, `null`, an array or an object,
  and for a pattern that matches only a part of the string. Check with
  `go test ./internal/constraint -run 'Matches|Expect'`.
- [x] 3.4 Add the `is-unique` group. Add unit tests for scenario CNS-013.01, for a node with no key,
  and for the order of three nodes of one key in a different order in the document and in
  `ComparePaths`. Check with `go test ./internal/constraint -run Unique`.
- [x] 3.5 Add the `index` and `index-has-key` group. Add unit tests for scenarios CNS-014.01,
  CNS-014.03, CNS-014.04, CNS-015.01 and CNS-015.02, for the index of a name with a node that two
  contexts select, and for an `index-has-key` entry with two keys. Check with
  `go test ./internal/constraint -run 'Index|HasKey'`.

## 4. The evaluator ([CEV-002], [CEV-003], [CEV-004], [CEV-006], [CEV-007], [CEV-008], [CNS-017])

- [x] 4.1 Add `Evaluator`, `Failure`, `Limits`, `Result`, `Run`, `ErrWorkLimit` and `Default` as
  design decisions 1, 10 and 11 state. `Default.Check` calls the six groups, joins the
  lists, removes a failure with the same entry, location and key as an earlier failure, and sorts
  the result by location and by entry order. A failure of an entry with no `id` is not in the
  result. Add unit tests for scenarios CEV-003.03, CEV-004.01 and CEV-004.02, and a test with two
  entries that have the same `id` and fail at one location (CEV-005.05). Check with
  `go test ./internal/constraint -run Check`.
- [x] 4.2 Add one test for each rule of [CNS-017]: the location of a failure for a target node and
  for the context node of a `has-cardinality` entry, at most one failure for one location and one
  key, and scenarios CNS-017.01, CNS-017.02 and CNS-017.03. Check with
  `go test ./internal/constraint -run Cns017`.
- [x] 4.3 Add a test with a catalog that has controls nested to depth four, each with a part that
  breaks `oscal-control-part-name` and `oscal-control-statement-part-name`. Check that each part
  gives one failure for each entry, and no more. Check with
  `go test ./internal/constraint -run Nested`.
- [x] 4.4 Add the tests of scenarios CEV-006.01, CEV-006.02 and CEV-006.03. The first has 100,000
  parties with one `uuid`, and it calls `Default.Check` with `Limits{Work: math.MaxInt64,
  Failures: 200_000}`. The second has 80 nested controls and 2,000 parts in the innermost control,
  each part with a `name` and a `prose` member. The third has 490 nested groups and 50,000
  properties in the innermost group. The second and the third sample `runtime.MemStats.HeapInuse`
  every 10 ms while `Check` runs. Each test has a limit of 10 seconds. Check with
  `go test ./internal/constraint -run 'Many|Nested'`.
- [x] 4.5 Add `BenchmarkCheck` to `internal/constraint`. It runs `Default.Check` on
  `benchdoc.Catalog(10_000_000)` with the budget of 30 seconds and a copy of the helper of
  `internal/query/bench_test.go`, which is in a test file of another package. Run
  `go test -run '^$' -bench . ./internal/constraint`. The generated catalog fails some constraints,
  so the benchmark times the path with failures. Check that it passes, and write the measured time
  in the comment of the constant. If it fails, add the memoization of design Risk 2 and run it
  again. Add `BenchmarkNested` with the document of scenario CEV-007.02. Give it the budget of 10
  seconds, and write its measured time in the comment of the constant.

- [x] 4.6 Add the work limit of design decision 10: the constants for the weight of 32 and the
  limit of 2,000 units for each node, the count of the selections in `Default.Check`, and the
  check after each run of a query. Add the entry `constraint-work` to `docs/limits.md` with its
  name, value, measure and operations, and a test that reads the file, as
  `internal/jsontree/limits_test.go` does. Add tests of scenarios CEV-007.01 and CEV-007.02 at
  the level of `Run`, with a peak heap sample for the second. The first uses
  `benchdoc.Catalog(10_000_000)`. It fails the schema check, so the test calls `Run`, not
  `Parse`. Check with
  `go test ./internal/constraint -run 'Limit|Work'`.
- [x] 4.7 Measure the work again. For each document of the table in design decision 10, write the
  count of units, the work for each node and the time in a comment next to the constants. If the
  catalog of 10 MB has more than 1,000 units for each node, or if the time for each unit is over
  50 nanoseconds, stop and ask the owner of this repository. The owner chose the limit of 2,000
  units for each node on the basis of the table of design decision 10.

- [x] 4.8 Add the failure limit of design decision 11. Each group returns short records, and
  `Default.Check` removes the duplicates, sorts the records with `Table.Compare`, builds the
  locations of the first 1,000 and sets `Result.Incomplete`. Add the entry `constraint-failures`
  to `docs/limits.md` with its name, value, measure and operations, and extend the test that reads
  the file. Add tests of scenarios CEV-008.01 and CEV-008.02 at the level of `Run`, and of
  scenario CEV-008.03 at the level of `Default.Check` with no work limit, because that document
  has 2,064 units for each node and `Run` stops it at the work limit of [CEV-007].
  The first test checks the 1,000 entries in order, and not by `id`, because other entries also
  fail. The third samples `runtime.MemStats.HeapInuse` every 10 ms. If its peak heap is over
  300 MB, or its time is over 30 seconds, stop and ask the owner of this repository. Check with
  `go test ./internal/constraint -run 'Failure|Cev008'`.
- [x] 4.9 Add the section "Input size" to `docs/limits.md`. It says that the binding sets no limit
  on the bytes of the input, that the caller sets it (design decision 12), and how to do so for
  `Parse`, `ParseString`, `ParseFile`, the typed parsers and a document wrapper that `encoding/json`
  fills. It gives the measured cost for each byte of input of the constraint check, from task 4.7.
  It states the three costs of the schema check for adversarial input that design decision 12, item
  5 lists, as facts of the current code, and it names issue [#34]. The note is not a limit, so
  [PRS-010.04] does not apply to it.

## 5. The parse path ([CEV-005], [CEV-007], [CEV-008], [JCD-001], [CEV-002])

- [x] 5.1 Change `checkDocument` in `oscal/v1/codec.go` as design decision 5 states. Hold the
  evaluator in an unexported variable of the package `oscal`, so that a test can replace it. Add
  `entriesOf`, and the mapping of `ErrWorkLimit` and `Result.Incomplete` to
  `oscalerr.NewParseLimitError`.  Update the
  comments of `checkDocument`, `Parse` and `Valid` in `oscal/v1/codec.go` and `oscal/v1/parse.go`,
  the comment of `adapter.Parse` in `oscal/v1/conformance_test.go` (a comment only, no code), the
  package documentation in `oscal/v1/doc.go` (two places), and the status paragraph of
  `README.md`, and item 1 of "Not yet available" in `README.md` so that it names only the element
  part: remove each sentence that says the parse path does not evaluate the manifest. Check with
  `go build ./...` and with
  `grep -rn "not evaluate the constraint\|accept a document that fails" README.md oscal/v1`, which
  gives no line.
- [x] 5.2 Add tests in `oscal/v1`. They check scenarios CEV-002.01 (a fake evaluator), CEV-005.01,
  CEV-005.02, CEV-005.03, CEV-005.04, CEV-007.02, CEV-007.03, CEV-008.01, CEV-008.02, JCD-001.03 and
  JCD-001.04. They also check that
  `ParseCatalog`, `ParseFile` and `Valid` give the same verdict as `Parse` for a document that fails
  a constraint. Add a test that no `parse` case of the corpus gives an error with a limit, because
  the conformance runner skips the comparison of the entries for an error with a limit. Check with
  `go test ./oscal/v1 -run 'Constraint|Codec'`.

## 6. The conformance run ([CFR-002])

- [x] 6.1 Remove the 239 `parse/` ids and the comment about them from
  `oscal/v1/testdata/conformance-expected-failures.txt`. Check with `go test ./oscal/v1 -run
  TestConformance` that the run passes, that no listed case passes, and that no `parse/` id is
  listed. Check that the ids `element/mapping-collection-mappings-list`,
  `element/hash-wrong-length`, `build-hash/wrong-length`, `build-resource/duplicate-rlink-href` and
  each id with the prefix `check-remote-constraints/` stay listed.

## 7. The record and the documents

- [x] 7.1 In `openspec/traceability.json`, set the status `implemented` for [CNS-006], [CNS-008],
  [CNS-010] to [CNS-017], [CNS-025] and [CNS-026]. Run the binding checker with `--write` to refresh
  `badge`. Check that `go test ./oscal/v1 -run TestTraceabilityRecord` passes and that the checker
  accepts the record.
- [x] 7.2 In `DEVELOPING.md`, add the copy of `manifest/<release>/constraints.json` to
  `internal/constraint/` to the steps of the pin move, add the benchmark of `internal/constraint` to
  the commands, and add the test name to step 5. Check that each command in the text runs as
  written.
- [x] 7.3 In the section "Binding notes" of `AGENTS.md`, add `internal/constraint` to the code map,
  add the keyed selection to the entry of `internal/query`, and add its copy to the gotcha about
  files that nobody edits. Do not change the text above that section. Change
  `.agents/summary/components.md`, `.agents/summary/index.md`,
  `.agents/summary/architecture.md` and `.agents/summary/workflows.md` so that they list the
  package and the new step of the parse path.
  Remove the sentences that say the binding does not evaluate constraints from
  `.agents/summary/interfaces.md`, `.agents/summary/codebase_info.md` and
  `.agents/summary/data_models.md`. Check with
  `grep -rn "internal/constraint" AGENTS.md .agents/summary` that each of the five files that it
  lists names the package. Check with
  `grep -rn "not evaluate" AGENTS.md README.md oscal .agents/summary` that no line says the parse
  path skips the manifest.
- [x] 7.4 Run the checks of `AGENTS.md`: `go vet ./...`, `go test ./...`,
  `go run ./internal/cmd/gen -check` and `openspec validate --all --strict`. Check that each
  passes.

## Workflow follow-up

- Close issue #10 with the pull request. Archive the change in that pull request. The pull
  request text says that the change passes the 239 `parse` cases, and that the element rules of
  [CNS-018] and [CNS-023] and the four other cases move to issues #11 and #13.
- In the archive commit, add the prefix `CEV` with the capability `constraint-evaluation` and
  `next: 9` to `openspec/spec-ids.yaml`, and change the ledger of `QRY` to `next: 12`. Run the
  binding checker.
- Issue #11 sets the status of [CNS-007], [CNS-018], [CNS-023] and [CNS-024] when it adds the
  element operation. Issue #13 and issue #30 pass the other cases that have `expected-constraints`.
- Issue #16 can replace one of the six groups of design decision 2 with a verified function.

[CNS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-006-a-binding-evaluates-the-queries-of-the-manifest-as-rfc-9535-defines
[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[CNS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-008-an-allowed-values-entry-checks-the-value-against-its-applicable-set
[CNS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-010-a-matches-entry-checks-the-full-value-against-its-pattern
[CNS-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-011-a-has-cardinality-entry-counts-the-target-nodes-of-each-context-node
[CNS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-012-a-key-is-the-list-of-the-values-of-the-key-fields
[CNS-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-013-an-is-unique-entry-fails-for-target-nodes-with-the-same-key
[CNS-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-014-an-index-holds-the-keys-of-each-index-entry-with-the-same-name
[CNS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-015-an-index-has-key-entry-fails-for-a-key-that-is-not-in-the-index
[CNS-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-016-an-expect-entry-fails-for-a-target-node-that-its-test-does-not-select
[CNS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-017-a-document-meets-the-manifest-when-no-entry-fails-for-it
[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[CNS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-023-the-element-queries-of-a-single-or-many-type-are-those-of-its-item-type
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-024.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-025]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-025-an-allowed-values-entry-compares-values-character-for-character
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order
[CFR-002]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[JCD-001]: ../../specs/json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[CEV-001]: specs/constraint-evaluation/spec.md#requirement-cev-001-the-evaluated-manifest-is-the-one-of-the-pinned-archive
[CEV-002]: specs/constraint-evaluation/spec.md#requirement-cev-002-one-interface-evaluates-the-entries-on-a-tree
[CEV-003]: specs/constraint-evaluation/spec.md#requirement-cev-003-an-entry-with-no-id-or-no-context-node-gives-no-failure
[CEV-003.03]: specs/constraint-evaluation/spec.md#requirement-cev-003-an-entry-with-no-id-or-no-context-node-gives-no-failure
[CEV-004]: specs/constraint-evaluation/spec.md#requirement-cev-004-the-failures-are-in-the-order-of-their-locations
[CEV-005]: specs/constraint-evaluation/spec.md#requirement-cev-005-a-failure-is-an-entry-of-the-parse-error
[CEV-008]: specs/constraint-evaluation/spec.md#requirement-cev-008-a-parse-error-carries-at-most-1000-entries
[CEV-007]: specs/constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[CEV-006]: specs/constraint-evaluation/spec.md#requirement-cev-006-the-work-of-an-evaluation-does-not-compare-each-node-with-each-other-node
[QRY-009]: specs/query-engine/spec.md#requirement-qry-009-a-query-can-select-nodes-as-keys-of-a-location-table
[QRY-010]: specs/query-engine/spec.md#requirement-qry-010-a-keyed-run-can-start-at-a-node-that-has-a-key
[QRY-011]: specs/query-engine/spec.md#requirement-qry-011-the-table-compares-two-keys-as-the-function-of-qry-007-compares-locations
[PRS-010.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[#34]: https://github.com/cairn-proofs/oscal-bindings-go/issues/34
