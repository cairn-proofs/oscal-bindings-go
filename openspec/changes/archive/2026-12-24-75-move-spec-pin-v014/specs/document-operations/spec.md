# Spec Delta

## MODIFIED Requirements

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

