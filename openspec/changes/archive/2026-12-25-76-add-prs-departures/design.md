# Design

## Context

See [proposal.md](proposal.md#why) for the motivation. These facts of the code shape the design.

1. `internal/schemacheck/schemacheck.go` compiles the embedded copy of the schema once, in `load`,
   with `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3. `load` decodes the bytes into a tree,
   calls `resolveListBranches`, registers the four format checks of `formats.go`
   (`registerFormats`), and sets the pattern engine `compilePattern` of `regex.go`. Then it compiles
   the eight document wrappers, `DateTimeWithTimezoneDatatype` and the element types.
2. `translate` in `regex.go` maps a pattern to RE2 with ECMA-262 as the reference: `\S` and the dot
   outside a class get the ECMA-262 sets. The schema has 10 patterns. Only `\S` and the dot outside
   a class need a rewrite ([docs/regex.md](../../../docs/regex.md)).
3. `Check` walks the error tree of the library with the `builder` of `entries.go`. The builder keeps
   one value fault for each location (`seenValue`), and one name fault for each location and name.
   `versionFault` of `version.go` adds the fault of the major number rule. `CheckElement` uses the
   same builder through `entries`.
4. The library stops at the first failing keyword among `type`, `enum`, `const` and `format`. A test
   with the compiled `DateTimeWithTimezoneDatatype` showed it: `1997-02-29T00:00:00Z` fails both the
   pattern and the format, and the error tree holds only the `kind.Format` leaf. The `SchemaURL` of
   that leaf is the pointer of the definition, `#/definitions/DateTimeWithTimezoneDatatype`. For
   an assessment subject with no member, the `SchemaURL` of each `kind.Required` leaf is the
   pointer of its branch, for example `.../assessment-subject/anyOf/0`.
5. `oscalerr.Failure` has `Location`, `Message` and `ConstraintID`. `entriesOf` in
   `oscal/v1/codec.go` maps each `constraint.Failure` to a `Failure`. `checkTree`,
   `validateElement` (`oscal/v1/element.go`) and `CheckRemoteConstraints` (`oscal/v1/remote.go`)
   call it.
6. `constraint.Entry` and `constraint.Failure` have no departure. `rawEntry` of
   `internal/constraint/manifest.go` does not read the member `departure`. The copy of the
   manifest has 13 entries with `departure`: `D-007`, `D-008`, `D-012` and `D-028`.
7. The five objects of [PRS-032] are unions (`anyOf`) with two branches each. No branch requires
   the member: `#/definitions/oscal-complete-oscal-assessment-common:assessment-subject` (`type`),
   `#/definitions/oscal-complete-oscal-control-common:parameter` (`id`),
   `#/definitions/oscal-complete-oscal-metadata:metadata/properties/parties/items` (`uuid`,
   `type`), `#/definitions/oscal-complete-oscal-profile:import` (`href`) and
   `#/definitions/oscal-complete-oscal-profile:modify/properties/set-parameters/items`
   (`param-id`). Each branch defines the member in `properties`.
8. `buildMetadata` in `internal/profile/assemble.go` calls `CheckMajor` for the `oscal-version` of
   the profile after each import resolved. A test that built a `ProfileDocument` with the
   `oscal-version` `2.0.0` and a resolver that gives `not json` got `ErrParse` from
   `ResolveProfile`. `parseProfileTarget` in `oscal/v1/profile.go` checks the major number of an
   imported target before its schema check, so the cases of an imported target pass.
9. `TestConformance` passes today with the record of expected failures. The record lists none of
   `yaml-parse/oscal-version-major-2`, `resolve-profile/version-none`,
   `resolve-profile/version-leading-zero`, `resolve-profile/version-numeric`,
   `resolve-profile/major-rc`, `resolve-profile/major-yaml` and
   `resolve-profile/major-yaml-syntax`, so these cases pass with no change.
10. The conformance runner, `internal/conformance/evaluate.go`, compares the departure of an
    expected constraint failure with the empty string (`sameConstraints`), and passes
    `expected-departures` only when the list is empty (`sameDepartures`).

## Goals / Non-Goals

**Goals:**

1. The 56 corpus cases under the comment of [#76] pass, and no other case starts to fail.
2. The specs of this change hold: [ERM-004](specs/error-values/spec.md),
   [SCC-001, SCC-008 and SCC-009](specs/schema-conformance/spec.md),
   [CEV-013](specs/constraint-evaluation/spec.md), [EOP-006](specs/element-operations/spec.md),
   [ROP-013](specs/reference-operations/spec.md) and [PRO-005](specs/profile-operations/spec.md).
3. ERR-017, PRS-007, PRS-016 to PRS-019, PRS-026 to PRS-030, PRS-032, PRS-033, YML-005, PRR-027
   and PRR-041 get the derived status `implemented`.

**Non-Goals:**

1. No change to the bytes of a copy of the archive.
2. No change to the decode of a base64 object in `internal/reference/content.go` ([REF-007]).
   It keeps its own check.
3. No change to the report forms of the parse operations. Issue [#82] owns them, and their cases
   stay in the record of expected failures.
4. No new limit, no new error category and no new exported identifier.

## Decisions

The technology stack stays as it is: Go 1.26 and 1.27, `github.com/santhosh-tekuri/jsonschema/v6`
v6.0.3, and the standard packages `regexp`, `encoding/base64` and `encoding/json`. The change adds
no dependency.

### 1. `Failure.Departure` is a string

Source: [#76] asks for a departure on `Failure` that a caller can read, with an empty value for
none, and [ERR-017] asks for a test that an entry has none. `oscalerr.Failure` gets the field
`Departure string` after `ConstraintID`. The empty string is no departure, so a caller tests for
none with `f.Departure == ""`. The alias `oscal.Failure` exports it. The doc comment of `Failure` in
`oscal/v1/errors.go` gets item 4: the departure of [ERR-017], `D-` and three digits, for an entry of
a parse error that has one, and the empty string for each other failure.

A pointer or a named type would also express "none". The string matches `ConstraintID`, which uses
the empty string for "none", so the design keeps one convention.

### 2. Only an entry of a parse error carries a departure

Source: [ERR-017] states departures for the entries of a parse error only, and the README of the
corpus states that an expected constraint of an operation other than a parse operation or a report
has no `departure`. The public package owns the rule, because it is the layer that knows which
result is a parse error:

1. `entriesOf` in `oscal/v1/codec.go` keeps its name and copies `Departure` from the
   `constraint.Failure`. `checkTree` uses it for the parse error and for the limit error of
   `constraint-failures`.
2. A new function `resultEntriesOf` in `oscal/v1/codec.go` makes the same entries with an empty
   `Departure`. `validateElement` and `CheckRemoteConstraints` call it in place of `entriesOf`.
3. `schemacheck.CheckElement` computes no departure (decision 7).

A parse error from a target of `ResolveImport`, `ResolveDocumentLink`, `ResolveLink`,
`CheckRemoteConstraints` or `ResolveProfile` comes from `schemacheck.Check`, so it carries its
departures as each parse error does.

### 3. A constraint failure takes the departure of its manifest entry

Source: [PRS-029] and [CEV-013](specs/constraint-evaluation/spec.md).

1. `rawEntry` reads `departure` (`json:"departure"`), and `Entry` gets `Departure string`.
   `buildEntry` panics for a departure that is not `D-` and three digits, as it panics for each
   other fault of the copy. The copy is the pinned file, so such a fault is a bug.
2. `Failure` of `internal/constraint/evaluator.go` gets `Departure string`. The function `check`
   of `evaluator.go` sets it from `entries[rec.entry].Departure` where it sets `ID`. `CheckList`
   in `internal/constraint/element.go` copies it with `ID`. `CheckRemote` gets its failures from
   `check` too, so it needs no change.

### 4. The patterns of the schema are read as XML Schema reads them

Source: [PRS-007], and [#76], which asks for the new reading in `internal/schemacheck` and in
`docs/regex.md`. `translate` in `regex.go` changes its reference from ECMA-262 to XML Schema.
Outside a class:

1. `\S` becomes `[^\t\n\r ]`, and `\s` becomes `[\t\n\r ]`. The `\s` of RE2 also holds FF.
2. The dot becomes `[^\n\r]`. The dot of RE2 matches CR.
3. `^` and `$` stay. RE2 without the flag `m` matches them only at the ends of the text. A Go test
   showed that `^a$` does not match `a` followed by LF.
4. The known escapes of a letter become `n`, `r`, `t`, `p` and `P`, which mean the same in both
   engines. Each other escape of a letter, for example `\d` (Unicode digits in XML Schema) or `\b`
   (not in XML Schema), gives an error. No pattern of the pinned schema has one. A test compiles
   each pattern, so a new schema with such an escape fails that test.
5. `\s` and `\S` inside a class and an empty class give an error, as today.

The constants `ecmaWhiteSpace` and `ecmaLineTerminators` become `xsdWhiteSpace` and
`xsdLineTerminators`. The type `ecmaRegexp` becomes `schemaRegexp`. `docs/regex.md` states the XML
Schema reference, the two rewrites, FF and CR as the characters that they affect, and the table of
the 10 patterns with the same rewrite column.

### 5. The corrections apply to the decoded schema tree

Source: [#76], which keeps the copy unchanged and applies the corrections in code,
and [SCC-001](specs/schema-conformance/spec.md). A new file `internal/schemacheck/corrections.go`
holds the three corrections. `load` applies them to the tree that `jsonschema.UnmarshalJSON`
returns, before `AddResource`. The embedded bytes do not change.

1. [PRS-032]: for each of the five pointers of [Context](#context) item 7, the function adds each
   member to the `required` array of each branch of the `anyOf`. It makes the array when the branch
   has none, and it skips a member that the array holds already. It records each added pair of
   branch pointer and member, for decision 7. It returns an error when a pointer does not resolve,
   when the object has no `anyOf`, or when a branch does not define the member in `properties`.
2. [PRS-033]: the function sets `"format": "base64"` on `#/definitions/Base64Datatype`, and
   `registerFormats` registers the format `base64` with `checkBase64`. `checkBase64` returns true
   when the value holds no CR and no LF, and `base64.StdEncoding.Strict().DecodeString` succeeds.
   The strict decoder requires the padding and pad bits of zero. It skips CR and LF, so the check
   rejects them first. The function returns an error when the definition has a `format` already.
3. [PRS-028]: `load` reads the `pattern` of `#/definitions/DateDatatype` and of
   `#/definitions/DateTimeWithTimezoneDatatype`, and returns an error when one is missing. The
   pattern engine becomes a closure over these two pattern texts. For each of them it returns a
   `correctedDate` value that holds the compiled pattern as XML Schema reads it. Its `MatchString`
   is false for `19-02-29` and for `19-02-29T00:00:00Z`. For each other value it is true when the
   pattern matches the value, or matches the value after the two replacements of [PRS-028]: a
   leading `YYYY-02-29` with a year from 1904 to 1996 that 4 divides becomes `YYYY-02-28`, and a
   trailing `+hh:mm` or `-hh:mm` from `00:00` to `13:59`, or `14:00`, becomes `Z`.

The rule of item 3 rejects only the two values that [PRS-028] names, and keeps the result of the
pattern for each other value, as [PRS-028] states. An edit of the pattern text could express the
leap days and the offsets. It could not express "reject these two values and keep each other
result" without a second rule, so the design uses one function that follows the text of the
requirement.

`IsDateTimeWithTimezone` uses the compiled corrected definition, so the timestamp of
`ResolveProfile` follows [PRS-028] too. Element validation and the builders compile from the same
corrected tree, as [PRS-016] requires.

### 6. The departures come from a copy of the requirement index

Source: [#76], which proposes a byte copy of the index, and [PRS-030.06] and [PRS-030.07], which
need the ids of the index. The new file `internal/schemacheck/requirements.json` is a byte copy of
`openspec/requirements.json` of the archive. A new file `internal/schemacheck/departures.go`
embeds it and reads it once (`sync.OnceValue`) into a map from requirement id to its `departures`.
The reader requires `format` `1`, a `requirements` array, a string `id` in each item, and a
`departures` array of strings that are each `D-` and three digits, when the item has the member.
Another content panics with the name of the copy, as `loaded` does for the schema. The copy tests
of `copies_test.go` add the path `openspec/requirements.json` and the copy.

An alternative is a table of departure ids in Go. A pin move would then need a hand edit, and a
stale id would pass each test, so the design keeps the copy.

### 7. The departure of a schema fault

Source: [PRS-030] and [SCC-009](specs/schema-conformance/spec.md). `Check` computes a departure
for each fault after the walk. `CheckElement` does not. A fault takes a departure only when both
conditions are true:

1. A rule of the table below rejects the value, and its requirement has `departures` in the copy
   of the index.
2. The schema as NIST writes it accepts the value at the location of the fault.

The departure is the first id, in string order, of the union of the `departures` of each
requirement whose rule rejects the value. Each other fault carries no departure.

The table of `departures.go`:

| Fault | Datatype or object | Requirement and check |
|---|---|---|
| A value fault whose leaf `SchemaURL` is the datatype | `#/definitions/URIDatatype` | PRS-017: `uri.IsURI` |
| same | `#/definitions/URIReferenceDatatype` | PRS-017: `uri.IsReference` |
| same, also the leaf `#/definitions/EmailAddressDatatype/allOf/1` | `#/definitions/EmailAddressDatatype` | PRS-018: `checkEmail` |
| same | `#/definitions/DateTimeWithTimezoneDatatype` | PRS-019: `checkDateTime`, and PRS-028: the corrected pattern |
| same | `#/definitions/DateDatatype` | PRS-028: the corrected pattern |
| same | `#/definitions/Base64Datatype` | PRS-033: `checkBase64` |
| A missing member that decision 5 item 1 added to the branch of the `SchemaURL` of the leaf | the object of the branch | PRS-032 |
| The fault of `versionFault` | the declared version | PRS-026 |

The library stops at the first failing format ([Context](#context) item 4). Thus the rules that
reject a value do not come from the error tree. For a value fault, the builder runs each check of
the datatype on the value, and each check that returns false names its requirement. For
`19-02-29T00:00:00Z`, `checkDateTime` and the corrected pattern both return false, so the union of
the `departures` of PRS-019 and PRS-028 applies, as [PRS-030.01] requires.

Condition 2 uses a second set of compiled schemas, the NIST schemas. `departures.go` compiles them
on the first need (`sync.OnceValue`) from a second decode of the copy, with no correction, with the
pattern engine of decision 4, and with the four format names registered as checks that accept
each value. It compiles only the six datatypes and the five objects of the table. The builder gives
the value at the location of the fault, converted with `convert`, to the NIST schema of the row.
For a missing member, the value is the object with all of its members. Thus a party with no `uuid`
and an email address that the pattern rejects gives a missing-member entry with no departure
([SCC-009.02](specs/schema-conformance/spec.md)). This follows the text of [PRS-030]: a schema
accepts an object only when it accepts each member. The fault of `versionFault` needs no NIST
check: `versionFault` adds its fault only when the schema has no value fault at the
`oscal-version`, and that value is a `StringDatatype`, which has no correction and no format.

The fault struct gets the row of the table and the departure. `addFault` keeps the first value
fault at a location as today, and the row of a dropped value fault at the same location replaces
an empty row of the kept fault. `failures` copies the departure into `oscalerr.Failure`.

The fault of `versionFault` takes its departure on both paths of `Check`: the walk path, and the path where the library reports no schema error and `Check` builds its one `Failure` directly. Both paths set it through one helper, so a conforming document with a major number other than the supported one gets `D-014`.

`Check` calls `check(root, index)` with the map of decision 6. A test calls `check` with another
map, for [PRS-030.03], [PRS-030.06] and [PRS-030.07].

PRS-016 and PRS-007 have no row. [PRS-016] states which rules decide a value and rejects no value
itself. The schema as NIST writes it in [PRS-030] already reads each pattern as [PRS-007] states,
so the rule of [PRS-007] never rejects a value that the NIST schema accepts.

### 8. A profile of another major version gives the resolution error before the first import

Source: [PRR-041], which keeps the resolution error when an import fails to parse, and
[PRO-003] of `profile-operations`, which reports the error of an argument before the first call of
the resolver. `Resolve` in `internal/profile/resolve.go` reads the `oscal-version` of the
`metadata` of the profile body after the document type check, and returns the error of
`CheckMajor` before `resolveBody`. The check in `buildMetadata` stays, because an imported profile
reaches it through its parent. The doc comment of `ResolveProfile` in `oscal/v1/profile.go` states
that the check of the profile comes before the first call of `resolver`.

### 9. The conformance runner compares the departures

Source: the README of the corpus, items 6 and 20 of the fields of a case. `sameConstraints` in
`internal/conformance/evaluate.go` puts `f.Departure` in the triple. `sameDepartures` gets the
failures, and compares the multiset of the location and the departure of each failure with no
`ConstraintID` and a `Departure`, with the expected list. The comments of `ExpectedConstraint` and
`ExpectedDeparture` in `corpus.go` drop the sentence that the binding carries no departure. In
`evaluate_test.go`, the two cases that expect a departure from an error without one keep their
result `Failed` with the new reason text, and new cases check a match and a departure that the case
does not expect.

### 10. The records

Source: [#76], which asks for the citations, the statuses, the removal of the passing cases and the
refresh of the corpus result.

1. `openspec/traceability.json`: `Failure` cites ERR-017, PRS-029 and PRS-030. `Parse`,
   `ParseString`, `ParseFile` and the eight typed parsers cite PRS-028, PRS-029, PRS-030, PRS-032
   and PRS-033. `ValidateElement` cites PRS-028, PRS-032 and PRS-033. The YAML parse operations
   reach these rules through YML-005, which they cite, so they get no new citation. Element
   validation carries no departure (decision 2), so `ValidateElement` does not cite ERR-017,
   PRS-029 or PRS-030.
2. The 56 cases leave `oscal/v1/testdata/conformance-expected-failures.txt`, with their comment
   line. 21 ids stay.
3. `corpus`, `badge`, `docs/conformance.md` and `requirements` come from the commands of the
   sections "The corpus result" and "The requirement statuses" of `DEVELOPING.md`.

### 11. Tests that register a scenario

Source: [#76], which states that the scenarios without a corpus case need a test with
`//spec:proves`. Each test is a top-level `TestXxx` with `//spec:proves` as the last line of its doc
comment.

1. `internal/schemacheck`: PRS-030.03, PRS-030.06 and PRS-030.07, with `check` and a map of the
   index that the scenario states. The tests also prove the binding scenarios SCC-009.01 to
   SCC-009.03 by name in their doc comments, not in a directive, because a directive names a
   scenario of the pinned archive only ([RST-001]).
2. `oscal/v1`: PRS-029.02 and PRS-029.03 through `Parse`, PRR-041.01 and PRR-041.03 through
   `ResolveProfile` with a `ProfileDocument` that the test builds, because the parse rejects a
   profile of another major version.

## Error handling

1. A correction that does not apply (decision 5), a NIST schema that does not compile, a copy of
   the index that does not read (decision 6) and a manifest departure of another form (decision 3)
   are bugs of the binding or of a pin move. Each is fatal: `loaded`, the reader of the index, the
   compile of the NIST schemas and `buildEntry` panic with `schemacheck: ` or `constraint: ` and
   the cause, as the existing loads do. `go test ./...` fails
   on the first `Check`, so no release has such a fault. The binding has no logger and logs nothing.
2. A requirement of the table with no entry in the index gives no departure and no error at run
   time. The test of [SCC-009.01](specs/schema-conformance/spec.md) fails for it.
3. A document that a correction rejects gives the parse error of today, `ErrParse`, with one entry
   for each fault. The caller can recover by fixing the document.
4. The check of decision 8 returns `oscalerr.NewResolutionError` with the message of `CheckMajor`.
   The caller receives `ErrResolution`, and the resolver gets no call.

## Input validation

The external input stays the document of the caller, and the parse path validates it as today.
The copies are trusted inputs fixed by the pin: the copy tests check their bytes, and decision 3
and decision 6 check the form of each departure.

## Invariants

1. The copies have the bytes of the archive. The copy tests own it, because the bytes are fixed
   at build time.
2. A correction does not change the embedded bytes. `load` owns it, because it decodes the bytes
   into a new tree before each change.
3. Only an entry of a parse error carries a departure. `oscal/v1` owns it (decision 2), because
   the internal packages do not know which result is a parse error.

## Testability

1. Unit tests: `translate` and the compiled patterns (`regex_test.go`), `correctedDate`,
   `checkBase64`, the corrections and their load errors (`corrections_test.go`), the reader of the
   index and the departure of each table row with a map of the index (`departures_test.go`), the
   manifest departure (`internal/constraint`), the runner comparisons (`evaluate_test.go`), and
   `Resolve` with a profile of another major version (`internal/profile`).
2. Tests of the public API in `oscal/v1`: ERM-004, CEV-013, EOP-006, ROP-013, PRO-005 and the
   scenarios of decision 11.
3. Integration: `TestConformance` runs the 56 cases and each other case of the corpus.

## Risks / Trade-offs

1. [The NIST schemas cost a second compile] → They compile on the first fault that has a row of
   the table, and only for 11 pointers. A valid document never compiles them.
2. [A new schema moves a pointer or a pattern of a correction] → `load` fails and names the
   pointer, so `go test ./...` fails on the pin move.
3. [The XML Schema reading accepts more characters than the ECMA-262 reading] → [PRS-007] requires
   it, and the proposal marks it as a breaking change.

[#76]: https://github.com/cairn-proofs/oscal-bindings-go/issues/76
[#82]: https://github.com/cairn-proofs/oscal-bindings-go/issues/82
[ERR-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-017-a-structured-entry-of-a-parse-error-can-carry-a-departure
[PRS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-007-a-pattern-gives-the-same-result-in-each-regex-engine
[PRS-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-016-the-patterns-of-the-schema-decide-a-value-not-its-format-keyword
[PRS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-028-a-date-pattern-accepts-a-leap-day-from-1904-to-1996-and-each-offset-up-to-14-hours
[PRS-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-029-a-constraint-failure-carries-the-departure-of-its-manifest-entry
[PRS-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-030-a-schema-fault-of-a-rule-that-departs-from-oscal-carries-its-departure
[PRS-030.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#scenario-prs-03001-a-date-time-with-a-two-digit-year
[PRS-030.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#scenario-prs-03003-a-requirement-without-departures
[PRS-030.06]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#scenario-prs-03006-two-requirements-with-other-departures
[PRS-030.07]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#scenario-prs-03007-one-requirement-with-two-departures
[PRS-032]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-032-an-object-holds-each-flag-that-the-metaschema-requires
[PRS-033]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-033-a-base64-value-is-a-valid-encoding-of-rfc-4648
[PRR-041]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-041-a-major-version-that-differs
[REF-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-007-the-bytes-of-a-candidate-are-its-content
[PRO-003]: ../../specs/profile-operations/spec.md#requirement-pro-003-the-timestamp-is-the-text-of-last-modified
[RST-001]: ../../specs/requirement-status/spec.md#requirement-rst-001-a-test-registers-the-scenarios-that-it-proves-in-a-fixed-form
