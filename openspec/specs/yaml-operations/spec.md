# yaml-operations Specification

## Purpose

Defines the Go form of the public YAML operations. Covers the YAML parse functions, the
parse-from-file function, the typed YAML parsers, the YAML serialize function, the faults of the
YAML reader, and the limits of the YAML parse.

## Requirements

### Requirement: YOP-001 Parse and ParseString read a document from YAML

The package `oscal/v1/yaml` SHALL export these functions for the YAML parse operation of
[YML-005]:

1. `Parse(data []byte) (oscal.OscalDocument, error)`.
2. `ParseString(text string) (oscal.OscalDocument, error)`.

Each function SHALL read the input as [YML-002], [YML-003], [YML-004] and [YML-009] state, and run
the parse path of [JCD-001] on the JSON text of [YML-005]. For the same content, both functions
SHALL give equal results.

#### Scenario: YOP-001.01 Parse from bytes

- **WHEN** `Parse` receives a valid catalog in YAML as bytes
- **THEN** it returns a `*oscal.CatalogDocument` that is equal to the result of `oscal.Parse` on
  the JSON form of the same catalog, and no error

#### Scenario: YOP-001.02 Parse from text

- **WHEN** `ParseString` receives the text of the same YAML catalog
- **THEN** it returns a value that is equal to the result of `Parse`, and no error

#### Scenario: YOP-001.03 A failure returns no document

- **WHEN** `Parse` receives a YAML catalog with a member that the schema does not define
- **THEN** the document is nil, and `errors.As` gives an `*oscal.Error` in the category
  `ErrParse` with the entries of the schema check

### Requirement: YOP-002 A fault of the YAML reader is a parse error with no entry

A fault of the YAML reader is an input that [YML-002], [YML-003] or [YML-009] rejects before the
parse path. For a fault of the YAML reader, the operation SHALL return no document and an
`*oscal.Error` in the category `ErrParse` with no entry. When the fault has a position in the
input, the message SHALL name its line and its column.

#### Scenario: YOP-002.01 Two keys with the same text

- **WHEN** `Parse` receives a YAML catalog whose metadata holds the key `title` on line 4 and the
  key `"title"` on line 5
- **THEN** the error has the category `ErrParse` and no entry, and its message names line 5

#### Scenario: YOP-002.02 Bytes that are not UTF-8

- **WHEN** `Parse` receives a YAML catalog in UTF-16 with a byte order mark
- **THEN** the error has the category `ErrParse` and no entry

#### Scenario: YOP-002.03 Alias inside its own anchored node

- **WHEN** `Parse` receives a YAML catalog whose back-matter is anchored as `&bm` and holds the
  alias `*bm`
- **THEN** the error has the category `ErrParse` and no entry, and its message names the line and
  the column of the alias

### Requirement: YOP-003 ParseFile reads a YAML document from a path

`ParseFile(path string) (oscal.OscalDocument, error)` SHALL read the file at `path` as bytes, and
then run the steps of `Parse` on them ([YML-006]). A path that the platform reports as missing
SHALL give an error of the category `ErrNotFound`. Each other read failure SHALL give an error of
the category `ErrRead`. The message of each of these errors SHALL name the path.

#### Scenario: YOP-003.01 An existing file

- **WHEN** `ParseFile` receives the path of a valid YAML profile
- **THEN** it returns a value that is equal to the result of `Parse` on the bytes of the file

#### Scenario: YOP-003.02 A path that does not exist

- **WHEN** `ParseFile` receives a path that does not exist
- **THEN** the error has the category `ErrNotFound`, its message names the path, and a test for
  `ErrParse` is false

#### Scenario: YOP-003.03 A path that is a directory

- **WHEN** `ParseFile` receives the path of a directory
- **THEN** the error has the category `ErrRead`, its message names the path, and a test for
  `ErrNotFound` is false

### Requirement: YOP-004 A typed YAML parser returns its document wrapper

For each document type, the package SHALL export `Parse<T>(data []byte) (*oscal.<T>Document,
error)` for [YML-007]. `<T>` is the name of the wrapper type without `Document`, for example
`ParseCatalog`. The parser SHALL run the steps of `Parse`. For a valid document of another type,
it SHALL give an error of the category `ErrDocumentTypeMismatch`, and its message SHALL name the
root key of the expected type.

#### Scenario: YOP-004.01 A document of another type

- **WHEN** `ParseCatalog` receives a valid YAML profile
- **THEN** the error has the category `ErrDocumentTypeMismatch`, and its message names `catalog`

#### Scenario: YOP-004.02 Each document type has a parser

- **WHEN** the typed YAML parser of each of the eight document types receives a valid YAML
  document of its own type
- **THEN** each parser returns the wrapper of that type, and no error

### Requirement: YOP-005 Serialize writes a document as YAML

`Serialize(doc oscal.OscalDocument) ([]byte, error)` SHALL write the JSON value that
`oscal.Serialize` gives for `doc` as one YAML document ([YML-008]) in this form:

1. Block style, with two spaces of indent for each level. An empty array is `[]`.
2. Each string is double-quoted, with no line folding.
3. Each number is its JSON text, and each boolean is `true` or `false`, with no quotes.
4. The members have the order of the JSON value.

An error of `oscal.Serialize` SHALL be returned unchanged.

#### Scenario: YOP-005.01 The number form of a string

- **WHEN** `Serialize` receives a catalog whose metadata `version` is the string `1.0`
- **THEN** the output holds the line `    "version": "1.0"`, and `Parse` of the output gives the
  string `1.0`

#### Scenario: YOP-005.02 Parse then serialize

- **WHEN** `Parse` reads a valid YAML catalog, and `Serialize` writes the result
- **THEN** `Parse` of the output gives a value that is equal to the first result

#### Scenario: YOP-005.03 A nil document

- **WHEN** `Serialize` receives a nil `oscal.OscalDocument`
- **THEN** it returns an error and no output

### Requirement: YOP-006 The limit yaml-alias-nodes stops alias expansion

An alias adds the nodes of its anchored node at its own location. A node is a mapping, a sequence
or a scalar, and each key counts. When the nodes that the aliases of one input add pass 1000000,
the YAML parse operations SHALL stop and give an `*oscal.Error` in the category `ErrParse` with
the limit property `yaml-alias-nodes` and no entry ([PRS-010]).

#### Scenario: YOP-006.01 Aliases that expand past the limit

- **WHEN** `Parse` receives a YAML catalog with seven levels of anchored sequences, where each
  level holds ten aliases of the level below it
- **THEN** the error has the category `ErrParse`, and its limit property is `yaml-alias-nodes`

#### Scenario: YOP-006.02 Many aliases under the limit

- **WHEN** `Parse` receives a valid YAML catalog where 500 property values are aliases of one
  anchored scalar
- **THEN** it returns the document, and no error

### Requirement: YOP-007 The limit json-depth applies to a YAML input

The YAML parse operations SHALL apply the limit `json-depth` of the JSON parse to the mappings and
sequences of the YAML input, with an alias read at its own location. A mapping is an object and a
sequence is an array for this measure. An input over the limit SHALL give an `*oscal.Error` in the
category `ErrParse` with the limit property `json-depth`.

#### Scenario: YOP-007.01 Nesting over the limit

- **WHEN** `Parse` receives a YAML input with 1001 nested flow sequences
- **THEN** the error has the category `ErrParse`, and its limit property is `json-depth`

#### Scenario: YOP-007.02 Nesting over the limit through an alias

- **WHEN** `Parse` receives a YAML input with 600 nested sequences, anchored, and an alias of it at
  a depth of 500
- **THEN** the error has the category `ErrParse`, and its limit property is `json-depth`

### Requirement: YOP-008 The limit yaml-alias-bytes stops alias expansion by size

The text of the scalars and keys that the aliases of one input write SHALL have a budget of
67108864 bytes (64 MiB). When the sum of their lengths passes it, the YAML parse operations SHALL
stop and give an `*oscal.Error` in the category `ErrParse` with the limit property
`yaml-alias-bytes` and no entry ([PRS-010]).

#### Scenario: YOP-008.01 Aliases of one large scalar

- **WHEN** `Parse` receives a YAML catalog with one anchored scalar of 1 MiB and 100 aliases of it
  in property values
- **THEN** the error has the category `ErrParse`, and its limit property is `yaml-alias-bytes`

### Requirement: YOP-009 ParseReport, ParseReportString and ParseReportFile read YAML and return the constraint failures

The package `oscal/v1/yaml` SHALL export `ParseReport(data []byte)`, `ParseReportString(text
string)` and `ParseReportFile(path string)` for [YML-012]. Each returns `(oscal.OscalDocument,
[]oscal.Failure, error)`. Each SHALL read its input as `Parse`, `ParseString` or `ParseFile` does
([YOP-001], [YOP-003]), apply the limits of [YOP-006], [YOP-007] and [YOP-008], and give the result
of `oscal.ParseReport` on the JSON text. A fault of the read gives that error, a nil document and no entry.

#### Scenario: YOP-009.01 A YAML catalog that fails only the constraint manifest

- **WHEN** `ParseReport` receives a YAML catalog that reads as the same JSON value as a catalog
  that conforms to the schema, and whose one control holds three properties that
  `oscal-control-prop-name` rejects
- **THEN** it returns a document and entries that are equal to the result of `oscal.ParseReport`
  on the JSON form of the same catalog, and no error

#### Scenario: YOP-009.02 Report from YAML text

- **WHEN** `ParseReportString` receives the text of the YAML catalog of [YOP-009.01]
- **THEN** it returns a document and entries that are equal to the result of `ParseReport`, and no
  error

#### Scenario: YOP-009.03 A fault of the YAML read

- **WHEN** `ParseReport` receives a YAML mapping with two keys that have the same text
- **THEN** the document is nil, it returns no entry, and the error has the category `ErrParse`
  and no entry

#### Scenario: YOP-009.04 A path that does not exist

- **WHEN** `ParseReportFile` receives a path that does not exist
- **THEN** the document is nil, it returns no entry, the error has the category `ErrNotFound`, and
  its message names the path

#### Scenario: YOP-009.05 The YAML limits apply

- **WHEN** `ParseReport` receives the input of [YOP-006.01]
- **THEN** the document is nil, it returns no entry, and the error has the category `ErrParse` and
  the limit property `yaml-alias-nodes`

### Requirement: YOP-010 A typed YAML report form returns its document wrapper and the constraint failures

For each typed YAML parser `Parse<T>` of [YOP-004], the package SHALL export
`Parse<T>Report(data []byte) (*oscal.<T>Document, []oscal.Failure, error)` for [YML-012]. It SHALL
read its input as [YOP-009] states, and then give the result of `oscal.Parse<T>Report` on the JSON
text.

#### Scenario: YOP-010.01 A document of another type

- **WHEN** `ParseCatalogReport` receives a valid YAML profile
- **THEN** the document is nil, it returns no entry, the error has the category
  `ErrDocumentTypeMismatch`, and its message names `catalog`

#### Scenario: YOP-010.02 Each document type has a report form

- **WHEN** the typed YAML report form of each of the eight document types receives a valid YAML
  document of its own type
- **THEN** each report form returns the wrapper of that type, no entry, and no error

[JCD-001]: ../json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[YML-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-002-a-yaml-input-is-one-yaml-12-document-in-utf-8
[YML-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-003-a-yaml-document-reads-as-a-json-value
[YML-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-004-the-schema-decides-the-type-of-each-scalar
[YML-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-005-parse-an-oscal-document-from-yaml-text-or-bytes
[YML-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-006-parse-an-oscal-document-from-a-yaml-file-path
[YML-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-007-a-typed-yaml-parser-behaves-as-a-typed-json-parser
[YML-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-008-serialize-an-oscal-document-to-yaml
[YML-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-009-aliases-tags-and-merge-keys-add-no-meaning
[YOP-001]: #requirement-yop-001-parse-and-parsestring-read-a-document-from-yaml
[YOP-003]: #requirement-yop-003-parsefile-reads-a-yaml-document-from-a-path
[YOP-004]: #requirement-yop-004-a-typed-yaml-parser-returns-its-document-wrapper
[YOP-006]: #requirement-yop-006-the-limit-yaml-alias-nodes-stops-alias-expansion
[YOP-006.01]: #scenario-yop-00601-aliases-that-expand-past-the-limit
[YOP-007]: #requirement-yop-007-the-limit-json-depth-applies-to-a-yaml-input
[YOP-008]: #requirement-yop-008-the-limit-yaml-alias-bytes-stops-alias-expansion-by-size
[YOP-009]: #requirement-yop-009-parsereport-parsereportstring-and-parsereportfile-read-yaml-and-return-the-constraint-failures
[YOP-009.01]: #scenario-yop-00901-a-yaml-catalog-that-fails-only-the-constraint-manifest
[YML-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-012-each-yaml-parse-operation-has-a-report-form
