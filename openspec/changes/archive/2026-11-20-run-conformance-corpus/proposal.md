# Proposal

## Why

Issue #3, a part of #1, adds a runner for the conformance corpus of the pinned spec artifact. The
corpus has 358 cases. Each later issue of #1 adds an operation, and the runner then shows which
cases that operation makes pass. Thus the runner comes before those operations.

## What Changes

1. `go test ./...` runs each case of `corpus/1.2.3/cases.json` from the checked archive as one Go
   subtest. The name of the subtest is the `id` of the case.
2. The runner calls the binding through an adapter interface. The interface has one method for each
   operation of the [corpus README](https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/corpus/1.2.3/README.md#operation-list)
   that does not start with `yaml-`. A method that has no implementation makes the case "not run",
   as the README states. A case is "not run", not "passed".
3. The runner skips each case of a `yaml-*` operation (28 cases), because this binding has no YAML
   operations.
4. A test helper makes the canonical form of
   [Canonical JSON for conformance comparison](https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/docs/canonical-json.md).
   Tests check the helper against the examples of that document.
5. For each case with `expected-category`, the runner tests the category tree of [ERR-009] with
   `errors.Is`.
6. A file in this repository holds the expected conformance failures of the binding, as [VER-007]
   requires. A listed case that passes fails the run. A listed `id` that is not in the corpus fails
   the run.
7. The file lists each of the 330 cases that are not `yaml-*`, because no operation has an
   implementation yet. The run passes.

This change adds no public operation.

## Capabilities

### New Capabilities

- `conformance-run`: how `go test` runs the corpus of the pinned archive, and how the record of
  expected conformance failures decides the result of the run.

### Modified Capabilities

None.

## Impact

1. A new internal package `internal/conformance` holds the runner, the adapter interface, the
   category tree check and the canonical-form helper.
2. A new test in `oscal/v1` runs the corpus through an adapter of the package.
3. A new file holds the expected failures.
4. A new prefix `CFR` in `openspec/spec-ids.yaml`.
5. `openspec/traceability.json` does not change, because the change adds no exported name to
   `oscal/v1`.
6. No new dependency.
7. The tests need the pinned archive. As for the generator tests, the first run downloads it.

[ERR-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-009-error-categories-form-a-tree
[VER-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-007-each-binding-keeps-its-own-expected-conformance-failures
