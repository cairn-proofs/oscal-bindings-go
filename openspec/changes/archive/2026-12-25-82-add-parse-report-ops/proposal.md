# Proposal

## Why

Issue [#82] is a follow-up of the pin move to `0.14.0+oscal.1.2.3` ([#75]). That release adds a
report form to each parse operation. A report form returns the typed document and one entry for
each constraint failure, for an input that only the constraint manifest rejects ([PRS-031]). Each
YAML parse operation that a binding offers also has a report form ([YML-012]).

The binding has no report form today. [PRS-031] and [YML-012] have the status `not-implemented` in
`openspec/traceability.json`. The record of expected failures,
`oscal/v1/testdata/conformance-expected-failures.txt`, lists 17 corpus cases under the comment of
[#82]. The six report methods of the adapter in `oscal/v1/conformance_test.go` return
`conformance.ErrNotImplemented`.

## What Changes

1. The package `oscal/v1` gets 11 report forms: `ParseReport`, `ParseReportString`,
   `ParseReportFile`, and one typed report form for each of the eight typed parsers, such as
   `ParseCatalogReport`. Each returns the document, the constraint failures and an error.
2. The package `oscal/v1/yaml` gets the same 11 report forms for YAML input:
   `yaml.ParseReport`, `yaml.ParseReportString`, `yaml.ParseReportFile` and eight typed YAML
   report forms, such as `yaml.ParseCatalogReport`.
3. A report form applies each rule of its parse operation, except the rule that a constraint
   failure is a parse error. The limits `json-depth`, `constraint-work` and `constraint-failures`
   apply to each report form as they apply to its parse operation. The YAML report forms also
   apply `yaml-alias-nodes` and `yaml-alias-bytes`. `docs/limits.md` states this. Reason: [PRS-031]
   applies the limits that the binding documents for the report form. [#82] documents the limits of
   the parse operation for the report form. This keeps the time and memory bounds of
   `docs/limits.md`.
4. The entries of a report form are the entries of the parse error that its parse operation
   gives for the same input. So an entry carries the departure of its manifest entry
   ([PRS-031.02]). The doc comments of `Failure` state this.
5. The six report methods of the adapter call the new public operations. The 17 corpus cases
   leave the record of expected failures.
6. The record `openspec/traceability.json` gets one entry for each of the 22 new operations. The
   statuses of [PRS-031] and [YML-012] become `implemented`. The `corpus`, the `badge` and
   `docs/conformance.md` show 2 expected failures in place of 19.

No change is **BREAKING**. The change adds identifiers and changes no existing signature or result.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `document-operations`: new requirements state the Go form of the JSON report forms and of the
   typed report forms.
2. `yaml-operations`: new requirements state the Go form of the YAML report forms and of the typed
   YAML report forms.

## Impact

1. Code: `oscal/v1/codec.go` (the constraint step of the parse path), a new file
   `oscal/v1/report.go`, and a new file `oscal/v1/yaml/report.go`.
2. Tests: new tests in `oscal/v1/report_test.go` and `oscal/v1/yaml/report_test.go`, the six
   report methods of the adapter in `oscal/v1/conformance_test.go`, and the documentation tests of
   `docs/limits.md` in `internal/constraint/limits_test.go` and `internal/yamljson/convert_test.go`.
3. Docs: `docs/limits.md`, the package doc comments in `oscal/v1/doc.go` and
   `oscal/v1/yaml/doc.go`, the doc comments of `Failure` in `oscal/v1/errors.go` and
   `internal/oscalerr/oscalerr.go`, the section YAML of `README.md`, the binding notes of
   `AGENTS.md`, and `.agents/summary/interfaces.md` and `.agents/summary/components.md`.
4. Records: `oscal/v1/testdata/conformance-expected-failures.txt`, `openspec/traceability.json`
   (`operations`, `requirements`, `corpus`, `badge`) and `docs/conformance.md`.
5. Public API: 11 new functions in `oscal/v1` and 11 new functions in `oscal/v1/yaml`. No new type.

[#75]: https://github.com/cairn-proofs/oscal-bindings-go/issues/75
[#82]: https://github.com/cairn-proofs/oscal-bindings-go/issues/82
[PRS-031]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-031-a-report-form-of-a-parse-operation-returns-the-document-and-its-constraint-failures
[PRS-031.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#scenario-prs-03102-a-failure-of-a-manifest-entry-with-a-departure
[YML-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-012-each-yaml-parse-operation-has-a-report-form
