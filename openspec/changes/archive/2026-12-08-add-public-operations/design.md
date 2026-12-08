# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. Six facts of the current code shape this
design:

1. `parseDocument` in `oscal/v1/codec.go` runs the parse path of [JCD-001]: read the tree, check
   it against the schema, decode it. The generated `UnmarshalJSON` of each document wrapper calls
   it, and tests the concrete type of the result against the receiver.
2. `render(pretty, write)` in the same file writes a document in the pretty form or the compact
   form. `encodeOscalDocument` writes any of the eight wrappers, and reports a nil document as an
   encoder error.
3. `readFile` in `oscal/v1/readfile.go` gives the not-found error and the read error with the
   path in the message. No public operation calls it yet.
4. `oscalerr.NewDocumentTypeMismatch(expected)` makes the mismatch error. Its message names the
   expected type.
5. The conformance adapter is in the package `oscal_test`. It reaches the parse path through
   `export_test.go`, and it calls `internal/jsontree` and `internal/schemacheck` directly.
6. `TestTraceabilityRecord` lists the exported functions and exported types of the package, and
   compares them with the entries of the record. It does not check the statuses of the record.

## Goals / Non-Goals

**Goals:**

1. One parse behavior. Each public operation uses the parse path that `json.Unmarshal` already
   uses, so a caller gets the same result from every entry point.
2. The adapter tests what a caller sees. It uses only exported names of `oscal/v1`.

**Non-Goals:**

1. A parse operation for an `io.Reader`, a typed parser for text or for a file path, a validity
   check for text, or a serialize operation for an element. No contract requirement defines them,
   so [SRF-001] does not permit them.
2. The constraint manifest. The parse path gains that step in the issues for the manifest, and
   `Parse`, `Valid` and the typed parsers gain it with the path.
3. YAML input and output.

## Decisions

### 1. The names follow the contract operations, one function for each Go form

| Operation | Function |
|---|---|
| Parse bytes ([PRS-001]) | `Parse(data []byte) (OscalDocument, error)` |
| Parse text ([PRS-001]) | `ParseString(text string) (OscalDocument, error)` |
| Parse a file ([PRS-002]) | `ParseFile(path string) (OscalDocument, error)` |
| Typed parse ([PRS-003]) | `ParseCatalog`, `ParseProfile`, `ParseComponentDefinition`, `ParseSystemSecurityPlan`, `ParseAssessmentPlan`, `ParseAssessmentResults`, `ParsePlanOfActionAndMilestones`, `ParseMappingCollection`, each `(data []byte) (*<T>Document, error)` |
| Validity check ([ERR-002]) | `Valid(data []byte) bool` |
| Serialize ([SER-003]) | `Serialize(doc OscalDocument, opts ...SerializeOption) ([]byte, error)` and `Compact() SerializeOption` |

The names are the names of the wrapper types without `Document`, and the verbs of the contract.
`Valid` has the name of `json.Valid`, which has the same shape.

The text form of [PRS-001] is `ParseString`. [PRS-001] says that the parse operation accepts text
or bytes, so the two functions are one operation in two Go forms. The traceability record gives
`Parse` and `ParseString` the same requirement, [PRS-001]. Both forms of [SRF-003] allow this, and
the issue lists it as the alternative to a binding-local requirement. The alternative would add a
binding-local requirement and a binding-local operation for a function that composes nothing.

The typed parsers and `Valid` take bytes only. A caller with text converts it with `[]byte(s)`.
The contract does not require a text form of these operations, and each extra function is a public
commitment that [SRF-001] must cover.

Alternatives:

1. One `Parse(input any)`. The compiler cannot check the type of the argument, and the record
   would need one entry for three forms.
2. `ParseReader(io.Reader)`. No requirement defines it. A caller reads the bytes first.
3. `Serialize` and `SerializeCompact`, with no option type. This adds no type, but the issue asks
   for `Serialize` with options, and a second function does not scale to a later option. The cost
   of the option form is two more exported names, `SerializeOption` and `Compact`.

### 2. `Parse` and `Valid` share one check function

The code splits `parseDocument` into two functions:

1. `checkDocument(data []byte) (jsontree.Value, error)` runs the steps that can fail: read the
   tree and check it against the schema.
2. `parseDocument` calls `checkDocument` and decodes the tree.

`Valid` calls `checkDocument` and returns `err == nil`. It never decodes, so it builds no model.
The decoder does not fail for a tree that passed the check ([JCD-001]), so `Valid` and `Parse`
agree, as [OPS-004] states. The constraint step that the later issues add goes into
`checkDocument`, and both operations gain it with no other change.

Alternative: `Valid` calls `Parse`. It is shorter, but it builds a model that it drops, and a
defect of the decoder would then be a panic in a function that must never panic.

### 3. A typed parser is a generic helper and a one-line function

One helper, `parseTyped[D OscalDocument](data []byte, rootKey string) (D, error)`, calls
`parseDocument` and tests the type of the result. For another type it returns
`oscalerr.NewDocumentTypeMismatch(rootKey)`. Each of the eight functions is one line that names
its type and its root key. The wrappers do the same in their `UnmarshalJSON`, so a typed parser
and `json.Unmarshal` into the wrapper agree. A document of another type that also fails the schema
gives the parse error of its failures, because the parse path runs first.

The functions are hand-written and not generated. The set of eight document types is fixed by the
contract, and a change to the generator needs generator tests. A test closes the gap that this
leaves: it fails when `models_gen.go` has a wrapper type for which no `Parse<T>` function exists.

Alternative: generate the functions with the wrappers. A new document type then needs no new line.
The OSCAL document types change with a major release, and a major release gets a new package.

### 4. `Serialize` writes through `render` and `encodeOscalDocument`

`Serialize` builds an options value from `opts`, and calls
`render(!options.compact, func(e *encoder) { encodeOscalDocument(e, doc) })`. A nil document, a
nil pointer in the interface, and a value that cannot be written give the encoder error of
[JCD-005] with no category. `SerializeOption` is `func(*serializeOptions)`, and `Compact()` returns
the function that sets `compact`. The type `serializeOptions` is not exported.

### 5. `ParseFile` reads bytes, and the reader decodes them

`ParseFile` calls `readFile` and then `parseDocument` on the bytes. It does not convert the bytes
to text first. The reader checks UTF-8 and reports a parse error for a bad byte, so a file with
characters outside ASCII gives the same document as its text through `ParseString`. The case
`round-trip/catalog-path` tests this. The function sets no size limit, because [PRS-010] forbids a
limit that `docs/limits.md` does not list.

### 6. The adapter uses the exported names only

The adapter methods map to the operations as follows:

1. `Parse`: for the input form `bytes`, call `oscal.Parse(in.Bytes)`. For no input form, call
   `oscal.ParseString(in.Text)`. The result `valid` is `oscal.Valid(in.Bytes)`.
2. `ParseTyped`: call the typed parser that the table in the adapter names for `documentType`,
   with `[]byte(text)`.
3. `ParseFile`: call `oscal.ParseFile(path)`.
4. `RoundTrip`: the generic parse is `ParseFile(in.Path)` for the input form `path`,
   `Parse(in.Bytes)` for `bytes` and `ParseString(in.Text)` for no form, as the corpus README
   states. The typed parse is the typed parser on the text. The output is `Serialize` of the
   generic result with no option. `valid` is `oscal.Valid(in.Bytes)`.

The file `export_test.go` and the imports of `internal/jsontree` and `internal/schemacheck` leave
the test package. The comment of the adapter loses its statement that the bodies are temporary.

The record of expected failures loses four lines: `round-trip/catalog-path`,
`parse-typed/wrong-document-type`, `parse-file/missing-file` and `parse-file/directory`. The run
fails if a listed case passes, so a pass of `TestConformance` shows that the four cases pass and
that no other case changed. The cases with `expected-constraints` stay listed.

### 7. The traceability test checks the statuses of the cited requirements

The issue asks for the contract requirement check of the traceability test for the new names. The
existing test already checks that each cited identifier is in the requirement index ([SRF-004]),
and it covers a new name once its entry exists. The design adds the check that CI cannot get from
the binding checker: each requirement that an entry cites has the status `implemented` in
`requirements` ([SRF-016]). Without it, an entry could cite a requirement that the record marks as
`not-implemented`, and only the pre-commit hook would find it.

### 8. The record and the documents

The statuses of [PRS-001], [PRS-002], [PRS-003], [PRS-020], [PRS-021], [PRS-022], [PRS-023],
[ERR-002], [SER-003] and SER-004 change to `implemented`. The badge changes with them. The entries and the
requirements that they cite are:

| Entry | Requirements |
|---|---|
| `Parse`, `ParseString` | PRS-001, PRS-020, PRS-021, PRS-022, PRS-023, ERR-004 |
| `ParseFile` | PRS-002, ERR-006, ERR-012 |
| the eight typed parsers | PRS-003, ERR-005 |
| `Valid` | ERR-002 |
| `Serialize` | SER-003, SER-004 |
| `SerializeOption`, `Compact` | SER-003 |

The requirements PRS-020 to PRS-023 and ERR-004 define the errors of a parse operation of
[PRS-001]. The reader and the schema check already implement them, so the two parse entries cite
them. The requirement SER-004 states that a parsed and serialized document has the canonical form
of its input. `Parse` followed by `Serialize` makes that true, and the round-trip cases of the
corpus test it, so `Serialize` cites it on the same basis. The ten statuses above are the only
status changes.

`docs/limits.md` names `Parse`, `ParseString`, `ParseFile`, the typed parsers, `Valid` and
`Serialize` in the entry `json-depth`, as [ERR-002] requires for the validity check. `doc.go`
gets a section that lists the operations, and an example for each one. One example, for
`ParseCatalog`, stands for the eight typed parsers, which have the same form.

## Risks / Trade-offs

1. [`Valid` returns true for a document that fails the constraint manifest, while [ERR-002] counts
   the manifest in a conformant document] → The record of expected failures lists the 239 parse
   cases with `expected-constraints`, so the gap is visible. `doc.go` says that the parse path does
   not evaluate the manifest yet. The record already gives [PRS-015] the status `implemented` on
   the same basis.
2. [A new document type has no typed parser] → The test of decision 3 fails and names the type.
3. [Three more exported names for the option form] → Each has a record entry and a godoc
   comment. The cost buys a stable signature for later options.

[ERR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-002-a-non-raising-validity-check-is-available
[JCD-001]: ../../specs/json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[JCD-005]: ../../specs/json-codec/spec.md#requirement-jcd-005-the-encoder-reports-a-value-that-no-oscal-json-text-can-represent
[OPS-004]: specs/document-operations/spec.md#requirement-ops-004-valid-is-the-validity-check
[PRS-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-001-parse-an-oscal-document-from-text-or-bytes
[PRS-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-002-parse-an-oscal-document-from-a-file-path
[PRS-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-003-typed-parsers-return-the-matching-document-type-or-report-a-type-mismatch
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-015-a-constraint-failure-is-a-parse-failure-that-names-its-constraint
[PRS-020]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-020-a-json-object-has-no-two-members-with-the-same-key
[PRS-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-021-a-fault-of-the-schema-has-the-location-of-its-failing-node
[PRS-022]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-022-each-fault-of-the-selected-failures-gives-one-structured-entry
[PRS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-023-a-json-string-has-no-lone-surrogate-escape
[SER-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-003-pretty-output-by-default-compact-output-on-request
[SRF-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-001-a-binding-exposes-only-operations-that-a-requirement-defines
[SRF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-003-a-binding-records-the-requirement-that-covers-each-public-operation
[SRF-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-004-contract-identifiers-in-a-traceability-record-resolve-in-the-requirement-index
[SRF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-016-each-requirement-that-a-binding-implements-has-a-status-in-the-record
