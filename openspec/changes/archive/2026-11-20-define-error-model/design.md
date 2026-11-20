# Design

## Context

The package `oscal/v1` holds the generated model types and the constant `OSCALRelease`. It has no
error type yet. The test `TestTraceabilityRecord` requires an entry in `openspec/traceability.json`
for each exported name outside the generated types. See [proposal.md, Why](proposal.md#why) for the
motivation.

Go reports errors as values of the `error` interface. A caller tests an error with `errors.Is` and
`errors.As`, and both follow the `Unwrap` chain of a wrapped error. A type can change the result of
`errors.Is` with an `Is` method.

## Goals / Non-Goals

**Goals:**

1. One error type for the error situations of [ERR-001], so that the later issues add no error type
   for them.
2. Constructors that the components of the later issues call, and that refuse an error that breaks
   [PRS-012] or has a failure entry with no location.

**Non-Goals:**

1. A limit. The JSON reader of #5 adds the first limit and `docs/limits.md`.
2. The validity check of [ERR-002]. The public operations of #8 add it.
3. The error of a situation that [ERR-001] does not name, for example a failed encode in #7. The
   issue that adds such a situation decides its error.

## Decisions

### 1. A category type whose constants are `error` values

`Category` is a small integer type with eight constants: `ErrParse`, `ErrDocumentTypeMismatch`,
`ErrNotFound`, `ErrAccess`, `ErrUnknownElementType`, `ErrLimitExceeded`, `ErrRead` and `ErrBuilder`.
The constants start at 1, so the zero value of `Category` is no category. `Category` has an `Error`
method, so each constant is a valid target of `errors.Is`. An unexported function gives the parent
of a category. Only `ErrDocumentTypeMismatch` has a parent, `ErrParse`.

The method `(*Error).Is` takes the target. If the target is a `Category`, the method walks from the
category of the error to the root, and returns true when it finds the target. Thus [ERM-001] holds.
`errors.Is` applies `Is` at each step of the `Unwrap` chain, so a wrapped error gives the same
result.

Alternatives:

1. Sentinel variables from `errors.New`. Any importer can change a Go variable, and the tree still
   needs an `Is` method. A constant cannot be changed.
2. One error type for each category. The mismatch must then also match the parse-error type, which
   needs an interface or an embedded type. Each later issue then also picks one of eight types. One
   type is simpler.

### 2. The error type has exported fields for the contract values only

```go
type Error struct {
	Category   Category
	Entries    []Failure // PRS-006
	Incomplete bool      // PRS-011, PRS-012
	Limit      string    // ERR-010: the name of the limit, as docs/limits.md names it
	msg        string
}

type Failure struct {
	Location     string // RFC 9535 Normalized Path
	Message      string
	ConstraintID string // PRS-015
}
```

`Error()` gives `oscal: <category>: <msg>`. For a parse error with entries, the text also gives the
number of entries and the first entry.

The message names the expected document type of a mismatch ([ERR-005]) and the path of a not-found
or read error ([ERR-006], [ERR-012]), without quotes. These requirements ask only that the error
name the value, and the corpus runner checks the message. A field for each value adds exported API
that no requirement asks for.

`fs.PathError` of the standard library uses exported fields in the same way. Accessor methods add
names and give no check that the fields do not.

### 3. The error type has no `Unwrap` method

The not-found and read errors put the text of the platform error in the message. They do not wrap
it. With an `Unwrap` method, `errors.Is` and `errors.As` could reach errors of the `os` and `io/fs`
packages. A caller could then depend on behavior that the contract does not define and that a later
change of the read can break.

### 4. The errors are in `internal/oscalerr`, and `oscal/v1` gives them again

The types `Error`, `Failure` and `Category`, the eight constants and the constructors are in the
package `internal/oscalerr`. The package `oscal/v1` declares each type again as an alias, for
example `type Error = oscalerr.Error`, and each constant again, for example
`const ErrParse = oscalerr.ErrParse`. A caller sees only the names of `oscal/v1`. An alias is the
same type, so `errors.As` to `*oscal.Error` gets an error that an internal package made.

`go doc` shows an alias without the fields and methods of its type. Thus the doc comment of each
alias in `oscal/v1` names each field and its meaning, the empty-string rules of [ERM-002] and
[ERM-003], and the `errors.Is` rule of [ERM-001].

The JSON reader of #5, the validator of #6 and the constraint evaluator of #9 and #16 can then be
internal packages that make errors. `oscal/v1` imports them. If the constructors were unexported in
`oscal/v1`, each of these components must be in `oscal/v1`, because an internal package cannot
import the package that imports it.

The test `TestTraceabilityRecord` collects each alias and each constant declaration of `oscal/v1`.
Thus the 11 names of decision 8 still need their entries.

Alternatives:

1. Each component in `oscal/v1`. The package then holds the reader, the validator and the evaluator
   next to the public operations.
2. Internal packages that return their own failure data, which `oscal/v1` changes into errors. Each
   component then needs its own result type and a conversion.

### 5. Exported constructors check the rules of the contract

The later issues make errors only through these constructors of `internal/oscalerr`:

1. `NewParseError(msg)`: a parse error with no entries, for example for input that is not valid
   JSON.
2. `NewValidationError(entries)`: a parse error with each failure entry of a document, and no limit.
   It panics when `entries` is empty.
3. `NewParseLimitError(limit, entries)`: a parse error that a limit stopped. It panics when `limit`
   is empty, or when `entries` has from 1 to 99 items ([PRS-012]). It sets `Incomplete` when
   `entries` is not empty.
4. `NewDocumentTypeMismatch(expected)`: the message names the expected document type.
5. `NewNotFound(path, cause)` and `NewReadError(path, cause)`: the message names the path and gives
   the text of `cause`.
6. `NewLimitExceeded(limit)`: the category is `ErrLimitExceeded`, and the error carries the limit
   ([ERR-011]). It panics when `limit` is empty.
7. `NewAccessError(msg)`, `NewUnknownElementType(name)` and `NewBuilderError(msg)`.

Constructors 2 and 3 panic when an entry has an empty `Location` ([PRS-006]). A panic marks a bug in
the binding, not a bad input. The unit tests reach each panic.

### 6. One internal read for file paths

The unexported function `readFile(path)` of `oscal/v1` calls `os.ReadFile`. When
`errors.Is(err, fs.ErrNotExist)` is true, it returns `NewNotFound` ([ERR-006]). For each other
error, it returns `NewReadError` ([ERR-012]). On Linux, Go maps `ENOENT` to `fs.ErrNotExist`, and
maps `EACCES`, `EISDIR`, `ELOOP` and `ENOTDIR` to other errors. Thus a directory, a file without
read permission and a loop of symbolic links give a read error. The file-path parse operation of #8
calls `readFile`.

### 7. The location is a Normalized Path string

[ERM-003] makes the location the RFC 9535 Normalized Path, as issue #4 recommends. The constraint
evaluator uses the same form for the location of a node ([CNS-024]). Store issue
cairn-proofs/oscal-bindings-specs#140 proposes this form for each failure location. The JSON reader
of #5 keeps the steps of each location and renders the string with the escaping rules of RFC 9535.

For a constraint failure, [CNS-017] gives the node. For a schema failure, the spike of #6 decides
the node, for example for a required member that is missing.

A structured path type adds exported names, and each consumer then renders it to a string.

### 8. Traceability entries

| Name | Requirements |
|---|---|
| `Error` | ERR-001, ERR-003, ERR-009, ERR-010, PRS-006, PRS-011, PRS-012 |
| `Failure` | ERR-003, PRS-006, PRS-015 |
| `Category` | ERR-001, ERR-009 |
| `ErrParse` | ERR-001, ERR-004 |
| `ErrDocumentTypeMismatch` | ERR-001, ERR-005, ERR-009 |
| `ErrNotFound` | ERR-001, ERR-006 |
| `ErrAccess` | ERR-001, ERR-007 |
| `ErrUnknownElementType` | ERR-001, ERR-008 |
| `ErrLimitExceeded` | ERR-001, ERR-011 |
| `ErrRead` | ERR-001, ERR-012 |
| `ErrBuilder` | ERR-001, ERR-013 |

## Risks / Trade-offs

1. [A caller compares `err == oscal.ErrParse`, which is false for each `*Error`] → The package
   documentation and the documentation of `Category` tell the caller to use `errors.Is`. An example
   in the documentation shows it.
2. [The scenarios of ERR-007, ERR-008 and ERR-013 need operations of later issues] → This change
   tests the category of each constructor. The issues #8, #11, #12 and #13 test the scenarios with
   their operations.
3. [This change makes no location, so scenarios ERM-003.01 and ERM-003.02 have no test here] → The
   JSON reader of #5 renders each location, and tests these scenarios.
4. [The permission test of ERR-012.02 gives no read error when the test runs as root] → The test
   skips when the effective user id is 0.

[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-002-a-non-raising-validity-check-is-available
[ERR-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-005-a-document-of-another-type-is-a-document-type-mismatch
[ERR-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-006-a-missing-file-is-a-not-found-error
[ERR-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-010-an-error-can-carry-portable-properties
[ERR-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-011-an-element-over-a-documented-limit-is-a-limit-exceeded-error
[ERR-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-values/spec.md#requirement-err-012-a-path-that-cannot-be-read-is-a-read-error
[PRS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-006-schema-validation-failures-carry-structured-error-detail
[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[ERM-001]: specs/error-values/spec.md#requirement-erm-001-the-category-test-is-errorsis-with-a-category-value
[ERM-003]: specs/error-values/spec.md#requirement-erm-003-a-failure-entry-identifies-its-location-with-an-rfc-9535-normalized-path

[ERM-002]: specs/error-values/spec.md#requirement-erm-002-errorsas-gives-the-limit-property-and-the-failure-entries
[CNS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-017-a-document-meets-the-manifest-when-no-entry-fails-for-it
