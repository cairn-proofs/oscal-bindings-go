# json-codec Specification

## Purpose

Defines how the generated Go types read and write OSCAL JSON. Covers the parse path that decodes a
checked tree, the forms that the decoder keeps, the forms that the encoder writes, the encoder
errors, and the JSON methods of the generated types, so that `encoding/json` conforms to the
contract.

## Requirements

### Requirement: JCD-001 The parse path decodes a tree that passed the schema check

The parse path of a byte string SHALL be these steps, in this order. It SHALL stop at the first step
that fails:

1. Read the bytes into a tree.
2. Check the tree against the schema.
3. Check the tree against the constraint manifest ([CEV-005]).
4. Decode the tree into a typed document. The decoder does this step.

The error of a failed step SHALL be the parse error of [ERR-004]. Step 4 SHALL NOT fail for a tree
that passed step 3.

#### Scenario: JCD-001.01 Valid catalog

- **WHEN** the byte string is a valid catalog document
- **THEN** the parse path returns a typed document whose concrete type is the catalog document
  wrapper

#### Scenario: JCD-001.02 Unknown field

- **WHEN** the byte string has a member that the schema does not define ([PRS-004])
- **THEN** the parse path reports a parse error with the entries of the schema check

#### Scenario: JCD-001.03 A catalog that fails a constraint

- **WHEN** the byte string is a catalog that conforms to the schema, and a control in it holds a
  property of the OSCAL namespace with the name `priority`
- **THEN** the parse path reports a parse error with the entries of the constraint check, and it
  returns no typed document

#### Scenario: JCD-001.04 A catalog that fails the schema and a constraint

- **WHEN** the byte string is a catalog that fails the schema, and it also holds a property that an
  entry of the manifest rejects
- **THEN** the parse path stops at step 2, and no entry of the parse error carries a constraint
  identifier

[CEV-005]: ../constraint-evaluation/spec.md#requirement-cev-005-a-failure-is-an-entry-of-the-parse-error
[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[PRS-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-004-unknown-fields-are-rejected-during-parsing

### Requirement: JCD-002 The decoder keeps the forms that the contract compares

The decoder SHALL keep these forms of the input:

1. For an object of a union, the branch that holds the distinguishing property that `names.json`
   records for the union. When the object holds none, the first branch of the union in the
   naming manifest.
2. For a single-or-many value, one item or a list of items.
3. For an enum value, the value as written. This includes a value that an open enum does not list
   ([PRS-009]).
4. For a datetime and a number, the text as written ([PRS-008]).

#### Scenario: JCD-002.01 Branch by distinguishing property

- **WHEN** a `merge` object holds the property `flat`
- **THEN** the decoded value is a `*MergeWithFlat`

#### Scenario: JCD-002.02 Object without a distinguishing property

- **WHEN** a catalog group holds `title`, and holds neither `groups` nor `controls`
- **THEN** the decoded value is a `*CatalogGroupWithControls`

#### Scenario: JCD-002.03 One item

- **WHEN** a mapping collection writes `mappings` as one object
- **THEN** the decoded value holds one `Mapping`, and its boolean that records the form says one
  item

#### Scenario: JCD-002.04 List with one item

- **WHEN** a mapping collection writes `mappings` as a list of one object
- **THEN** the decoded value holds one `Mapping`, and its boolean that records the form says a list

#### Scenario: JCD-002.05 Off-list value of an open enum

- **WHEN** the `algorithm` of a hash is `SHA-999`
- **THEN** the field holds `HashAlgorithm("SHA-999")`

#### Scenario: JCD-002.06 Text of a datetime and a number

- **WHEN** `last-modified` is `2024-01-02T03:04:05.1234567-05:00`, and a confidence `percentage` is
  `0.50`
- **THEN** the fields hold exactly these two texts

### Requirement: JCD-003 The encoder writes the forms that the contract requires

The encoder SHALL write a typed value as OSCAL JSON with these rules:

1. Each property has its OSCAL key ([SER-001]).
2. An optional field with no value is absent. An optional list with no item is absent. The encoder
   writes no `null` ([SER-002]).
3. A single-or-many value has the form that its boolean records.
4. A datetime and a number have their text, so the offset and each fraction digit stay ([SER-005]).

#### Scenario: JCD-003.01 OSCAL key

- **WHEN** a `Link` has the media type `text/xml`
- **THEN** the output has the member `media-type` and no member `MediaType`

#### Scenario: JCD-003.02 Absent optional field

- **WHEN** the `Class` field of a `Control` is nil
- **THEN** the output has no `class` member and no `null`

#### Scenario: JCD-003.03 Optional list with no item

- **WHEN** an optional list field is not nil and has no item
- **THEN** the output has no member for that field

#### Scenario: JCD-003.04 Single-or-many written as one item

- **WHEN** a single-or-many value holds one item and records one item
- **THEN** the output holds that item as an object, not as a list

#### Scenario: JCD-003.05 Single-or-many written as a list

- **WHEN** a single-or-many value holds one item and records a list
- **THEN** the output holds a list of one item

#### Scenario: JCD-003.06 Datetime with offset and seven fraction digits

- **WHEN** a datetime field holds `2024-01-02T03:04:05.1234567-05:00`
- **THEN** the output holds the same text

### Requirement: JCD-004 The encoder has a pretty form and a compact form

The encoder SHALL have a pretty form and a compact form ([SER-003]). In the pretty form, each member
of an object and each item of an array is on its own line. Each level has two more spaces of indent,
and a colon has one space after it. An empty object and an empty array have no line break. The
compact form has no white space outside strings. Both forms hold the same document.

#### Scenario: JCD-004.01 Pretty form

- **WHEN** the encoder writes a `Hash` with the algorithm `SHA-256` and the value `ab` in the pretty
  form
- **THEN** the output has four lines: `{`, `  "algorithm": "SHA-256",`, `  "value": "ab"` and `}`

#### Scenario: JCD-004.02 Compact form

- **WHEN** the encoder writes the same `Hash` in the compact form
- **THEN** the output is `{"algorithm":"SHA-256","value":"ab"}`

### Requirement: JCD-005 The encoder reports a value that no OSCAL JSON text can represent

The encoder SHALL return an error and no output when one of these conditions is true:

1. A union value that the output needs is nil.
2. A single-or-many value records one item and does not hold exactly one item.
3. The text of a number is not a JSON number. The empty text of a required number is not a JSON
   number.
4. A string is not valid UTF-8.
5. The output would nest more than 1000 levels of arrays and objects.

The error carries no category of the error model.

#### Scenario: JCD-005.01 Nil item of a union list

- **WHEN** the list `Params` of a `Control` holds a nil item
- **THEN** the encoder returns an error

#### Scenario: JCD-005.02 One item recorded and two items held

- **WHEN** a single-or-many value records one item and holds two items
- **THEN** the encoder returns an error

#### Scenario: JCD-005.03 Number text that is not a number

- **WHEN** the text of a number field is `abc`
- **THEN** the encoder returns an error

#### Scenario: JCD-005.04 String that is not valid UTF-8

- **WHEN** the `Title` of a `Metadata` holds the byte `0xFF`
- **THEN** the encoder returns an error

#### Scenario: JCD-005.05 Model that holds itself

- **WHEN** a `CatalogGroupWithGroups` holds a pointer to itself in its `Groups` list
- **THEN** the encoder returns an error

### Requirement: JCD-006 A document wrapper reads JSON through the parse path

The `UnmarshalJSON` method of each of the eight document wrapper types SHALL run the parse path
([JCD-001]) on its input and store the decoded document in the receiver. For a document of another
type, it SHALL report the document-type mismatch error of [ERR-005]. The message names the expected
document type.

#### Scenario: JCD-006.01 Valid catalog

- **WHEN** `json.Unmarshal` reads a valid catalog document into a `CatalogDocument`
- **THEN** the value equals the typed document that the parse path gives for the same bytes

#### Scenario: JCD-006.02 Document of another type

- **WHEN** `json.Unmarshal` reads a profile document into a `CatalogDocument`
- **THEN** the error is in the category `ErrDocumentTypeMismatch`, and its message names `catalog`

#### Scenario: JCD-006.03 Schema failure

- **WHEN** `json.Unmarshal` reads a catalog document with an unknown member into a
  `CatalogDocument`
- **THEN** `errors.As` gives an `*Error` with the entries of the schema check

### Requirement: JCD-007 A generated type writes JSON through the encoder

Each generated struct type and the single-or-many type SHALL have a `MarshalJSON` method with a
value receiver. The method SHALL return the compact form of the encoder for the value, or the error
of [JCD-005]. Thus `json.Marshal` of a value or of a pointer writes a document that is equivalent to
that form at each depth of nesting ([SER-004]).

#### Scenario: JCD-007.01 Value and pointer

- **WHEN** `json.Marshal` writes a `Hash` and a `*Hash` with the same content
- **THEN** both outputs are equivalent to the compact form of the encoder

#### Scenario: JCD-007.02 Document held in an interface

- **WHEN** `json.Marshal` writes an `OscalDocument` that holds a `*CatalogDocument`
- **THEN** the output is equivalent to the compact form of the encoder for that document

#### Scenario: JCD-007.03 Single-or-many alone

- **WHEN** `json.Marshal` writes a `MappingCollectionMappings` that records one item
- **THEN** the output is the item as an object, not `{"Items":...}`

#### Scenario: JCD-007.04 Encoder error

- **WHEN** `json.Marshal` writes a value with a number text `abc`
- **THEN** `json.Marshal` returns an error and no output

[SER-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-001-serialization-emits-oscal-property-keys
[SER-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-002-serialization-never-emits-null
[SER-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-003-pretty-output-by-default-compact-output-on-request
[SER-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-004-round-trip-equivalence-uses-the-shared-canonical-form
[SER-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-005-a-datetime-keeps-its-instant-and-offset
[PRS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-timezone-aware-datetimes-are-enforced-where-oscal-requires-them
[PRS-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-009-enum-values-are-checked-by-the-kind-of-the-enum
[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[ERR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-005-a-document-of-another-type-is-a-document-type-mismatch
[JCD-001]: #requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[JCD-005]: #requirement-jcd-005-the-encoder-reports-a-value-that-no-oscal-json-text-can-represent
[PRS-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-004-unknown-fields-are-rejected-during-parsing
