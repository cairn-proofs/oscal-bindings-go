# Workflows

## Parse and check a document (`Parse` and `Valid`)

```mermaid
sequenceDiagram
    participant C as caller
    participant P as oscal.Parse or oscal.Valid
    participant K as checkDocument
    participant J as jsontree.Parse
    participant S as schemacheck.Check
    participant L as jsonschema library
    participant E as constraint.Run
    participant D as decodeOscalDocument
    C->>P: bytes
    P->>K: bytes
    K->>J: bytes
    J-->>K: tree, or parse error (first fault, maybe Limit json-depth)
    K->>S: tree
    S->>S: select the oneOf wrapper by root key
    S->>L: Validate(convert(tree))
    L-->>S: ValidationError tree
    S->>S: resolve locations on tree, one entry per fault, pre-order
    S-->>K: nil, or *oscalerr.Error with Entries
    K->>E: tree (only when the schema check passed)
    E-->>K: failures, or ErrWorkLimit
    K-->>P: tree, or error (entries with a constraint id, or a limit error)
    P->>D: tree (Parse only)
    D-->>P: OscalDocument
    P-->>C: OscalDocument and error, or bool (Valid)
```

`checkDocument` in `oscal/v1/codec.go` runs the three steps that can fail: the reader, the schema check and the
constraint check of `internal/constraint`. The constraint check runs only for a tree that passed the schema check. Its
failures become the entries of the parse error. The limits `constraint-work` and `constraint-failures` give a parse
error that names the limit. `parseDocument` calls it and decodes the tree
with the generated decoder. `Parse`, `ParseString`, `ParseFile`, the typed parsers and `UnmarshalJSON` of each document
wrapper call `parseDocument`. `Valid` calls `checkDocument` and builds no model. `ParseFile` reads the bytes with
`readFile` first. A typed parser tests the type of the result and gives `ErrDocumentTypeMismatch` for another type.
The conformance adapter calls the public operations only.

## Check remote constraints (`CheckRemoteConstraints`)

`CheckRemoteConstraints` writes the document, reads its JSON again and checks it against the
schema. It then calls `constraint.CheckRemote` in `internal/constraint/remote.go`. That step
selects the document links of the remote index entries, orders their locations, and calls the
callback for each distinct location. `oscal/v1/remote.go` builds the callback from
`reference.DocumentLink`, so each target goes through the parse path. The constraint package
adds the keys of the target nodes to the indexes and evaluates the index-has-key entries of the
complete remote indexes.

A link that does not resolve leaves its index incomplete. In strict mode, the operation returns
the error of the first such link in the order of locations. In non-strict mode, it returns no
failure of that index. The operation does not read a document link of a target. It applies
`constraint-work` to the link selection, the evaluation of the document and the key selection of
each target. It has no failure limit. The conformance adapter calls the public operation only.

## Validate an element (`ValidateElement`)

```mermaid
sequenceDiagram
    participant C as caller
    participant V as oscal.ValidateElement
    participant S as schemacheck
    participant E as constraint
    C->>V: element type, bytes
    V->>S: ElementInfo(type)
    S-->>V: kind, item type, or unknown (ErrUnknownElementType)
    V->>V: jsontree.Parse (ErrParse, or ErrLimitExceeded json-depth)
    V->>S: CheckElement(type, tree)
    S-->>V: failures with locations in [element]
    V->>E: CheckElement or CheckList (only when the schema check passed)
    E-->>V: failures, Incomplete, or ErrWorkLimit (ErrLimitExceeded constraint-work)
    V-->>C: ElementResult
```

An element that is not valid is a result. The schema check runs first, and a result for an element that fails it lists no
constraint failure. The constraint check runs the element context queries of the type on the array that holds only
the element, of each kind. An index holds the keys of the nodes in the element, so an `index` or `index-has-key` entry
fails on a duplicate key or a reference to a key that the element does not hold. For a single-or-many type, `ValidateElement` uses
the item type, and a list goes to `CheckList`, which evaluates each item on its own array. The conformance adapter calls
`ValidateElement` and `ElementTypes`.

## Read a document through the facade

`NewFacade` checks that its argument is a non-nil pointer to one of the eight wrappers. The three facade parsers call
`Parse`, `ParseString` or `ParseFile` and then `NewFacade`, and return each parse error with no change. A `Facade`
keeps only the wrapper. Each method runs a type switch on it at each call, and a zero `Facade` or a nil `*Facade` panics.
`AssessmentPeriod` walks the tasks of an Assessment Plan or the results of Assessment Results in document order, and
keeps the earliest start and the latest end. The end is nil when a result of Assessment Results has no end. A tie keeps
the first value. The conformance adapter calls the public operations only.

## Read and write YAML

`yaml.Parse` (and `ParseString`, `ParseFile` and the typed parsers) calls `yamljson.Convert`, and then the function of
`oscal/v1` with the same name on the JSON text. `Convert` checks UTF-8, loads the YAML `Node` tree, and walks it with a
`schemacheck.Cursor` to write the JSON text: the schema decides whether a scalar is a string, a number or a boolean. It
stops with a parse error for a fault (not UTF-8, not well-formed, no or two documents, a key that is not a scalar, a
repeated key, an alias inside its own anchored node) and for the limits `json-depth`, `yaml-alias-nodes` and
`yaml-alias-bytes`. `yaml.Serialize` writes `oscal.Serialize(doc, oscal.Compact())` as a block-style YAML tree with
double-quoted strings.

The `init` function of `oscal/v1/yaml` calls `reference.SetYAML(yamljson.Convert)`. With the hook set,
`internal/reference` treats a YAML rlink or base64 object as a candidate and converts a target whose first byte is not
`{` before the parse. A program that does not import `oscal/v1/yaml` has no hook and acts as a binding with no YAML.
The test binary of `oscal/v1` has the hook set, because `conformance_test.go` imports `oscal/v1/yaml`, so a test of
`oscal/v1` that gives a non-JSON target must give bytes that YAML rejects, such as `[`.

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
    GN->>GN: Emit + EmitAccessors + go/format
    GN-->>G: source or error
    G->>G: write models_gen.go and accessors_gen.go atomically (or compare both with -check)
```

Run the generator with the Go release of `mise.toml`, because two Go releases can format code differently. Commit
`models_gen.go` and `accessors_gen.go` with each change to the pin or the generator.

## Conformance run

```mermaid
flowchart TD
    start[TestConformance] --> load[LoadCorpus from archive into t.TempDir]
    load --> rec[ReadRecord testdata/conformance-expected-failures.txt]
    rec --> each[for each case: subtest named by id]
    each --> eval[Evaluate with adapter]
    eval --> st{status}
    st -->|"yaml": false| skip[Skipped]
    st -->|passed and listed| fail1[run fails: remove from record]
    st -->|failed or not run and not listed| fail2[run fails]
    st -->|failed or not run and listed| xfail[skip as expected failure]
    st -->|passed and not listed| ok[pass]
    each --> stale[ids in record that are not cases fail the run]
    each --> res[Run returns CorpusResult and whether each case ran]
    res --> full{each case ran?}
    full -->|no, a -run pattern| partial[log, no comparison; the flag -corpus-results fails]
    full -->|yes| cmp[CompareCorpus: corpus of openspec/traceability.json against the run]
    cmp --> diff[a difference fails the run, naming the member and the id]
```

`TestConformance` compares the member `corpus` of `openspec/traceability.json` with the run [CFR-003]. The flag
`-corpus-results <file>` writes the arrays `failed` and `expected` of the run for the binding checker.

When an operation gets an implementation:

1. Give the adapter method in `oscal/v1/conformance_test.go` a body that calls the public operation.
2. Run `go test ./oscal/v1 -run TestConformance`. Each listed case that now passes fails the run.
3. Remove those ids from `oscal/v1/testdata/conformance-expected-failures.txt`.
4. Add the new exported identifiers to `openspec/traceability.json`.
5. Refresh `corpus` in the record with the steps of `DEVELOPING.md`, section "The corpus result". Until then,
   `TestConformance` fails with the member and the ids that differ.

## Pin move

Follow the order in `DEVELOPING.md`, section "The spec pin":

1. Change `Version`, `SHA256` and `ArchiveURL` together in `internal/specpin/specpin.go`.
2. Copy `schemas/<release>/oscal_complete_schema.json` and `manifest/<release>/names.json` from the new archive into
   `internal/schemacheck/` without change. Copy `manifest/<release>/constraints.json` into `internal/constraint/`
   without change.
3. Run `go test ./internal/schemacheck ./internal/constraint`, then regenerate the model, refresh `corpus`
   (`DEVELOPING.md`, section "The corpus result") and run all checks.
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

## CI (.github/workflows/)

1. Job `test` of `build.yml`: `go vet ./...` and `go test ./...` on Go 1.26 and 1.27. One cache entry holds the spec
   artifact archive and one holds the NIST catalog, each keyed by the pinned sha256 of its file.
2. Job `generated` of `build.yml`: reads the Go version from `mise.toml` and runs `go run ./internal/cmd/gen -check`.
3. CI does not run `openspec validate` or the binding checker. The pre-commit hook runs them.
4. Workflow `docs.yml`: on each push to `main`, it builds the API reference of `oscal/v1`, checks its label
   and links, and publishes it on GitHub Pages. It does not run on pull requests.
5. Job `release-tool` of `build.yml`: `go vet ./...` and `go test ./...` in `.github/release/`, the nested module of
   the release tool. The root `go test ./...` does not reach it.
6. Workflow `release.yml`: a release is a manual dispatch on `main` with a `version` input. The jobs run in
   this order: `check` (main, version, tag does not exist), `gate` (calls `build.yml`), `zip` (module zip and its
   hashes, built by `.github/release/`), `test-zip` (vet and test of the extracted zip on Go 1.26 and 1.27), `tag`
   (the GitHub App creates the tag on the tested commit), `proxy` (the module on `proxy.golang.org` has the hashes of
   the zip), `publish` (the GitHub release with the zip, `SHA256SUMS`, the attestation and the `go.sum` lines).
   `DEVELOPING.md` holds the settings, the recovery steps and the retraction steps.
