# Design

## Context

The package `internal/jsontree` reads bytes into a tree. The package `internal/oscalerr` makes the
errors. `NewValidationError(entries)` needs one entry or more. `NewParseError(msg)` makes a parse
error with no entries. No operation of `oscal/v1` has an implementation. The adapter methods of
`oscal/v1/conformance_test.go` return "not implemented", and the record of expected failures lists
each case that is not a `yaml-` case. See [proposal.md, Why](proposal.md#why) for the motivation.

The schema `oscal_complete_schema.json` of the pinned archive has these facts:

1. It is a JSON Schema of draft-07. Its root is a `oneOf` of the 8 document wrappers. Each wrapper
   has one root key, sets `required` for it, and sets `additionalProperties` to false.
2. It has 41 `anyOf` keywords. Of these, 13 are the object unions of `names.json`, 27 are open
   enums, and 1 is the single-or-many property `mappings`. No other `anyOf` exists.
3. A closed enum is an `allOf` of a base datatype and an `enum`. There are 20 of them.
4. The keyword `format` occurs 4 times: `uri`, `uri-reference`, `email` and `date-time`. Each occurs
   in one datatype definition.
5. Three patterns use `.`, and one of these also uses `\S`.

The library `github.com/santhosh-tekuri/jsonschema/v6` is already a dependency. Its version 6.0.3
has these properties:

1. For draft-07 it always asserts `format`. No option turns this off. `RegisterFormat` replaces the
   check of a format name.
2. It returns a tree of `ValidationError` values. Each has the location of the instance, the
   absolute location of the schema, and an error kind. The kind of a `required` failure lists all
   missing names. The kind of an `additionalProperties` failure lists all unknown names.
3. `UseRegexpEngine` replaces the engine that compiles each `pattern`. The default engine is the
   RE2 engine of Go.
4. A `$id` that holds only a JSON pointer as fragment adds no anchor, so the `$id` values of the
   definitions of the schema do not stop the compile.

The spec delta [schema-conformance](specs/schema-conformance/spec.md) holds the rules that the
contract leaves open. The contract rules [PRS-007], [PRS-008], [PRS-009], [PRS-013],
[PRS-014] and [PRS-016] to [PRS-019] hold the rest.

## Goals / Non-Goals

**Goals:**

1. Each parse case of the corpus without `expected-constraints` passes.
2. Each document in `documents/valid/` of the corpus, and the input of each `parse` case with
   `expected-constraints`, passes the check. The README of the corpus says that each of these
   documents conforms to the schema.

**Non-Goals:**

1. The evaluation of the constraint manifest ([PRS-015]). The issues #9 and #10 add it.
2. The typed decoder (#7) and the public parse operations (#8).
3. A limit on the number of entries, and the check of a YAML input.

## Decisions

### 1. A spike decides the method before any other work

The spike is a throwaway program. It does not enter the repository. It does these steps:

1. Compile the schema with the library, and compile each wrapper as `#/oneOf/N`. Replace the 4
   formats with short first versions of the checks of decision 6. A check that accepts each value
   would hide the 13 documents whose only fault is a format fault. The pattern of
   `DateTimeWithTimezoneDatatype` accepts `19-02-29T00:00:00Z`, so the date-time check is needed
   for `datetime-two-digit-year`.
2. Run the library on the 25 documents of the 28 cases that have a wrapper to compile. Count the
   leaf errors for each document, with no filter. The document `unknown-root` has no root key and
   so no wrapper. Decision 3 covers it.
3. Apply the rules of decisions 4 and 5 and count again.
4. Make a catalog of 10 MB with a generator of the spike that makes a document that conforms to
   the schema. A group holds `controls` or `groups`, and not both, because no branch of the group
   union allows both. The generator of `internal/jsontree/bench_test.go` makes groups that hold
   both, so the spike does not use it. Check the catalog, and record the time and the memory.

The criterion: with the rules of decisions 4, 5 and 6, and with no code for a single case, each of
the 25 documents gives a number of entries from its `expected-min-failures` to its
`expected-max-failures`, and the check of the catalog of 10 MB gives no error. The time and the
memory are recorded, and have no bound. If the criterion holds, the library is the method. If it
does not hold, the alternative is a validator that the generator writes from the schema. That
change affects the scope, so work stops and the user decides.

#### Result of the spike

The criterion holds. The library is the method. The spike used the library with the 4 short format
checks, the rules of decisions 4, 5 and 6, and no code for a single case.

1. The compile of the 8 wrappers `#/oneOf/N` succeeds. It takes about 20 ms.
2. Each of the 25 documents gives a number of entries from its `expected-min-failures` to its
   `expected-max-failures`. No `anyOf` node of the 25 documents has a kind that is not known.
3. The catalog of 10,486,658 bytes conforms to the schema and gives no error. The read takes about
   275 ms, and the check takes about 335 ms. The heap in use is 140 MB after the check, and the
   maximum resident memory of the process is 166 MB. These values have no bound.
4. The `anyOf` node has the location of the schema that holds the `anyOf`. This is the pointer in
   the `sites` of `names.json`. A branch that has one error has no node of its own in the error
   tree. The cause then has a deeper location, for example `.../anyOf/0/properties/email-addresses`.
   The checker therefore finds the index of a branch from the text that follows `<holder>/anyOf/` in
   the schema location of the cause.

The table shows the unfiltered leaf count and the entry count for each case.

| Case | Leaves | Entries | Min | Max |
|---|---|---|---|---|
| `parse/unknown-root` | no wrapper | none, parse error (decision 3) | none | 1 |
| `parse/unknown-field-top` | 1 | 1 | none | 1 |
| `parse/unknown-field-nested` | 1 | 1 | none | 1 |
| `parse/name-keyed-field` | 1 | 1 | none | 1 |
| `parse/missing-required-field` | 1 | 1 | 1 | 1 |
| `parse/two-failures` | 1 | 2 | 2 | 2 |
| `parse/many-failures` | 101 | 101 | 100 | none |
| `parse/invalid-uuid` | 1 | 1 | none | 1 |
| `parse/datetime-without-timezone` | 1 | 1 | none | 1 |
| `parse/uri-reference-space` | 1 | 1 | 1 | 1 |
| `parse/uri-reference-invalid-escape` | 1 | 1 | 1 | 1 |
| `parse/uri-reference-open-bracket` | 1 | 1 | 1 | 1 |
| `parse/uri-reference-trailing-space` | 1 | 1 | 1 | 1 |
| `parse/uri-reference-control-character` | 1 | 1 | 1 | 1 |
| `parse/uri-space` | 1 | 1 | 1 | 1 |
| `parse/uri-no-path-after-scheme` | 1 | 1 | 1 | 1 |
| `parse/uri-reference-non-ascii` | 1 | 1 | 1 | 1 |
| `parse/uri-reference-backslash` | 1 | 1 | 1 | 1 |
| `parse/uri-reference-trailing-line-feed` | 1 | 1 | 1 | 1 |
| `parse/email-control-character` | 3 | 1 | 1 | 1 |
| `parse/email-delete-character` | 3 | 1 | 1 | 1 |
| `parse/datetime-lowercase-zone` | 1 | 1 | 1 | 1 |
| `parse/datetime-two-digit-year` | 1 | 1 | 1 | 1 |
| `parse/uri-reference-and-constraint-failure` | 1 | 1 | 1 | 1 |
| `parse/closed-enum-out-of-set` | 2 | 1 | 1 | 1 |
| `parse/schema-and-constraint-failure` | 1 | 1 | 1 | 1 |

### 2. One package, one function

The package `internal/schemacheck` has one entry point:

```go
func Check(root jsontree.Value) error
```

It returns nil for a tree that conforms to the schema. For other trees it returns an error of
`internal/oscalerr`: a parse error with entries, or a parse error with no entries (decision 3). The
package compiles the schema on first use and keeps the result. The compile is the same for each
call, so a concurrent call is safe.

The package holds `oscal_complete_schema.json` and `names.json` with `go:embed`. A test compares
each with the file of the pinned archive ([SCC-001]). The copies are needed because `Check` runs in
the library, where the archive is not present. The files are copied without a change, as `AGENTS.md`
requires. A pin move copies them again, and the test fails until the copy is done. `DEVELOPING.md`
gets the step.

A test runs `gen.ReadInputs` and `gen.CheckManifest` on the pinned archive. It checks that each
embedded copy equals the input that `gen` checked. The consumer rules for the manifest ([NAM-003],
[NAM-012], [NAM-021] and [NAM-022]) and the hash of the schema ([NAM-002.03]) then apply to the
copies, and a pin move to a new manifest format fails the test.

Alternative: the generator writes the unions, the enums and the wrappers into Go tables, as it
writes `models_gen.go`. This avoids parsing `names.json` at start. It also joins the checker to the
generator, and it needs the schema anyway. Parsing 244 entries once costs less than that coupling.

### 3. The root key selects the wrapper

The checker reads the document wrappers from `names.json`: the entries of kind `document` give the
body field and the site `#/oneOf/N`. A root key is a body field. `$schema` is not a root key
([SCC-002]).

1. One root key: validate the tree against `#/oneOf/N` only. Each entry is a failure against that
   wrapper.
2. No root key, or an input that is not an object: `NewParseError` with the message "input names no
   OSCAL document type" ([PRS-013]).
3. Two or more root keys: `NewValidationError` with one entry at `$`. The message of the entry is
   "input names more than one OSCAL document type" ([SCC-002]). [PRS-006] and [ERR-003] require an
   entry for a document that does not conform to the schema, and [PRS-013] gives no rule for this
   input. The input does not conform, because each wrapper sets `additionalProperties` to false.

The tree of an object with one root key and an unknown member gives one entry at the root, from the
`additionalProperties` of the wrapper.

### 4. From the error tree to entries

The library gives a tree. The checker walks it and builds the list of faults ([SCC-003]).

1. Nodes for `$ref`, `allOf`, `properties`, `items` and `oneOf` hold no fault. The walk goes through
   them.
2. A `required` failure gives one fault for each missing name. The location is the object. The
   message is "missing required property" and the name.
3. An `additionalProperties` failure gives one fault for each unknown name. The location is the
   object. The message is "unknown property" and the name.
4. Each other leaf is a value fault. The checker keeps the first leaf for each instance location
   and drops the others. A value that breaks `type`, `pattern`, `enum` and `format` together is one
   fault, so it gives one entry.
5. An `anyOf` node follows decision 5.

The entry for a value fault is at the value, and the entry for a missing or unknown name is at the
object. [PRS-013.01] and [PRS-014.01] say that an entry "identifies" an object, and the corpus does
not compare locations. Store issue #158 asks the contract to state the rule. If it states another
rule, [SCC-003] changes to match it.

The library gives the location of the instance as a list of strings. A string "0" can be an index
or a member name. The checker resolves each step against the tree, which it holds, and so it builds
the exact `jsontree.Path`. The location of the entry is `Path.String`.

The order of the entries is the pre-order of their locations in the tree. At one location, the
entries for missing names come first, in the order of the `required` list of the schema. The
entries for unknown names follow, in the order of the members of the object in the tree. The
library builds its list of unknown names from a map, so its order changes between runs, and the
checker does not use it. The order is not a contract rule. It makes the tests exact.

The message of a value fault is the localized message of its leaf, from the printer of
`golang.org/x/text/message`, which the module already requires.

### 5. The three kinds of `anyOf`

The checker finds the kind of an `anyOf` node from the schema location of the node and the `sites`
of `names.json`.

1. **Object union.** The entry of kind `union` has `sites` with the pointer of the schema that holds
   the `anyOf`. Each variant has a `property` and a `type`. The entry of that type has a site
   `.../anyOf/N`, so the variant gives the index N of its branch. A branch is a candidate when the
   object holds its property. When no branch is a candidate, all branches are. The checker keeps the
   failures of the first candidate in the order of the branches ([SCC-004], [PRS-014]).
2. **Open enum.** The entry of kind `enum` with `closed` false has one site `.../anyOf/N` for each
   place that uses the enum. Each site gives one `anyOf`, and N is the index of the enum branch.
   The checker keeps the failures of the other branch, the base datatype. The `anyOf` fails only
   when both branches fail, so a value that fits the base datatype gives no failure ([PRS-009]).
3. **Single-or-many.** The entry of kind `single-or-many` has the site of the property. The checker
   keeps the branch with `type` set to `array` when the instance is an array. In each other case it
   keeps the other branch ([SCC-005]).

A test checks that each of the 41 `anyOf` keywords of the schema has one of these three kinds. A
new release of the schema with a fourth kind then fails the test, and does not give wrong entries.

### 6. `format` decides nothing, and the datatype rules use the same hook

The checker registers its own check for each of the 4 format names. The library then does not use
its built-in checks ([PRS-016]).

1. `uri` and `uri-reference`: a hand-written check of the grammar of RFC 3986, for the productions
   `URI` and `URI-reference` ([PRS-017]).
2. `email`: a check that the value holds no character from U+0000 to U+001F and not U+007F
   ([PRS-018]). It applies no other rule.
3. `date-time`: a hand-written check of the production `date-time` of RFC 3339 ([PRS-019]).

The pattern of the schema still applies in the library, so the rule for the time zone ([PRS-008])
needs no code. The design uses the format hook as the place where the rules attach. The rules
belong to the datatypes. A test reads the schema and checks that each format name occurs once, in
the definition `URIDatatype`, `URIReferenceDatatype`, `EmailAddressDatatype` or
`DateTimeWithTimezoneDatatype`. A new use of a format name then fails the test.

Alternative: a second pass over the tree that finds the values of each datatype from the schema.
This needs a second walk with the schema, and the library already does that walk.

Go `net/url` is not an option for the URI check. It accepts values that the grammar of RFC 3986
rejects, for example a space in some positions.

### 7. The regular expression engine maps ECMA-262 to RE2

The library compiles each `pattern` through an engine that the checker supplies. The engine rewrites
two tokens, outside a character class, before it compiles with the engine of Go ([PRS-007]):

1. `\S` becomes the complement of the white space of ECMA-262. The set is TAB, VT, FF, SP, CR, LF,
   U+00A0, U+FEFF, U+2028, U+2029 and the category Zs. The `\s` of RE2 lacks VT, U+00A0, U+FEFF,
   U+2028, U+2029 and the characters of Zs other than SP.
2. `.` becomes the complement of the line terminators of ECMA-262: LF, CR, U+2028 and U+2029. The
   `.` of RE2 excludes only LF.

The engine returns an error for each other escape of a letter that it does not know. It also
returns an error for `\S` inside a class and for an empty class, `[]` or `[^]`, because RE2 reads
these in another way. No pattern of the schema has them. A test compiles each pattern of the schema
through the engine, so a new release with another escape fails the test.

The reference semantics are those of ECMA-262. Draft-07 of JSON Schema defines a `pattern` as a
regular expression of ECMA-262, and the corpus is checked with a JSON Schema validator. The
contract notes that OSCAL writes some patterns for an XSD engine. The XSD `\S` and `.` do not treat
U+00A0, U+FEFF, U+2028 and U+2029 as ECMA-262 does, and the corpus has no case that separates the
two. `docs/regex.md` names ECMA-262 as the reference and states this difference.

`docs/regex.md` lists each of the 10 patterns of the schema with its place and its mapping. A
pattern with no `\S` and no `.` maps without a change, for example the `\p{L}` and `\p{N}` of
`TokenDatatype`. The file also lists the two rewrites, the characters that each affects, and the
patterns that each rewrite applies to. The tests use these characters: U+00A0, U+FEFF, U+2028,
U+2029, VT and CR. Each test states the expected result from the rules of ECMA-262, and not from
the engine.

### 8. The input of the library

`Check` converts the tree into the values that the library takes: `map[string]any`, `[]any`,
`json.Number`, `string`, `bool` and nil. No number goes to the
library as it is. The library reads each number with `big.Rat.SetString`. That call returns no
value above an exponent of 1e6, so the library stops with a nil pointer, for example for
`1e1000001`. It also takes time that grows with the square of the number of digits, so an integer
of 1,000,001 digits costs about 3 s for each read. Such an integer is valid for
`NonNegativeIntegerDatatype`, and [PRS-010.04] forbids a rejection for an undocumented limit. The
checker therefore finds the class of each number from its text, in one pass over the digits. The
class is the sign, whether the value is zero, whether it is an integer, and whether its magnitude
is below 1. The library gets a short stand-in of the same class: `0`, `1`, `-1`, `1.5`, `-1.5`,
`0.5` or `-0.5`. The only numeric keywords of the schema are `type` and `minimum` with the values 0
and 1, so the stand-in gives the same result as the original. A test reads the schema and checks
this. The conversion
loses member order. The checker does not
need it, because it resolves locations on the tree. The reader has already rejected duplicate keys.
Alternative: serialize the tree and read it with `jsonschema.UnmarshalJSON`. This adds a second
parse.

### 9. The adapter calls the internal reader and the checker

The issue #6 requires that the 28 cases pass and leave the record of expected failures. The public
parse operation arrives with issue #8. The archived design of the conformance run says that the
adapter calls only the public API. The two statements conflict. This design follows the
requirement of the issue.

`adapter.Parse` calls `jsontree.Parse` and then `schemacheck.Check`. It returns `valid` true when
both return no error. It returns the error as it is. The comment of the adapter and the header of
the record state that the body of `Parse` is temporary. The issue #8 replaces it with a call of the
public operation.

The 236 cases with `expected-constraints` stay in the record. Their inputs conform to the schema,
so the adapter returns no error and each case fails. A listed case that fails does not fail the run
([CFR-002.04]).

### 10. Tests

1. One unit test for each scenario of the spec delta.
2. A test that gives each of the 25 schema-failure documents of the corpus, and `unknown-root`, to
   `Check` and compares the number of entries with the case.
3. A test that gives to `Check` each document of `documents/valid/` and the input of each `parse`
   case of `cases.json` with `expected-constraints`, and expects no error. The test takes the list
   from `cases.json`, because 3 of these inputs are not in `documents/invalid/constraints/`. This
   finds a false failure of the checker.
4. The tests of decisions 5, 6 and 7 that read the schema.
5. A test for each scenario of [PRS-017] and [PRS-018] and for [PRS-019.01], with the input as a
   catalog. Each result is the same through `Check` and through the corpus.

## Risks / Trade-offs

1. [The library cannot meet [PRS-013.01] with filtering] → The spike of decision 1 finds this first.
   The change stops there and the user decides.
2. [The library changes the shape of its error tree] → The checker depends on the kinds of the
   errors and on the schema locations. The version is fixed in `go.mod`. The corpus tests find a
   change.
3. [A rule for a union that has no contract rule gives a surprising entry] → [SCC-004] states the
   rule. It follows from [PRS-014] and uses one choice for each of the cases with no branch and
   with several branches.
4. [A hand-written URI grammar differs from RFC 3986] → The scenarios of [PRS-017] and the
   documents of the corpus test it. The grammar is a direct copy of the ABNF of the RFC.
5. [A number text can stop or slow the library] → The stand-in of decision 8, and tests for
   `1e1000001`, `1e-2000000`, `1e999999`, `0e5000`, an integer of 3,000,000 digits, and decimals of
   1,000,001 digits.
6. [A new schema release adds a construct that the checker does not know] → The tests of decisions
   5, 6 and 7 read the schema and fail.
7. [The copies of two contract files differ from the archive after a pin move] → [SCC-001] makes the
   test fail, and `DEVELOPING.md` gives the step.

[CFR-002.04]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[ERR-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-003-parse-errors-expose-structured-validation-detail
[NAM-002.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-002-the-manifest-records-each-canonical-type-with-its-name-kind-and-kind-data
[NAM-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-003-canonical-names-are-unique-pascalcase-identifiers
[NAM-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-012-the-manifest-matches-the-format-version-and-the-oscal-release-of-the-consumer
[NAM-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-021-each-manifest-format-holds-its-format-version-in-the-member-format
[NAM-022]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/naming-manifest/spec.md#requirement-nam-022-a-consumer-checks-the-format-version-before-the-other-checks-of-the-manifest
[PRS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-006-schema-validation-failures-carry-structured-error-detail
[PRS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-007-regex-patterns-follow-a-defined-portability-rule
[PRS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-timezone-aware-datetimes-are-enforced-where-oscal-requires-them
[PRS-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-009-enum-values-are-checked-by-the-kind-of-the-enum
[PRS-010.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-013.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-014-a-distinguishing-property-selects-the-nested-union-branch-of-parse-failures
[PRS-014.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-014-a-distinguishing-property-selects-the-nested-union-branch-of-parse-failures
[PRS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-015-a-constraint-failure-is-a-parse-failure-that-names-its-constraint
[PRS-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-016-the-patterns-of-the-schema-decide-a-value-not-its-format-keyword
[PRS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-018-an-email-address-holds-no-control-character
[PRS-019]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-019-a-date-time-value-matches-the-grammar-of-rfc-3339
[PRS-019.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-019-a-date-time-value-matches-the-grammar-of-rfc-3339
[SCC-001]: specs/schema-conformance/spec.md#requirement-scc-001-the-checked-schema-and-the-naming-manifest-are-those-of-the-pinned-archive
[SCC-002]: specs/schema-conformance/spec.md#requirement-scc-002-an-input-with-root-keys-of-two-document-types-gives-a-parse-error-with-one-entry-at-the-root
[SCC-003]: specs/schema-conformance/spec.md#requirement-scc-003-one-entry-stands-for-one-fault
[SCC-004]: specs/schema-conformance/spec.md#requirement-scc-004-a-union-object-that-does-not-select-one-branch-gives-the-failures-of-one-branch
[SCC-005]: specs/schema-conformance/spec.md#requirement-scc-005-a-single-or-many-property-gives-the-failures-of-the-branch-of-its-kind
