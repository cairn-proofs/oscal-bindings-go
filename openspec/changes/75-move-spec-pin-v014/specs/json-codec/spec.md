# Spec Delta

## MODIFIED Requirements

### Requirement: JCD-001 The parse path decodes a tree that passed the schema check

The parse path of a byte string SHALL be these steps, in this order. It SHALL stop at the first step
that fails:

1. Read the bytes into a tree.
2. Check the tree against the schema.
3. Check the tree against the constraint manifest ([CEV-005]).
4. Decode the tree into a typed document. The decoder does this step.

The error of a failed step SHALL be a parse error ([PRS-001], [PRS-004], [PRS-015]). Step 4 SHALL
NOT fail for a tree that passed step 3.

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

### Requirement: JCD-003 The encoder writes the forms that the contract requires

The encoder SHALL write a typed value as OSCAL JSON with these rules:

1. Each property has its OSCAL key ([SER-001]).
2. An optional field with no value is absent. An optional list with no item is absent. The encoder
   writes no `null` ([SER-001]).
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

The encoder SHALL have a pretty form and a compact form. In the pretty form, each member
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

### Requirement: JCD-006 A document wrapper reads JSON through the parse path

The `UnmarshalJSON` method of each of the eight document wrapper types SHALL run the parse path
([JCD-001]) on its input and store the decoded document in the receiver. For a document of another
type, it SHALL report the document-type mismatch error of [PRS-003]. The message names the expected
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

