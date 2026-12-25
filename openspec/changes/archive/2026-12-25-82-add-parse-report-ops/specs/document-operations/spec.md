# Spec Delta

## ADDED Requirements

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

[OPS-001]: #requirement-ops-001-parse-and-parsestring-read-a-document-from-bytes-or-text
[OPS-002]: #requirement-ops-002-parsefile-reads-a-document-from-a-path
[OPS-003]: #requirement-ops-003-a-typed-parser-returns-its-document-wrapper
[OPS-006]: #requirement-ops-006-parsereport-parsereportstring-and-parsereportfile-return-the-constraint-failures
[OPS-006.01]: #scenario-ops-00601-a-document-that-fails-only-the-constraint-manifest
[PRS-031]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-031-a-report-form-of-a-parse-operation-returns-the-document-and-its-constraint-failures
