# Architecture

## The two repositories

The binding depends on the spec store. The store never depends on the binding [VER-006]. The binding reads the
contract only from one release archive, pinned by its sha256 [VER-005], [PIN-001], [PIN-002].

```mermaid
graph LR
    subgraph store[cairn-proofs/oscal-bindings-specs]
        rel[Release archive<br/>schemas, naming manifest,<br/>corpus, requirement index]
    end
    subgraph binding[oscal-bindings-go]
        pin[internal/specpin<br/>Version, SHA256, ArchiveURL]
        art[internal/specartifact<br/>download, cache, hash check]
        copies[internal/schemacheck<br/>embedded byte copies]
        tools[generator, tests, conformance run]
    end
    rel -- HTTPS download, once --> art
    pin --> art
    art --> tools
    rel -. copied by hand on a pin move .-> copies
    copies -. TestCopiesHaveTheBytesOfTheArchive .-> art
```

OpenSpec reads the specs of the store of the pinned archive for planning context. The `references` entry in
`openspec/config.yaml` names the store id of that release, so the `main` branch of the contract store is never read.
Builds, tests and the binding checker use the pinned archive only.

## Layers of the binding

```mermaid
graph TD
    pub[oscal/v1<br/>public API: model types, Error, Category, Failure]
    yamlpub[oscal/v1/yaml<br/>public API: YAML parse and serialize]
    yamljson[internal/yamljson<br/>YAML to JSON text]
    oscalerr[internal/oscalerr<br/>error model]
    jsontree[internal/jsontree<br/>reader and tree]
    schemacheck[internal/schemacheck<br/>schema check]
    constraint[internal/constraint<br/>constraint evaluation]
    query[internal/query<br/>queries]
    iregexp[internal/iregexp<br/>I-Regexp]
    conformance[internal/conformance<br/>corpus runner, no reference to oscal/v1]
    gen[internal/gen + internal/cmd/gen]
    specartifact[internal/specartifact]
    specpin[internal/specpin]

    pub -->|type aliases| oscalerr
    yamlpub --> pub
    yamlpub --> yamljson
    yamljson --> schemacheck
    yamljson --> jsontree
    jsontree --> oscalerr
    schemacheck --> jsontree
    schemacheck --> oscalerr
    pub --> constraint
    constraint --> jsontree
    constraint --> query
    constraint --> iregexp
    query --> jsontree
    query --> iregexp
    conformance --> oscalerr
    conformance --> specpin
    gen --> specartifact
    gen --> specpin
    specartifact --> specpin
    gen -. writes .-> pub
```

The conformance test `oscal/v1/conformance_test.go` connects the runner to the binding through an adapter. The methods
`Parse`, `ParseTyped`, `ParseFile` and `RoundTrip` call the public operations only, so the run tests what a caller sees.

## Design patterns

1. **Generated model from the contract.** The Go types come from the complete OSCAL JSON Schema and the naming
   manifest of the archive. The canonical type names come from the manifest, not from the schema. The generator
   checks the manifest and the schema and writes nothing when a check fails ([MGN-007], [MGN-012]). CI checks that
   the committed file equals the generator output ([MGN-009]).
2. **Errors are one type with a category.** Every contract error is `*oscal.Error` (alias of `*oscalerr.Error`).
   Callers test the category with `errors.Is`. `Error.Is` walks a fixed parent chain, so a document-type mismatch is
   also a parse error ([ERR-009], [ERM-001]). The error has no `Unwrap`.
3. **Internal error package with public aliases.** Internal packages cannot import `oscal/v1`, so the error model lives
   in `internal/oscalerr` and `oscal/v1/errors.go` gives it again as type aliases and constants.
4. **Order-preserving tree, then schema check.** `jsontree` keeps member order and the text of each number. The schema
   check converts the tree for the library, then resolves each library location back on the tree to build
   RFC 9535 Normalized Paths and a stable pre-order of failure entries ([SCC-003]).
5. **Wrapper selection before validation.** The checker selects the `#/oneOf/N` wrapper by the root key of the
   document, so the failures come from one document type, not from every branch of the `oneOf` ([SCC-002]).
   The same idea applies to unions and single-or-many properties ([SCC-004], [SCC-005]).
6. **Engine gaps closed in the binding.** The binding rewrites `\S` and `.` in schema patterns to XML Schema
   meaning (`docs/regex.md`), as `metaschema-datatypes.xsd` reads them: `\s` is TAB, LF, CR and SPACE, and
   the dot excludes LF and CR. It registers its own `email`, `date-time`, `uri` and `uri-reference` format
   checks, and replaces each number by a stand-in of the same numeric class so huge numbers cannot slow the
   check (`numclass.go`).
7. **Expected failures as data.** The runner runs every corpus case. The record of expected failures decides the run
   result: a listed case that passes fails the run, and so does a listed id that is not a case ([CFR-002]).
8. **Hash at every use.** `specartifact` recomputes the sha256 of the cached archive on each use and reads files from
   memory, never from an extracted tree.

## Limits

The binding documents the limits `json-depth` = 1000, `yaml-alias-nodes` = 1000000 and `yaml-alias-bytes` = 64 MiB
(`docs/limits.md`). A limit that `docs/limits.md` does not
list must not exist ([PRS-010]).
