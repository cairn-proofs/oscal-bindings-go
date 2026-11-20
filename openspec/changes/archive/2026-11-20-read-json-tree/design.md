# Design

## Context

The package `internal/oscalerr` makes the errors of the binding. `NewParseError(msg)` makes a parse
error with no entries. `NewParseLimitError(limit, nil)` makes a parse error that carries the limit
property. The package `internal/conformance` has a function `Canonical` that reads JSON with
`encoding/json` for the comparison of corpus output. It is test support and is not the reader of
this change. See [proposal.md, Why](proposal.md#why) for the motivation.

The module supports Go 1.26 and Go 1.27. Go 1.27.4 builds `encoding/json/jsontext` by default. On
Go 1.26 that package needs `GOEXPERIMENT=jsonv2`, so the reader cannot use it. The package
`encoding/json` has two implementations: the one of Go 1.27 is built on `jsontext`, and the legacy
one has the scanner with `maxNestingDepth`. `Unmarshal` and `Valid` stop at 10000 levels in both,
and no documentation of this binding names that limit. `Decoder.Token` stops at 10000 levels on Go
1.27 and has no limit in the legacy implementation.

## Goals / Non-Goals

**Goals:**

1. A tree with the shape of the `Json` datatype of the Dafny specification of store issue #142:
   `JNull`, `JBool`, `JNum(lexeme)`, `JStr`, `JArr` and `JObj` with members in a list. A verified
   evaluator can then take the tree without a conversion of its shape.
2. A reader whose time is linear in the size of the input, and whose stack use is bounded by the
   depth limit.

**Non-Goals:**

1. A limit on the size of the input in bytes, or on the number of nodes. [PRS-010] permits such a
   limit and does not require it.
2. A reader for YAML input.
3. A public parse operation. The issue #8 adds it.

## Decisions

### 1. A sealed interface with one struct or named type for each kind

The package `internal/jsontree` has an interface `Value` with an unexported method, so no other
package can add a kind. Each kind is one type:

```go
type Null struct{}
type Bool bool
type Number string // the text of the number
type String string
type Array []Value
type Object []Member
type Member struct {
	Key   string
	Value Value
}
```

`Object` is a slice of members, not a map. A map loses the order of members, and the order is part
of the comparison in `docs/canonical-json.md`. A lookup of a key in an object scans the slice. The
evaluator of #9 can build an index when it needs one.

Alternatives:

1. One struct with a kind field and one field for each kind of payload. It wastes memory for each
   node and permits a combination that no kind has.
2. `any` with the types of `encoding/json` (`map[string]any`, `float64`). This loses member order
   and number text.

### 2. A location is computed by a walk, not stored in a node

A node holds no location. In the Dafny specification, `Json` has no location, and `Node(path, val)`
pairs a value with the path that a walk carries. The same shape in Go avoids a pointer to the
parent and a path of O(depth) steps in each node.

```go
type Step struct {
	Name  string // used when IsIndex is false
	Index int    // used when IsIndex is true
	IsIndex bool
}
type Path []Step

func (p Path) String() string
func Walk(root Value, fn func(Path, Value))
```

`Walk` calls `fn` for each node in pre-order, with the members of an object and the items of an array
in input order, as `VisitJ` does in the Dafny specification. It uses one buffer for the path. The
`Path` that `fn` gets is valid only during that call, and the doc comment says so. A caller that
keeps a location calls `slices.Clone`.

The text of a path follows RFC 9535 section 2.7. The test of the escape rules has a case for each
line of [JTR-003] and each character class. It also checks each character from U+0000 to U+007F
against a table that the test writes out from the grammar of `normal-hexchar` in RFC 9535. The
test does not use the output of the function under test to make the table.

### 3. A hand-written reader, not the tokens of `encoding/json`

The reader is a recursive-descent function over a `[]byte`. It reads tokens by index, and a number
is a substring of the input. It checks the UTF-8 of a string with `utf8.DecodeRune` as it reads the
string. Outside a string, a byte over 0x7F is a grammar fault. The reader reports the first fault of
[JTR-010] in this one pass, so a `utf8.Valid` call on the whole input first would add an order
that [JTR-010] does not have. `utf8.DecodeRune` gives `RuneError` with size 1 for a bad byte and
`RuneError` with size 3 for a valid literal U+FFFD, so the reader tests the size and not the rune.

The deciding fact is the lone surrogate. `"\ud800"` is valid under the grammar of RFC 8259 but is
not a Unicode scalar value. `encoding/json` replaces it with U+FFFD and reports no error, so the
tree would differ from the input with no sign of the change. Store issue #157 asks the contract to
state the rule. This design rejects the string, so each `String` of the tree holds only Unicode
scalar values, as the `string` of the Dafny datatype does ([JTR-008]). If the contract states
another rule, [JTR-008] and the reader change to match it.

RFC 8785 (JCS) also requires an error for a lone surrogate, so a document with one has no canonical
form under `docs/canonical-json.md`.

A second fact is that `Decoder.Token` has no duplicate-key check, and its depth limit differs
between the two Go versions. The reader needs one limit with one documented value. A third fact is
that `Decoder.Token` makes an `interface` value for each token, which costs more memory than direct
reads on an input of 10 MB.

Alternatives:

1. `Decoder.Token` with `UseNumber`, as `internal/conformance` does. It is shorter. But the decoder
   replaces a lone surrogate before the reader sees it. The reader would need its own scan of the
   escapes of each string, and that scan is most of a reader.
2. `encoding/json/v2`. It is not available in Go 1.26.

### 4. A depth of 1000, counted when the reader enters a container

The reader keeps a depth counter. When it reads `[` or `{`, it adds 1 and reports the limit error if
the counter is over 1000. A scalar adds nothing. The check comes before the recursive call, so the
stack of the reader never grows past 1000 frames of the container function, also for input that is
invalid later (scenario JTR-009.04). The reader stops at its first fault, so an input with a fault
before the 1001st level gives that fault, and an input with the 1001st level before its first other
fault gives the limit error ([JTR-010]). The reader counts only at the `[` or `{` of a value, so a
bracket where the grammar permits no value is a grammar fault and not a depth fault (scenario
JTR-009.05).

The value 1000 is above the nesting of real OSCAL documents. Their groups, controls and parts nest to
a few tens of levels. It is below 10000, the limit of `encoding/json`. The typed decoder of #7 can
then use `encoding/json` without a second, undocumented limit ([PRS-010.04]). It is also far below
the stack size at which Go stops the process, for the recursive walkers of #6, #7 and #9.

The limit error is `oscalerr.NewParseLimitError("json-depth", nil)`. The name `json-depth` is the
name that `docs/limits.md` gives to the limit. The error has no entries, so [PRS-012] holds. The
message of that constructor names the limit. The value 1000 is in `docs/limits.md`.

The reader serves the parse operations, so its limit error is a parse error. Element validation
over a depth limit reports the limit-exceeded error ([ELV-004], [ERR-011]). The issue that adds
element validation (#11) calls the reader and converts the limit error with
`oscalerr.NewLimitExceeded(e.Limit)`. This change adds neither the conversion nor the call.

### 5. A map for the duplicate-key check

The reader makes one `map[string]struct{}` for each object, on the first member, and fills it as it
reads the members. Each key is compared after the decoding of escapes, so `"a"` and `"\u0061"` are
the same key. The work is linear in the number of members. Most objects of an OSCAL document have
fewer than ten members, and a scan of the members read so far would be as fast for them. One method
is simpler than two. The benchmark of the tasks shows whether the maps cost too much.

### 6. Other errors have no entries

An error for text that is not valid JSON is `oscalerr.NewParseError(msg)`. The message names the
kind of fault and the byte offset of the fault. The contract gives structured entries only to
failures of the schema and of the manifest ([ERR-004]), so these errors carry none.

A byte order mark at the start is a fault. RFC 8259 section 8.1 lets a parser ignore it. The
contract does not say that a parse operation ignores it, and a byte order mark is not white space
of the JSON grammar. The input is therefore text that is not valid JSON ([ERR-004]).

### 7. `docs/limits.md` documents the depth limit

The file lists each limit of the binding. For each, it gives the name that the limit property
carries, the value, what the limit measures, and the operations that the limit applies to ([PRS-010]).
This change adds one entry, `json-depth`. It applies to the JSON reader that each parse operation of
the contract uses. This change adds no public operation, so the list of operations of the entry
is empty. The issue that adds an operation that calls the reader adds that operation to the entry.
The test of the depth limit reads the value from the constant that the reader uses. A second test
checks that `docs/limits.md` names `json-depth`, the value 1000 and the measure. The measure reads:
the depth of an array or an object that the reader reaches, where the reader stops at the first fault
of the input. Thus
the file and the code cannot differ unseen.

### 8. Tests and benchmark

1. A unit test for each scenario of [JTR-001] to [JTR-010].
2. A fuzz test that runs the reader on arbitrary bytes and checks four things: it does not panic,
   each error is a parse error of the type `*oscalerr.Error`, each input that the reader accepts is
   also valid for `json.Valid`, and each input that the reader accepts is valid for `utf8.Valid`.
   The third check finds a reader that accepts invalid JSON. The fourth check is needed because
   `json.Valid` accepts invalid UTF-8 inside a string. The seed corpus has the `.json` documents of the conformance corpus and the inputs of the
   unit tests.
3. A benchmark that makes a catalog-like document in memory, with nested groups, controls and parts,
   at 1.25 MB, 2.5 MB, 5 MB and 10 MB. It calls `b.SetBytes`, so the report gives MB/s for each
   size. The time is linear when MB/s is about the same for all four sizes.

The NIST SP 800-53 rev5 catalog is not in the pinned archive. A generated document needs no
download and has a known size.

## Risks / Trade-offs

1. [The contract states a different rule for the lone surrogate] → [JTR-008] is binding-local. The
   change of rule is a change of one requirement and one branch of the string reader, and a store
   issue (#157) already asks for the rule.
2. [A hand-written reader has defects that the standard decoder does not have] → The fuzz test, the
   unit tests for each rule, the fuzz oracle, and the corpus documents check it. The unit test of the grammar has cases
   for the forms of numbers, the escapes of strings and the structure characters.
3. [Recursion in the reader and in the walkers] → The depth limit bounds the stack for each of them.
4. [A map for each object costs memory and time] → The benchmark measures it. A scan for small objects
   replaces the map if the benchmark shows a cost. This does not change a spec.

[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-010.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[ELV-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-004-a-binding-can-limit-the-resources-that-element-validation-uses
[ERR-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-011-an-element-over-a-documented-limit-is-a-limit-exceeded-error
[JTR-003]: specs/json-tree/spec.md#requirement-jtr-003-a-member-name-renders-with-the-escapes-of-rfc-9535
[JTR-010]: specs/json-tree/spec.md#requirement-jtr-010-the-reader-reports-the-first-fault-of-an-input
[JTR-008]: specs/json-tree/spec.md#requirement-jtr-008-an-escape-of-a-lone-surrogate-is-a-parse-error
[JTR-001]: specs/json-tree/spec.md#requirement-jtr-001-the-tree-keeps-the-order-of-members-and-the-text-of-numbers
