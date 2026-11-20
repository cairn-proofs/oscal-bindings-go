# Design

## Context

The package `internal/specartifact` gives the files of the checked archive as an `fs.FS` in memory.
The package `internal/oscalerr` holds the error type and the eight categories, and `oscal/v1` gives
them again as aliases. The package `oscal/v1` has no public operation yet. See
[proposal.md, Why](proposal.md#why) for the motivation, and
[the spec delta](specs/conformance-run/spec.md) for the requirements.

The [corpus README](https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/corpus/1.2.3/README.md)
defines the case fields, the input forms, the steps and checks of each operation, the category tree
check, and when a runner reports a case as not run. This design does not repeat those rules.

## Goals / Non-Goals

**Goals:**

1. A later issue that adds an operation changes only the adapter method of that operation and the
   expected-failure record. It does not change the runner.
2. The runner checks each expected result of the README for the 11 operations that do not start
   with `yaml-`. Tests with a fake adapter show each check.

**Non-Goals:**

1. An implementation of an operation. Each adapter method returns "not implemented".
2. Adapter methods for the `yaml-*` operations.

## Decisions

### 1. Two places: the runner in `internal/conformance`, the corpus test in `oscal/v1`

The package `internal/conformance` holds the case model, the adapter interface, the checks of each
operation, the category tree check, the canonical-form helper, the reader of the expected-failure
record and the verdict. It has no reference to `oscal/v1`. Its own tests use a fake adapter.

The file `oscal/v1/conformance_test.go`, in the external test package `oscal_test`, holds the
adapter of the binding and the test `TestConformance`. The adapter calls only the public API of
`oscal/v1`, so the run tests what a caller sees. The adapter is test code, so it adds no exported
name and no traceability entry.

Alternative: the adapter and the test in `internal/conformance`. Then the package imports
`oscal/v1`, and `go test ./oscal/v1` does not run the corpus.

### 2. Adapter methods take corpus values and return corpus values

The adapter translates between the corpus and the binding. Each method gets the input in the form
of the case, and returns the values that the runner compares: JSON bytes, strings, a bool and an
`error`. No method uses a type that a later issue defines, so the interface does not change when
an operation gets an implementation.

The runner gives an input as one value that holds the form of the case, the text, the bytes and the
path. The runner fills each of the four. The form tells the adapter which one to give to the
binding. Thus the adapter never reads or decodes a file. For example, the `RoundTrip` adapter gives
the form input to the generic parse, and the text to the typed parse, as the README states for each
form. A method gets JSON arguments of a builder case as `json.RawMessage`. The adapter makes the
binding elements from that JSON.

| Method | Gets | Returns |
|---|---|---|
| `RoundTrip` | input, document type | serialized JSON of the generic parse, result of the validity check, error of either parse |
| `Parse` | input | result of the validity check, error of the parse |
| `ParseTyped` | text, document type | error |
| `ParseFile` | path | error |
| `AssessmentPeriod` | text | start and end, each a string or nil, error |
| `ValidateElement` | text, element type | valid, failures as `[]oscalerr.Failure`, limit name, error |
| `ElementTypes` | nothing | names, error |
| `BuildResource` | arguments | JSON of the resource, error |
| `BuildHash` | arguments | JSON of the hash, error |
| `BuildRlink` | arguments | JSON of the rlink, error |
| `Facade` | input | JSON of the wrapper, the body and the metadata, OSCAL version, body identifier, error |

The runner reads the category, the entries and the limit of an error with `errors.Is` and
`errors.As` to `*oscalerr.Error`. A caller of `oscal/v1` uses the same calls.

`ValidateElement` returns an invalid element as a result, not as an error, because [ELV-001]
defines a result that lists the failures. Its error is only for an error situation, for example an
unknown element type. When `expected-valid` is `false`, an error fails the case.

Alternative: one adapter method for each binding primitive, for example generic parse, typed parse
and serialize. The runner then knows the call order of each operation, and the README already gives
that order in terms of operations. The issue asks for one method for each operation.

### 3. `ErrNotImplemented` makes a case not run

`internal/conformance` exports the sentinel `ErrNotImplemented`. When a method returns an error for
which `errors.Is(err, ErrNotImplemented)` is true, the result of the case is not run. The runner
also gives not run, before it calls the adapter, in these conditions of the README:

1. The operation of the case is not one of the 11 operations of the adapter, and does not start
   with `yaml-`.
2. The case has an `input-form` that the README table does not permit for its operation.
3. The case has a field whose name starts with `expected`, and the runner has no check of that field
   for the operation.

These conditions protect a later pin move. A new operation or a new field in the corpus gives not
run, not a false pass. A case that is not run and not listed fails the run.

### 4. The checks that are not an expected field

The README gives some checks that no `expected` field names. The runner applies each of them:

1. `parse-file`, and `facade` with `expected-category`: the text of the error contains the path that
   the runner gave.
2. `parse`: the validity check gives false. `round-trip`: the validity check gives true.
3. `expected-constraints` of a `parse` or `validate-element` case: the runner compares the list with
   the `ConstraintID` of each failure whose `ConstraintID` is not empty, as a multiset. It does not
   compare them when the error or the result carries a limit name.
4. `expected-constraints` of a builder case: the runner checks only that the builder reports the
   builder-error category.
5. `build-resource` with no `key` and no `identifier`: the `uuid` of the result matches the
   `pattern` of `UUIDDatatype` in `schemas/1.2.3/oscal_complete_schema.json` of the archive. The
   runner then removes `uuid` and compares the rest with `expected-element`.

### 5. The runner writes the corpus to a temporary directory once

The archive is in memory, but a `path` input, `parse-file` and the `path` form of `facade` need a
real path. `TestConformance` writes each file of `corpus/1.2.3/` of the archive to `t.TempDir()`
once, and resolves each `input` against that directory. Then `documents/does-not-exist.json` does not
exist and `documents/valid` is a directory, as the `parse-file` cases need. The text and bytes forms
read the same files.

The corpus test calls `specartifact.Pinned()`, so it reads only the checked archive.

### 6. The whole run is a function of a small test interface

The runner splits into these steps:

1. `Evaluate(case, adapter)` gives the result (passed, failed, not run or skipped) and a reason.
2. `Verdict(result, listed)` gives nil or the failure of [CFR-002].
3. `Stale(record, cases)` gives each listed `id` that is not a case `id`.
4. `Run(t, corpus, adapter, record)` calls `t.Run(case.id, ...)` for each case. In the subtest, it
   reports a verdict failure with `t.Error`. It calls `t.Skip` with the reason for a skipped case and
   for a listed case that is failed or not run. After the subtests, it reports each stale `id` with
   `t.Error`.

The parameter `t` of `Run` is an interface with the methods `Run`, `Error` and `Skip`. A small
wrapper gives `*testing.T` that interface. `TestConformance` calls `Run` with the wrapper, so
`go test -v` shows each expected failure and its reason.

The tests of `internal/conformance` call `Run` with a fake `t` that records each call, a small
corpus, a fake adapter and a record. One test lists a case that passes, and one lists an `id` that
is not in the corpus. Each test observes the failure of the whole run. Thus the tests cover the
code that `TestConformance` runs, with no `go test` subprocess.

### 7. The category tree check uses a map in the runner

The runner maps each name of the `categories` list of `cases.json` to an `oscalerr` constant, for
example `parse-error` to `ErrParse`. The names of the corpus are not the `Error()` texts of the
constants. The runner holds the one parent edge of the README: `parse-error` is the parent of
`document-type-mismatch`. The runner is the test oracle, so it does not take the tree from the
binding.

For each case with `expected-category`, the check calls `errors.Is` with each category of the list.
The result must be true for the expected category and its ancestors, and false for each other
category. A name of the list that has no entry in the map fails the case.

### 8. A canonical-form helper with no dependency

The helper makes the canonical form of `docs/canonical-json.md`:

1. It reads the JSON with `json.Decoder` tokens and `UseNumber`, and fails on a duplicate key.
2. It normalizes each datetime value of the eight keys of the document. A string that does not
   match the `xs:dateTime` lexical form stays as it is.
3. It writes JCS: keys sorted by UTF-16 code units, the JCS string escapes, and the ECMAScript form
   of each number from its IEEE 754 double.

The standard library has no JCS writer. The writer is about 150 lines. A dependency for this is more
to audit than the code. Tests check each example of `docs/canonical-json.md`.

### 9. The record is a text file with one `id` on each line

The record is `oscal/v1/testdata/conformance-expected-failures.txt`. Each line holds one case `id`.
The reader ignores blank lines and lines that start with `#`. A comment can give the reason for a
group of entries. The file of this change lists the 330 cases that are not `yaml-*`, in the order of
`cases.json`.

A Go test can read `testdata` with a relative path, and `go build` ignores the directory.

## Risks / Trade-offs

1. [A later issue finds that the return values of an adapter method cannot express a result of its
   operation.] → That issue changes the method and its check in `internal/conformance`. The change
   stays in test code.
2. [A runner check has a defect, and a case passes when the binding is wrong.] → The tests of
   `internal/conformance` give the fake adapter a wrong result for each check, and expect a failed
   result.
3. [A pin move changes the corpus.] → New cases that are not listed fail the run, and removed ids
   are stale. The pin move then updates the record. Decision 3 gives not run for a new operation
   and a new expected field.

[ELV-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-001-validate-a-standalone-element-against-a-named-type
[CFR-002]: specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
