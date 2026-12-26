# Knowledge base index: oscal-bindings-go

## How to use this index

This is the main file to load into context. Read it first. It tells you which file answers which question. Open a
detail file only when the question needs it. The rules of the repository are in the root `AGENTS.md`, and the
commands and pin-move steps are in `DEVELOPING.md`. These summary files describe the code and do not replace those
two files. When a summary file and the code disagree, the code and the specs in `openspec/specs/` win.

Requirement ids in brackets, such as [MGN-009], resolve in `openspec/specs/` for the binding
prefixes `BOP`, `CEV`, `CFR`, `EOP`, `ERM`, `FOP`, `GEN`, `IRX`, `JCD`, `JTR`, `OPS`, `PIN`, `PRO`, `QRY` and `SCC`. All other
prefixes resolve in the pinned spec artifact. The prefix `BOP` is the spec `builder-operations`, `QRY` is the
spec `query-engine`, and `IRX` is the
spec `iregexp-mapping`. The packages `internal/query`, `internal/iregexp`, `internal/constraint`, `internal/uuid`,
`internal/nistcatalog`, `internal/uri` and `internal/reference` are in [components.md](components.md).
`internal/canonical` and `internal/profile` are there too.

## Files

| File | Content | Read it for |
|---|---|---|
| [codebase_info.md](codebase_info.md) | Identity, pin, state, languages, stack, structure diagram | "What is this repo and what is done?" |
| [architecture.md](architecture.md) | Store and binding relationship, package layers, design patterns, limits | "Why is it built this way?", "Which package may import which?" |
| [components.md](components.md) | Each package: responsibility, main files, governing spec | "Where is X implemented?" |
| [interfaces.md](interfaces.md) | Public API of `oscal/v1`, traceability, internal seams (`Adapter`, `Check`, `Generate`) | "What can a caller use?", "What must I add for a new export?" |
| [data_models.md](data_models.md) | Generated type shapes by manifest kind, error model, tree, corpus records | "What Go type does an OSCAL construct become?" |
| [workflows.md](workflows.md) | Read and check flow, generator, conformance verdict, pin move, change routing, CI | "How do I add an operation?", "What does CI run?" |
| [dependencies.md](dependencies.md) | Go modules, parts of the spec archive in use, tools, CI actions | "What does the binding depend on?" |
| [review_notes.md](review_notes.md) | Consistency findings, gaps, recommendations | "What does this summary not cover?" |

## Relationships

```mermaid
graph LR
    index[index.md] --> info[codebase_info.md]
    info --> arch[architecture.md]
    arch --> comp[components.md]
    comp --> intf[interfaces.md]
    comp --> dm[data_models.md]
    intf --> wf[workflows.md]
    arch --> dep[dependencies.md]
    index --> rn[review_notes.md]
```

## Quick routing

1. Implementing a contract operation: `interfaces.md` (traceability), then `workflows.md` ("Conformance run").
2. Changing generated types: `data_models.md`, then `components.md` (internal/gen). Never edit `models_gen.go` or `accessors_gen.go`.
3. A schema-check failure entry looks wrong: `components.md` (internal/schemacheck), `architecture.md` patterns 4 to
   6, and `openspec/specs/schema-conformance/spec.md`.
4. Moving the pin: `workflows.md` ("Pin move") and `DEVELOPING.md`.
5. Checking an element or listing the element types: `workflows.md` ("Validate an element"), then `components.md`
   (`internal/schemacheck` and `internal/constraint`).
6. Reading a document through the facade, or the assessment period: `workflows.md` ("Read a document through the
   facade"), then `components.md` (`oscal/v1`, item 8).
7. Deciding whether a change belongs here or in the store: `workflows.md` ("Change workflow") and `AGENTS.md`.
8. Building a back-matter hash, rlink or resource: `interfaces.md` (the builders), then `components.md` (`oscal/v1`,
   item 9, and `internal/uuid`).
9. Resolving an import reference, a document link or a link to a back-matter resource: `interfaces.md` (the resolve
   operations), then `components.md` (`internal/reference` and `internal/uri`).
10. Resolving a profile to a catalog: `interfaces.md` (`ResolveProfile`), then `components.md`
    (`internal/profile` and `internal/canonical`).
11. Reading or writing a YAML document, or a YAML resolver target: `workflows.md` ("Read and write YAML"), then
    `components.md` (`oscal/v1/yaml`, `internal/yamljson`, `internal/reference`) and `docs/yaml.md` for the YAML 1.2
    inputs that the library rejects.

## Example queries

1. "Which test fails if I export a new function from oscal/v1 without a traceability entry?" →
   `interfaces.md`: `TestTraceabilityRecord`.
2. "Why does schemacheck not use the regexp of the JSON Schema library?" → `architecture.md` pattern 6 and
   `docs/regex.md`.
3. "What happens when a listed expected failure starts to pass?" → `workflows.md` ("Conformance run").
