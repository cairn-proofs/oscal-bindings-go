# Design

## Context

See [proposal.md](proposal.md#why) for the motivation. The specs of this change are
[yaml-operations](specs/yaml-operations/spec.md), the delta of
[conformance-run](specs/conformance-run/spec.md), the delta of
[requirement-status](specs/requirement-status/spec.md) and the delta of
[reference-operations](specs/reference-operations/spec.md).

The current state that shapes the approach:

1. The parse path of `oscal/v1` takes JSON bytes. `checkDocument` in `oscal/v1/codec.go` reads them
   with `jsontree.Parse`, checks the tree against the schema and the constraint manifest, and
   `parseDocument` decodes the tree. The contract defines the YAML parse result as the JSON parse
   result for the JSON text of the input ([YML-005]). So the YAML code makes JSON text and gives
   it to the existing public parse functions.
2. `internal/schemacheck` has no function that gives the types that the schema names at a
   location. The schema has 949 `$ref`, 41 `anyOf`, 29 `allOf` and 1 `oneOf` (the root). Each
   `$ref` is local (`#/definitions/...`), and each `items` is one schema object. The scalar
   `type` values are `string` (11), `number` (3), `integer` (1) and `boolean` (1).
3. `internal/reference` selects the candidates of a resource (`candidates` in `content.go`) with
   no YAML type, and `parseTarget` rejects each target whose first byte is not `{`.
   `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and `ResolveProfile` all read
   a target through `parseTarget`. `ResolveProfile` gives its own parse function
   (`oscal/v1/profile.go`), so the YAML step must come before the parse function, not inside it.
4. `internal/conformance` skips each case whose operation starts with `yaml-` or that has
   `"yaml": true` (`Case.Skipped` in `corpus.go`). `Case.YAML` is a `bool`, so it cannot tell an
   absent `yaml` field from `"yaml": false`. `internal/reqstatus` calls `Case.Skipped`.
5. A spike outside this repository, with `go.yaml.in/yaml/v4` v4.0.0, gave these facts:
   1. `yaml.Load` into a `yaml.Node` reports an error for two documents and for a stream with no
      document. It accepts UTF-16 with a byte order mark, duplicate keys, keys with the same
      text, non-scalar keys and an alias cycle.
   2. An alias is a node of the kind `AliasNode` whose field `Alias` points to the anchored
      node. The library does not copy the anchored node, and an alias cycle is a cyclic graph.
   3. The `<<` key is a scalar with the tag `!!merge`, and its value stays an alias. The `Node`
      API applies no merge.
   4. The depth that the library gives to its depth check is the nesting of mappings and
      sequences, with 1 for the root collection. This is the measure of `json-depth`.
   5. The library has a depth limit of 10000 and an alias ratio check by default. Neither is a
      documented limit of this binding.
   6. `yaml.Dump` of a node tree with double-quoted string scalars, `WithIndent(2)` and
      `WithLineWidth(-1)` writes block style, keeps each string on one line, escapes control
      characters, and writes an empty sequence as `[]`. `yaml.Load` reads the output again.
   7. The `go.mod` of the library has no `require`, so `go get` adds only one module.
   8. The library runs the YAML test suite in `yts/`, and lists 66 known failing tests in
      `yts/known-failing-tests`. Its README states that it supports most of YAML 1.2.

## Goals / Non-Goals

**Goals:**

1. Pass the 31 corpus cases that need YAML, with no new expected failure.
2. Keep `go.yaml.in/yaml/v4` out of the build of a program that imports only `oscal/v1`.
3. Make each YAML parse result come from the existing JSON parse path, so that the two formats
   cannot drift.

**Non-Goals:**

1. A YAML validity check (a YAML form of `Valid`), a YAML document facade, and serialize options.
   The contract and [#15] ask for none.
2. A limit on the bytes of a YAML input. The binding sets no limit on the bytes of a JSON input
   either ([`docs/limits.md`](../../../docs/limits.md#input-size)).
3. The published API reference of `oscal/v1/yaml`. [APR-001] covers the package `oscal/v1` only,
   and [#15] does not ask for more. pkg.go.dev shows the godoc of the new package.

## Decisions

### 1. The public package is oscal/v1/yaml, with the package name yaml

Source: the decision comments of [#15] ("Layout: separate package in the same module", and the
recommendation `oscal/v1/yaml`, which no later comment changes).

The import path is `github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml`. The package name
`yaml` reads well at the call site (`yaml.Parse`, `yaml.Serialize`). Inside the package, the
library import gets the name `goyaml`. A caller that also imports a YAML library gives one of the
two an import name, as Go requires for each name collision.

The package has these files:

1. `doc.go`: the package godoc. It states that the import also makes the resolve operations of
   `oscal/v1` read YAML targets (decision 7), and names the limits.
2. `parse.go`: `Parse`, `ParseString`, `ParseFile` and the eight typed parsers ([YOP-001],
   [YOP-003], [YOP-004]).
3. `serialize.go`: `Serialize` ([YOP-005]).
4. `register.go`: the `init` function of decision 7.

Each parse function calls `yamljson.Convert(data)` (decision 3). On success, it gives the JSON
bytes to the function of `oscal/v1` with the same name: `oscal.Parse`, or the typed parser such as
`oscal.ParseCatalog`. `ParseString` converts the text with `[]byte(text)`. So each parse error of
the parse path, the version property of [PRS-027] and the type mismatch come from `oscal/v1`
without a change. The typed parsers return the wrapper types of `oscal/v1`, for example
`*oscal.CatalogDocument`.

### 2. The schema type lookup is a cursor over sets of schema nodes in internal/schemacheck

Source: finding 5 of the exploration comment of [#15] ("That function is the main new piece of
work"), and [YML-004].

A new file `internal/schemacheck/types.go` exports:

```go
// Cursor is the set of the schema objects that apply at one location of a document.
type Cursor struct{ id int32 }

// ScalarTypes is the set of scalar types that a `type` keyword names at a location.
type ScalarTypes uint8

const (
	String  ScalarTypes = 1 << iota // "string"
	Number                          // "number" or "integer"
	Boolean                         // "boolean"
)

func Root() Cursor                        // the location of the document root
func (c Cursor) Member(name string) Cursor // the location of the member name of an object
func (c Cursor) Item() Cursor              // the location of an item of an array
func (c Cursor) Types() ScalarTypes        // the scalar types that the set names
```

The table is built once, at the first call of `Root`, with `sync.OnceValue` from the bytes of the
embedded schema copy. The build has these steps:

1. Close a schema object: add it, and follow each `$ref`, each item of `allOf`, `anyOf` and
   `oneOf`, until no new object is added. The key of an object is its JSON pointer in the schema,
   so a cycle of references ends.
2. A cursor is one closed set, interned by its sorted list of pointers. Cursor 0 is the empty
   set: its `Types` is 0, and each of its transitions goes to cursor 0.
3. From the root set, a breadth-first walk makes the transitions: for each name in a
   `properties` member of an object of the set, `Member(name)` is the closure of the union of
   the property schemas, and `Item` is the closure of the union of the `items` schemas. A name
   that no object of the set has goes to cursor 0. `additionalProperties` is `false` in each
   object of the schema, and the schema has no `patternProperties`, so no other rule adds a
   schema.

After the build, the table is read-only, so the lookup is safe for use from several goroutines
with no lock. A single-or-many property gives a set that holds the object branch and the array
branch, so `Member` follows the object and `Item` follows the array.

A build that finds a `$ref` that is not local, or that names no definition, panics. The schema is
a byte copy of the archive, so such a schema is a defect of the binding, and a unit test runs the
build.

### 3. A new package internal/yamljson converts YAML to JSON text

Source: the recommended direction of the exploration comment of [#15] (the conversion code is in
`internal/`), and the decision comment "Decision: YAML library" (`go.yaml.in/yaml/v4` v4.0.0,
`Node` API).

`internal/yamljson` exports one function:

```go
// Convert reads one YAML document and returns the JSON text of [YML-005].
func Convert(data []byte) ([]byte, error)
```

It is the only package of the module, except `internal/conformance`, that imports
`go.yaml.in/yaml/v4`. It imports `internal/schemacheck`, `internal/oscalerr` and
`internal/jsontree` (for `MaxDepth` and `DepthLimit`), and has no reference to `oscal/v1`.
`Convert` runs these steps, in this order, and stops at the first that fails:

1. Check `utf8.Valid(data)` ([YML-002], scenario YML-002.04).
2. Call `goyaml.Load(data, &node, goyaml.WithPlugin(loaderlimits.New(loaderlimits.DepthFunc(f),
   loaderlimits.AliasNone())))`. The function `f` returns an error and sets a flag when the depth
   is over `jsontree.MaxDepth`. `AliasNone` turns off the ratio check of the library, because the
   limit of decision 4 takes its place. The default single-document mode of `Load` rejects zero
   and two documents.
3. Walk the root node with `schemacheck.Root()`, and write JSON into a `bytes.Buffer`:
   1. A mapping writes an object. For each pair, the key node, or its anchored node for an alias
      key, must be a scalar. The key text is its `Value`. A key text that the mapping already
      holds is a fault. The value goes with `cursor.Member(key)`.
   2. A sequence writes an array, and each item goes with `cursor.Item()`.
   3. An alias walks its anchored node at the location of the alias, with the cursor of the
      alias ([YML-009], scenario YML-009.01).
   4. A scalar takes the first type of [YML-004] that `cursor.Types()` names and that its
      `Value` matches. `String` matches each text. `Number` matches the RFC 8259 number grammar,
      `-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?`, and the walk writes the text unchanged.
      `Boolean` matches `true` and `false`. Each other scalar writes the text as a JSON string.
   5. The walk reads no tag and no style. `<<` is an ordinary key.
4. Return the bytes.

Step 3.4 writes a scalar that matches no named type as a string. So a plain `0x1BB` at a number
location becomes `"0x1BB"`, and the schema check of the parse path gives one entry at that
location ([YML-010]). This holds also for an empty scalar at an object location, which gives a
type failure at that location. The string is written with an escape for `"`, `\` and each
character below U+0020, and with no other escape, so the text is unchanged.

The walk is recursive. Its depth is at most `jsontree.MaxDepth` plus one, because of the depth
check of decision 4, so the recursion is bounded.

### 4. The limits of the YAML parse

Source: [PRS-010] (each limit is documented, and no other limit exists), [PRS-010.03], and "Left
to design: the alias expansion limit (name and value)" in the decision comment "Decisions: scope
and layout" of [#15].

1. `yaml-alias-nodes`, value 1000000 ([YOP-006]). The walk counts each node that it writes while
   it is inside one or more alias expansions: each mapping, sequence and scalar, with each key.
   When the count passes 1000000, `Convert` stops with
   `oscalerr.NewParseLimitError("yaml-alias-nodes", nil)`. The value is about five times the
   184,785 nodes of the NIST SP 800-53 rev5 catalog, the largest document that the binding
   measures. So a document that uses aliases to repeat content can expand to five such catalogs,
   and a nested alias attack stops after 1000000 nodes of work. The count makes the cost linear
   in the input plus the limit.
   `yaml-alias-bytes`, value 67108864 (64 MiB, [YOP-008]). The count of nodes does not bound the output
   size, because one scalar or key is one node of any length. So the walk also adds `len(text)`
   of each scalar and key that it writes inside an alias expansion, before it writes the text,
   and stops with `oscalerr.NewParseLimitError("yaml-alias-bytes", nil)` when the sum passes the
   value. Two limits keep each measure simple and testable, and the two together
   bound the time and the memory of the walk by a constant that does not depend on the input.
2. `json-depth`, the existing limit ([YOP-007]). The library check of step 2 stops the read of a
   collection over `jsontree.MaxDepth`. The walk of step 3 counts the depth with each alias read
   at its own location, and stops at a mapping or sequence over `jsontree.MaxDepth`. Both give
   `oscalerr.NewParseLimitError(jsontree.DepthLimit, nil)`, the error that `jsontree.Parse` gives
   for JSON. The library depth check uses the flag of `f`, and not the text of the library
   error, to tell this error from a syntax error.

`docs/limits.md` gets an entry for `yaml-alias-nodes` and one for `yaml-alias-bytes`. Each entry
names the operations `yaml.Parse`, `yaml.ParseString`, `yaml.ParseFile`, the eight typed YAML
parsers and, when the program imports `oscal/v1/yaml`, `ResolveImport`, `ResolveDocumentLink`,
`CheckRemoteConstraints` and `ResolveProfile`, and states that the budget is for each input or
target. The lists of operations for
`json-depth`, `constraint-work` and `constraint-failures` get the YAML parse operations. The
section "Input size" gets an item for the YAML parse operations.

### 5. A fault of the YAML reader is a parse error with no entry

Source: [YML-002], [YML-003], [YML-009], and [YOP-002].

Each fault of `Convert` that is not a limit is `oscalerr.NewParseError(message)`. The messages
have the form `yaml: line L, column C: <text>` when the fault has a node:

| Fault | Text of the message | Position |
|---|---|---|
| Not UTF-8 | `the YAML input is not valid UTF-8` | none |
| Error of `goyaml.Load` | `the YAML input is not well-formed: ` and the library text | in the library text when it has one |
| Non-scalar key | `a mapping key is not a scalar` | the key node |
| Duplicate key | `the mapping holds the key %q two times` | the second key node |
| Alias cycle | `the alias *%s is inside its own anchored node` | the alias node |

Each fault is fatal for the call, and the caller receives no document and the `*oscal.Error`
(`oscal.Error` is an alias of `oscalerr.Error`). The package writes no log, as `oscal/v1` writes
none.

The cycle check keeps the set of anchored nodes that the walk is inside, by pointer. An alias
whose anchored node is in the set is the fault. A node enters the set when the walk starts it and
its `Anchor` is not empty, and leaves the set when the walk ends it.

### 6. Serialize writes the compact JSON as a node tree

Source: [YML-008] (the binding chooses the style, the quoting, the indentation and the key order),
and the item "Serialization: building a node tree with double-quoted string scalars" of the
decision comment "Decision: YAML library" of [#15], which the spike checked (context 5.6).

`Serialize(doc)` runs these steps:

1. Call `oscal.Serialize(doc, oscal.Compact())`. Return its error unchanged, with no output. So
   a nil document and a value that no JSON text can represent give the errors of [OPS-005].
2. Read the bytes with `jsontree.Parse`. A failure is a defect of the encoder, so it panics, as
   `resolveDocumentTree` in `oscal/v1/resolve.go` does.
3. Build a `goyaml.Node` tree: an object is a block mapping with its members in order, an array is
   a block sequence, a string is a scalar with the tag `!!str` and `DoubleQuotedStyle`, a number
   is a plain scalar with its JSON text, and a boolean is a plain `true` or `false`. A key is a
   double-quoted scalar.
4. Call `goyaml.Dump(root, goyaml.WithIndent(2), goyaml.WithLineWidth(-1))`. An error of `Dump`
   has no category, and the function returns it wrapped as `oscal/v1/yaml: ...`. No input makes
   this error, so a unit test does not cover it.

A double-quoted string keeps its text for each schema type, and a number at a number location
reads back as the same JSON token. So the output reads back to an equal document ([YML-008],
scenario YML-008.02). The encoder writes no absent field, so the output holds no null
([YML-008], scenario YML-008.03).

### 7. The resolve operations read YAML through a hook that oscal/v1/yaml sets

Source: the answer of the user to the question of this step: choose registration, because the
decision of [#15] that a JSON-only program links no YAML parser rules out a direct import, and
separate YAML resolve operations would break REF-006.07 and REF-009.02.

`internal/reference` gets a file `yaml.go`:

```go
// yamlToJSON is the conversion of internal/yamljson when the program imports oscal/v1/yaml, and
// nil otherwise. Only SetYAML writes it, from an init function, so a read needs no lock.
var yamlToJSON func([]byte) ([]byte, error)

// SetYAML records the conversion of a YAML target. oscal/v1/yaml calls it from its init function.
func SetYAML(convert func([]byte) ([]byte, error))
```

The init function of `oscal/v1/yaml` calls `reference.SetYAML(yamljson.Convert)`. `oscal/v1`
imports neither `oscal/v1/yaml` nor `internal/yamljson`, so a program that imports only
`oscal/v1` links no YAML code ([ROP-012]).

The changes to `internal/reference/content.go`:

1. `candidates` takes the YAML types when `yamlToJSON` is not nil. The order is the order of
   [REF-006]: the `rlink` objects with no media type or a JSON type, then the `rlink` objects with
   a YAML type, each in document order, then the `base64` object with no media type, a JSON type
   or a YAML type.
2. `parseTarget` calls `parse(data)` when the first byte selects JSON. Otherwise, when
   `yamlToJSON` is not nil, it calls `yamlToJSON(data)` and then `parse` on the JSON text. The
   error of the conversion is returned unchanged, so a YAML fault of a target is a parse error
   ([ROP-012], scenario ROP-012.03). When `yamlToJSON` is nil, the message of the parse error
   becomes `the target %q is not JSON, and the program does not import oscal/v1/yaml`.
3. The comments of `isYAMLMediaType` and `candidates` state the two modes.

The godoc of `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and
`ResolveProfile` states that the operation reads a YAML target only when the program imports
`oscal/v1/yaml`, and that the limit `yaml-alias-nodes` then applies to the target. The godoc of
`Resolver` names the hook too.

### 8. The conformance runner offers YAML

Source: the done criterion of the decision comment "Decisions: scope and layout" of [#15], and
the YAML operations of the [corpus README].

1. `Case.YAML` becomes `*bool`. `Case.Skipped` returns true only when `YAML` is not nil and false
   ([CFR-001]). The reason of the result is `this binding offers YAML, and the case is for a
   binding without YAML`. `internal/reqstatus` keeps its call of `Case.Skipped`.
2. The `Adapter` gets four methods:

   ```go
   // YAMLRoundTrip parses the input with the YAML parse operation of its form, and returns the JSON
   // that oscal.Serialize gives for the result and the YAML that the YAML serialize operation gives.
   YAMLRoundTrip(in Input) (serializedJSON, serializedYAML []byte, err error)
   // YAMLParse parses the input with the YAML parse operation of its form.
   YAMLParse(in Input) error
   // YAMLParseFile parses the file at path with the YAML parse-from-file operation.
   YAMLParseFile(path string) error
   // YAMLParseTyped parses text with the typed YAML parser of documentType.
   YAMLParseTyped(text, documentType string) error
   ```

3. `operationFields` gets `yaml-round-trip` (`expected`, `expected-absent-keys`), `yaml-parse`
   (`expected-category`, `expected-min-failures`), `yaml-parse-file` (`expected-category`) and
   `yaml-parse-typed` (`expected-category`). `operationForms` gets `yaml-round-trip` (`bytes`,
   `path`) and `yaml-parse` (`bytes`).
4. For `yaml-round-trip`, the runner calls `YAMLRoundTrip` with the input, and compares the
   canonical form of `serializedJSON` with `expected`. Then it makes a second input of the same
   form from `serializedYAML`: the text, the bytes, or a file that it writes with `os.CreateTemp`
   and removes after the call. It calls `YAMLRoundTrip` again and compares the canonical form of
   the JSON with `expected`. For `expected-absent-keys`, it reads `serializedYAML` with
   `goyaml.Load` into a `Node` and fails when a mapping at any depth has a key in the list.
5. For `yaml-parse`, the runner checks the category, and for `expected-min-failures` the number of
   entries of the error, as it does for `parse`. For `yaml-parse-file`, it checks the category and
   that the message names the path, as it does for `parse-file`.
6. `oscal/v1/conformance_test.go` gets the bodies. They call only `oscal/v1/yaml` and `oscal/v1`.
   The import of `oscal/v1/yaml` in this external test package also sets the hook of decision 7
   for each test of `oscal/v1`, so the three `resolve-import` cases with `"yaml": true` read YAML
   through the existing `ResolveImport` method.

The expected-failure record stays empty. `corpus.cases` stays 572, and `corpus.failed` stays
empty.

### 9. The file read moves to internal/oscalerr

Source: item 4 of "Work that follows from the split" of the exploration comment of [#15] ("Move or
duplicate `readFile`"), and [YML-006], which requires the not-found condition of [PRS-002].

`readFile` of `oscal/v1/readfile.go` moves to `internal/oscalerr/readfile.go` as `ReadFile(path
string) ([]byte, error)`, with no change to its body. `oscal/v1` and `oscal/v1/yaml` call it. One
function then maps the errors of the platform to `ErrNotFound` and `ErrRead` for both formats.
`oscal/v1/readfile_test.go` moves with it.

### 10. The traceability record names the new identifiers with the prefix yaml.

Source: [SRF-003] (one entry for each public operation), and the gotcha of `AGENTS.md` that each
new exported identifier needs an entry.

The names `Parse` and `Serialize` are already entries of `oscal/v1`, and each entry name occurs
once. So the entries of the new package have the names `yaml.Parse`, `yaml.ParseString`,
`yaml.ParseFile`, `yaml.ParseCatalog` and the seven other typed parsers, and `yaml.Serialize`.
The record schema allows each name with no white space. `exportedOperations` in
`oscal/v1/traceability_test.go` also reads the directory `oscal/v1/yaml`, and adds the prefix
`yaml.` to each name that it finds there.

| Entry | Requirements |
|---|---|
| `yaml.Parse`, `yaml.ParseString` | YML-001, YML-002, YML-003, YML-004, YML-005, YML-009, YML-010, PRS-010 |
| `yaml.ParseFile` | YML-006, PRS-010 |
| The eight typed parsers | YML-007, PRS-010 |
| `yaml.Serialize` | YML-008 |

`go run ./internal/cmd/reqstatus` then writes the statuses. The hand-written `not-offered`
statuses of YML-002 to YML-010 give way to the derived `implemented`, because the derivation keeps
`not-offered` only for a requirement with no evidence.

## Error handling, input validation and invariants

The input of each YAML parse operation is untrusted bytes or text of any size. The validation is
the list of steps of decision 3, and each failure is the fatal parse error of decision 5 or a limit
error of decision 4. No step reads a file, a URL or an environment variable, and the conversion
keeps no state between calls, so it is safe for use from several goroutines.

| Operation | Failure | Caller receives |
|---|---|---|
| `Parse`, `ParseString`, typed parsers | A fault of decision 5 | No document, `ErrParse`, no entry |
| Same | Over `yaml-alias-nodes` or `json-depth` | No document, `ErrParse`, the limit property |
| Same | The parse path fails | The error of the `oscal/v1` function, unchanged |
| Typed parsers | A valid document of another type | `ErrDocumentTypeMismatch` from `oscal/v1` |
| `ParseFile` | A missing path, another read failure | `ErrNotFound`, `ErrRead` (decision 9) |
| `Serialize` | An error of `oscal.Serialize` | That error, no output |
| A resolve operation | A YAML target that fails | The parse error of the target, as for JSON |

The invariants and the layer that owns each:

1. Each YAML parse result is a JSON parse result. `oscal/v1/yaml` owns it, because each parse
   function ends in a call of the `oscal/v1` function with the same name.
2. The type of a scalar comes from the schema only. `internal/yamljson` owns it, because it is
   the one place that reads a YAML scalar.
3. `oscal/v1` does not link YAML. A test in `oscal/v1/yaml` owns the check (see "Testability").
4. Each limit is in `docs/limits.md`. The review of the change owns it, as for the existing
   limits.

## Testability

Unit tests, with no corpus:

1. `internal/schemacheck/types_test.go`: the build of the table, and the types at known locations:
   the metadata `version` (`String`), the `start` of a port range (`Number`), the `as-is` of a
   merge (`Boolean`), a member that the schema does not define (cursor 0), and a
   single-or-many property through `Member` and `Item`.
2. `internal/yamljson/convert_test.go`: each fault of decision 5, each scalar rule of
   [YML-004] with the scenarios YML-004.01 to YML-004.10, the alias rules of [YML-009], the key
   `<<`, the three limits with their boundaries (exactly 1000000 alias nodes passes, one more fails; exactly 67108864 alias bytes passes, one more fails),
   and the escape of strings.
3. `internal/reference/content_test.go`: the candidates and `parseTarget` with the hook nil and
   with a test conversion. A test sets the hook with a helper that restores nil at the end. The
   package does not import `oscal/v1/yaml`, so its other tests keep the mode without YAML.

Tests of the public package, in `oscal/v1/yaml`:

1. The scenarios of [YOP-001] to [YOP-008]. Name each in a trailing comment or in the subtest
   name, as `parse_test.go` and `remote_test.go` do, because `//spec:proves` accepts only a
   scenario of the pinned archive (for example YML-004.01). The same holds for ROP-012.
2. A test that runs `go list -deps github.com/cairn-proofs/oscal-bindings-go/oscal/v1` and fails
   when a line starts with `go.yaml.in/`. It proves the scenario ROP-012.06.
3. The scenarios ROP-012.01 to ROP-012.03 with `oscal.ResolveImport`, because this package sets
   the hook. ROP-012.04 and ROP-012.05 are tests of `internal/reference` (unit test 3), because
   each test binary of `oscal/v1` links `oscal/v1/yaml` through `conformance_test.go`.

Integration: the corpus run of `go test ./...` covers the 31 YAML cases and the five skipped cases
([CFR-001]).

## Risks / Trade-offs

1. [The library supports most of YAML 1.2, not all of it, and keeps some YAML 1.1 behavior] →
   The binding reads only the node tree, the scalar text and the positions. It reads no tag and
   no resolved type, so the 1.1 type rules have no effect. A difference of syntax gives a parse
   error or another scalar text. The corpus cases and the unit tests of decision 3 check the
   forms that OSCAL documents use. The contract ([YML-002]) makes only input that is not
   well-formed YAML 1.2 a parse error, so a valid YAML 1.2 input that the library rejects is a gap.
   The library is a settled decision of [#15]. Task 6.4 lists the gap, and the godoc of
   `oscal/v1/yaml` and `README.md` state it.
2. [The behavior of `oscal.ResolveImport` depends on an import of the program] → The godoc of
   each resolve operation, the godoc of `oscal/v1/yaml` and [ROP-012] state it. The message of
   the parse error names the package to import (scenario ROP-012.04).
3. [Valid UTF-8 can hold a character that YAML does not permit, such as NUL] → The library
   rejects a character that is not printable in YAML, and the result is a parse error. A unit
   test of `Convert` checks a NUL byte.
4. [The YAML path costs more than the JSON path: the library read, the walk, and then the JSON
   read] → The cost stays linear in the input plus the alias limit. The change adds no
   performance number to `docs/performance.md`, because no requirement sets one.
5. [The library error text can change in a later version] → No test compares the text of a
   library error. Tests check the category, the absence of entries and the line of the binding
   faults.

## Migration Plan

The change adds a package and a dependency, and changes no exported signature of `oscal/v1`. A
program that does not import `oscal/v1/yaml` keeps its behavior. Rollback is a revert of the
commit.

[#15]: https://github.com/cairn-proofs/oscal-bindings-go/issues/15
[APR-001]: ../../specs/api-reference/spec.md#requirement-apr-001-the-repository-publishes-the-api-reference-of-oscalv1-from-main
[CFR-001]: specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[corpus README]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/corpus/1.2.3/README.md#operations
[OPS-005]: ../../specs/document-operations/spec.md#requirement-ops-005-serialize-writes-a-document-in-the-pretty-or-the-compact-form
[PRS-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-002-parse-an-oscal-document-from-a-file-path
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-010.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-027-a-parse-error-carries-the-version-property-of-another-release
[REF-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-006-the-binding-reads-the-first-candidate-of-a-resource
[ROP-012]: specs/reference-operations/spec.md#requirement-rop-012-an-operation-reads-a-yaml-target-only-when-the-program-imports-oscalv1yaml
[SRF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-003-a-binding-records-the-requirement-that-covers-each-public-operation
[YML-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-002-a-yaml-input-is-one-yaml-12-document-in-utf-8
[YML-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-003-a-yaml-document-reads-as-a-json-value
[YML-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-004-the-schema-decides-the-type-of-each-scalar
[YML-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-005-parse-an-oscal-document-from-yaml-text-or-bytes
[YML-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-006-parse-an-oscal-document-from-a-yaml-file-path
[YML-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-008-serialize-an-oscal-document-to-yaml
[YML-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-009-aliases-tags-and-merge-keys-add-no-meaning
[YML-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-010-a-grammar-error-of-a-scalar-carries-the-location-of-the-scalar
[YOP-001]: specs/yaml-operations/spec.md#requirement-yop-001-parse-and-parsestring-read-a-document-from-yaml
[YOP-002]: specs/yaml-operations/spec.md#requirement-yop-002-a-fault-of-the-yaml-reader-is-a-parse-error-with-no-entry
[YOP-003]: specs/yaml-operations/spec.md#requirement-yop-003-parsefile-reads-a-yaml-document-from-a-path
[YOP-004]: specs/yaml-operations/spec.md#requirement-yop-004-a-typed-yaml-parser-returns-its-document-wrapper
[YOP-005]: specs/yaml-operations/spec.md#requirement-yop-005-serialize-writes-a-document-as-yaml
[YOP-006]: specs/yaml-operations/spec.md#requirement-yop-006-the-limit-yaml-alias-nodes-stops-alias-expansion
[YOP-007]: specs/yaml-operations/spec.md#requirement-yop-007-the-limit-json-depth-applies-to-a-yaml-input
[YOP-008]: specs/yaml-operations/spec.md#requirement-yop-008-the-limit-yaml-alias-bytes-stops-alias-expansion-by-size
