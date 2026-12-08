## MODIFIED Requirements

### Requirement: JCD-001 The parse path decodes a tree that passed the schema check

The parse path of a byte string SHALL be these steps, in this order. It SHALL stop at the first step
that fails:

1. Read the bytes into a tree.
2. Check the tree against the schema.
3. Decode the tree into a typed document. The decoder does this step.

The error of a failed step SHALL be the parse error of [ERR-004]. Step 3 SHALL NOT fail for a tree
that passed step 2.

#### Scenario: JCD-001.01 Valid catalog

- **WHEN** the byte string is a valid catalog document
- **THEN** the parse path returns a typed document whose concrete type is the catalog document
  wrapper

#### Scenario: JCD-001.02 Unknown field

- **WHEN** the byte string has a member that the schema does not define ([PRS-004])
- **THEN** the parse path reports a parse error with the entries of the schema check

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

[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[PRS-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-004-unknown-fields-are-rejected-during-parsing
[PRS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-timezone-aware-datetimes-are-enforced-where-oscal-requires-them
[PRS-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-009-enum-values-are-checked-by-the-kind-of-the-enum
[SER-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-001-serialization-emits-oscal-property-keys
[SER-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-002-serialization-never-emits-null
[SER-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/serialization/spec.md#requirement-ser-005-a-datetime-keeps-its-instant-and-offset
