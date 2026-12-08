# Workflows

## Read and check a document (internal path used by the conformance adapter)

```mermaid
sequenceDiagram
    participant A as adapter.Parse (oscal/v1 test)
    participant J as jsontree.Parse
    participant S as schemacheck.Check
    participant L as jsonschema library
    A->>J: bytes
    J-->>A: tree, or parse error (first fault, maybe Limit json-depth)
    A->>S: tree
    S->>S: select the oneOf wrapper by root key
    S->>L: Validate(convert(tree))
    L-->>S: ValidationError tree
    S->>S: resolve locations on tree, one entry per fault, pre-order
    S-->>A: nil, or *oscalerr.Error with Entries
```

The parse path `parseDocument` in `oscal/v1/codec.go` runs these two steps and then decodes the tree with the generated
decoder. `UnmarshalJSON` of each document wrapper calls it.

## Generate the model types

```mermaid
sequenceDiagram
    participant C as go generate ./oscal/v1
    participant G as internal/cmd/gen
    participant SA as specartifact
    participant GN as internal/gen
    C->>G: run
    G->>SA: Pinned().Open()
    SA-->>G: fs.FS (hash checked)
    G->>GN: ReadInputs, Generate
    GN->>GN: CheckManifest (format, schema, names, release)
    GN->>GN: BuildModel (sites, fields, enums, unions)
    GN->>GN: Emit + go/format
    GN-->>G: source or error
    G->>G: write models_gen.go atomically (or compare with -check)
```

Run the generator with the Go release of `mise.toml`, because two Go releases can format code differently. Commit
`models_gen.go` with each change to the pin or the generator.

## Conformance run

```mermaid
flowchart TD
    start[TestConformance] --> load[LoadCorpus from archive into t.TempDir]
    load --> rec[ReadRecord testdata/conformance-expected-failures.txt]
    rec --> each[for each case: subtest named by id]
    each --> eval[Evaluate with adapter]
    eval --> st{status}
    st -->|yaml-*| skip[Skipped]
    st -->|passed and listed| fail1[run fails: remove from record]
    st -->|failed or not run and not listed| fail2[run fails]
    st -->|failed or not run and listed| xfail[skip as expected failure]
    st -->|passed and not listed| ok[pass]
    each --> stale[ids in record that are not cases fail the run]
```

When an operation gets an implementation:

1. Give the adapter method in `oscal/v1/conformance_test.go` a body that calls the public operation.
2. Run `go test ./oscal/v1 -run TestConformance`. Each listed case that now passes fails the run.
3. Remove those ids from `oscal/v1/testdata/conformance-expected-failures.txt`.
4. Add the new exported identifiers to `openspec/traceability.json`.

## Pin move

Follow the order in `DEVELOPING.md`, section "The spec pin":

1. Change `Version`, `SHA256` and `ArchiveURL` together in `internal/specpin/specpin.go`.
2. Copy `schemas/<release>/oscal_complete_schema.json` and `manifest/<release>/names.json` from the new archive into
   `internal/schemacheck/` without change.
3. Run `go test ./internal/schemacheck`, then regenerate the model and run all checks.
4. If the new release ships `templates/binding`, run its `bin/install.sh` (see AGENTS.md "Where a change goes").

## Change workflow

```mermaid
flowchart LR
    q{What changes?} -->|binding code or binding-local requirement| os[OpenSpec change in this repo]
    q -->|contract: store spec, corpus, manifest, a rule the binding cannot meet| si[Issue on the store tracker]
    q -->|binding-local op another binding needs| promo[Store issue for promotion]
    os --> checks[Manual checks before each commit]
    checks --> pr[PR. Archive the change in the same PR]
```

The archive commit also updates `openspec/spec-ids.yaml` (`next`, new prefixes, retired ids).

## CI (.github/workflows/build.yml)

1. Job `test`: `go vet ./...` and `go test ./...` on Go 1.26 and 1.27, with the archive cache.
2. Job `generated`: reads the Go version from `mise.toml` and runs `go run ./internal/cmd/gen -check`.
3. CI does not run `openspec validate` or the binding checker. The pre-commit hook runs them.
