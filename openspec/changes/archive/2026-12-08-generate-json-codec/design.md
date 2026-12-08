# Design

## Context

The generator `internal/gen` writes one file, `oscal/v1/models_gen.go`. The file holds the types
of the naming manifest and nothing else. The types keep their `json` struct tags and have no JSON
method. See [proposal.md, Why](proposal.md#why) for the reason.

Three facts of the current code shape this design:

1. The JSON reader `internal/jsontree` makes a tree with the members in input order and the text
   of each number. `internal/schemacheck.Check` accepts or rejects that tree and gives the failure
   entries. Both work on the tree and do not import `oscal/v1`. The package `oscal/v1` may import
   both.
2. An error type for each category is in `internal/oscalerr`. `NewDocumentTypeMismatch(expected)`
   makes the mismatch error that [ERR-005] requires.
3. `TestTraceabilityRecord` lists the exported functions and the exported types of the package. It
   skips methods and unexported names. Methods that this change adds need no record entry.

In the pinned manifest, the branches of each union differ only in their distinguishing property. A
check of the 13 unions found no other field that is in one branch and not in the others.

## Goals / Non-Goals

**Goals:**

1. One decoding behavior. The parse path that `json.Unmarshal` runs is the parse path that the
   public operations of issue [#8] run.
2. A decoder and an encoder whose time is linear in the size of the document.

**Non-Goals:**

1. A public parse or serialize operation. Issue [#8] adds them.
2. A way to read an element, such as a `Metadata`, with `json.Unmarshal`. See decision 4.
3. YAML input and output.

## Decisions

### 1. The codec is in `models_gen.go`, and a hand-written file holds the runtime

The generator writes the decoder and the encoder into the same file as the types. A hand-written
file `oscal/v1/codec.go` holds what does not depend on the manifest: the writer, the readers of the
node kinds, and the parse path. The generated code only says which key goes to which field.

Alternatives:

1. Two new generated files, `decode_gen.go` and `encode_gen.go`. The command `gen` and its `-check`
   mode would write and compare three files, and the traceability test would need to know the new
   file names. One file keeps `Generate`, the drift check of [GEN-009] and the command unchanged.
   The check of the file compares the codec with no new code.
2. All code generated, with no runtime file. The generated file would repeat the same writer
   helpers for each type, and a defect in a helper would need a change of the generator.

### 2. The decoder reads a checked tree and treats a wrong tree as a bug

For each object type and each document type, the generator writes `decodeT(v jsontree.Value) T`.
The function makes one pass over the members of the object and sets the field that each key names.
A union gets `decodeU`, which selects the branch ([JCD-002]) and calls the decoder of the branch.
A single-or-many type gets a decoder that tests whether the node is an array. The decoder of
`OscalDocument` finds the body key at the root and calls the decoder of that wrapper.

The decoder runs only after `schemacheck.Check`. For that tree, the decoder never meets a missing
node kind, an unknown key or a value that is not in a closed enum. When it does, the check or the
decoder has a defect, so the decoder panics with a message that names the type and the key. The
package `internal/oscalerr` sets the same precedent: a panic marks a bug of the binding and not a
bad input. A fuzz test shows that no input reaches such a panic ([JCD-001]).

Alternatives:

1. Each decoder returns an error. This adds an error path for each field, and no input can use it.
   An error that no input can cause is not covered by any test.
2. A decoder that checks the tree itself. This repeats the schema check and gives two sources of
   truth for the failure entries.

### 3. A union takes the first branch when the object holds no distinguishing property

The generator reads the variants of the union from the manifest in manifest order. `decodeU` tests
each variant in that order and takes the first variant whose property the object holds. When the
object holds none, it takes the first variant. This is the case of [NAM-020]: an object without an
optional distinguishing property conforms to each branch.

The first variant is correct because the branches of a union have the same fields except for the
distinguishing property. An object without that property then fits the first branch and loses no
member. The encoder writes only the members that are set, so the round trip of such an object gives
the same members. A test reads the pinned manifest and the generated types and fails when a union
has a branch with a field that another branch does not have. The test tells a developer who moves
the pin that this decision needs a new look.

Alternatives:

1. Take the last variant, or the first in name order. Each is as correct as the first, and the
   manifest order is the order that a reader of the manifest sees.
2. A branch that records "no distinguishing property". This adds a type to each union that no
   contract requirement asks for.

### 4. `UnmarshalJSON` is on the eight document wrappers only

`UnmarshalJSON` on a document wrapper calls `parseDocument(data)`. That function runs the three
steps of [JCD-001]: `jsontree.Parse`, `schemacheck.Check` and the decoder of `OscalDocument`. The
method then tests the concrete type of the result. When it is the type of the receiver, the method
copies the value into the receiver. When it is another wrapper, the method returns
`oscalerr.NewDocumentTypeMismatch` with the body key of the receiver, such as `catalog`.

The parse path is defined for a document, because the root key selects the schema wrapper. No part
of the binding checks an element against its own schema yet. A decoder for an element type that
skips the schema check would accept input that the contract rejects. The element operations of
issue [#11] add the check and a conforming way to read an element. This change therefore adds no
`UnmarshalJSON` to the other types, and `doc.go` says so.

Alternatives:

1. `UnmarshalJSON` on each struct, with the decoder and no schema check. It gives a second parse
   behavior that is weaker than the first.
2. `UnmarshalJSON` on each struct that always returns an error. It blocks the default behavior of
   `encoding/json`, but it adds an error situation that no requirement describes.

### 5. `MarshalJSON` has a value receiver and returns the compact form

A value receiver is in the method set of the value and of the pointer. `json.Marshal` of a
`CatalogDocument` that is not addressable then still calls the method. A pointer receiver would
leave that call to the default behavior, which does not conform.

`encoding/json` compacts the bytes that a `MarshalJSON` method returns, and `json.MarshalIndent`
indents them again. A pretty result from the method would be lost in both. The method therefore
returns the compact form. `json.Marshal` also writes `<`, `>` and `&` as `\u003c`, `\u003e` and
`\u0026` in the output of the method. The text differs and the document does not, so tests compare
documents in their canonical form, and [JCD-007] says equivalent and not equal.

The generated method is one line: `return render(false, func(e *encoder) { encodeT(e, &v) })`.

### 6. The writer makes the compact form, and `json.Indent` makes the pretty form

The `encoder` type of `codec.go` appends to one `[]byte`. It has a method for each node kind. It
writes the separators, and it keeps the first error. A string is valid when `utf8.ValidString` is
true. The writer escapes `"`, `\` and each character below U+0020, and writes each other character
as UTF-8. A number text is valid when `jsontree.Parse` of the text gives a `jsontree.Number` with
that same text, so the encoder and the reader use one number grammar.

`render(pretty, write)` runs `write`, returns the error of the writer if there is one, and for the
pretty form passes the bytes through `json.Indent` with two spaces. `json.Indent` changes white
space only, so [JCD-004] holds by construction: the two forms hold the same document, an empty
object and an empty array have no line break, and a colon has one space after it.

The writer counts the arrays and objects that are open. When the count passes 1000, it keeps an
error. This is the limit `json-depth` of `docs/limits.md`, with the same value and the same
measure as for the reader. A model that holds itself, such as a group in its own `Groups` list,
then gives an error and not a stack overflow, which no code can catch. A document that the parse
path accepted has at most 1000 levels, so the limit never stops the output of a parsed document.
The error has no category, as [JCD-005] states, and `docs/limits.md` lists the encoder as an
operation that applies the limit ([PRS-010]).

The encoder never uses `encoding/json` to read or write a generated type. `json.Indent` works on
bytes. The gotcha of `AGENTS.md` about `encoding/json` stays true for the types.

Alternatives:

1. A writer with its own indent code. It would be 40 lines that `json.Indent` already covers, with
   the same output.
2. `encoding/json` to marshal a map of the fields. It loses the member order and the number text.

### 7. A field is written by its position in the model, not by its zero value alone

The generator gives each field type the write rule that [GEN-002] sets for its zero value:

1. A pointer, and a `json.Number` that is optional: absent when nil or empty.
2. An optional slice: absent when it has no item.
3. An optional union: absent when nil.
4. A required field: always written. A required slice with no item is written as `[]`, a required
   `json.Number` with empty text is an error, and a required string with empty text is written as
   `""`.

An absent value is never `null` ([JCD-003]). A nil union inside a list is an error ([JCD-005]).
The schema allows a list with no item for some properties and not for others. The encoder does not
check this, because the schema check is the place for that rule, and the encoder gives the caller a
value that the caller built.

### 8. The adapter gets a temporary `RoundTrip` body, and a test file exports the parse path

The adapter lives in the package `oscal_test`, so it cannot call `parseDocument`. A file
`oscal/v1/export_test.go` in the package `oscal` gives the adapter a variable that holds the
function. The file is compiled in tests only and adds no public name.

The body of `RoundTrip`:

1. Generic parse: the exported test variable on `in.Bytes`.
2. Typed parse: `json.Unmarshal` of `in.Bytes` into a new wrapper that `documentType` names.
3. Serialize: `json.Marshal` of the result of step 1.
4. Return the output and `true`. The error of step 1 or step 2 is the error of the case.

The runner reads the input file for each input form and gives the bytes to the adapter. For the
form `path`, the case tests the parse-from-file operation of issue [#8], which does not exist yet.
The adapter therefore returns `conformance.ErrNotImplemented` when `in.Form` is `path`, and the
case `round-trip/catalog-path` stays in the record. Issue [#8] removes it.

The body is temporary, as the body of `Parse` is. Issue [#8] replaces both with the public
operations. The comment of the adapter and the header of
`oscal/v1/testdata/conformance-expected-failures.txt` say so.

### 9. Tests

1. A test for each scenario of [JCD-001] to [JCD-007].
2. A test over the valid documents of the conformance corpus: the decoder result, encoded and
   decoded again, equals the first result with `reflect.DeepEqual`.
3. The test of done-when 2 of issue [#7]: for each valid document, `json.Unmarshal` into the typed
   wrapper equals `parseDocument` with `reflect.DeepEqual`, and `json.Marshal` of the result has
   the canonical form of the compact output of the encoder.
4. A fuzz test on `parseDocument`. For each input: no panic. For each accepted input: the encoder
   gives no error, and the parse path accepts the output and decodes it to an equal value. The seed
   corpus has the valid documents of the conformance corpus.
5. The test of decision 3 on the branches of the unions.
6. Generator tests in `internal/gen`: the generated source parses as Go, each struct type and the
   single-or-many type has `MarshalJSON`, only the eight wrappers have `UnmarshalJSON`, and a key
   with a quote and a backslash stays a valid Go string literal ([GEN-008]).
7. `go run ./internal/cmd/gen -check` shows no drift ([GEN-009]).
8. The 17 `round-trip/` cases of the corpus that do not have the form `path` pass through
   `TestConformance`. The case `round-trip/catalog-path` stays in the record.

## Risks / Trade-offs

1. [`encoding/json` checks the syntax before it calls `UnmarshalJSON`] → For input that is not
   valid JSON, `json.Unmarshal` returns its own `*json.SyntaxError`, not a parse error of this
   package. The same holds for nesting over 10000 levels, which is above the limit of 1000 that the
   reader applies ([PRS-010]). `doc.go` says this. The parse operations of issue [#8] report each
   such input as a parse error ([ERR-004]), because they call the parse path with the raw bytes.
2. [The parse path has no constraint step yet] → A document that fails the constraint manifest
   is accepted by `json.Unmarshal` into a wrapper, as the adapter of `Parse` accepts it today. The
   issues #9 and #10 add the step, and [JCD-001] changes with them. `doc.go` says that the parse
   path does not evaluate the constraint manifest yet.
3. [A decoder panic on a tree that the schema check accepted] → The corpus test, the fuzz test and
   the unit tests cover each kind of node. A panic would show a defect of the check.
4. [A pin move adds a union branch with its own field] → The test of decision 3 fails and names the
   union.
5. [A model that the caller builds cannot be written] → The encoder returns an error and no
   output. This includes a model that holds itself, which the depth limit of decision 6 stops. The
   error has no category, because the error model lists no situation for it. This matches the way
   `encoding/json` reports an unsupported value.
6. [A value receiver copies a large struct for each call of `MarshalJSON`] → The copy is one
   shallow copy of a struct for each call. Slices and pointers inside it are not copied.
7. [A type that is not a document wrapper keeps the default reading of `encoding/json`] →
   `json.Unmarshal` into such a type drops unknown members, which [MDL-008] forbids, and reads a
   single-or-many value in a wrong form. This follows from decision 4 and is accepted. `doc.go`
   tells the caller not to read an element with `json.Unmarshal`. The element operations of issue
   [#11] can remove the gap.

[#8]: https://github.com/cairn-proofs/oscal-bindings-go/issues/8
[#11]: https://github.com/cairn-proofs/oscal-bindings-go/issues/11
[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[ERR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-005-a-document-of-another-type-is-a-document-type-mismatch
[MDL-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/model-derivation/spec.md#requirement-mdl-008-models-reject-unknown-fields-strict-coverage
[GEN-002]: ../../specs/model-generation/spec.md#requirement-gen-002-an-object-entry-is-a-struct-with-one-field-for-each-property
[GEN-008]: ../../specs/model-generation/spec.md#requirement-gen-008-a-manifest-string-goes-into-the-code-only-as-a-name-or-an-escaped-literal
[GEN-009]: ../../specs/model-generation/spec.md#requirement-gen-009-the-committed-generated-code-equals-the-generator-output
[NAM-020]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-020-a-distinguishing-property-identifies-a-branch-only-when-an-object-holds-it
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[JCD-001]: specs/json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[JCD-002]: specs/json-codec/spec.md#requirement-jcd-002-the-decoder-keeps-the-forms-that-the-contract-compares
[JCD-003]: specs/json-codec/spec.md#requirement-jcd-003-the-encoder-writes-the-forms-that-the-contract-requires
[JCD-004]: specs/json-codec/spec.md#requirement-jcd-004-the-encoder-has-a-pretty-form-and-a-compact-form
[JCD-005]: specs/json-codec/spec.md#requirement-jcd-005-the-encoder-reports-a-value-that-no-oscal-json-text-can-represent
[JCD-006]: specs/json-codec/spec.md#requirement-jcd-006-a-document-wrapper-reads-json-through-the-parse-path
[JCD-007]: specs/json-codec/spec.md#requirement-jcd-007-a-generated-type-writes-json-through-the-encoder
