# Proposal

## Why

Issue [#7], a part of [#1], makes the generated types read and write OSCAL JSON as the contract
requires. The types have `json` struct tags and no JSON methods. Thus `encoding/json` does not
conform to the contract for these types:

1. It writes `null` for a nil list that the schema requires, against [SER-002].
2. It writes a single-or-many value as `{"Items":...}`, against [MDL-012].
3. It ignores an unknown field, against [MDL-008].
4. It cannot fill a union interface.

This change fixes items 1 and 2 for every generated type, and items 3 and 4 for the document
wrappers. A type that is not a document wrapper keeps the default reading of `encoding/json`,
because no element check exists yet. `doc.go` says so.

The public parse and serialize operations of issue [#8] need a decoder and an encoder that conform.
Issue [#8] depends on this change.

## What Changes

1. The generator writes a decoder. It turns a tree that passed the schema check ([#5], [#6]) into
   the typed model. The decoder selects the branch of a union by its distinguishing property. It
   sets `Single` for a single-or-many value that the input wrote as one item. It keeps the value of
   an open enum, the text of a datetime and the text of a number.
2. The generator writes an encoder. It writes OSCAL property keys, omits each absent field, writes
   no `null`, writes a single-or-many value in the form that `Single` records, and writes a
   datetime and a number as their text. It has a pretty form and a compact form ([SER-003]).
3. A value that no OSCAL JSON text can represent gives an encoder error. Five conditions cause it:
   a nil union that the output needs, a `Single` value that has not one item, a number text outside
   the JSON number grammar, a string that is not valid UTF-8, and output that nests deeper than the
   limit `json-depth`. The last condition stops a model that holds itself, which would otherwise
   end the process with a stack overflow. A method that returns an error needs this rule to be
   correct.
4. `UnmarshalJSON` of each of the eight document wrapper types runs the full parse path: read the
   tree, check it against the schema, decode. The wrapper of another document type gives the
   document-type mismatch error ([ERR-005]).
5. `MarshalJSON` of each generated struct type and of the single-or-many type writes the compact
   form of the encoder.
6. The conformance adapter gets a temporary `RoundTrip` body. 17 of the 18 `round-trip` cases
   leave the record of expected failures. The case `round-trip/catalog-path` stays, because it
   needs the parse-from-file operation of issue [#8]. Issue [#8] replaces the body.
7. The documentation loses the statement that `encoding/json` does not conform. `README.md`,
   `docs/limits.md`, `AGENTS.md` and the knowledge base in `.agents/summary` change to match.

This change adds no exported function and no exported type. The public operations of issue [#8]
call the decoder and the encoder.

## Capabilities

### New Capabilities

- `json-codec`: the parse path that decodes a checked tree, the forms that the decoder keeps, the
  forms that the encoder writes, the encoder errors, and the JSON methods of the generated types.

### Modified Capabilities

None. The requirements of `model-generation` do not change. The generated file `models_gen.go`
holds the decoder and the encoder, so the check of [GEN-009] covers them.

## Impact

1. The generator `internal/gen` writes the decoder and the encoder into `oscal/v1/models_gen.go`.
2. A new hand-written file in `oscal/v1` holds the writer, the decoder helpers and the parse path.
   The package `oscal/v1` imports `internal/jsontree` and `internal/schemacheck`.
3. A new test file `oscal/v1/export_test.go` gives the adapter access to the parse path. It adds no
   public name.
4. `openspec/traceability.json` needs no new entry. Methods and unexported names are not public
   operations ([SRF-002]).
5. `oscal/v1/testdata/conformance-expected-failures.txt` loses 17 `round-trip/` lines.
6. A new prefix `JCD` in `openspec/spec-ids.yaml`.
7. No new dependency.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#5]: https://github.com/cairn-proofs/oscal-bindings-go/issues/5
[#6]: https://github.com/cairn-proofs/oscal-bindings-go/issues/6
[#7]: https://github.com/cairn-proofs/oscal-bindings-go/issues/7
[#8]: https://github.com/cairn-proofs/oscal-bindings-go/issues/8
[ERR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-005-a-document-of-another-type-is-a-document-type-mismatch
[GEN-009]: ../../specs/model-generation/spec.md#requirement-gen-009-the-committed-generated-code-equals-the-generator-output
[MDL-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/model-derivation/spec.md#requirement-mdl-008-models-reject-unknown-fields-strict-coverage
[MDL-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/model-derivation/spec.md#requirement-mdl-012-a-property-that-holds-one-item-or-a-list-of-items-is-a-single-or-many-type
[SER-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-002-serialization-never-emits-null
[SER-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-003-pretty-output-by-default-compact-output-on-request
[SRF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-002-a-binding-local-operation-adds-no-contract-behavior
