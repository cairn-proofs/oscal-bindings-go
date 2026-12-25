# Proposal

## Why

Issue [#76] is a follow-up of the pin move to `0.14.0+oscal.1.2.3` ([#75]). That release changes
the result of the parse operations for these rules:

1. A structured entry of a parse error can carry a departure, the `id` of a departure of the
   contract from OSCAL ([ERR-017]). A constraint failure carries the departure of its manifest
   entry ([PRS-029]). A schema fault carries the departure of the requirement whose rule rejects
   the value, when the schema as NIST writes it accepts the value ([PRS-030]).
2. The patterns of the schema are read as the XML Schema engine reads them ([PRS-007]).
3. The schema gets three corrections: the leap days from 1904 to 1996 and each offset up to 14
   hours ([PRS-028]), five members that the metaschema requires ([PRS-032]), and the RFC 4648
   encoding of a base64 value ([PRS-033]).
4. `ResolveProfile` reports the resolution error for a profile of another major version also when
   an import fails to parse ([PRR-041]).

The binding implements none of items 1 to 3 today. The record of expected failures,
`oscal/v1/testdata/conformance-expected-failures.txt`, lists 56 corpus cases under the comment
of [#76]. For item 4, a profile whose `oscal-version` is `2.0.0` and whose import is not JSON gives
`ErrParse` today, because `buildMetadata` in `internal/profile/assemble.go` checks the major
number of the profile only after each import resolves.

## What Changes

1. `Failure` gets the field `Departure`. It holds the departure of an entry of a parse error, or
   the empty string when the entry has none ([ERR-017]). The failures of `ValidateElement` and of
   `CheckRemoteConstraints` are not entries of a parse error, so their `Departure` is always the
   empty string.
2. A constraint failure of a parse error carries the `departure` of its entry in the copy of the
   constraint manifest ([PRS-029]).
3. The schema check reads each pattern as [PRS-007] states: `\s` is TAB, LF, CR and SPACE, and the
   dot excludes LF and CR. The binding followed ECMA-262 until now. `docs/regex.md` states the new
   reading.
4. The schema check applies the corrections of [PRS-028], [PRS-032] and [PRS-033] to the schema in
   memory. The copy `internal/schemacheck/oscal_complete_schema.json` keeps the bytes of the
   archive, as [#76] requires. Element validation and the builders use the same corrected schema.
5. A schema fault of a parse error carries a departure as [PRS-030] states. The departures come
   from a new byte copy, `internal/schemacheck/requirements.json`, of `openspec/requirements.json`
   of the archive. A test compares it with the archive, as for the other three copies.
6. `ResolveProfile` checks the major number of the profile before the first import, and gives
   the resolution error with no call of the resolver ([PRR-041]).
7. Tests with `//spec:proves` prove the scenarios that have no corpus case: PRS-029.02,
   PRS-029.03, PRS-030.03, PRS-030.06, PRS-030.07, PRR-041.01 and PRR-041.03.
8. The 56 corpus cases leave the record of expected failures. The record
   `openspec/traceability.json` cites [ERR-017], [PRS-028] to [PRS-030], [PRS-032] and [PRS-033]
   in the entries of `Failure`, the JSON parse operations and `ValidateElement`. The `corpus`, the
   `badge`, the statuses and `docs/conformance.md` show 21 expected failures in place of 77.
9. The parse error of a YAML input of another major version already carries the version
   property ([YML-005], [PRS-027], [ERR-010]), and the cases of [PRR-027] already pass. These
   items of [#76] need no code. The corpus run proves them.

**BREAKING** for a caller that parses a document that the corrections reject: a party without a
`uuid` or a `type`, a parameter without an `id`, an import without an `href`, a `set-parameters`
item without a `param-id`, an assessment subject without a `type`, or a base64 value without
padding or with pad bits that are not zero. The parse now accepts a leap day from 1904 to 1996, an
offset up to `+14:00` or `-14:00`, and a value that holds VT, FF, U+00A0, U+FEFF, U+2028, U+2029
or another space character of the category Zs where a pattern of the schema has `\S` or the dot.
The contract requires each of these results.

**BREAKING** for a caller that writes a `Failure` literal without field names. The new field
makes such a literal fail to compile.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `error-values`: a new requirement states that each failure entry gives its departure.
2. `schema-conformance`: SCC-001 states that the check applies the corrections to the schema in
   memory. New requirements state the copy of the requirement index, and which rule of the check
   names which requirement for [PRS-030].
3. `constraint-evaluation`: a new requirement states that an entry of the parse error carries the
   departure of its manifest entry.
4. `element-operations`: a new requirement states that no failure of `ElementResult` carries a
   departure.
5. `reference-operations`: a new requirement states that no failure of `CheckRemoteConstraints`
   carries a departure.
6. `profile-operations`: a new requirement states that a profile of another major version gives
   the resolution error before the first call of the resolver.

## Impact

1. Code: `internal/oscalerr` (`Failure`), `internal/schemacheck` (the pattern mapping, the
   corrections, the departures and the index copy), `internal/constraint` (the departure of an
   entry and of a failure), `internal/profile/resolve.go` (`Resolve`), `oscal/v1/codec.go`,
   `oscal/v1/element.go` and `oscal/v1/remote.go` (the entries), and `internal/conformance`
   (the comparison of departures).
2. Tests: the regex tests and the doc test of `internal/schemacheck`, the copy tests, the runner
   tests of `internal/conformance`, and new tests in `internal/schemacheck`, `internal/constraint`
   and `oscal/v1`.
3. Docs: `docs/regex.md`, the doc comments of `Failure`, `ValidateElement`,
   `CheckRemoteConstraints` and `ResolveProfile`, step 7 of the section "The spec pin" of
   `DEVELOPING.md`, the binding notes of `AGENTS.md`, and `.agents/summary/`.
4. Records: `oscal/v1/testdata/conformance-expected-failures.txt`, `openspec/traceability.json`
   (`operations`, `requirements`, `corpus`, `badge`) and `docs/conformance.md`.
5. Public API: one new field, `Failure.Departure`. No new or removed identifier.

[#75]: https://github.com/cairn-proofs/oscal-bindings-go/issues/75
[#76]: https://github.com/cairn-proofs/oscal-bindings-go/issues/76
[ERR-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-010-an-error-can-carry-portable-properties
[ERR-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-017-a-structured-entry-of-a-parse-error-can-carry-a-departure
[PRS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-007-a-pattern-gives-the-same-result-in-each-regex-engine
[PRS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-027-a-parse-error-carries-the-version-property-of-another-release
[PRS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-028-a-date-pattern-accepts-a-leap-day-from-1904-to-1996-and-each-offset-up-to-14-hours
[PRS-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-029-a-constraint-failure-carries-the-departure-of-its-manifest-entry
[PRS-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-030-a-schema-fault-of-a-rule-that-departs-from-oscal-carries-its-departure
[PRS-032]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-032-an-object-holds-each-flag-that-the-metaschema-requires
[PRS-033]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-033-a-base64-value-is-a-valid-encoding-of-rfc-4648
[PRR-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-027-the-oscal-version-of-the-result
[PRR-041]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-041-a-major-version-that-differs
[YML-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-005-parse-an-oscal-document-from-yaml-text-or-bytes
