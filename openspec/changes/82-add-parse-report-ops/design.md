# Design

## Context

See [proposal.md](proposal.md#why) for the motivation. These facts of the code shape the design.

1. `checkDocument` in `oscal/v1/codec.go` runs the parse path: `jsontree.Parse`, then
   `checkTree`, then `withVersion` on the error of `checkTree`. `checkTree` runs
   `schemacheck.Check`, and then `constraint.Run(constraintEvaluator, constraint.Entries(), tree)`.
   It maps `constraint.ErrWorkLimit` to `oscalerr.NewParseLimitError(constraint.WorkLimitName,
   nil)`, an incomplete result to `oscalerr.NewParseLimitError(constraint.FailureLimitName,
   entriesOf(res.Failures))`, and failures to `oscalerr.NewValidationError(entriesOf(...))`.
   `parseDocument` calls `checkDocument` and then `decodeOscalDocument(tree)`. In the package, only
   `checkTree` calls `constraint.Run`.
2. `entriesOf` copies the `Departure` of each failure. `resultEntriesOf` clears it for the results
   of `ValidateElement` and `CheckRemoteConstraints`.
3. `schemacheck.Check` applies the major number rule of [PRS-026], so a document of another major
   version fails before the constraint step.
4. `parseTyped` in `oscal/v1/typed.go` calls `parseDocument`, and then tests the type with
   `documentTypeMismatch(doc, rootKey)`. So for a document of another type that fails a
   constraint, a typed parser gives the constraint error, not the type mismatch.
5. `oscal/v1/yaml/parse.go` converts YAML with `yamljson.Convert` and then calls the JSON operation
   of `oscal/v1`. Its `parseTyped` takes the typed JSON parser as a function.
   `oscalerr.ReadFile` reads the file for `ParseFile` in both packages.
6. The adapter in `oscal/v1/conformance_test.go` has six report methods that return
   `conformance.ErrNotImplemented`. The runner (`report` in `internal/conformance/evaluate.go`)
   requires a nil document for an error case, an entry with a constraint id for each failure, and
   the root key of `document-type` for a typed case. It compares the canonical form of the document
   with `expected`.
7. `oscal/v1/testdata/conformance-expected-failures.txt` lists 19 ids. 17 of them are the report
   cases under the comment `# #82`. The 2 ids under `# #79` stay.
8. `docs/limits.md` names the operations of each limit. `TestLimitsDocument` in
   `internal/constraint/limits_test.go` requires the sentence "The number of entries of a parse
   error that name a constraint." in the entry `constraint-failures`.
   `TestLimitOperationsAreDocumented` in `internal/yamljson/convert_test.go` requires the names of
   the YAML parse operations in the entries `json-depth`, `constraint-work` and
   `constraint-failures`, and in `yaml-alias-nodes`.
9. `TestTraceabilityRecord` in `oscal/v1/traceability_test.go` requires an entry of
   `openspec/traceability.json` for each exported identifier of `oscal/v1` and of `oscal/v1/yaml`,
   with the prefix `yaml.` for the second package. It fails for an entry that cites a requirement
   whose status is not `implemented`. The record has 74 entries today.

## Goals / Non-Goals

**Goals:**

1. The 17 corpus cases under the comment of [#82] pass, and no other case starts to fail.
2. The requirements [OPS-006 and OPS-007](specs/document-operations/spec.md) and
   [YOP-009 and YOP-010](specs/yaml-operations/spec.md) hold.
3. `Parse`, the typed parsers, `Valid` and the `UnmarshalJSON` method of each document wrapper
   give the same results as before.

**Non-Goals:**

1. A report form of the facade functions, of `UnmarshalJSON`, or of the resolve operations.
   [PRS-031] names only the operations of [PRS-001], [PRS-002] and [PRS-003].
2. A change to a limit value. The report forms use the values of `docs/limits.md`.

## Decisions

### 1. The names follow the facade functions

The JSON report forms are `ParseReport`, `ParseReportString` and `ParseReportFile`. The typed
report forms are `Parse<T>Report`, for example `ParseCatalogReport`. The package `oscal/v1/yaml`
uses the same 11 names. Reason: the facade functions `ParseFacade`, `ParseFacadeString` and
`ParseFacadeFile` put the variant word after `Parse` and the input-form word last. The typed name
adds the variant word to the typed parser name, so each report form is its parse function name
with `Report` before the input-form word. The adapter methods `ParseReport`, `ParseReportFile` and
`ParseReportTyped` of `internal/conformance` use the same order.

The alternative `ParseStringReport` puts `Report` last in each name. It breaks the order of the
facade functions, so the design does not use it.

### 2. A report form returns three values

Each report form returns `(document, []Failure, error)`. Reason: `ResolveImport` and
`ResolveDocumentLink` already return a document, a second value and an error. `CheckRemoteConstraints`
returns `([]Failure, error)`. Three values add no new type to the public API.

The values obey these rules:

1. Error: the document is nil (a nil `OscalDocument` or a nil wrapper pointer), the failures are
   nil, and the error is the error of the parse function.
2. No error and no constraint failure: the document is the parse result, and the failures are nil.
   A caller tests `len(failures) == 0`.
3. No error and constraint failures: the document is the parse result of the tree, and the
   failures are the entries in the order of their locations ([CEV-004]).

A `Report` struct that holds the document and the failures is the alternative. It needs one new
type for the generic form and a generic type for the eight typed forms, and the error still needs
a second return value. It adds API with no gain, so the design does not use it.

### 3. The parse path has one constraint step for the parse and the report

`checkTree` splits in two functions in `oscal/v1/codec.go`:

1. `checkTreeEntries(tree jsontree.Value) ([]oscalerr.Failure, error)` runs the schema check and
   the constraint check. It returns the error of the schema check, the limit error of
   `constraint-work`, and the limit error of `constraint-failures` with its 1000 entries, as
   `checkTree` does today. For a complete result, it returns `entriesOf(res.Failures)` and a nil
   error.
2. `checkTree(tree)` calls `checkTreeEntries`, and returns `oscalerr.NewValidationError(entries)`
   when the entries are not empty.

A new function `reportDocument(data []byte) (OscalDocument, []Failure, error)` in
`oscal/v1/codec.go` runs `jsontree.Parse`, then `checkTreeEntries`. It gives the error of
`checkTreeEntries` through `withVersion(err, tree)`, as `checkDocument` does. Then it returns
`decodeOscalDocument(tree)` and the entries.

Reason: the parse operation and its report form then share each step and each limit. So the
document of the report form is the value of `Parse` for an input that meets the manifest
([PRS-031]). The entries are the entries of the parse error, with the same departures
([PRS-031.02]). The constraint step reads the tree and does not change it. The decoder reads the
shape that the schema check fixes, and the corpus case `parse-report/constraint-failures` compares
the decoded document with `expected`. A copy of the steps in a new file is the alternative. It
can drift from the parse path, so the design does not use it.

### 4. The limits apply to the report forms

The limits `json-depth`, `constraint-work` and `constraint-failures` apply to each JSON report
form as to its parse function. The YAML report forms also apply `yaml-alias-nodes` and
`yaml-alias-bytes`. Over a limit, the report form gives the parse error of its parse function, a
nil document and no failures. Reason: [PRS-031] applies "the limits of [PRS-010] documented for
it", and [#82] documents the limits of the parse operation for the report form. This keeps the
time and memory bounds of `docs/limits.md`. The scenario [PRS-031.12] does not apply, because no
limit applies only to the parse operation.

`docs/limits.md` adds the report forms to the operations of each limit. The entry
`constraint-failures` keeps its first sentence, and adds: "For a report form, the measure is the
number of constraint failures that it returns. When a document fails more than 1000 constraints,
the report form gives the parse error that its parse function gives, and returns no document."
The entry `constraint-work` adds: "A report form gives the parse error that its parse function
gives, and returns no document."

### 5. A typed report form tests the type after the constraint step

`reportTyped[D OscalDocument](data []byte, rootKey string) (D, []Failure, error)` in
`oscal/v1/report.go` calls `reportDocument`. On an error it returns the zero `D`, nil and the
error. Then it tests the type. For another type it returns the zero `D`, nil and
`documentTypeMismatch(doc, rootKey)`. Reason: [PRS-031] removes only the rule of [PRS-015].
So a document of another type that fails a constraint reaches the type test. It gives the type
mismatch of [PRS-003] ([OPS-007.03](specs/document-operations/spec.md)).

### 6. The YAML report forms call the JSON report forms

`oscal/v1/yaml/report.go` holds the 11 YAML report forms. `ParseReport(data)` runs
`yamljson.Convert(data)`, and then `oscal.ParseReport(text)`. `ParseReportString(text)` calls
`ParseReport([]byte(text))`. `ParseReportFile(path)` reads the file with `oscalerr.ReadFile`, and
then calls `ParseReport`. A typed YAML report form calls a helper
`reportTyped[D any](data []byte, report func([]byte) (D, []oscal.Failure, error))`, which runs
`yamljson.Convert` and then the typed JSON report form. Reason: this is the form of
`oscal/v1/yaml/parse.go`, and [YML-012] states the YAML report form as the YAML parse with the
report form of [PRS-031] in place of the JSON parse.

### 7. The errors

| Operation | Failure condition | Caller receives | Recoverable |
|---|---|---|---|
| Each report form | Bytes that are not JSON, or not UTF-8, or nesting over `json-depth` | nil document, nil failures, `*Error` in `ErrParse` | Yes: the caller fixes the input |
| Each report form | A schema fault, or another major version | nil document, nil failures, `*Error` in `ErrParse` with the schema entries and the version property of [PRS-027] when it applies | Yes |
| Each report form | Over `constraint-work` | nil document, nil failures, `*Error` in `ErrParse` with `Limit` `constraint-work` and no entry | Yes |
| Each report form | Over `constraint-failures` | nil document, nil failures, `*Error` in `ErrParse` with `Limit` `constraint-failures`, 1000 entries and `Incomplete` true | Yes |
| `ParseReportFile`, `yaml.ParseReportFile` | Missing path, or another read failure | nil document, nil failures, `*Error` in `ErrNotFound` or `ErrRead` whose message names the path | Yes |
| YAML report forms | A fault of the YAML read, or over `yaml-alias-nodes` or `yaml-alias-bytes` | nil document, nil failures, `*Error` in `ErrParse` with no entry | Yes |
| Typed report forms | A document of another type | nil wrapper, nil failures, `*Error` in `ErrDocumentTypeMismatch` that names the root key | Yes |

No error is fatal, and no operation panics for an input. The package logs nothing, as each other
operation of the package. Each input is a byte string, a text or a path that the caller gives. The
parse path validates it, so the report forms add no input check.

### 8. The adapter

The adapter in `oscal/v1/conformance_test.go` gets these bodies. They call the public API only.

1. `ParseReport(in)` calls `oscal.ParseReport(in.Bytes)` for the form `bytes`, and
   `oscal.ParseReportString(in.Text)` otherwise. `ParseReportFile(path)` calls
   `oscal.ParseReportFile(path)`.
2. `ParseReportTyped(text, documentType)` reads a table `typedReports` that maps the root key to
   the typed report form, as `typedParsers` does.
3. The three YAML methods do the same with the YAML report forms and a table `yamlTypedReports`.
4. A helper `reportJSON(doc oscal.OscalDocument, failures []oscal.Failure, err error)` returns
   `nil, nil, err` on an error, and otherwise `oscal.Serialize(doc)` and the failures.

### 9. The records

1. `openspec/traceability.json` gets 22 entries, with these `requirements`. Each entry follows the
   entry of the parse function that it extends.
   1. `ParseReport` and `ParseReportString`: `["PRS-031","PRS-001","PRS-010"]`.
   2. `ParseReportFile`: `["PRS-031","PRS-002","PRS-010","ERR-012"]`.
   3. Each of the eight typed report forms: `["PRS-031","PRS-003","PRS-010"]`.
   4. `yaml.ParseReport` and `yaml.ParseReportString`: `["YML-012","YML-005","PRS-010"]`.
   5. `yaml.ParseReportFile`: `["YML-012","YML-006","PRS-010"]`.
   6. Each of the eight typed YAML report forms: `["YML-012","YML-007","PRS-010"]`.
2. The order of the work: the new entries cite `PRS-031` and `YML-012`. Their status stays
   `not-implemented` until `go run ./internal/cmd/reqstatus` writes the derived status, and
   `TestTraceabilityRecord` fails for the new entries until then. The tasks add the entries, then
   refresh `corpus`, then run the derivation, and then run the test.

## Testability

1. Unit tests in package `oscal` (`oscal/v1/report_test.go`) prove [OPS-006] and [OPS-007]. They
   use `catalogWithControls` and `propsControl` of `constraint_test.go` for the constraint
   failures, and `replaceEvaluator` with `workLimitEvaluator` of `element_test.go` for
   `constraint-work`. They compare each result with the result of `Parse` for the same input.
2. Unit tests in package `yaml_test` (`oscal/v1/yaml/report_test.go`) prove [YOP-009] and
   [YOP-010]. They compare each result with the result of the JSON report form on the JSON form of
   the input.
3. A test with `//spec:proves YML-012.08` checks that each of the eight typed YAML report forms
   returns the wrapper of its type. No corpus case cites YML-012.08.
4. The corpus run is the integration test of [PRS-031] and [YML-012]. `TestConformance` runs it.

## Risks / Trade-offs

1. [The split of `checkTree` changes the parse path] → The tests of `oscal/v1` that cover the
   parse path, the corpus run and `TestValidAgreesWithParseOnTheCorpus` run on the changed code.
   A change of a result makes them fail.
2. [A report form over `constraint-failures` gives an error, not the document with 1000 entries]
   → `docs/limits.md` and the doc comments state it. A caller with such a document gets the first
   1000 entries from the error, as from `Parse`.
3. [The public API grows by 22 functions] → Each is a short wrapper with its own doc comment and
   record entry. `TestTraceabilityRecord` fails for a missing entry.

[#82]: https://github.com/cairn-proofs/oscal-bindings-go/issues/82
[CEV-004]: ../../specs/constraint-evaluation/spec.md#requirement-cev-004-the-failures-are-in-the-order-of-their-locations
[OPS-006]: specs/document-operations/spec.md#requirement-ops-006-parsereport-parsereportstring-and-parsereportfile-return-the-constraint-failures
[OPS-007]: specs/document-operations/spec.md#requirement-ops-007-a-typed-report-form-returns-its-document-wrapper-and-the-constraint-failures
[YOP-009]: specs/yaml-operations/spec.md#requirement-yop-009-parsereport-parsereportstring-and-parsereportfile-read-yaml-and-return-the-constraint-failures
[YOP-010]: specs/yaml-operations/spec.md#requirement-yop-010-a-typed-yaml-report-form-returns-its-document-wrapper-and-the-constraint-failures
[PRS-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-001-parse-an-oscal-document-from-text-or-bytes
[PRS-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-002-parse-an-oscal-document-from-a-file-path
[PRS-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-003-typed-parsers-return-the-matching-document-type-or-report-a-type-mismatch
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-015-a-constraint-failure-is-a-parse-failure-that-names-its-constraint
[PRS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-026-a-document-of-another-oscal-major-version-is-a-parse-error
[PRS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-027-a-parse-error-carries-the-version-property-of-another-release
[PRS-031]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-031-a-report-form-of-a-parse-operation-returns-the-document-and-its-constraint-failures
[PRS-031.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#scenario-prs-03102-a-failure-of-a-manifest-entry-with-a-departure
[PRS-031.12]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#scenario-prs-03112-an-entry-limit-that-applies-only-to-the-parse-operation
[YML-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-012-each-yaml-parse-operation-has-a-report-form
