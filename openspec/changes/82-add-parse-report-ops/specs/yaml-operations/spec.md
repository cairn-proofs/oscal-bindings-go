# Spec Delta

## ADDED Requirements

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
