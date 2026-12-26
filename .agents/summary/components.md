# Components

Each section names a package, what it owns, its main files and the spec that defines it.

## oscal/v1 (package `oscal`)

Public package. Spec: the store contract, plus `openspec/specs/error-values` and `openspec/specs/model-generation`.

1. `models_gen.go`: generated model types and `OSCALRelease`. Never edit.
   `accessors_gen.go`: the generated getter of each field of each struct type. Never edit.
2. `doc.go`: package documentation and the `//go:generate go run ../../internal/cmd/gen` directive.
3. `errors.go`: `Category`, `Error`, `Failure` and the eleven `Err*` constants, as aliases of `internal/oscalerr`.
4. `parse.go` calls `oscalerr.ReadFile` for `ParseFile`. `ReadFile` maps a missing path to `ErrNotFound` and each other
   failure to `ErrRead`.
   `ParseFile` calls it.
5. `codec.go`: the runtime of the JSON codec [JCD-001]. The `encoder` writes the compact form and keeps the first
   error, with the `json-depth` limit. `render` makes the compact form or the pretty form. The `read*` functions give the
   Go value of a node of a checked tree. `checkDocument` runs the steps of the parse path that can fail: read, schema check. `parseDocument` calls it and
   decodes the tree.
6. `parse.go`: `Parse`, `ParseString`, `ParseFile` and `Valid` [OPS-001], [OPS-002], [OPS-004]. `typed.go`: the
   generic `parseTyped` and the eight typed parsers [OPS-003]. `serialize.go`: `Serialize`, `SerializeOption` and
   `Compact` [OPS-005]. `report.go`: `ParseReport`, `ParseReportString`, `ParseReportFile` and the eight typed report
   forms [PRS-031].
7. `element.go`: `ElementResult`, `ElementTypes` and `ValidateElement` [EOP-001] to [EOP-005]. The unexported
   `validateElement` checks the type, reads the bytes, runs `schemacheck.CheckElement`, and runs the constraint check
   of the element with `constraintEvaluator` of `codec.go`. `ValidateElement` calls it and drops the tree. The
   builders call it and decode the tree that the check accepted. One test replacement covers the parse path, the
   element path and the builder path.
8. `facade.go`: `Facade`, `DocumentBody`, `NewFacade`, the three facade parsers and `AssessmentPeriod` [FOP-001] to
   [FOP-006]. `AssessmentPeriod` compares two datetimes by instant, and then by the fraction digits as text.
9. `backmatter.go`: `NewHash`, `NewRlink`, `NewResource`, their option types and option constructors [BMB-001] to
   [BMB-005]. The builders encode the result, run the shared element check and decode the accepted tree. Thus the
   result shares no memory with the arguments. `internal/uuid` gives the resource identifiers. Invalid input gives
   an error in the category `ErrBuilder` [ERR-013].
10. `resolve.go`: `Resolver`, `ResolveImport`, `ResolveDocumentLink` and `ResolveLink` [REF-001] to [REF-016]. The
    public layer writes the document to a tree, calls `internal/reference`, and decodes the target. `ErrReference` and
    `ErrIntegrity` name the operations that report them.
11. `profile.go`: `ResolveProfile` [PRR-001] to [PRR-050]. It checks the arguments and the timestamp, writes the
    profile to a tree, calls `internal/profile`, and decodes the catalog. `internal/profile` applies the resolution
    steps and reads each target through the caller's resolver.
12. `remote.go`: `CheckRemoteConstraints` [CNS-027] to [CNS-030]. It checks the document
    against the schema, resolves the selected document links through `internal/reference`, and
    calls `internal/constraint`. A target goes through the parse path. The operation applies
    `constraint-work` and has no failure limit.
13. Tests:
    1. `conformance_test.go`: the adapter and `TestConformance`.
    2. `traceability_test.go`: checks `openspec/traceability.json` against the exported identifiers, leaving out
       the generated types and enum constants, and checks each contract id against `openspec/requirements.json` of
       the archive.
    3. `models_test.go`: checks the generated types against the manifest and `TestCommittedCodeEqualsGeneratorOutput`.
    4. `testdata/conformance-expected-failures.txt`: the record of expected failures [VER-007].
    5. `element_test.go`: one test for each scenario of the element operations.
    6. `codec_test.go`, `codec_corpus_test.go`: the scenarios of `json-codec`, the valid documents of the corpus, and
       `FuzzParseDocument`.
    7. `parse_test.go`, `typed_test.go`, `serialize_test.go`: the scenarios of `document-operations`, and the tests
       over the corpus.
    8. `backmatter_test.go`: the scenarios of `builder-operations`, including the replacement of the constraint
       evaluator for the work limit.
    9. `resolve_test.go` and `ExampleResolveImport`: the scenarios of the reference operations, the hash algorithm
       list and the absolute href cases.
    10. `remote_test.go`: the scenarios of `CheckRemoteConstraints`, including the schema
        check, the strict mode, the work limit and a context that ends during the resolver call.

## oscal/v1/yaml (package `yaml`)

Public package of the YAML operations. It imports `oscal/v1`, and `oscal/v1` never imports it. Spec:
`openspec/specs/yaml-operations` (prefix `YOP`), and the contract capability yaml-documents (`YML`).

1. `doc.go`: the package godoc, with the limits and the YAML 1.2 inputs that the library rejects (`docs/yaml.md`).
2. `parse.go`: `Parse`, `ParseString`, `ParseFile` and the eight typed parsers. Each calls `yamljson.Convert`, and then
   the function of `oscal/v1` with the same name, so a YAML result is the JSON result of the converted text.
3. `report.go`: `ParseReport`, `ParseReportString`, `ParseReportFile` and the eight typed report forms. Each converts
   the YAML text, and then calls the report form of `oscal/v1` with the same name [YML-012].
4. `serialize.go`: `Serialize` writes the output of `oscal.Serialize(doc, oscal.Compact())` as a `Node` tree with
   double-quoted strings and block style.
5. `register.go`: the `init` function calls `reference.SetYAML(yamljson.Convert)`, so the resolve operations of
   `oscal/v1` read YAML targets in a program that imports this package.
6. The tests cover the scenarios of `YOP-001` to `YOP-010` and `ROP-012`, and a test that `oscal/v1` links no YAML
   library (`go list -deps`).

## internal/yamljson

Converts one YAML document to JSON text. Imports `go.yaml.in/yaml/v4`. It has no reference to `oscal/v1`.

1. `convert.go`: `Convert(data) ([]byte, error)` checks UTF-8, loads the `Node` tree with the loader limits plugin
   (depth through `json-depth`, no library alias ratio check), and walks the tree with a `schemacheck.Cursor`. A scalar
   takes the first type of YML-004 that the schema names and the text matches. An alias is read at its own location, a
   tag and the key `<<` add no meaning. Faults are parse errors with no entry. The limits `yaml-alias-nodes` and
   `yaml-alias-bytes` count the nodes and bytes that aliases add.

## internal/oscalerr

The error model of the contract. Spec: `openspec/specs/error-values`.

1. `oscalerr.go`: `Category` (an `int` that implements `error`), `Error`, `Failure`, `Error.Is` with the parent chain.
2. `readfile.go`: `ReadFile`, the file read of both the JSON and the YAML parse-from-file operations.
3. `new.go`: one constructor for each situation, such as `NewParseError`, `NewValidationError`, `NewParseLimitError`,
   `NewNotFound`, `NewReferenceError` and `NewIntegrityError`. Constructors panic on a broken rule (an empty location,
   a validation error with no entries, a limit error with 1 to 99 entries [PRS-012]). A panic marks a binding bug,
   not bad input.

## internal/uuid

Makes UUID versions 4 and 5 of RFC 9562. It has no reference to `oscal/v1`, and it is not the standard library
`uuid` package of Go 1.27.

1. `uuid.go`: `UUID`, `String`, `V5` and `V4`. `V5` hashes the namespace bytes and then the name bytes with SHA-1.
   `V4` reads random bytes. The builders use the package for resource identifiers [BMB-003], [BMB-004].
   `ResolvedCatalogNamespace` is the namespace of the resolved catalog [PRR-026].
2. `uuid_test.go`: the RFC 9562 vector, the resource-key vectors and the version and variant checks of 1,000 random
   identifiers.

## internal/jsontree

The JSON reader and its tree. Spec: `openspec/specs/json-tree`.

1. `tree.go`: `Value` with six closed kinds (`Null`, `Bool`, `Number`, `String`, `Array`, `Object`). `Object` is an
   ordered `[]Member`, not a map. `Number` is the input text. `Walk` visits each node with its `Path`.
2. `parse.go`: `Parse`. Rejects invalid UTF-8, invalid JSON, duplicate keys, escapes of lone surrogates and nesting
   over `MaxDepth` (1000, limit name `json-depth`). Stops at the first fault.
3. `path.go`: `Path` and `Step`. `Path.String` renders an RFC 9535 Normalized Path.
4. Tests include a fuzz test (`FuzzParse`) and a benchmark.

## internal/query

The query engine for the constraint manifest. Spec: `openspec/specs/query-engine` (prefix `QRY`). It
imports `internal/jsontree` and `internal/iregexp`, and `internal/constraint` uses it.

1. `compile.go`: a recursive descent parser for the RFC 9535 syntax that the manifest uses: name,
   index and wildcard selectors, child and descendant segments, and filters with `==`, `&&`, `||`,
   `!`, parentheses, existence tests and `match()`. Other syntax is a `*CompileError` with a byte
   offset.
2. `query.go`: `Compile(texts ...string) (Query, error)` (several texts give their union), `Query`
   (`Select`, and the keyed runs `SelectKeys` and `SelectKeysFrom`), `Node` (a value and its `Path`), and
   the automaton states.
3. `eval.go`: `Select` reads the tree once. A node has a set of states, and a child with an empty
   set is not read. A query with only name and index selectors finds children by subscript or
   lookup. A node is selected once.
4. `compare.go`: `ComparePaths` orders two locations by index number and by code point of names.
5. `keys.go`: the keyed selection ([QRY-009] to [QRY-011]). A `Table` holds each distinct location once, as
   a parent key and one step. `SelectKeys`, `SelectKeysEach` (one read of the tree for the many queries of a union), `SelectKeysFrom` (a run from a start node that has a key) and `SelectValuesFrom` (the same run, with values and no keys)
   return `Ref` values with a `Key`, copy no path, and add their reads to the table. `Table.Path` builds a
   location, and `Table.Compare` gives the order of `ComparePaths` without a location. A table is for
   one goroutine. The keyed mode is a second mode of the evaluator in `eval.go`.
6. Tests include a differential test against a reference evaluator (`differential_test.go`), a fuzz
   test (`FuzzCompile`), the manifest queries on the corpus (`corpus_test.go`), and two benchmarks
   (`bench_test.go`).

## internal/iregexp

The mapping of an I-Regexp (RFC 9485) to a Go regular expression. Spec:
`openspec/specs/iregexp-mapping` (prefix `IRX`). It imports nothing of this module. The rules are in
`docs/regex.md`.

1. `Compile(pattern string) (*regexp.Regexp, error)`: a checking implementation. It gives an
   `*Error` with a byte offset for a text that RFC 9485 does not allow. It writes `\A(?:...)\z` and
   writes each character as `\x{H}`.
2. An error of the `regexp` package, such as a count over 1000, passes on with the offset -1.

## internal/constraint

Evaluates the constraint manifest on a tree that passed the schema check. Spec:
`openspec/specs/constraint-evaluation` (prefix `CEV`). It imports
`internal/jsontree`, `internal/query` and `internal/iregexp`, and it has no reference to `oscal/v1`.

1. `constraints.json`: a byte copy of `manifest/<release>/constraints.json` of the archive. A test compares
   it with the archive. A pin move copies it again.
2. `manifest.go`: `Entry`, `Kind` and `Entries()`. It reads the copy once, compiles each query and each
   `matches` pattern, and panics for a kind or a format that it does not know. It reads `context.elements` as text
   into `Entry.ElementTexts`. `ElementEntries(typeName)` builds the entries of one element type on first use, with
   the element context queries of the type, of each kind [CEV-010]. An index holds the keys of the target nodes in the
   element, so an `index` or `index-has-key` entry applies as each other entry. An index entry can hold `Remote` queries
   and `RemoteKeys` [CNS-027].
3. `nodes.go`: the steps of the Dafny specification: `contextNodes`, `targetNodes`, the set of seen keys
   and the key of a node ([CNS-012]).
4. `groups.go`: one function for each of six groups of kinds (`allowed-values`, `has-cardinality`,
   `is-unique`, `index` with `index-has-key`, `expect`, `matches`). A group adds short records and builds
   no location. An index also holds the remote keys of its entries, and a remote key gives no failure [CNS-029].
5. `element.go`: `CheckElement` runs the entries of a type on the array that holds only the element. `CheckList` runs
   the entries of the item type on each item of a list on its own array, rewrites the locations to `$[0][i]...`, and
   gives each item the failure budget that is left [CEV-011], [CEV-012].
6. `keytargets.go`: `KeyTargets(root, index)` selects the target nodes of the `index-has-key` entries of one index and
   gives their locations once. `ResolveLink` uses it for `index-back-matter-resource`.
7. `evaluator.go`: `Evaluator`, `Default`, `Run`, `RunWith`, `Limits`, `Result` and `Failure`. `Default.Check` calls the
   six groups, removes duplicates, sorts by location and entry, and builds the locations of the first 1,000
   failures. The limits `constraint-work` (2,000 units for each node) and `constraint-failures` (1,000)
   are in `docs/limits.md`.
8. `remote.go`: `ResolveLink`, `CheckRemote` and `checkRemote` [CNS-027] to [CNS-030].
   The package receives the resolution of a document link as a function, so it keeps no reference
   to `internal/reference`. It resolves each distinct link once, adds the keys of the remote target
   nodes to the indexes, and evaluates only the complete remote indexes.
   `CheckRemoteConstraints` in `oscal/v1` calls it.
9. Tests include the scale tests of the work and of the memory (`scale_test.go`), the benchmarks
   (`bench_test.go`), the measure of the work (`TestMeasureTheWork`) and the differential test of the element path
   against the document path on the corpus (`TestElementDifferentialWithTheDocument`).

## internal/nistcatalog

`Bytes()` gives the NIST SP 800-53 rev5 catalog of the commit `78650f02ad93` of `usnistgov/oscal-content`. It downloads the
file once, checks its sha256 and keeps it in the user cache directory. `Scaled(fractions...)` gives valid catalogs that hold
the first groups of it. The tests of selection, the benchmarks, and `internal/cmd/bench` read it.

## internal/schemacheck

Checks a tree against the complete OSCAL JSON Schema and builds the failure entries. Spec:
`openspec/specs/schema-conformance`.

1. `schemacheck.go`: embeds the two archive copies, compiles each document wrapper and the schema of each of the
   244 element types once (`sync.OnceValue`), and exposes `Check(root jsontree.Value) error` and
   `IsDateTimeWithTimezone(s string) bool`. Safe for concurrent use.
2. `model.go`: reads from `names.json` the wrapper indexes and the kind of each `anyOf` (union, open enum,
   single-or-many).
3. `entries.go`: walks the library's validation error tree and builds one entry for each fault, in tree pre-order.
4. `regex.go`: maps schema patterns to RE2 (see `docs/regex.md`).
5. `formats.go`: the own checks for the `email` and `date-time` formats, and the calls of `internal/uri` for the
   `uri` and `uri-reference` formats.
6. `numclass.go`, `convert.go`: tree-to-library conversion with numeric stand-ins.
7. `elements.go`: the table of the element types. `ElementTypes()` gives the sorted kebab-case names, and
   `ElementInfo(name)` gives the kind and the item type. `CheckElement(typeName, element)` checks one element against
   the schema of its type and gives locations in the array `[element]` [SCC-006], [SCC-007].
8. `oscal_complete_schema.json`, `names.json`, `requirements.json`: byte copies of the pinned archive. Do not edit.
9. `version.go`: `DeclaredVersion`, `MajorNumber` and `VersionProperty` [PRS-025], [PRS-027], and the major number rule of
   `Check` [PRS-026]. A document of another major version gives one value fault at its `oscal-version`.
11. `types.go`: `Root`, `Cursor.Member`, `Cursor.Item` and `Cursor.Types`. A cursor is the set of schema objects that
    apply at a location. The table is built once from the embedded schema and is read-only. `internal/yamljson` types
    a scalar with it.
10. `markup.go`: `MarkupMembers()` gives the names of the properties whose type is `MarkupLine` or `MarkupMultiline`
    [PRR-053]. It reads the properties in the branches of an `anyOf` too, so `label` and `usage` of a parameter count.

## internal/uri

The RFC 3986 grammar and the resolution of a URI reference. It imports no package of this module and has no
reference to `oscal/v1`.

1. `uri.go`: the ABNF of RFC 3986. `IsURI` checks the production `URI`, and `IsReference` checks `URI-reference`.
2. `resolve.go`: `Resolve(base, ref)` applies the strict algorithm of RFC 3986, Section 5.2.2, removes dot segments and
   the fragment, and changes no case and no percent-encoding. It panics when the caller did not check the arguments.
3. The tests hold the grammar table, the normal and abnormal examples of Section 5.4, and the scenarios of REF-002 and
   REF-003.

## internal/reference

The steps of reference resolution on a JSON tree. It has no reference to `oscal/v1`, and it reads a target only
through the `Fetch` function that the caller gives. It does no file or network operation of its own.

1. `reference.go`: `Fetch`, `Parse`, `Target` and the location check. A location is an RFC 9535 Normalized Path in the
   tree of the written document.
2. `tables.go`: the import references of REF-004 and the document links of REF-015. A test compares the document link
   table with the `remote` entries of the pinned manifest.
3. `content.go`: the candidates of REF-006, the media types of REF-014, the base64 decoder, the hash check with the
   eight algorithms of ROP-008, and the first-byte check of REF-009. `yaml.go` has `SetYAML`, the hook that turns on
   YAML targets: with it, a YAML rlink or base64 object is a candidate and `parseTarget` converts a YAML target to JSON
   text. Without it, the package acts as a binding with no YAML [ROP-012].
4. `resolve.go`: `BaseURIError`, `Import`, `DocumentLink` and `Link`. It searches the back-matter resources, resolves
   earlier component-definition imports at most once, calls `Fetch`, and applies the type check.
5. The tests hold the scenarios of REF-005 to REF-010, REF-013 and REF-016, and of ROP-007.

## internal/gen and internal/cmd/gen

The model generator. Spec: `openspec/specs/model-generation`.

1. `internal/gen/manifest.go`: `ReadInputs`, `CheckManifest`. Reads `manifest/<release>/names.json`,
   `manifest/names.schema.json` and `schemas/<release>/oscal_complete_schema.json` from the archive. Supports
   manifest format `1` only.
2. `internal/gen/walk.go`: `BuildModel`. Resolves each manifest site in the schema and builds fields, enum constants
   and union checks.
3. `internal/gen/names.go`: `GoName`, the PascalCase rule of [MGN-011], and uniqueness checks.
4. `internal/gen/emit.go`: `Generate` (gives `Files`: `Models` and `Accessors`), `Emit`. Writes and `go/format`s the
   source. `internal/gen/accessors.go`: `EmitAccessors`, the source of `accessors_gen.go`.
5. `internal/gen/encode.go`, `internal/gen/decode.go`: the codec emission. For each type they write the encoder, the
   decoder, `MarshalJSON` (struct types and the single-or-many type) and `UnmarshalJSON` (the eight document
   wrappers) into `models_gen.go`. The generated code uses the runtime in `oscal/v1/codec.go`.
6. `internal/gen/jsonvalue.go`: an order-preserving JSON value for the generator, separate from `jsontree`.
7. `internal/cmd/gen/main.go`: writes `oscal/v1/models_gen.go` and `oscal/v1/accessors_gen.go` atomically, or compares
   both with `-check` and names each file that differs.

## internal/conformance

Runs the corpus of the archive against any binding through `Adapter`. It has no reference to `oscal/v1`. Spec:
`openspec/specs/conformance-run`.

1. `adapter.go`: `Adapter` (one method per corpus operation, with `YAMLRoundTrip`, `YAMLParse`, `YAMLParseFile` and
   `YAMLParseTyped` for the `yaml-*` operations), `Input`, `Resolve`, `FacadeResult`,
   `ErrNotImplemented`. The resolve methods take a `Resolve` function that the runner builds from the resolver table
   of a case.
2. `corpus.go`: `Case`, `LoadCorpus`. Writes the corpus to a temporary directory so path inputs are real files.
3. `evaluate.go`: `Corpus.Evaluate`. A case with an expected field that the runner has no check for is `NotRun`.
   Only a case with `"yaml": false` is `Skipped`, because this binding offers YAML. `yaml.go` runs `yaml-round-trip`,
   including the second parse and `expected-absent-keys`.
4. `run.go`: `Record`, `Verdict`, `Run`, `WrapT`.
5. `category.go`: checks the category tree with `errors.Is` against the corpus category names. The runner holds its
   own copy of the tree because it is the oracle.
6. `canonical.go`: the canonical JSON form for comparing round-trip output, following
   `docs/canonical-json.md` of the archive. It moved to `internal/canonical` so that profile resolution can use it.

## internal/canonical

The canonical JSON form of `docs/canonical-json.md` of the archive. It has no reference to `oscal/v1`.

1. `canonical.go`: `JSON(data []byte)` reads JSON text, normalizes the datetime members, and writes JCS (RFC 8785).
   `NormalizeDateTime` gives the canonical datetime text. `Tree(v jsontree.Value)` writes a tree in the same canonical
   form without a JSON text between the tree and the writer.
2. The tests compare `Tree` with `JSON` on each valid corpus document and check a number that is not an IEEE 754
   double.

## internal/profile

Resolves an OSCAL profile to a catalog on JSON trees. It has no reference to `oscal/v1`, and it reads a target only
through `internal/reference`. Spec: the store contract `profile-resolution` [PRR-001] to [PRR-050].

1. `tree.go`: the mutable object with identity, `fromTree`, `toTree`, `clone`, and `cloneExcept`.
2. `merge.go`: the index, the selection, the glob, and the flat, as-is, and custom merges.
3. `modify.go`: `set-parameters`, `alters`, the document order, and the remove criteria.
4. `assemble.go`: the metadata, the versions, the back-matter, the pruning, and the assembly with the UUIDv5 of the
   canonical form.
5. `resolve.go`: `Resolve`, the import chain, the circular-import checks, and the schema check of each resolved
   catalog.

## internal/specartifact

Hash-checked access to the archive. Spec: `openspec/specs/spec-pin`.

1. `Pinned()`: the `Source` of the pin with the cache directory `<user cache dir>/oscal-bindings-go`.
2. `Ensure()`: reads or downloads `<sha256>.tar.gz`, checks the hash, writes the cache atomically.
3. `Open()`: returns an in-memory `fs.FS` of the archive. `Expand` rejects unsafe tar entries and limits the size to
   64 MiB.

## internal/specpin

The one place for `Version`, `SHA256` and `ArchiveURL`. `Release()` returns the OSCAL release from the build metadata
after `+oscal.`.

## internal/cmd/specfetch

Fills the cache and prints the cache path. Useful before running offline, or to extract the archive for the binding
checker.
