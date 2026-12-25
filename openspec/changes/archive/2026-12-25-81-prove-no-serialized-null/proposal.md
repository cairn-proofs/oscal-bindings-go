# Proposal

## Why

Issue [#81] is part of the pin move to `0.14.0+oscal.1.2.3` ([#75]). In that release, the
requirement SER-002 folds into [SER-001]. The scenario SER-002.02 becomes SER-001.04 "No path writes
null", with the same words: when a document with absent optional fields is serialized through any
path, the output contains no null values.

No corpus case cites SER-001.04, and no test of this binding registers it. The record
`openspec/traceability.json` gives SER-001 the status `implemented` today. The evidence is the
corpus cases `round-trip/minimal-catalog` (SER-001.03) and `round-trip/component-definition`
(SER-001.01). Thus no evidence proves SER-001.04.

The existing tests check for null only in part:

1. `TestEncodeAbsentOptionalField` in `oscal/v1/codec_test.go` checks one `Control` through the
   internal encoder, not through a public operation.
2. `TestSerializeThenParseRoundTrips` in `oscal/v1/yaml/serialize_test.go` searches the YAML output
   for the text `null`. It does not check a document whose text holds `null`, for example in a
   string.

## What Changes

1. A new test registers SER-001.04 with `//spec:proves SER-001.04`. It serializes documents with
   absent optional fields through each serialization path that the binding offers: `Serialize` in
   the pretty form and in the compact form, `yaml.Serialize`, and `json.Marshal` of the document.
   It parses each output and fails for each null value that it finds. The test covers
   `json.Marshal` in addition to the two operations that issue [#81] names. Reason: [SER-001]
   requires the rule on each serialization path that the binding offers, and the binding-local
   requirement JCD-007 makes `json.Marshal` of a generated type one of these paths.
2. If the test finds a path that writes null, the change fixes that path. The code survey of the
   design finds no such path, so the change is expected to add only the test. Issue [#81] states
   this expected result in its open point 1.
3. `go run ./internal/cmd/reqstatus` derives the statuses again. SER-001 stays `implemented`, now
   also with the evidence of the new test.
4. The steps of the section "The corpus result" of `DEVELOPING.md` refresh `corpus`, `badge` and
   `docs/conformance.md`. The change does not change the corpus run or a status, so these files
   are expected to stay the same.

The change adds no public identifier and changes no behavior. It is not breaking.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change sets `skip_specs: true`. The contract requirement [SER-001] states the full rule,
and the change adds only a test that proves it. The binding-local requirement JCD-003 of
`openspec/specs/json-codec/spec.md` already states that the encoder writes no `null`. The issue
lists no change to a binding-local spec.

## Impact

1. Tests: two new test functions in `oscal/v1/yaml/serialize_test.go`: the test of SER-001.04
   and a test of its null check.
2. Code: none, unless the test finds a path that writes null.
3. Records: `openspec/traceability.json` and `docs/conformance.md`, refreshed with no expected
   change.
4. Public API: none.

[#75]: https://github.com/cairn-proofs/oscal-bindings-go/issues/75
[#81]: https://github.com/cairn-proofs/oscal-bindings-go/issues/81
[SER-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-001-serialization-output-conforms-to-the-schema
