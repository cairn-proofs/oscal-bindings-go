# Tasks

## 1. Spike ([design decision 1](design.md#1-a-spike-decides-the-method-before-any-other-work))

- [x] 1.1 Write the throwaway spike program outside the repository. Compile the schema with each
  wrapper as `#/oneOf/N` and with short first versions of the 4 format checks of design decision 6.
  Run it on the 25 documents of the 28 cases that have a wrapper. Check that the compile succeeds
  and that the output lists the unfiltered leaf count for each document.
- [x] 1.2 Apply the rules of design decisions 4, 5 and 6 in the spike and count the entries again.
  Check that each document gives a count from its `expected-min-failures` to its
  `expected-max-failures`, with no code for one case. Make a catalog of 10 MB that conforms to the
  schema, as design decision 1 states. Check that it gives no error, and record the time and the
  memory.
- [x] 1.3 Write the result into design decision 1 as a table of cases, leaf counts and entry
  counts. Check that the table has a row for each of the 25 documents and a row for `unknown-root`.
  If the criterion does not hold, stop and ask the user to decide before task group 2.

## 2. The checker for a valid document ([SCC-001])

- [x] 2.1 Add `internal/schemacheck` with the two embedded copies of `oscal_complete_schema.json`
  and `names.json`. Add the test of [SCC-001]. Check that the test passes, and that it fails and
  names the copy when a test copy has one changed byte. Add the test that runs `gen.ReadInputs` and
  `gen.CheckManifest` on the pinned archive and compares the copies with its inputs. Check that
  the test fails for a copy of the manifest with `format` 2.
- [x] 2.2 Add `Check(root jsontree.Value) error` with the compile of the schema, the conversion of
  the tree (design decision 8), and the replaced formats that accept each value. Check that each
  document of `documents/valid/` and the input of each `parse` case of `cases.json` with
  `expected-constraints` passes.
- [x] 2.3 Add the class of a number and its stand-in (design decision 8). Check with unit tests,
  with a `start` of a port range as the integer site, that each of these numbers gives no panic, and
  that each check ends in 2 s: `1e1000001`, `-1e999999`, `1e-2000000`, `0e5000`, `0.0e-5000`, an
  integer of 3,000,000 digits, `1.` followed by 1,000,001 zeros, and `0.` followed by 1,000,001
  digits that include a non-zero digit. Check that `1e1000001`, `1e999999`, `0e5000`, `0.0e-5000`,
  the long integer and `1.` followed by zeros are accepted, and that the other three are rejected.
  Add a test that gives the class of a table of numbers, with the expected class written from the
  rules of JSON and not from the function. Add a test that reads the schema and checks that `type`
  and `minimum` with the values 0 and 1 are its only numeric keywords.

## 3. Wrapper and root keys ([SCC-002], [PRS-013])

- [x] 3.1 Select the wrapper from the root key (design decision 3). Check with unit tests for
  [SCC-002.01] and [PRS-013.02], and with a test for an input that is an array, a string and an
  empty object. Check that the error of [SCC-002.01] has one entry at `$`, and that each other
  error has no entries.

## 4. Entries ([SCC-003], [SCC-004], [SCC-005])

- [x] 4.1 Build the entries from the error tree: the expansion of `required` and
  `additionalProperties`, the first leaf for each value location, the exact location from the tree,
  and the order of the entries (design decision 4). Check with unit tests for [SCC-002.02],
  [SCC-003.01] to [SCC-003.07] and [PRS-013.01]. Check that the order of the entries is the same in
  20 runs for a document with five unknown names.
- [x] 4.2 Add the rules for the three kinds of `anyOf` (design decision 5). Check with unit tests
  for [SCC-003.08], [SCC-004.01], [SCC-004.02], [SCC-005.01] to [SCC-005.03] and
  [PRS-014.01]. Add a test that
  finds the kind of each of the 41 `anyOf` keywords of the schema, and that fails for a keyword of
  no kind.

## 5. Datatype rules ([PRS-016] to [PRS-019], [PRS-008])

- [x] 5.1 Add the check for `uri` and `uri-reference` as the grammar of RFC 3986. Check with a unit
  test for each parse scenario of [PRS-017], which are [PRS-017.01] to [PRS-017.07] and
  [PRS-017.10] to [PRS-017.13], through `Check` with a catalog as input.
- [x] 5.2 Add the checks for `email` and `date-time`. Check with unit tests for [PRS-016.01],
  [PRS-016.02], [PRS-016.03], [PRS-018.01] to [PRS-018.03], [PRS-019.01] and [PRS-008.01].
- [x] 5.3 Add the test that reads the schema and checks that each format name occurs once, in the
  datatype that design decision 6 names. Check that the test fails for a copy of the schema with a
  fifth use of a format name.

## 6. Regular expressions ([PRS-007])

- [x] 6.1 Add the engine of design decision 7. Check with unit tests that `\S` and `.` treat each
  of U+00A0, U+FEFF, U+2028, U+2029, VT and CR as ECMA-262 does, with the expected results written
  from the rules of ECMA-262. Check that a pattern with an unknown escape is an error, and that each
  pattern of the schema compiles.
- [x] 6.2 Write `docs/regex.md` as design decision 7 states. Check with a test that the file names
  each of the 10 patterns of the schema by its place, names ECMA-262 as the reference, and names
  each affected character. Check that a test
  for [PRS-007.01] and [PRS-007.03] passes with a value that holds a letter outside ASCII.

## 7. Conformance run and documents

- [x] 7.1 Give `adapter.Parse` the body of design decision 9. Update the comment of the adapter
  and the header of the record. Remove the 28 passing cases from
  `oscal/v1/testdata/conformance-expected-failures.txt`. Check that `go test ./oscal/v1` passes,
  and that each of the 28 cases passes and each other `parse` case is failed and listed.
- [x] 7.2 Add a test that gives each of the 25 schema-failure documents and `unknown-root` to
  `Check` and compares the number of entries with the case. Check that the test passes.
- [x] 7.3 Add to `DEVELOPING.md` the step of a pin move that copies the two contract files into
  `internal/schemacheck`. Check that the step lists both file names and the test that finds a
  difference.

## 8. Specs and checks

- [x] 8.1 Sync the delta into `openspec/specs/schema-conformance/spec.md`. Add the prefix `SCC` to
  `openspec/spec-ids.yaml` with the capability `schema-conformance` and `next: 6`. Check that
  `openspec validate --all --strict` passes.
- [x] 8.2 Run the checks of `AGENTS.md`: `go vet ./...`, `go test ./...`,
  `go run ./internal/cmd/gen -check` and the binding checker. Check that each passes, and that the
  checker accepts the prefix `SCC`.

## Workflow follow-up

- Close issue #6 with the pull request.
- Watch store issue #158. If the contract states another location rule for the entry of a rejected
  value, change [SCC-003] and the entry builder.
- The issue #8 replaces the body of `adapter.Parse` with a call of the public operation, and
  restores the rule that the adapter calls only the public API.
- The issues #9 and #10 add the evaluation of the constraint manifest. The 236 cases with
  `expected-constraints` then leave the record.

[PRS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-007-regex-patterns-follow-a-defined-portability-rule
[PRS-007.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-007-regex-patterns-follow-a-defined-portability-rule
[PRS-007.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-007-regex-patterns-follow-a-defined-portability-rule
[PRS-008.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-timezone-aware-datetimes-are-enforced-where-oscal-requires-them
[PRS-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-013.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-013.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-014.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-014-a-distinguishing-property-selects-the-nested-union-branch-of-parse-failures
[PRS-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-016-the-patterns-of-the-schema-decide-a-value-not-its-format-keyword
[PRS-016.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-016-the-patterns-of-the-schema-decide-a-value-not-its-format-keyword
[PRS-016.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-016-the-patterns-of-the-schema-decide-a-value-not-its-format-keyword
[PRS-016.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-016-the-patterns-of-the-schema-decide-a-value-not-its-format-keyword
[PRS-017.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.05]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.06]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.07]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.10]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.11]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.12]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-017.13]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-018.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-018-an-email-address-holds-no-control-character
[PRS-018.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-018-an-email-address-holds-no-control-character
[PRS-019.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-019-a-date-time-value-matches-the-grammar-of-rfc-3339
[PRS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-018-an-email-address-holds-no-control-character
[PRS-019]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-019-a-date-time-value-matches-the-grammar-of-rfc-3339
[PRS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-timezone-aware-datetimes-are-enforced-where-oscal-requires-them
[SCC-001]: specs/schema-conformance/spec.md#requirement-scc-001-the-checked-schema-and-the-naming-manifest-are-those-of-the-pinned-archive
[SCC-002]: specs/schema-conformance/spec.md#requirement-scc-002-an-input-with-root-keys-of-two-document-types-gives-a-parse-error-with-one-entry-at-the-root
[SCC-002.01]: specs/schema-conformance/spec.md#requirement-scc-002-an-input-with-root-keys-of-two-document-types-gives-a-parse-error-with-one-entry-at-the-root
[SCC-002.02]: specs/schema-conformance/spec.md#requirement-scc-002-an-input-with-root-keys-of-two-document-types-gives-a-parse-error-with-one-entry-at-the-root
[SCC-003]: specs/schema-conformance/spec.md#requirement-scc-003-one-entry-stands-for-one-fault
[SCC-003.01]: specs/schema-conformance/spec.md#requirement-scc-003-one-entry-stands-for-one-fault
[SCC-003.08]: specs/schema-conformance/spec.md#requirement-scc-003-one-entry-stands-for-one-fault
[SCC-003.07]: specs/schema-conformance/spec.md#requirement-scc-003-one-entry-stands-for-one-fault
[SCC-004]: specs/schema-conformance/spec.md#requirement-scc-004-a-union-object-that-does-not-select-one-branch-gives-the-failures-of-one-branch
[SCC-004.01]: specs/schema-conformance/spec.md#requirement-scc-004-a-union-object-that-does-not-select-one-branch-gives-the-failures-of-one-branch
[SCC-004.02]: specs/schema-conformance/spec.md#requirement-scc-004-a-union-object-that-does-not-select-one-branch-gives-the-failures-of-one-branch
[SCC-005]: specs/schema-conformance/spec.md#requirement-scc-005-a-single-or-many-property-gives-the-failures-of-the-branch-of-its-kind
[SCC-005.01]: specs/schema-conformance/spec.md#requirement-scc-005-a-single-or-many-property-gives-the-failures-of-the-branch-of-its-kind
[SCC-005.03]: specs/schema-conformance/spec.md#requirement-scc-005-a-single-or-many-property-gives-the-failures-of-the-branch-of-its-kind
