# Tasks

## 1. Two generated files

- [x] 1.1 Change `Generate` in `internal/gen` to return the bytes of `models_gen.go` and of
      `accessors_gen.go`. The second file has the license header, the generated-code notice and
      the package clause, and no getter yet. Verify that `go test ./internal/gen` passes.
- [x] 1.2 Change `internal/cmd/gen` to write both files, and with `-check` to compare both files
      and name each file that differs. Verify that `go generate ./oscal/v1` writes both files and
      that `go run ./internal/cmd/gen -check` passes, then fails and names `accessors_gen.go`
      after a hand edit of that file.
- [x] 1.3 Extend `TestCommittedCodeEqualsGeneratorOutput` (MGN-009.01) and the header test of
      `internal/headers` to cover `accessors_gen.go`. Verify that both tests pass, and that each
      fails after a hand edit of the file.
- [x] 1.4 Name both generated files where a file names `models_gen.go` as the only one:
      `oscal/v1/doc.go` (package doc), `internal/cmd/gen/main.go` (command doc and error text),
      `NOTICE`, `DEVELOPING.md`, the comment in `.golangci.yml`, the gotcha list and the code map
      of `AGENTS.md` (outside the contract store markers), and `.agents/summary/`. Verify that
      `grep -rn models_gen.go . --exclude-dir=.git --exclude-dir=archive` shows no sentence that
      names one generated file where there are two.

## 2. Getters

- [x] 2.1 Add the getter emitter to `internal/gen` with the result rules of design decision 2, the
      nil receiver of decision 3, and the fixed `GetItems` and `GetSingle` of decision 4. Add
      `EmitAccessors` as decision 1 states. Verify that `go generate ./oscal/v1` writes
      `accessors_gen.go` and that `go build ./...` passes.
- [x] 2.2 Write the doc comments of design decision 5. Add a test that reads `accessors_gen.go`
      with `go/ast` and checks that each getter of an optional scalar or enum has the second
      sentence (MGN-015.01). Verify that the test passes.
- [x] 2.3 Add tests in `oscal/v1` for MGN-013.01, MGN-013.02 and MGN-014.01 to MGN-014.05, and
      tests for a required enum (`Hash.GetAlgorithm`) and the chain
      `GetMappings().GetItems()`. Add the `go/ast` test of design decision 2 in `internal/gen`,
      which checks that each field has one getter with the expected result type. Verify that
      `go test ./oscal/v1 ./internal/gen` passes.
- [x] 2.4 Add the name check of design decision 6 and a generator test for MGN-016.01 with a model
      that has the properties `title` and `get-title`. Verify that the test passes and that the
      generator reports `GetTitle` with its struct and writes nothing.

## 3. Docs and examples

- [x] 3.1 Add the section "Optional fields" to the package doc in `oscal/v1/doc.go`, as design
      decision 7 states. Verify that `go doc ./oscal/v1` shows the section.
- [x] 3.2 Add to `oscal/v1/example_test.go` an example of a getter chain, an example that reads
      the field `End` of a result to tell an open period, and an example of `new(expr)` for a
      write. Each example has an `// Output:` comment. Verify that `go test -run Example
      ./oscal/v1` passes.
- [x] 3.3 Add the getter chain and `new(expr)` to `README.md`. Verify that the code compiles by
      copying it into a scratch program outside the repository and running `go build`.
- [x] 3.4 Use `new(expr)` at `oscal/v1/resolve_test.go` (the `Title` of a resource) and at
      `oscal/v1/conformance_test.go` (the `Scheme` of a document id). Verify that
      `go test ./oscal/v1` passes.

## 4. Integration checks

- [x] 4.1 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and
      `mise run lint`. Verify that each passes.
- [x] 4.2 Run the pre-commit hook checks: the binding checker of the pinned archive and
      `openspec validate --all --strict`. Verify that both pass.
- [x] 4.3 Build and check the API reference with step 10 of the section on checks in
      `DEVELOPING.md`, because CI checks it only after a push to `main`. Verify that
      `check-api-reference.sh` passes.

## Workflow follow-up

- Sync the delta into `openspec/specs/model-generation/spec.md` and set `next` of `MGN` to 17 in
  `openspec/spec-ids.yaml` in the same commit.
- Archive the change after review.
