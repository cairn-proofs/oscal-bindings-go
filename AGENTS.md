<!-- BEGIN oscal-bindings-specs -->
## OSCAL bindings contract store

The contract store owns the text between the two marker lines of this block. The install script rewrites the block on
each run, so do not edit it. Write the notes of this binding outside the markers. The block comes from
`templates/binding/AGENTS.md` of the spec artifact that this binding pins.

A citation such as [PRS-001] names a requirement that this binding implements. It resolves in `openspec/specs/` of the
pinned spec artifact. The spec artifact holds the specs of the capabilities that a binding implements, and no other
spec. Do not cite a requirement that the contract store implements.

### The contract store and this binding

1. The contract store,
   [cairn-proofs/oscal-bindings-specs](https://github.com/cairn-proofs/oscal-bindings-specs), holds the
   language-neutral contract: the capability specs, the vendored NIST OSCAL JSON Schema, the naming manifest, the
   conformance corpus and the binding templates. It holds no binding code.
2. This binding implements the contract in one programming language. It holds its code, its binding-local
   requirements, its traceability record and its expected conformance failures.
3. Dependencies go from this binding to the contract store, never back. Do not put the state of this binding in the
   contract store: no defect, no expected failure, no supported version, and no link to an issue of this binding.

### How this binding reads the contract store

1. Builds, conformance runs and checks use only the release archive that this binding pins by its sha256 [VER-005].
   Do not read the `main` branch of the contract store. The archive file can be at any path, in this repository or
   outside it. `OSCAL_SPECS_ARCHIVE` names the file for the pre-commit hook, and `--archive` names it for the install
   script.
2. Do not copy a contract file of the contract store into this binding and edit it. The schemas, the manifest and the
   corpus come from the pinned archive without change.
3. No step of an install, of a pin move or of a build needs a clone of the contract store, and none needs a checkout
   of a tag.

### The contract rules that this binding follows

1. A contract requirement defines each public operation, or the operation is binding-local [SRF-001]. A
   binding-local operation adds no contract behavior [SRF-002].
2. A binding-local requirement is in `openspec/specs/` of this binding. Its identifier uses a prefix of this binding
   from `openspec/spec-ids.yaml`, never a prefix of the contract store [SRF-010].
3. The traceability record, `openspec/traceability.json` by default, holds one entry for each public operation
   [SRF-003]. Each contract identifier in it is in the requirement index of the pinned archive [SRF-016].
4. The record also holds `pin`, a status for each requirement in the index [SRF-016], the `badge` text [SRF-017], and
   optionally the result of the corpus [SRF-019]. `pin` is the only place that holds the pin of this binding.
   `pin.archive` is the URL of the release asset that holds the pinned archive [SRF-015], and `pin.sha256` fixes the
   content. The workflow `pin-move-check.yml` compares `pin.sha256` with the hashes that each release publishes.
5. This binding keeps its expected conformance failures in its own repository [VER-007].
6. This binding can run the evaluator that the pinned archive ships in `evaluator/<language>/`. A JavaScript or Python
   binding keeps the files of its copy with no change, and gives the `language` and the `path` of the copy in the member
   `evaluator` of the record. On each pin move, copy the directory again. Do not edit a file of the copy [SRF-020]. A Go
   binding requires the module `github.com/cairn-proofs/oscal-bindings-specs/evaluator/go` at the version of the pin, with
   no `replace` directive, and keeps no `go.work` file and no `vendor/` copy of the module at its root [SRF-024]. It
   commits `go.mod` and `go.sum`, and gives `language` `go` and the module `version` in the member `evaluator`, with no
   `path` [SRF-023].

### Where a change goes

1. A change to the code of this binding, or to a binding-local requirement that meets [SRF-002], is a change in this
   repository.
2. A change to the contract goes to the
   [contract store issue tracker](https://github.com/cairn-proofs/oscal-bindings-specs/issues). Examples: an
   operation that does not meet [SRF-002], a defect in a contract store spec, the corpus or the manifest, and a rule
   that this binding cannot meet. Do not work around the contract in this binding.
3. A binding-local operation that another binding also needs goes to the contract store issue tracker for promotion.
   When a pinned release defines it, follow [SRF-005].
4. A pin move has these steps:
   1. Edit `sha256` in `pin`.
   2. Run `templates/binding/bin/install.sh` of the new spec artifact. Give it `--archive <new file>`, or set
      `OSCAL_SPECS_ARCHIVE` to the new file. Give no `--sha256`. Give the same `--record`, `--hooks-dir` and
      `--openspec` options as the first install. When the first install gave `--store-dir`, give another directory,
      because a store directory holds the store of one release. The script writes the new `pin.archive` URL, this
      block, and the pre-commit hook.
   3. With `--openspec`, set the `id` of the `references` entry in `openspec/config.yaml` to the store id that the
      script prints.
   4. Give a status to each new requirement, and apply the requirements of the new release. Give `not-offered`, as
      [SRF-016] states, to each conditional requirement of a feature that this binding does not offer, also when the
      requirement is not new.
   5. Run the script again to refresh `badge` and to write the conformance report. Commit the report.

### Checks before each commit

The pre-commit hook reads `pin.sha256` from the staged record, and verifies the archive file that `OSCAL_SPECS_ARCHIVE`
names by that hash. The hook fails when the variable is not set or names no file. Its message holds the `pin.archive`
URL. Then it runs the binding checker of that archive on the staged files. When the staged files hold
`openspec/spec-ids.yaml`, it also runs `openspec validate --all --strict`. The binding checker checks the traceability
record: its contract identifiers, its statuses, its corpus result and its badge. It also checks the conformance report,
`docs/conformance.md` by default, which restates the record. For a binding that has `openspec/spec-ids.yaml`, it also
applies the identifier rules of the contract store to the specs of this binding. Each failure starts with the name of
its rule. Fix the cause. Run the checker with `--write` to refresh `badge` and to write the report, and commit the
report with the record. Do not skip the hook with `--no-verify`.

### When this binding uses OpenSpec

This section applies when this binding has `openspec/spec-ids.yaml`.

1. Setup: run the install script with `--openspec`. It writes `openspec/spec-ids.yaml` and a scaffold
   `openspec/config.yaml` when they do not exist. It also registers the pinned archive as an OpenSpec store.
2. Work against the pinned version: the `references` entry of `openspec/config.yaml` names the store id of the pinned
   archive. The install script prints the id. Do not use a git clone of the contract store for a released version.
3. Work against another released version, such as the planning of a pin move: register the archive of that release
   under its own store id, and reference that id for the planning. `README.md` of the templates gives the commands.
4. The binding checker enforces these authoring rules:
   1. Each requirement heading and each scenario heading holds its identifier.
   2. `next` in the ledger is above the number of each requirement of its prefix. A new requirement and a new scenario
      take the next numbers.
   3. Each capability has one prefix. A prefix of the contract store is not allowed [SRF-010].
   4. An identifier is never reused.
   5. A citation has the form `[PREFIX-NNN]`, or `[PREFIX-NNN.NN]` for a scenario.
   6. A citation names a requirement that is above it in its spec.
   7. A scenario is not renamed and not removed in place.
   8. A link to a spec heading resolves.
   9. A citation with a prefix of the contract store names a live or retired identifier of a capability that a binding
      implements.
   10. A new prefix enters the ledger in the commit that writes the first requirement of its capability, through
       `spec-ids prefix add`. Every other ledger change, such as `retire` and `sync`, is in the commit that syncs or
       archives a change. Each removed identifier gets a `retired` entry.
<!-- END oscal-bindings-specs -->

## Binding notes

<!-- Facts of this binding that an agent needs: its language, its pin location, its commands. The install script
     rewrites only the text between the two marker lines above, so it keeps this section on each pin move. -->

1. Language: Go. The module supports Go 1.26 and Go 1.27. `DEVELOPING.md` gives the tools and the commands.
2. The pin is in two places. The Go source `internal/specpin/specpin.go` holds `Version`, `SHA256` and `ArchiveURL`.
   The member `pin` of `openspec/traceability.json` holds `archive`, the download URL of the archive, and `sha256`. The
   repository holds no copy of the archive. The requirement PIN-003 and the test `TestRecordRepeatsThePin` keep the two
   places equal. The pre-commit hook `.githooks/pre-commit` reads `pin.sha256` from the record, and reads the archive
   file from `OSCAL_SPECS_ARCHIVE`. It has no line that reads the Go source. `mise.toml` sets `OSCAL_SPECS_ARCHIVE` to
   `.cache/oscal-bindings-specs.tar.gz`, and `mise run archive` writes that file. The steps of a pin move are in the
   section "The spec pin" of `DEVELOPING.md`.
3. The Go tools read the archive from the cache file `<sha256>.tar.gz` in the user cache directory of Go, and check
   its hash at each use. They do not read `OSCAL_SPECS_ARCHIVE`.
4. Checks: the hook runs the binding checker and `openspec validate --all --strict`. It does not run the Go checks.
   Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and `mise run lint` (golangci-lint) by hand
   before each commit. The hook needs Node.js 22 or later, `openspec` and `go` on the path, and `OSCAL_SPECS_ARCHIVE`
   set to an existing archive file. CI runs the Go checks. The workflow `docs.yml` also builds and publishes the API
   reference on each push to `main`. The workflow `release.yml` makes a release by manual dispatch on `main`. Its
   release tool is the nested module `.github/release/`, which the root `go test ./...` does not reach. Run
   `go vet ./...` and `go test ./...` in that directory after a change to it.

### Code map

<!-- tags: navigation, packages. Detail: .agents/summary/index.md -->

The detailed knowledge base is `.agents/summary/index.md`. Read it before you look for code.

1. `oscal/v1` (package `oscal`) is the public package of the JSON operations, and `oscal/v1/yaml` (package `yaml`) holds
   the YAML operations: `Parse`, `ParseString`, `ParseFile`, `ParseReport`, `ParseReportString`, `ParseReportFile`, the
   eight typed parsers, the eight typed report forms and `Serialize`. The package
   `yaml` imports `oscal/v1`, and `oscal/v1` never imports it, so a program that imports only `oscal/v1` links no YAML
   library. The `init` function of `oscal/v1/yaml` calls `reference.SetYAML`, which makes the resolve operations read a
   YAML target. Today `oscal/v1` exports the generated model types,
   `OSCALRelease`, `SpecArtifactVersion`, the error model and the document operations. The document operations are `Parse`,
   `ParseString`, `ParseFile`, `ParseReport`, `ParseReportString`, `ParseReportFile`, the eight typed parsers such as
   `ParseCatalog`, the eight typed report forms such as `ParseCatalogReport` in `oscal/v1/report.go`, `Valid`,
   `Serialize`, `SerializeOption` and `Compact`. The element operations are `ElementTypes`, `ValidateElement` and
   `ElementResult`, in `oscal/v1/element.go`. Each generated struct type has `MarshalJSON`. Each of the eight
   document wrappers has `UnmarshalJSON`. The file `oscal/v1/codec.go` holds the runtime of the JSON codec:
   the writer, the node readers and the parse path. The generated file holds the encoders and the decoders.
   The facade operations are `Facade`, `DocumentBody`, `NewFacade`, `ParseFacade`, `ParseFacadeString` and
   `ParseFacadeFile`, and the method `AssessmentPeriod`, in `oscal/v1/facade.go`. The builder operations are
   `NewHash`, `NewRlink` and `NewResource`, with their option types and the `With*` options, in
   `oscal/v1/backmatter.go`. The resolve operations are `Resolver`, `ResolveImport`,
   `ResolveDocumentLink` and `ResolveLink`, in `oscal/v1/resolve.go`. They read a target only
   through the caller's resolver. The remote constraint operation is `CheckRemoteConstraints`,
   in `oscal/v1/remote.go`. It checks the document against the schema, resolves each selected
   document link through the caller's resolver, and returns the failures of the remote index
   entries. The profile operation is `ResolveProfile`, in `oscal/v1/profile.go`. It resolves a
   profile and its imports to a catalog.
2. `internal/oscalerr` holds the error model. `oscal/v1/errors.go` exports it again as aliases, because an internal
   package cannot import `oscal/v1`. Its `ReadFile` reads a file for `ParseFile` and `yaml.ParseFile`, and maps the
   errors of the platform to `ErrNotFound` and `ErrRead`.
3. `internal/jsontree` is the JSON reader. It keeps the member order and the number text, and has the `json-depth`
   limit.
4. `internal/schemacheck` checks a tree against the embedded schema and builds the failure entries. It also holds
   the table of the 244 element types (`ElementTypes`, `ElementInfo`) and checks one element against the schema of
   its type (`CheckElement`). Its `types.go` gives the cursor over the schema (`Root`, `Cursor.Member`, `Cursor.Item`,
   `Cursor.Types`) that the YAML conversion uses to type a scalar. Its `formats.go` calls the URI grammar of `internal/uri` for the formats `uri` and
   `uri-reference`. Its `version.go` gives the declared version, the major number and the version property of an input,
   and `Check` applies the major number rule [PRS-026] with them. Its `markup.go` gives the names of the markup members
   (`MarkupMembers`), which the pruning of `internal/profile` reads. Its `corrections.go` applies the corrections of
   [PRS-028], [PRS-032] and [PRS-033] to the decoded schema in memory, and its `departures.go` gives the departure of a
   schema fault from the copy of the requirement index [PRS-030].
5. `internal/gen` and `internal/cmd/gen` generate `oscal/v1/models_gen.go` and `oscal/v1/accessors_gen.go`. The second
   file holds the getter of each field of each struct type.
6. `internal/conformance` runs the corpus through the `Adapter` interface. It has no reference to `oscal/v1`. The
   adapter is in `oscal/v1/conformance_test.go`. The six YAML parse methods are `YAMLParse`, `YAMLParseFile`,
   `YAMLParseTyped`, `YAMLParseReport`, `YAMLParseReportFile` and `YAMLParseReportTyped`. `YAMLRoundTrip` runs the
   `yaml-round-trip` operation. The six report methods are `ParseReport`, `ParseReportFile`, `ParseReportTyped`,
   `YAMLParseReport`, `YAMLParseReportFile` and `YAMLParseReportTyped`, and they call the report forms of
   `oscal/v1` and `oscal/v1/yaml`. The runner skips only a case with `"yaml": false`. `yaml.go` holds the
   `yaml-round-trip` step. The canonical JSON helper moved to `internal/canonical`.
7. `internal/specartifact` and `internal/specpin` hold the pin and give hash-checked access to the archive.
8. `internal/cmd/specfetch` fills the archive cache and prints its path. Use that path for the binding checker.
9. `internal/query` compiles the RFC 9535 queries of the constraint manifest and selects nodes from
   the `internal/jsontree` tree. It selects each node once, gives the location of each node, and
   orders locations with `ComparePaths`. It also selects nodes as keys of a location table
   (`SelectKeys`, `SelectKeysFrom`, `SelectKeysEach` and `Table.Compare`), which copies no location. `SelectValuesFrom`
   selects values with no key. It has no reference
   to `oscal/v1`. The specs are `openspec/specs/query-engine` (prefix `QRY`).
10. `internal/iregexp` maps an I-Regexp (RFC 9485) to a Go regular expression that matches a full
    string. The function `match()` of `internal/query` uses it. The spec is
    `openspec/specs/iregexp-mapping` (prefix `IRX`).
11. `internal/nistcatalog` gives the bytes of the NIST SP 800-53 rev5 catalog, pinned by commit and sha256 and kept in
    the user cache directory, and prefixes of it for the benchmarks that check linear time. The tests of selection and
    the benchmarks read it and the JSON documents of the corpus.
12. `internal/constraint` evaluates the constraint manifest on a tree that passed the schema
    check. It holds a byte copy of `constraints.json` of the archive, reads the entries, and
    gives the failures in the order of their locations. `checkDocument` in `oscal/v1/codec.go`
    calls it after the schema check. It has no reference to `oscal/v1`. It uses the document
    context queries for a document, and the element context queries of a type for an element
    (`ElementEntries`, `CheckElement` and `CheckList`). The file `remote.go` holds `ResolveLink`,
    `CheckRemote` and `checkRemote` for the constraints that read another document. It receives
    the resolution of a document link as a function, so it has no reference to
    `internal/reference`. The limits `constraint-work` and `constraint-failures` are in
    `docs/limits.md`. The specs are in `openspec/specs/constraint-evaluation` (prefix `CEV`).
13. `internal/cmd/bench` measures the parse, the validity check and the serialization for time and memory, on the
    corpus documents and on the pinned NIST SP 800-53 rev5 catalog. `docs/performance.md` holds the numbers.
14. `internal/uuid` makes UUID versions 4 and 5 of RFC 9562. It has no reference to `oscal/v1`. The builders use it
    for resource identifiers.
15. `internal/uri` holds the RFC 3986 grammar and the resolution of a URI reference against a base URI. It exports
    `IsURI`, `IsReference` and `Resolve`. It has no reference to `oscal/v1`. `internal/schemacheck` uses the grammar
    for the `uri` and `uri-reference` formats.
16. `internal/reference` runs the steps of reference resolution on a JSON tree. It exports `Fetch`, `Parse`, `Target`,
    `HashAlgorithms`, `Import`, `DocumentLink`, `Link`, `BaseURIError` and `SetYAML`. It reads a target only through `Fetch`, and
    it has no reference to `oscal/v1`. `oscal/v1/resolve.go` calls it.
17. `internal/profile` resolves an OSCAL profile to a catalog. It has the mutable tree, the selection, the three
    merges, the modify phase, the metadata, the back-matter, the pruning and the import chain. It has no reference to
    `oscal/v1` and reads a target only through `internal/reference`.
18. `internal/canonical` gives the canonical JSON form. `JSON` reads JSON text, `Tree` reads a `jsontree` tree, and
    `NormalizeDateTime` normalizes a datetime. `internal/conformance` and `internal/profile` call it.
19. `internal/reqstatus` derives the status of each requirement of the pinned index from evidence: a passing corpus
    case, an operation entry of the record, or a test whose doc comment holds `//spec:proves <scenario>`. It exports
    `Load`, `Derive`, `Compare` and `Rewrite`, reads files only, and has no reference to `oscal/v1`. `TestRecordStatuses`
    in it fails when `requirements` of the record differs from the derivation. The command `internal/cmd/reqstatus`
    (`go run ./internal/cmd/reqstatus`) writes the derived statuses into the record and prints the reason for each
    `not-implemented` requirement. `internal/conformance` gives it `ReadCases` and `Case.Skipped`. A person writes the
    status `not-offered` by hand for a conditional requirement of a feature that this binding does not offer, and
    `Derive` keeps it only when the requirement is conditional in the index and has no evidence. The specs are in
    `openspec/specs/requirement-status` (prefix `RST`).
20. `internal/followup` lists the corpus documents whose expected result waits for a follow-up issue of this
    repository. `Documents` maps the path of each document to the number of its issue. The test
    `TestEachListedDocumentWaitsForItsIssue` fails when a listed document gives its expected result, and the tests that
    read the corpus skip a listed document.
21. `internal/releasegate` has only a test. It reads `.github/workflows/release.yml` and `.github/workflows/build.yml` as
    text, and checks that the release pipeline runs `go test ./...` (the corpus) before it creates the tag, and that the
    attestation covers each published asset [SRF-022].

22. `internal/yamljson` converts one YAML document to JSON text (`Convert`). It is the only package of the module,
    besides `internal/conformance`, that imports `go.yaml.in/yaml/v4`. It types each scalar from the schema with the
    cursor of `internal/schemacheck`, and applies the limits `json-depth`, `yaml-alias-nodes` and `yaml-alias-bytes`.
    It has no reference to `oscal/v1`. The requirements of the YAML operations have the prefix `YOP`.

### Gotchas

<!-- tags: generated-code, tests, traceability. Detail: .agents/summary/workflows.md -->

1. Do not edit `oscal/v1/models_gen.go`, `oscal/v1/accessors_gen.go`, `internal/schemacheck/oscal_complete_schema.json`,
   `internal/schemacheck/names.json`, `internal/schemacheck/requirements.json` or
   `internal/constraint/constraints.json`. The generator writes the first two files. The other four are byte copies of
   the archive, and a test compares each with it.
2. Each new exported identifier of `oscal/v1`, except the generated types and constants, needs an entry in
   `openspec/traceability.json`. If it has none, `TestTraceabilityRecord` fails. The test also fails for an entry that
   cites a requirement whose status is not `implemented`.
   Do not write a status in `requirements` by hand: `go run ./internal/cmd/reqstatus` writes it from the evidence, and
   `TestRecordStatuses` fails when the record differs. The one exception is `not-offered`: write it by hand for a
   conditional requirement of a feature that this binding does not offer. `TestRecordStatuses` accepts it only when the
   requirement is conditional in the index and has no evidence. The steps are in the section "The requirement
   statuses" of `DEVELOPING.md`.
3. When an adapter method gets a body, the run fails for each listed case that now passes. Remove those ids from
   `oscal/v1/testdata/conformance-expected-failures.txt`. A follow-up issue also removes its documents from
   `followup.Documents`.
4. The methods `Parse`, `ParseTyped`, `ParseFile`, `RoundTrip`, `YAMLRoundTrip`, `YAMLParse`, `YAMLParseFile`,
   `YAMLParseTyped`, `ResolveImport`, `ResolveDocumentLink`, `ResolveLink` and `CheckRemoteConstraints` of the adapter
   call the public API only. Do not add a test export or an
   import of an internal package to `oscal/v1/conformance_test.go`.
5. `encoding/json` conforms to the contract for the document wrappers and for `MarshalJSON`. `json.Unmarshal` into
   a document wrapper runs the parse path. `json.Marshal` of a generated struct type writes OSCAL JSON. No element
   has `UnmarshalJSON`, so do not read an element with `json.Unmarshal`.
6. CI runs `go vet`, `go test` and `gen -check` in `build.yml`, and golangci-lint in `lint.yml`. The release calls
   `build.yml` as its gate, so it does not run golangci-lint. CI does not run `openspec validate` or the binding
   checker. The workflow `docs.yml` builds and publishes the API reference on each push to `main`. The workflow
   `release.yml` makes a release by manual dispatch on `main`: it tests the commit and the module zip, creates the tag,
   checks the module on `proxy.golang.org`, and publishes the GitHub release. The job `release tool` of `build.yml`
   tests the nested module `.github/release/`. Do not create a `v*` tag by hand: the rulesets reject it.

## Custom Instructions
<!-- This section is for human and agent-maintained operational knowledge.
     Add repo-specific conventions, gotchas, and workflow rules here.
     This section is preserved exactly as-is when re-running codebase-summary. -->
