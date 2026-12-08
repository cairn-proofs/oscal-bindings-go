# Tasks

## 1. The writer ([JCD-004], [JCD-005])

- [x] 1.1 Add `oscal/v1/codec.go` with the `encoder` type of design decision 6. It has a method for
  an object, an array, a string, a number and a boolean, and it keeps the first error. Check with
  unit tests: a string with `"`, `\`, each character from U+0000 to U+001F, U+2028 and U+00E9 is
  written as design decision 6 states, the byte `0xFF` gives an error (scenario JCD-005.04), and a
  number text is accepted for `0`, `-0` and `1.5e3` and rejected for `01`, `+1`, `.5`, `abc`, the
  empty text, ` 1` and `1 ` (scenario JCD-005.03). Add the depth count of design decision 6, and
  check that 1000 open levels are accepted and the 1001st gives an error.
- [x] 1.2 Add `render(pretty, write)` to `codec.go`. Check with unit tests for scenarios JCD-004.01
  and JCD-004.02, with a case for an empty object and an empty array, and with a case that the
  canonical form of the pretty output equals the canonical form of the compact output. Use
  `conformance.Canonical` for the canonical form.

## 2. The encoder generator ([JCD-003], [JCD-005], [JCD-007])

- [x] 2.1 Add the emission of the encoders to `internal/gen`. Emit `encodeT(e *encoder, v *T)` for
  each object and document type, with the write rules of design decision 7 for a string, a boolean,
  a number, an enum, a struct, a slice and a pointer. In the same task, emit the encoder of each
  union, the encoder of the single-or-many type, and the encoder of `OscalDocument`, because the
  object encoders call them. Run `go generate ./oscal/v1`. Check that `go build ./...` passes, that
  a test in `internal/gen` parses the generated source with `go/parser`, and with unit tests for
  scenarios JCD-003.04, JCD-003.05, JCD-005.01, JCD-005.02 and JCD-005.05.
- [x] 2.2 Emit `MarshalJSON` with a value receiver for each struct type and for the single-or-many
  type, as design decision 5 states. Check with `oscal/v1/codec_test.go` for scenarios JCD-003.01 to
  JCD-003.03, JCD-003.06 and JCD-007.01 to JCD-007.04. Check with a test in `internal/gen` that
  each struct type and the single-or-many type has a `MarshalJSON` method, and no other type has
  one.

## 3. The decoder generator ([JCD-002])

- [x] 3.1 Add the readers of the node kinds to `codec.go`. Each reader returns the Go value of its
  kind and panics with a message that names the wanted kind and the found kind. Check with a unit
  test for each reader, for the right kind and for a wrong kind.
- [x] 3.2 Add the emission of the decoders to `internal/gen`. Emit `decodeT(v jsontree.Value) T` for
  each object and document type, as design decision 2 states. An enum is a conversion of the
  string. A number is a `json.Number` of the node text. In the same task, emit the decoder of each
  union as design decision 3 states, the decoder of the single-or-many type, and the decoder of
  `OscalDocument`, because the object decoders call them. Run `go generate ./oscal/v1`. Check that
  `go build ./...` passes, and check scenarios JCD-002.01 to JCD-002.06 with unit tests that decode
  a hand-built tree. Add a test that reads the pinned manifest and the generated types, and fails
  when a union has a branch with a field that another branch does not have, except for the
  distinguishing property.

## 4. The parse path and the wrappers ([JCD-001], [JCD-006])

- [x] 4.1 Add `parseDocument(data []byte) (OscalDocument, error)` to `codec.go`, with the three
  steps of [JCD-001]. Check scenarios JCD-001.01 and JCD-001.02 with unit tests. Check that input
  that is not valid UTF-8, and input with nesting over 1000 levels, each give a parse error that is
  not a lower-level error.
- [x] 4.2 Emit `UnmarshalJSON` with a pointer receiver for each of the eight document wrappers, as
  design decision 4 states. Check scenarios JCD-006.01 to JCD-006.03 with unit tests. Check with a
  test in `internal/gen` that exactly the eight wrappers have an `UnmarshalJSON` method.

## 5. Equivalence, round trip and fuzz ([JCD-001], [JCD-006], [JCD-007])

- [x] 5.1 Add a test over each `.json` file in `documents/valid` of the conformance corpus in the
  pinned archive. Check three things for each file. The decoder result, encoded and decoded again,
  equals the first result with `reflect.DeepEqual`. `json.Unmarshal` into the typed wrapper equals
  the result of `parseDocument`. `json.Marshal` of that result has the canonical form of the
  compact output of the encoder.
- [x] 5.2 Add `FuzzParseDocument` with the checks of design decision 9. Check that
  `go test -fuzz=FuzzParseDocument -fuzztime=60s ./oscal/v1` finds no failure, and that
  `go test ./oscal/v1` runs the seeds.

## 6. The conformance adapter

- [x] 6.1 Connect the adapter and update the record in one step, because the run fails when a
  listed case passes. Add `oscal/v1/export_test.go` with the variable of design decision 8. Give
  `adapter.RoundTrip` in `oscal/v1/conformance_test.go` the body of that decision, including the
  `ErrNotImplemented` result for the input form `path`. Change the comment of the adapter, so that
  it says that the bodies of `Parse` and `RoundTrip` are temporary. Remove the 17 `round-trip/`
  lines from `oscal/v1/testdata/conformance-expected-failures.txt`, and keep
  `round-trip/catalog-path`. Change the header of the file to say that issue #8 replaces the
  bodies of `Parse` and `RoundTrip`, and removes `round-trip/catalog-path`. Check that
  `go test ./oscal/v1 -run TestConformance` passes. The run fails when a listed case passes or an
  unlisted case fails, so a pass shows that the 17 cases pass and that the record is complete.

## 7. Documentation

- [x] 7.1 Replace the section "Use of encoding/json" of `oscal/v1/doc.go`. The new section says
  four things. `json.Unmarshal` into a document wrapper runs the parse path. `json.Marshal` of a
  generated type writes OSCAL JSON. `encoding/json` reports input that is not valid JSON, and
  nesting over 10000 levels, with its own error before the parse path runs. The parse path does
  not evaluate the constraint manifest yet. The types that are not
  document wrappers have no `UnmarshalJSON`, so a caller does not read an element with
  `json.Unmarshal`. Check with `go doc ./oscal/v1` that the section shows, and with
  `grep -n "does not conform" oscal/v1/doc.go` that the old sentence is gone.
- [x] 7.2 Change the `Operations` line of the entry `json-depth` in `docs/limits.md`. It names the
  `UnmarshalJSON` method of each document wrapper for the reader. It says that the encoder applies
  the same limit to the arrays and objects that it writes. Do not change the measure. Add a note
  that the `encoding/json` path applies its own limit of 10000 levels before the reader, and that
  the error of that limit is not a parse error. Check that `go test ./internal/jsontree` passes.
- [x] 7.3 Change the section "Binding notes" of `AGENTS.md`: the first item of the code map says
  what `oscal/v1` exports and which JSON methods the types have, the code map names `codec.go`, and
  gotcha 5 says that `encoding/json` conforms for the document wrappers and for `MarshalJSON`, and
  that no element has `UnmarshalJSON`. Do not change the text above that section.
- [x] 7.4 Change the note in `README.md` that says not to use `encoding/json` on the types. The new
  text says what conforms and what does not, as `doc.go` states it. Keep the statement that the
  module has no public operation yet to parse, serialize or validate a document.
- [x] 7.5 Change the files of `.agents/summary` that state that the types have no JSON method:
  `interfaces.md`, `codebase_info.md` and the items 1, 3 and 4 of `review_notes.md`. Item 1 says
  that `README.md` does not exist, and the file exists. Add `codec.go` and the codec emission of
  `internal/gen` to `components.md`. Check with
  `grep -rn "no JSON method\|encoding/json" README.md .agents/summary AGENTS.md` that no line says
  the types do not conform.

## 8. Specs and checks

- [x] 8.1 Sync the delta into `openspec/specs/json-codec/spec.md`. Add the prefix `JCD` to
  `openspec/spec-ids.yaml` with the capability `json-codec` and `next: 8`. Check that
  `openspec validate --all --strict` passes.
- [x] 8.2 Run the checks of `AGENTS.md`: `go vet ./...`, `go test ./...`,
  `go run ./internal/cmd/gen -check` and the binding checker. Check that each passes, that
  `TestTraceabilityRecord` needs no new entry, and that the checker accepts the prefix `JCD`.

## Workflow follow-up

- Close issue #7 with the pull request. Archive the change in that pull request.
- The issue #8 replaces the bodies of `adapter.Parse` and `adapter.RoundTrip` with calls of the
  public operations, removes `round-trip/catalog-path` from the record, and removes
  `export_test.go`. The public operations call `parseDocument` and
  `render`.
- The issues #9 and #10 add the evaluation of the constraint manifest. The parse path of
  [JCD-001] gains a step then, and that requirement changes.
- The issue #11 adds element validation. Review design decision 4 then, to see whether an element
  can have an `UnmarshalJSON` that conforms.

[JCD-001]: specs/json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[JCD-002]: specs/json-codec/spec.md#requirement-jcd-002-the-decoder-keeps-the-forms-that-the-contract-compares
[JCD-003]: specs/json-codec/spec.md#requirement-jcd-003-the-encoder-writes-the-forms-that-the-contract-requires
[JCD-004]: specs/json-codec/spec.md#requirement-jcd-004-the-encoder-has-a-pretty-form-and-a-compact-form
[JCD-005]: specs/json-codec/spec.md#requirement-jcd-005-the-encoder-reports-a-value-that-no-oscal-json-text-can-represent
[JCD-006]: specs/json-codec/spec.md#requirement-jcd-006-a-document-wrapper-reads-json-through-the-parse-path
[JCD-007]: specs/json-codec/spec.md#requirement-jcd-007-a-generated-type-writes-json-through-the-encoder
