# document-operations Specification

## Purpose

Defines the Go form of the public operations that read, check and write an OSCAL document. Covers
the parse functions, the typed parsers, the validity check and the serialize function.

## Requirements

### Requirement: OPS-001 Parse and ParseString read a document from bytes or text

The package SHALL export these functions for the parse operation of [PRS-001]:

1. `Parse(data []byte) (OscalDocument, error)`.
2. `ParseString(text string) (OscalDocument, error)`.

Each function SHALL run the parse path of [JCD-001] on its input. For the same content, both
functions SHALL give equal results.

#### Scenario: OPS-001.01 Parse from bytes

- **WHEN** `Parse` receives a valid catalog document as bytes
- **THEN** it returns a `*CatalogDocument` in the `OscalDocument` value, and no error

#### Scenario: OPS-001.02 Parse from text

- **WHEN** `ParseString` receives the text of the same catalog document
- **THEN** it returns a value that is equal to the result of `Parse`, and no error

#### Scenario: OPS-001.03 Bytes that are not valid UTF-8

- **WHEN** `Parse` receives bytes that are not valid UTF-8
- **THEN** the error has the category `ErrParse`, and it is an `*Error`

#### Scenario: OPS-001.04 A failure returns no document

- **WHEN** `Parse` receives a catalog document with a member that the schema does not define
- **THEN** the document is nil, and `errors.As` gives an `*Error` with the entries of the schema
  check

### Requirement: OPS-002 ParseFile reads a document from a path

`ParseFile(path string) (OscalDocument, error)` SHALL read the file at `path` as bytes, and then run
the parse path of [JCD-001] on them ([PRS-002]). A path that the platform reports as missing SHALL
give an error of the category `ErrNotFound`. Each other read failure SHALL give an error of the
category `ErrRead`. The message of each of these errors names the path ([PRS-002], [ERR-012]).

#### Scenario: OPS-002.01 A file with characters outside ASCII

- **WHEN** `ParseFile` receives the path of a valid catalog file that holds characters outside ASCII
- **THEN** it returns a value that is equal to the result of `ParseString` on the text of the file

#### Scenario: OPS-002.02 A path that does not exist

- **WHEN** `ParseFile` receives a path that does not exist
- **THEN** the error has the category `ErrNotFound`, its message names the path, and a test for
  `ErrParse` is false

#### Scenario: OPS-002.03 A path that is a directory

- **WHEN** `ParseFile` receives the path of a directory
- **THEN** the error has the category `ErrRead`, its message names the path, and a test for
  `ErrParse` and a test for `ErrNotFound` are false

#### Scenario: OPS-002.04 A file that is not a valid document

- **WHEN** `ParseFile` receives the path of a file that holds text that is not JSON
- **THEN** the error has the category `ErrParse`

### Requirement: OPS-003 A typed parser returns its document wrapper

For each document type, the package SHALL export `Parse<T>(data []byte) (*<T>Document, error)`.
`<T>` is the name of the wrapper type without `Document`, for example `ParseCatalog` ([PRS-003]).
The parser SHALL run the parse path of [JCD-001]. For a valid document of another type, it SHALL
give an error of the category `ErrDocumentTypeMismatch`, and its message SHALL name the root key of
the expected type ([PRS-003]).

#### Scenario: OPS-003.01 A document of the expected type

- **WHEN** `ParseCatalog` receives a valid catalog document
- **THEN** it returns the `*CatalogDocument`, and no error

#### Scenario: OPS-003.02 A document of another type

- **WHEN** `ParseCatalog` receives a valid profile document
- **THEN** the error has the category `ErrDocumentTypeMismatch`, its message names `catalog`, and a
  test for `ErrParse` is true

#### Scenario: OPS-003.03 A document that fails the schema

- **WHEN** `ParseCatalog` receives a catalog document with a member that the schema does not define
- **THEN** the error has the category `ErrParse` and the entries of the schema check, and it does
  not have the category `ErrDocumentTypeMismatch`

#### Scenario: OPS-003.04 Each document type has a parser

- **WHEN** the typed parser of each of the eight document types receives a valid document of its
  own type
- **THEN** each parser returns the wrapper of that type

### Requirement: OPS-004 Valid is the validity check

`Valid(data []byte) bool` SHALL be the validity check of [ERR-002]. It SHALL return true when
`Parse` reports no error for the same bytes, and false otherwise. It SHALL NOT panic, and SHALL NOT
report an error. A limit that applies to `Parse` applies to `Valid`.

#### Scenario: OPS-004.01 A valid document

- **WHEN** `Valid` receives a valid catalog document
- **THEN** it returns true

#### Scenario: OPS-004.02 Input that is not a valid document

- **WHEN** `Valid` receives text that is not JSON, bytes that are not valid UTF-8, a document with
  an undefined member, and an empty input, each in one call
- **THEN** each call returns false

#### Scenario: OPS-004.03 A valid document over a limit

- **WHEN** `Valid` receives a valid document that nests arrays deeper than the limit `json-depth`
- **THEN** it returns false

### Requirement: OPS-005 Serialize writes a document in the pretty or the compact form

`Serialize(doc OscalDocument, opts ...SerializeOption) ([]byte, error)` SHALL write `doc` as OSCAL
JSON with the encoder of [JCD-003]. The output SHALL have the pretty form of [JCD-004], and the
compact form when `opts` holds the option that `Compact()` returns. For a value that
the encoder cannot write, it SHALL return the error of [JCD-005] and no output.

#### Scenario: OPS-005.01 The default is the pretty form

- **WHEN** `Serialize` receives a parsed document and no option
- **THEN** each member and each item of the output is on its own line, with two spaces of indent
  for each level

#### Scenario: OPS-005.02 The compact form on request

- **WHEN** `Serialize` receives the same document and the option `Compact()`
- **THEN** the output has no white space outside strings, and its canonical form is the same bytes
  as the canonical form of the default output

#### Scenario: OPS-005.03 A nil document

- **WHEN** `Serialize` receives a nil `OscalDocument`
- **THEN** it returns an error and no output

#### Scenario: OPS-005.04 A document that no JSON text can represent

- **WHEN** `Serialize` receives a catalog whose `Title` holds a string that is not valid UTF-8
- **THEN** it returns an error and no output

### Requirement: OPS-006 ParseReport, ParseReportString and ParseReportFile return the constraint failures

The package SHALL export `ParseReport(data []byte)`, `ParseReportString(text string)` and
`ParseReportFile(path string)` for [PRS-031]. Each returns `(OscalDocument, []Failure, error)`.
Each SHALL give the result of `Parse`, `ParseString` or `ParseFile` on its argument ([OPS-001],
[OPS-002]), with one exception. When that result is a parse error with the entries of the
constraint check and no limit, the function SHALL return the document, those entries and no error.

#### Scenario: OPS-006.01 A document that fails only the constraint manifest

- **WHEN** `ParseReport` receives a catalog that conforms to the schema, whose one control holds
  three properties that `oscal-control-prop-name` rejects, and whose one back-matter resource
  holds the property `published` with the value `zz-invalid`
- **THEN** it returns a `*CatalogDocument`, the entries of the parse error that `Parse` gives for
  the same bytes, in the same order and with the same departures, and no error

#### Scenario: OPS-006.02 A conformant document

- **WHEN** `ParseReport` receives a valid catalog document
- **THEN** it returns a value that is equal to the result of `Parse`, no entry, and no error

#### Scenario: OPS-006.03 Report from text

- **WHEN** `ParseReportString` receives the text of the catalog of [OPS-006.01]
- **THEN** it returns a document and entries that are equal to the result of `ParseReport`, and no
  error

#### Scenario: OPS-006.04 A document that fails the schema

- **WHEN** `ParseReport` receives a catalog document with a member that the schema does not define
- **THEN** the document is nil, it returns no entry, and the error has the category `ErrParse` and
  the entries of the schema check

#### Scenario: OPS-006.05 A path that does not exist

- **WHEN** `ParseReportFile` receives a path that does not exist
- **THEN** the document is nil, it returns no entry, the error has the category `ErrNotFound`, and
  its message names the path

#### Scenario: OPS-006.06 More constraint failures than the limit

- **WHEN** `ParseReport` receives a catalog that conforms to the schema, whose one control holds
  2000 properties that `oscal-control-prop-name` rejects
- **THEN** the document is nil, it returns no entry, and the error is a parse error with the limit
  property `constraint-failures`, 1000 entries and `Incomplete` true

#### Scenario: OPS-006.07 Work over the limit

- **WHEN** the evaluation of the constraint manifest on a catalog that conforms to the schema
  passes the limit `constraint-work`
- **THEN** `ParseReport` returns a nil document and no entry, and the error is a parse error with
  the limit property `constraint-work` and no entry

#### Scenario: OPS-006.08 Nesting over the limit

- **WHEN** `ParseReport` receives 1001 nested arrays
- **THEN** the document is nil, it returns no entry, and the error is a parse error with the limit
  property `json-depth`

### Requirement: OPS-007 A typed report form returns its document wrapper and the constraint failures

For each typed parser `Parse<T>` of [OPS-003], the package SHALL export
`Parse<T>Report(data []byte) (*<T>Document, []Failure, error)` for [PRS-031]. It SHALL give the
result of `ParseReport` for the same bytes ([OPS-006]), with the wrapper of `<T>` in place of the
`OscalDocument`. When `ParseReport` returns a document of another type, it SHALL return a nil
document, no entry, and an error of the category `ErrDocumentTypeMismatch` whose message names the
root key of `<T>`.

#### Scenario: OPS-007.01 A catalog that fails only the constraint manifest

- **WHEN** `ParseCatalogReport` receives the catalog of [OPS-006.01]
- **THEN** it returns the `*CatalogDocument` and the entries that `ParseReport` returns for the
  same bytes, and no error

#### Scenario: OPS-007.02 A document of another type

- **WHEN** `ParseCatalogReport` receives a valid profile document
- **THEN** the document is nil, it returns no entry, the error has the category
  `ErrDocumentTypeMismatch`, and its message names `catalog`

#### Scenario: OPS-007.03 A document of another type that fails the constraint manifest

- **WHEN** `ParseCatalogReport` receives a profile that conforms to the schema and fails an entry
  of the constraint manifest
- **THEN** the document is nil, it returns no entry, and the error has the category
  `ErrDocumentTypeMismatch`

#### Scenario: OPS-007.04 Each document type has a report form

- **WHEN** the typed report form of each of the eight document types receives a valid document of
  its own type
- **THEN** each report form returns the wrapper of that type, no entry, and no error

[ERR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-002-a-non-raising-validity-check-is-available
[ERR-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-012-a-path-that-cannot-be-read-is-a-read-error
[JCD-001]: ../json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[JCD-003]: ../json-codec/spec.md#requirement-jcd-003-the-encoder-writes-the-forms-that-the-contract-requires
[JCD-004]: ../json-codec/spec.md#requirement-jcd-004-the-encoder-has-a-pretty-form-and-a-compact-form
[JCD-005]: ../json-codec/spec.md#requirement-jcd-005-the-encoder-reports-a-value-that-no-oscal-json-text-can-represent
[PRS-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-001-parse-an-oscal-document-from-text-or-bytes
[PRS-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-002-parse-an-oscal-document-from-a-file-path
[PRS-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-003-typed-parsers-return-the-matching-document-type-or-report-a-type-mismatch
[OPS-001]: #requirement-ops-001-parse-and-parsestring-read-a-document-from-bytes-or-text
[OPS-002]: #requirement-ops-002-parsefile-reads-a-document-from-a-path
[OPS-003]: #requirement-ops-003-a-typed-parser-returns-its-document-wrapper
[OPS-006]: #requirement-ops-006-parsereport-parsereportstring-and-parsereportfile-return-the-constraint-failures
[OPS-006.01]: #scenario-ops-00601-a-document-that-fails-only-the-constraint-manifest
[PRS-031]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-031-a-report-form-of-a-parse-operation-returns-the-document-and-its-constraint-failures
