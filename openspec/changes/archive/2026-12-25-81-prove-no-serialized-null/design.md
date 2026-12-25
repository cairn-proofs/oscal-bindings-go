# Design

## Context

See [proposal.md](proposal.md) for the motivation. The change adds one test that registers the
scenario SER-001.04 of [SER-001]. It changes code only if the test finds a path that writes null.

The binding offers four serialization paths:

1. `oscal.Serialize(doc)` writes the pretty form. `oscal/v1/serialize.go` calls `render(true, ...)`
   with the generated encoder.
2. `oscal.Serialize(doc, oscal.Compact())` writes the compact form through the same encoder.
3. `yaml.Serialize(doc)` in `oscal/v1/yaml/serialize.go` calls `oscal.Serialize` in the compact
   form, reads the output with `jsontree.Parse`, and converts the tree to YAML nodes. Its function
   `toNode` panics for a `jsontree.Null`, so this path writes null only if the JSON encoder does.
4. `json.Marshal` of a generated type calls its `MarshalJSON` method. The method calls
   `render(false, ...)` with the same encoder (JCD-007 in `openspec/specs/json-codec/spec.md`).

A survey of the code finds no path that writes null:

1. The generated encoder in `oscal/v1/models_gen.go` writes an optional pointer field only when the
   pointer is not nil, and an optional list only when it has an item (JCD-003). The text `null` is
   not in `oscal/v1/models_gen.go`.
2. No generated field has the type `any` or a map type. The file has 14 generated interface types.
   `OscalDocument` holds one of the eight document wrappers. The other 13, such as `CatalogGroup`
   and `ConfidenceScore`, are union types. The encoder writes an optional union
   field only when it is not nil, for example `if v.ConfidenceScore != nil`. For a nil item of a
   union list, the encoder calls `badUnion`, and the path returns an error and no output
   (JCD-005.01).
3. In `oscal/v1/codec.go`, the text `null` occurs only in `kindName`, which names the kind of a
   node in a panic message of a reader.

The test proves this result for each path. The existing checks are weaker: the proposal names
them.

## Goals / Non-Goals

**Goals:**

1. One test proves SER-001.04 on each of the four paths, with inputs that have absent optional
   fields, and registers the scenario with `//spec:proves SER-001.04`.
2. A second test proves that the null check of the first test finds a null.

**Non-Goals:**

1. The change does not add a requirement or a scenario to a binding-local spec. The change sets
   `skip_specs: true`.
2. The change does not add a citation of SER-001 to an operation entry of
   `openspec/traceability.json`. The issue lists no such change, and SER-001 has the status
   `implemented` from corpus cases today.
3. The change does not replace the null checks of the existing tests.

## Decisions

### 1. The test is in `oscal/v1/yaml/serialize_test.go`

The new test function `TestNoSerializationPathWritesNull` is in the external test package
`yaml_test`, in `oscal/v1/yaml/serialize_test.go`. Reason: only a package that imports both
`oscal/v1` and `oscal/v1/yaml` can call all four paths. `oscal/v1` must not import `oscal/v1/yaml`
(code map item 1 of `AGENTS.md`). The file already holds the tests of `yaml.Serialize`, and the
package already has the helper `corpusDocuments` in `oscal/v1/yaml/parse_test.go`.

The scanner of `internal/reqstatus` reads the directives of an external test package. For
example, `oscal/v1/yaml/report_test.go` registers `YML-012.08` in the same package.

The doc comment of the test states what it checks, and its last lines are an empty comment line
and `//spec:proves SER-001.04`, as the section "The requirement statuses" of `DEVELOPING.md`
states.

### 2. The inputs

The test uses two kinds of input. Each one is a document that conforms to the schema, because
[SER-001] applies to such a document only.

1. A document that the test builds in Go, `absentFieldsCatalog`. It is a `*oscal.CatalogDocument`
   with these values:
   1. `Schema` is nil.
   2. `Catalog.Uuid` is `11111111-1111-4111-8111-111111111111`.
   3. `Catalog.Metadata` has only the required fields: `Title` `Example`, `LastModified`
      `2024-01-02T03:04:05Z`, `Version` `1.0` and `OscalVersion` `1.2.3`. Each optional field is
      nil.
   4. `Catalog.Params` is an empty list that is not nil, `[]oscal.Parameter{}`.
   5. `Catalog.Controls` holds one `oscal.Control` with `Id` `c1`, `Title` `T`, a nil `Class`, an
      empty list that is not nil in `Props` (`[]oscal.Property{}`), one part with `Name` `statement` in
      `Parts`, and nil in each other list. The part has only its name: the constraint manifest requires a
      control to have a statement part or a status property, and a statement part with no optional field
      keeps the empty `Props` list.
   6. `Catalog.Groups` and `Catalog.BackMatter` are nil.

   Reason: this document has both forms of an absent optional field, a nil pointer and an empty
   list, at three levels of nesting. The test checks that `oscal.Parse` of the compact output
   succeeds. That check fails the test if the built document does not conform to the schema.
2. Each valid JSON document of the pinned corpus. The helper `corpusDocuments` gives them, and the
   test reads each one with `oscal.Parse`. The pinned corpus has 39 such files in
   `corpus/1.2.3/documents/valid/`, and `internal/followup.Documents` lists none of them today.
   Reason: these documents cover the eight document types, and each one leaves many optional
   fields absent. The test does not hard-code the count.

The test runs one subtest for each input. The name of the built document is `built-catalog`, and
the name of a corpus document is the key that `corpusDocuments` gives.

### 3. The four paths in each subtest

For each input `doc`, the subtest gets four outputs:

1. `pretty`: `oscal.Serialize(doc)`.
2. `compact`: `oscal.Serialize(doc, oscal.Compact())`.
3. `json.Marshal`: `json.Marshal(doc)`, where `doc` has the static type `oscal.OscalDocument`. This
   is the form of JCD-007.02, a document in an interface.
4. `yaml`: `yaml.Serialize(doc)`.

The test covers `json.Marshal` in addition to the two operations that issue [#81] names. Reason:
[SER-001] requires the rule on each serialization path that the binding offers, and JCD-007 makes
`json.Marshal` of a generated type one of these paths.

An error from a path fails the subtest with `t.Fatalf`, and the message names the path and the
error. An error is not an expected result, because each input is valid.

### 4. The null check reads the output as a tree

The test parses each output and walks the tree. It does not search the text for `null`. Reason: a
string value can hold the text `null`, so a text search gives a false failure or, if it skips such
a document, no proof.

1. JSON outputs (`pretty`, `compact` and `json.Marshal`): the helper `jsonNulls` reads the output
   with `jsontree.Parse` from `internal/jsontree`. A parse error fails the subtest. The helper walks
   each `jsontree.Object` member and each `jsontree.Array` item, and returns the location of each
   `jsontree.Null` as a JSON Pointer text, for example `/catalog/metadata/remarks`.
2. The YAML output: the helper `yamlNulls` reads the output with `goyaml.Unmarshal` of
   `go.yaml.in/yaml/v4` into a `goyaml.Node`. A parse error fails the subtest. The helper walks
   the `Content` of each node, and returns the location of each `goyaml.ScalarNode` whose
   `ShortTag()` is `!!null`. In a mapping node, the location step is the key text. In a sequence
   node, the step is the index.

The subtest calls `t.Errorf` once for each null, with the path name and the location. Thus one run
reports each null on each path.

A second test, `TestNullHelpersFindEachNull`, checks the helpers themselves. Reason: a null
check that never fires proves nothing. It gives `jsonNulls` the text `{"a":[1,null],"b":null}`
and expects the locations `/a/1` and `/b`. It gives `yamlNulls` the text `a: [1, null]` followed
by the line `b: ~` and expects the locations `/a/1` and `/b`. It also gives `yamlNulls` the text
`a: "null"` and expects no location, because a quoted scalar is a string.

Both libraries are already in the module: `oscal/v1/yaml/serialize.go` imports
`internal/jsontree` and `go.yaml.in/yaml/v4`. The test adds no dependency to `go.mod`.

### 5. A path that writes null

The generator `internal/gen` writes the encoders. Thus a null that the test reports most likely
comes from the generator.
The fix goes into the template or the code of `internal/gen` that writes the encoder of that
field, so that the encoder omits the field when it has no value, as JCD-003 states. Then
`go run ./internal/cmd/gen` writes `oscal/v1/models_gen.go` again. Do not edit
`oscal/v1/models_gen.go` by hand (gotcha 1 of `AGENTS.md`). If the cause is in
`oscal/v1/codec.go` or `oscal/v1/yaml/serialize.go`, fix it there. The survey of the context
section expects no such fix.

### 6. The records

The change does not change a corpus case, an adapter method or
`oscal/v1/testdata/conformance-expected-failures.txt`. Thus the corpus run gives the same result,
and the statuses stay the same: SER-001 is `implemented` today from the corpus cases
`round-trip/minimal-catalog` and `round-trip/component-definition`. The tasks run the refresh
steps that the issue asks for, and check that `openspec/traceability.json` and
`docs/conformance.md` have no change. A change in these files shows an unexpected effect and stops
the task.

## Risks / Trade-offs

1. [A new valid corpus document in a later pin holds a field that the encoder writes as null] →
   The test reads each valid corpus document, so it fails on the pin move that brings such a
   document.
2. [`internal/followup.Documents` lists a corpus document later] → `corpusDocuments` skips a
   listed document, so the test does not check it until its issue closes. The built document still
   checks each path.
3. [The test runs four serializations and two parses for each of 39 documents] → The existing test
   `TestSerializeThenParseRoundTrips` does similar work for the same documents. The cost is in the
   same order.

[#81]: https://github.com/cairn-proofs/oscal-bindings-go/issues/81
[SER-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-001-serialization-output-conforms-to-the-schema
