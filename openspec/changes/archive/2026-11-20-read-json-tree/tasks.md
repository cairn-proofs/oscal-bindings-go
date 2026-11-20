# Tasks

## 1. Tree and locations ([JTR-002], [JTR-003], [JTR-004])

- [x] 1.1 Add `internal/jsontree` with `Value` and the kinds of design decision 1, and with `Step`,
  `Path` and `Walk` of design decision 2. Check with a unit test that a walk of a hand-built tree
  gives the nodes in pre-order and in member order, and the locations of the empty list, the
  member `a` and the member `a` followed by the index 0 (scenario JTR-002.01).
- [x] 1.2 Add `Path.String` with the escape rules of [JTR-003]. Check with table tests for scenarios
  JTR-003.01 to JTR-003.03, JTR-004.01 and JTR-004.02. Add a test that checks each character from
  U+0000 to U+007F in a member name against a table that the test writes out from the grammar of
  RFC 9535, not from the function under test. Check that an index of 0, 7 and 10 renders without a
  leading zero.

## 2. The reader ([JTR-001], [JTR-005], [JTR-006], [JTR-007], [JTR-008])

- [x] 2.1 Add `Parse(data []byte) (Value, error)` for valid JSON: the six kinds, the decoding of
  escapes including a surrogate pair, and white space. A number keeps its text. Check with unit
  tests for scenarios JTR-001.01, JTR-001.02, JTR-005.01 and JTR-005.02. Check that each `.json`
  file in `documents/valid` of the conformance corpus in the pinned archive parses.
- [x] 2.2 Reject the inputs of [JTR-006]: invalid UTF-8, text that is not JSON, text after the
  document, a byte order mark, a number outside the grammar and a raw control character in a string.
  Check with unit tests for scenarios JTR-006.01 to JTR-006.04, and with one case for each of `01`,
  `+1`, `1.`, `.5`, `NaN`, `-`, `1e`, `[1,]`, `{"a"}`, `'a'` and an unterminated string. Add cases for a literal U+FFFD in a string (it parses), a
  truncated multi-byte sequence before the closing quote, and the byte `0xFF` in a key, between
  tokens and after the document (each is a parse error). Check that
  each error is `ErrParse`, has no limit name and has no entries. Check that the file
  `documents/invalid/invalid-utf8.json` of the corpus gives a parse error.
- [x] 2.3 Reject the inputs of [JTR-007] and [JTR-008]. Check with unit tests for scenarios
  JTR-007.01 to JTR-007.03 and JTR-008.01 to JTR-008.04, and with a case where the duplicate key is
  in a nested object and a case where a key repeats after other members.

## 3. Depth limit, first fault ([JTR-009], [JTR-010]) and documentation

- [x] 3.1 Add the depth counter of design decision 4 and the limit error. Make the reader stop at
  its first fault. Check with unit tests for scenarios JTR-009.01 to JTR-009.05 and JTR-010.01 to
  JTR-010.03, and that the limit error is `ErrParse`, carries the name `json-depth`, has no entries
  and is not incomplete.
- [x] 3.2 Add `docs/limits.md` as design decision 7 states, with the entry `json-depth`. Check with
  a test that the file names `json-depth`, the value of the constant of the reader and the measure of
  design decision 7.
- [x] 3.3 Add the package comment of `internal/jsontree`. It states the shape of the tree, that a
  `Path` of `Walk` is valid only during the call, and the link to `docs/limits.md`. Check that
  `go doc ./internal/jsontree` shows it.

## 4. Fuzz test and benchmark

- [x] 4.1 Add `FuzzParse` with the four checks and the seed corpus of design decision 8. Check that
  `go test -fuzz=FuzzParse -fuzztime=60s ./internal/jsontree` finds no failure, and that
  `go test ./internal/jsontree` runs the seeds.
- [x] 4.2 Add the benchmark of design decision 8. Check that `go test -bench=Parse ./internal/jsontree`
  gives MB/s within a factor of 1.5 for the four sizes. If it does not, find the cause before the
  change goes on.

## 5. Specs and checks

- [x] 5.1 Sync the delta into `openspec/specs/json-tree/spec.md`. Add the prefix `JTR` to
  `openspec/spec-ids.yaml` with the capability `json-tree` and `next: 11`. Check that
  `openspec validate --all --strict` passes.
- [x] 5.2 Run the checks of `AGENTS.md`: `go vet ./...`, `go test ./...`,
  `go run ./internal/cmd/gen -check` and the binding checker. Check that each passes, and that
  the checker accepts the prefix `JTR`.

## Workflow follow-up

- Close issue #5 with the pull request.
- Watch store issue #157. If the contract states a rule for the lone surrogate that differs from
  [JTR-008], change that requirement and the reader.
- The issue that adds a public operation that calls the reader (#8) adds the operation to the
  `json-depth` entry of `docs/limits.md`. The issue that adds element validation (#11) converts the
  limit error of the reader to the limit-exceeded error.

[JTR-001]: specs/json-tree/spec.md#requirement-jtr-001-the-tree-keeps-the-order-of-members-and-the-text-of-numbers
[JTR-002]: specs/json-tree/spec.md#requirement-jtr-002-a-walk-gives-the-location-of-each-node
[JTR-003]: specs/json-tree/spec.md#requirement-jtr-003-a-member-name-renders-with-the-escapes-of-rfc-9535
[JTR-004]: specs/json-tree/spec.md#requirement-jtr-004-a-location-renders-as-an-rfc-9535-normalized-path
[JTR-005]: specs/json-tree/spec.md#requirement-jtr-005-the-reader-makes-the-tree-from-the-bytes-of-a-json-document
[JTR-010]: specs/json-tree/spec.md#requirement-jtr-010-the-reader-reports-the-first-fault-of-an-input
[JTR-009]: specs/json-tree/spec.md#requirement-jtr-009-nesting-over-1000-levels-is-a-parse-error-that-carries-the-limit-property
[JTR-006]: specs/json-tree/spec.md#requirement-jtr-006-input-that-is-not-valid-utf-8-or-not-valid-json-is-a-parse-error
[JTR-007]: specs/json-tree/spec.md#requirement-jtr-007-an-object-with-a-duplicate-key-is-a-parse-error
[JTR-008]: specs/json-tree/spec.md#requirement-jtr-008-an-escape-of-a-lone-surrogate-is-a-parse-error
