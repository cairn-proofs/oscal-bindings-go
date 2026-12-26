# Codebase information

## Identity

1. Module: `github.com/cairn-proofs/oscal-bindings-go`. Remote: `https://github.com/cairn-proofs/oscal-bindings-go`.
2. Purpose: the Go binding of the OSCAL bindings contract. The contract lives in the spec store
   `cairn-proofs/oscal-bindings-specs`. This repository holds only Go code, binding-local specs, the traceability
   record and the record of expected conformance failures.
3. Pinned contract: spec artifact `0.14.0+oscal.1.2.3` (OSCAL release `1.2.3`). The pin is in
   `internal/specpin/specpin.go`. The member `pin` of `openspec/traceability.json` repeats the hash and the download URL
   of the archive. The repository holds no copy of the archive. The pre-commit hook reads the archive from the file of
   `OSCAL_SPECS_ARCHIVE`, which `mise run archive` writes. `DEVELOPING.md`, section "The spec pin", gives the pin-move
   steps.
4. State: early. The public package `oscal/v1` has the generated model types, the error
   model and the document operations: `Parse`, `ParseString`, `ParseFile`, the eight typed
   parsers, `Valid`, `Serialize`, `ElementTypes`, `ValidateElement`, the builders `NewHash`,
   `NewRlink` and `NewResource`, the facade operations `NewFacade`, `ParseFacade`,
   `ParseFacadeString` and `ParseFacadeFile`, the reference operations `Resolver`,
   `ResolveImport`, `ResolveDocumentLink`, `ResolveLink` and `CheckRemoteConstraints`, and
   profile resolution with `ResolveProfile`. The generated types read and write OSCAL JSON
   through `encoding/json`: `MarshalJSON` on each struct type and `UnmarshalJSON` on the eight
   document wrappers. The parse path checks the constraint manifest after the schema check.
   Each builder checks its result with the schema and the element constraints. The conformance
   run lists each case of an unimplemented operation in
   `oscal/v1/testdata/conformance-expected-failures.txt`.

## Languages and formats

| Language or format | Where | Notes |
|---|---|---|
| Go | all code | `go 1.26.0` in `go.mod`. CI tests Go 1.26 and 1.27. `mise.toml` pins Go 1.27.4 for the generator. |
| Markdown | `openspec/`, `docs/`, root docs | OpenSpec specs, design records, limits and regex notes. |
| JSON | `internal/schemacheck/*.json`, `openspec/traceability.json` | Three byte copies of contract files, and the traceability record. |
| YAML | `openspec/*.yaml`, `.github/workflows/build.yml`, `mise.toml` (TOML) | OpenSpec config, identifier ledger, CI. |
| Plain text | `oscal/v1/testdata/conformance-expected-failures.txt` | One corpus case id per line. |

No other language is in the repository. The binding offers YAML in the package `oscal/v1/yaml`, so the conformance
runner runs each `yaml-*` case and skips only a case with `"yaml": false`.

## Structure

```mermaid
graph TD
    root[oscal-bindings-go]
    root --> oscal[oscal/v1<br/>public package oscal]
    root --> internal[internal/]
    root --> openspec[openspec/<br/>binding specs, ledger, traceability]
    root --> docs[docs/<br/>limits.md, regex.md]
    root --> gh[.github/workflows/build.yml]

    internal --> cmd[cmd/]
    cmd --> cmdgen[gen<br/>writes models_gen.go<br/>and accessors_gen.go]
    cmd --> specfetch[specfetch<br/>fills the archive cache]
    internal --> gen[gen<br/>manifest checks, model, emitter]
    internal --> jsontree[jsontree<br/>JSON reader and tree]
    internal --> uri[uri<br/>RFC 3986 grammar and resolution]
    internal --> reference[reference<br/>reference resolution steps]
    internal --> profile[profile<br/>profile resolution]
    internal --> schemacheck[schemacheck<br/>schema check, failure entries]
    internal --> constraint[constraint<br/>constraint manifest evaluation]
    internal --> oscalerr[oscalerr<br/>error model]
    internal --> uuid[uuid<br/>UUID versions 4 and 5]
    internal --> conformance[conformance<br/>corpus runner]
    internal --> canonical[canonical<br/>canonical JSON form]
    internal --> profile[profile<br/>profile resolution]
    internal --> specartifact[specartifact<br/>hash-checked archive access]
    internal --> specpin[specpin<br/>the one pin]
```

## Technology stack

1. Go standard library for nearly everything, including the JSON reader (`internal/jsontree` is hand-written, not
   `encoding/json`).
2. `github.com/santhosh-tekuri/jsonschema/v6`: compiles the OSCAL JSON Schema and the naming-manifest schema.
3. `golang.org/x/text`: English message printer for validation messages of the schema library.
4. Tooling from `mise.toml`: Go, `actionlint`, and the OpenSpec CLI (`npm:@fission-ai/openspec`).
5. GitHub Actions for CI.

## Key facts an agent needs early

1. `oscal/v1/models_gen.go` and `oscal/v1/accessors_gen.go` are generated. Never edit them. Regenerate with `go generate ./oscal/v1` using
   the Go release of `mise.toml`, and check with `go run ./internal/cmd/gen -check`.
2. `internal/schemacheck/oscal_complete_schema.json`, `internal/schemacheck/names.json` and
   `internal/schemacheck/requirements.json` are byte copies of the pinned archive. A test fails if they differ from
   the archive.
3. Tests that need the archive download it on first use into the Go user cache directory, `oscal-bindings-go/`.
4. Comments and specs cite requirement ids in brackets. Store prefixes (`PRS`, `ERR`, `VER`, `SRF`, `NAM` and others)
   resolve in the pinned archive. Binding prefixes (`CFR`, `ERM`, `GEN`, `JTR`, `PIN`, `PRO`, `SCC`) resolve in
   `openspec/specs/`.
