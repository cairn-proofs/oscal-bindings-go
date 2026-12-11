# Tasks

## 1. The UUIDs ([BOP-003], [BOP-004])

- [x] 1.1 Add the package `internal/uuid` with `UUID`, `String`, `V5` and `V4`, as design
  decision 4 states. The package comment states that it has no reference to `oscal/v1`. Add the
  unit tests of design decision 10, item 1: the vector of RFC 9562, Appendix A.4, the two values
  of BMB-004.01 and BMB-004.03, and the version and variant bits of 1,000 values of `V4` with no
  two equal. Check with `go test ./internal/uuid`.

## 2. The shared check ([BOP-006], [BOP-007])

- [x] 2.1 Move the body of `ValidateElement` in `oscal/v1/element.go` into the unexported
  `validateElement`, which also returns the tree, as design decision 5 states. `ValidateElement`
  calls it and drops the tree. Check with `go test ./oscal/v1 -run 'Element|TestConformance'`,
  which must pass with no change to a test.

## 3. The builders ([BOP-001] to [BOP-007])

- [x] 3.1 Add `oscal/v1/backmatter.go` with the option types, the options, `NewHash`, `NewRlink`
  and `NewResource`, and the variable `resourceKeyNamespace`, as design decisions 1 to 3 and 6
  state. Write the godoc of each identifier: the default algorithm and the two forms of
  `WithAlgorithm`, the rules of step 2, the error categories, the panic of decision 5 as a defect,
  and for `WithKey` a link to `docs/back-matter-keys.md` of the contract store at the pinned tag.
  Run `go vet ./oscal/v1`.
- [x] 3.2 Add `oscal/v1/backmatter_test.go` (package `oscal`) with one test for each scenario of
  BOP-001 to BOP-007. For BOP-007.01, replace `constraintEvaluator` as `constraint_test.go` does.
  Add a test that `hash`, `back-matter-resource-rlink` and `back-matter-resource` are in
  `ElementTypes`. Check with `go test ./oscal/v1 -run 'Hash|Rlink|Resource|Builder'`.
- [x] 3.3 Add `ExampleNewResource` to `oscal/v1/example_test.go`, as design decision 10, item 3
  states, with an `// Output:` line that does not hold a random value. Check with
  `go test ./oscal/v1 -run ExampleNewResource`.
- [x] 3.4 Replace the bodies of `BuildHash`, `BuildRlink` and `BuildResource` of the adapter in
  `oscal/v1/conformance_test.go`, as design decision 8 states. Remove the 17 ids of `build-hash/`,
  `build-rlink/` and `build-resource/`, and the two header lines that name them, from
  `oscal/v1/testdata/conformance-expected-failures.txt`. Check with
  `go test ./oscal/v1 -run TestConformance`, which must pass with no case that is listed and
  passes.

## 4. The record and the documents

- [x] 4.1 Add the 15 entries of design decision 9 to `openspec/traceability.json`. Set the status
  `implemented` for BMB-001 to BMB-005. Check with `go test ./oscal/v1 -run TestTraceabilityRecord`.
- [x] 4.2 Update `docs/limits.md`: add `NewHash`, `NewRlink` and `NewResource` to the operations of
  `constraint-work` and `constraint-failures`. State for `constraint-work` that a builder gives an
  `ErrLimitExceeded` error, and for `constraint-failures` that a builder gives a builder error
  ([BOP-007]). Check that `json-depth` does not list the builders.
- [x] 4.3 Update `README.md` (remove item 1 of "Not yet available", and add a short section on
  the builders), `oscal/v1/doc.go` (a new item for the builders),
  `.agents/summary/` (the interfaces, the codebase info, the components and the index) and the
  section "Binding notes" of `AGENTS.md` (code map item 1, and a new item for `internal/uuid`).
  Check with `grep -rn "no builder\|builder operations of the contract have no\|builder operations have no\|back-matter builders" README.md oscal .agents AGENTS.md`.
  The check passes when no line that it prints says that a builder is missing.
- [x] 4.4 Run the full checks: `go vet ./...`, `go test ./...`, `go test -race ./internal/...`,
  `go run ./internal/cmd/gen -check` and `openspec validate --all --strict`.
- [x] 4.5 Archive the change in this pull request. Add the prefix `BOP` for `builder-operations`
  with `next` 8 to `openspec/spec-ids.yaml`. Refresh the `badge` with the binding checker of the
  pinned archive and `--write`. Check with the pre-commit hook on the staged files.

## Workflow follow-up

- Close issue #13 when the pull request merges.
- Update the status of the parent issue #1 after the merge.

[BOP-001]: specs/builder-operations/spec.md#requirement-bop-001-newhash-builds-a-hash
[BOP-003]: specs/builder-operations/spec.md#requirement-bop-003-newresource-builds-a-resource
[BOP-004]: specs/builder-operations/spec.md#requirement-bop-004-a-key-gives-a-uuid-version-5
[BOP-006]: specs/builder-operations/spec.md#requirement-bop-006-invalid-input-gives-a-builder-error
[BOP-007]: specs/builder-operations/spec.md#requirement-bop-007-the-limits-of-the-binding-apply-to-the-builders
