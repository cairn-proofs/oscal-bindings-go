# Proposal

## Why

Issue [#8], a part of [#1], adds the public parse, serialize and validity operations. The package
`oscal/v1` has the model types, the error model and the JSON codec. It has no function that a
caller can use to read a document from bytes, text or a file, to read a document of one known type,
to check a document without an error, or to write a document with the options of [SER-003].

The conformance adapter shows the gap. Its `Parse` and `RoundTrip` methods call internal packages
and a test export, and four cases stay in the record of expected failures only because the
operation does not exist. The decoder and the encoder of issue [#7] are ready, so the operations
can call them now.

## What Changes

1. A parse operation for bytes, `Parse`, and for text, `ParseString` ([PRS-001]). A parse operation
   for a file path, `ParseFile` ([PRS-002], [ERR-006], [ERR-012]). Each returns an `OscalDocument`.
2. One typed parser for each of the eight document types, such as `ParseCatalog` ([PRS-003],
   [ERR-005]). A document of another type gives the document-type mismatch error that names the
   expected type.
3. A validity check, `Valid`, that returns a boolean and never reports an error ([ERR-002]).
4. A serialize operation, `Serialize`, with the pretty form as the default and the compact form on
   request ([SER-003]).
5. A requirement for each of these operations in a new binding-local capability. It states the Go
   form: the names, the signatures and the way each operation uses the parse path and the encoder
   of the `json-codec` capability.
6. A traceability entry for each new exported name ([SRF-003]). The status of each requirement that
   the operations now implement changes to `implemented` ([SRF-016]), and the badge changes with
   it. `TestTraceabilityRecord` also checks that an entry cites only requirements with the status
   `implemented`, because CI does not run the binding checker.
7. The documentation of the package gets an example for each operation. `docs/limits.md` names the
   operations that apply the limit `json-depth`, as [ERR-002] requires for the validity check.
8. The conformance adapter calls only the public API. The file `oscal/v1/export_test.go` is
   removed. The cases `round-trip/catalog-path`, `parse-typed/wrong-document-type`,
   `parse-file/missing-file` and `parse-file/directory` leave the record of expected failures.
9. `README.md`, `AGENTS.md` (the section "Binding notes") and `.agents/summary` stop saying that
   the operations do not exist.

The requirements [PRS-020], [PRS-021], [PRS-022] and [PRS-023] need no new code. The reader of
`internal/jsontree` and the check of `internal/schemacheck` already implement them. The public
operations make them reachable, so their status changes with item 6.

The parse path does not evaluate the constraint manifest. The parse cases that have
`expected-constraints` stay in the record until the issues for the constraint manifest add that
step.

## Capabilities

### New Capabilities

- `document-operations`: the Go form of the public operations that read, check and write a
  document. Covers the parse functions, the typed parsers, the validity check and the serialize
  function.

### Modified Capabilities

None. The requirements of `json-codec` and `error-values` do not change. The new operations call
the parse path of [JCD-001] and the encoder of [JCD-003] and [JCD-004], and report the errors that
`error-values` defines.

## Impact

1. New hand-written files in `oscal/v1` hold the operations. No change to the generator or to
   `models_gen.go`.
2. `oscal/v1/export_test.go` is removed. `oscal/v1/conformance_test.go` loses its imports of
   `internal/jsontree` and `internal/schemacheck`.
3. `oscal/v1/testdata/conformance-expected-failures.txt` loses four lines and gets a new header.
4. `openspec/traceability.json` gets one entry for each new exported name, new statuses and a new
   badge.
5. `oscal/v1/traceability_test.go` gets the status check.
6. A new prefix `OPS` in `openspec/spec-ids.yaml`.
7. `oscal/v1/doc.go`, `oscal/v1/example_test.go`, `docs/limits.md`, `README.md`, `AGENTS.md` and
   the files of `.agents/summary` change.
8. No new dependency.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#8]: https://github.com/cairn-proofs/oscal-bindings-go/issues/8
[ERR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-002-a-non-raising-validity-check-is-available
[ERR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-005-a-document-of-another-type-is-a-document-type-mismatch
[ERR-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-006-a-missing-file-is-a-not-found-error
[ERR-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-012-a-path-that-cannot-be-read-is-a-read-error
[JCD-001]: ../../specs/json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[JCD-003]: ../../specs/json-codec/spec.md#requirement-jcd-003-the-encoder-writes-the-forms-that-the-contract-requires
[JCD-004]: ../../specs/json-codec/spec.md#requirement-jcd-004-the-encoder-has-a-pretty-form-and-a-compact-form
[PRS-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-001-parse-an-oscal-document-from-text-or-bytes
[PRS-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-002-parse-an-oscal-document-from-a-file-path
[PRS-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-003-typed-parsers-return-the-matching-document-type-or-report-a-type-mismatch
[PRS-020]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-020-a-json-object-has-no-two-members-with-the-same-key
[PRS-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-021-a-fault-of-the-schema-has-the-location-of-its-failing-node
[PRS-022]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-022-each-fault-of-the-selected-failures-gives-one-structured-entry
[PRS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-023-a-json-string-has-no-lone-surrogate-escape
[SER-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-003-pretty-output-by-default-compact-output-on-request
[SRF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-003-a-binding-records-the-requirement-that-covers-each-public-operation
[SRF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
