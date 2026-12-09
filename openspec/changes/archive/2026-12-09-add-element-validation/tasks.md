# Tasks

## 1. The registry and the schema check of an element ([SCC-006], [EOP-001])

- [x] 1.1 Add the reader of the types to `internal/schemacheck` as design decisions 2 and 3
  state: the table of the 244 types with the canonical name, the kind, the first site and the item
  type, `ElementTypes()` and `ElementInfo(name)`. Add a test that compares `ElementTypes()` with
  `expected/element-types.json` of the pinned archive, a test that checks that the list has 244
  sorted names, and a test that resolves each site of each type and compares the raw schemas of the
  types with more than one site. For an open enum, the test compares the holders and ignores their
  `title` and `description`, because the holder is the schema that the check uses. Check with
  `go test ./internal/schemacheck -run 'ElementTypes|Sites'`.
- [x] 1.2 Add `CheckElement(typeName string, element jsontree.Value) ([]oscalerr.Failure, error)` as
  design decisions 3 and 4 state. `load()` compiles the schema of each type, so the checker
  stays immutable. The check uses the holder for an open enum, gives one failure at `$[0]`
  for a value that is not an object when the site has no `type`, selects the wrapper by the
  root key for `oscal-document`, and gives the locations of the failures in the array
  `[element]`. A type that the table does not have is an error of the caller. Add a test
  that the schema of each of the 244 types compiles. Add a test that, for each of the 244
  types, a value of each JSON kind that the schema does not accept gives at least one
  failure at `$[0]` (scenarios SCC-007.01 to SCC-007.03). Add one test for each of the
  scenarios SCC-006.01 to SCC-006.07. Add a positive test: the corpus elements, each
  valid document of the corpus as its `-document` type and as `oscal-document`, its body as the
  body type (`catalog`, `profile` and so on), and the elements of the NIST catalog that a list of
  key names selects (`control`, `part`, `property`, `link`, `metadata`, `back-matter` and the
  like) pass the check. The test
  prints the types that it does not cover, and it makes no claim of a positive check for
  each type. Measure the time of `load()` before and after, and report the two numbers in
  the commit message. Check with `go test ./internal/schemacheck -run Element`.

## 2. The element context queries ([CEV-010], [CEV-011], [CEV-012])

- [x] 2.1 Read `context.elements` in `internal/constraint/manifest.go` into `Entry.ElementTexts`.
  Add the function that builds and caches the entries of one type as design decision 5 states. It
  leaves out `index` entries, `index-has-key` entries and entries with no query for the type. Add
  a test that counts the entries for the types `hash`, `property` and `catalog`, and a test that the
  start of the package still does not compile the element queries. Check with
  `go test ./internal/constraint -run ElementEntries`.
- [x] 2.2 Add `RunWith(ev, entries, root, failures)` and `CheckElement(ev Evaluator, typeName
  string, element jsontree.Value)` as design decision 5 states. `CheckElement` runs on
  `jsontree.Array{element}` with the entries of 2.1. Add unit tests for the scenarios
  CEV-010.01 to CEV-010.04, and for an element whose entry has no `id`. Check with `go test
  ./internal/constraint -run Element`.
- [x] 2.3 Add `CheckList(ev Evaluator, itemType string, items jsontree.Array)` as design decision 6
  states. It evaluates each item on its own array, rewrites the location, and gives each
  item the failure budget that is left. Add unit tests for the scenarios CEV-011.01 to
  CEV-011.03, CEV-012.02, CEV-012.04 and CEV-012.05, and one for a list of 2,000 items that
  checks the time against the time of the same nodes in one document. Check with `go test
  ./internal/constraint -run List`.
- [x] 2.4 Add tests for the scenarios CEV-012.01 and CEV-012.03 with a `control` element. Add a
  differential test on the 239 `parse` cases of the corpus that have `expected-constraints`: the
  element path for the type `oscal-document` gives the failures of the document path, without the
  failures of `index` entries and `index-has-key` entries, and with the location `$[0]` in front
  of the root key. This test reads the element queries of the manifest, which no other test of this
  group reads on a large body of input. Check with
  `go test ./internal/constraint -run 'Limit|Differential'`.

## 3. The public operations ([EOP-001] to [EOP-005])

- [x] 3.1 Add `oscal/v1/element.go` with `ElementResult`, `ElementTypes` and `ValidateElement` as
  design decisions 1 and 7 state. Map the depth error of `jsontree.Parse` and `ErrWorkLimit`
  to `oscalerr.NewLimitExceeded`. Pass the variable `constraintEvaluator` to the functions
  of group 2. Write the godoc of each identifier, with the limits and the locations. Run `go
  vet ./oscal/v1`.
- [x] 3.2 Add `oscal/v1/element_test.go` with one test for each scenario of EOP-001 to EOP-005,
  using the evaluator replacement of `constraint_test.go` for the scenario EOP-005.02, and the named
  scenarios of the contract that the corpus does not cover: ELV-004.01, ELV-004.02, ELV-004.03,
  PRS-009.03 and PRS-017.08.
  Check with `go test ./oscal/v1 -run 'Element'`.
- [x] 3.3 Replace the bodies of `ValidateElement` and `ElementTypes` of the adapter in
  `oscal/v1/conformance_test.go`. The adapter calls the public API only. Remove the 15 case ids of
  `element/` and `element-types/` and the part of the header comment that names them from
  `oscal/v1/testdata/conformance-expected-failures.txt`. Check with `go test ./oscal/v1 -run
  TestConformance`, which must pass with no case that is listed and passes.

## 4. The record, the documents and the archive

- [x] 4.1 Add the entries of `ElementTypes`, `ValidateElement` and `ElementResult` to
  `openspec/traceability.json` as design decision 9 states. Set the status `implemented` for
  ELV-001 to ELV-006, CNS-007, CNS-018, CNS-023 and CNS-024. Check with `go test ./oscal/v1 -run
  TestTraceabilityRecord`.
- [x] 4.2 Update `docs/limits.md`: add `ValidateElement` to the operations of `json-depth`,
  `constraint-work` and `constraint-failures`, and state the form of each limit for an
  element (decision 8). State the measure for a list: each item has its own budget of
  `constraint-work`, and `constraint-failures` counts the failures of all items. Update
  `README.md`, `oscal/v1/doc.go`, the package comment of `internal/constraint/manifest.go`,
  `.agents/summary/` (components, interfaces, workflows and the index) and the section "Binding
  notes" of `AGENTS.md`, items 1 and 12. No sentence may say that the package has no element
  operation, that the element operations are not available, or that `internal/constraint` uses the
  document context queries only. The sentence of `AGENTS.md` item 1 that the package has no
  public facade or builder stays, and it drops the words "element-validation". Check with
  `grep -rn "element operations are not available\|document context queries only\|element-validation or builder\|are not here" README.md oscal .agents AGENTS.md internal`.
  The check passes when no line that it prints says that an element operation is missing.
- [x] 4.3 Run the full checks: `go vet ./...`, `go test ./...`, `go test -race ./internal/... `,
  `go run ./internal/cmd/gen -check` and `openspec validate --all --strict`.
- [x] 4.4 Archive the change in this pull request. Update `openspec/spec-ids.yaml`: add the prefix
  `EOP` for `element-operations` with `next` 6, set `next` of `CEV` to 13 and `next` of `SCC` to
  8. Refresh the `badge` with the binding checker of the pinned archive and `--write`. Check with
  the pre-commit hook on the staged files.

## Workflow follow-up

- Close issue #11 when the pull request merges.
- Update the status of the parent issue #1 after the merge.

[SCC-006]: specs/schema-conformance/spec.md#requirement-scc-006-an-element-is-checked-against-the-schema-of-its-type
[EOP-001]: specs/element-operations/spec.md#requirement-eop-001-elementtypes-lists-the-element-types
[EOP-005]: specs/element-operations/spec.md#requirement-eop-005-the-limits-of-the-binding-apply-to-validateelement
[EOP-003]: specs/element-operations/spec.md#requirement-eop-003-validateelement-checks-one-element-from-json-bytes
[CEV-010]: specs/constraint-evaluation/spec.md#requirement-cev-010-the-evaluator-evaluates-the-element-context-queries-of-a-type
[CEV-011]: specs/constraint-evaluation/spec.md#requirement-cev-011-an-element-of-a-single-or-many-type-is-evaluated-item-by-item
[CEV-012]: specs/constraint-evaluation/spec.md#requirement-cev-012-the-limits-of-the-work-and-of-the-failures-apply-to-an-element
