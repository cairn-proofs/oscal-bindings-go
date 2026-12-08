# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. Four facts of the current code and the
manifest shape this design:

1. `internal/jsontree` makes the tree. An `Array` is a slice, and an `Object` is a slice of
   members in input order. An object has no duplicate key ([JTR-007]). A lookup of a name scans the
   members of that one object. `jsontree.Walk` visits each node in pre-order with one buffer for
   the path. `Path.String` renders the Normalized Path ([JTR-004]).
2. A node of the tree has no identity. A `Value` is an interface over a slice or a scalar. A slice
   is not comparable, so a caller cannot use a `Value` as a map key to find that two selections are
   one node.
3. The pinned manifest holds 6,025 queries, and 557 of them are distinct. The issue counts 6,023
   and 556, because it leaves out the `remote` member of one entry ([#9]). The queries use `$`, name
   selectors, index selectors, `*`, `..[S]`, and filters. A filter has `==` with a string literal,
   `&&`, `||`, `!`, parentheses, `match()` and existence tests. An existence test has a relative
   query of child segments. It uses `*` and a nested filter in some queries. No filter has a
   descendant segment. The manifest uses no bracket union, no slice, no negative index, no
   shorthand, no `!=`, no `<`, no number, boolean or null literal, and no function other than
   `match()`. The `match` pattern is `#(.|\n|\r)*` in each case.
4. The Dafny pilot of the checker was quadratic. It took more than 9 minutes on a catalog of 10 MB
   ([#9]).

The pinned archive also ships an evaluator in `evaluator/go/`. The record can use it
([SRF-020]). Issue [#9] asks for an engine in this binding, so this design does not use it.

## Goals / Non-Goals

**Goals:**

1. One pass over the tree for a query or for a union of queries, whatever the number of
   descendant segments.
2. A package that issue [#10] calls with a tree and gets nodes with locations.

**Non-Goals:**

1. The constraint kinds, the entries of the manifest and the failure entries. Issue [#10] adds
   them.
2. Any syntax that the manifest does not use. The engine gives a compile error for it.
3. A public operation. Both packages are internal.

## Decisions

### 1. Two internal packages: `internal/query` and `internal/iregexp`

`internal/query` holds the compiler, the evaluator and the order of locations. `internal/iregexp`
holds the mapping of an I-Regexp. The package `query` imports both `jsontree` and `iregexp`. The
package `iregexp` imports nothing of this module. Issue [#10] imports `iregexp` for the `matches`
kind, and that kind has no query.

The interface that issue [#9] asks for is this:

```go
type Node struct {
    Value jsontree.Value
    Path  jsontree.Path
}

type Query interface {
    Select(root jsontree.Value) []Node
}

func Compile(texts ...string) (Query, error) // one text: a query. Several texts: their union.
func ComparePaths(a, b jsontree.Path) int
```

Issue [#10] runs a target query on an array that holds one context node. It makes that array
with `jsontree.Array{node}`. The array copies no subtree.

Alternative: `Union(...Query) Query` as a separate function. It needs the internals of each
`Query`, so it needs a type assertion or a second interface. `Compile` with several texts gives
the same result with one function and no assertion.

### 2. The evaluator is an automaton that reads the tree once

The compiler turns each query into a list of segments. A state is a pair of a query and a
position in its segment list. The evaluator reads the tree in pre-order, as `jsontree.Walk` does.
Each node it reads has a set of active states. The rules are these:

1. The root has the set that holds the start state of each query.
2. A state at a node is "this node is the input of the segment at that position". A state at the
   end of a segment list is an accept state. A node with an accept state is a selection.
3. To get the set of a child, take each state of the parent. Add the next state when the segment
   selects the child. When the segment is a descendant segment, also keep the state itself, because
   the child is a descendant of the input.
4. A child with an empty set, and no accept state, is not read. The evaluator does not enter its
   subtree.
5. A set holds a state once. A node is therefore read once, and it is selected once, whatever
   number of segments or queries reach it. This gives [QRY-006] and [QRY-008] with one mechanism.
6. A filter tests a child once for each state that has the filter, because a state is in a set
   once.

The bitset of a set has one bit for each state of the union. The evaluator keeps one bitset for
each depth of the walk, and reuses them. It also counts each child that it reads. The count is
unexported, and the tests use it to check the work of a query. The tree has at most 1000 levels
([JTR-009]), so the memory is bounded. The path buffer works as in `jsontree.Walk`. The evaluator
copies the path only for a selected node.

The evaluator reaches the children of a node in one of two ways. If each state at the node has a
name selector or an index selector, it does not enumerate the children. It finds the child of each
state by a subscript of the array or by a lookup in the one object. It merges the states that find
the same child, and it enters each child once. If any state at the node has a wildcard, a filter
or a descendant segment, the evaluator enumerates the children once. It decides for each child
which states select it, by a comparison with the name or the position of the child. It does no
lookup in this case, so no child is entered by two routes. Thus the engine does not scan a list to
find the item of an index. A lookup of a name scans the members of one object, and it costs at
most the width of that object.

The nodes of a result are in no promised order. A caller that needs an order sorts with
`ComparePaths` ([CNS-026]). The tests sort the result before they compare it.

Alternatives:

1. Select segment by segment, with a list of nodes after each segment. A node has no identity
   (see Context, item 2), so removal of duplicates needs a location for each node. Without
   removal, `$..a..a..a` reads a node once for each chain of nodes above it, and the work grows
   with the depth.
2. Number each node of the tree in pre-order, and index the nodes by name once for each document.
   A descendant name selector then reads only the matching nodes. The index costs one pass and
   memory for each input, and issue [#10] makes many small inputs. The benchmark decides whether
   this is needed. The interface does not change if it is added later.
3. Memoize the result of each distinct query for each document. Issue [#10] decides when it runs
   a query, so the caching belongs there.

### 3. A filter is compiled to a small expression tree

A compiled filter is a tree with these nodes:

1. `exists(relative query)`. It runs the evaluator of decision 2 from the tested node and stops at
   the first accept state. A relative query has child segments only ([QRY-002]). A node that a
   sub-walk reads is then at most as deep below the tested node as the filter has segments. Thus
   each node is read by the sub-walks of at most that number of ancestors, and the total work stays
   within [QRY-008].
2. `equals(operand, literal)`. The operand is a relative query of name and index segments. The
   evaluator follows the segments by lookup. The test is true when the node exists, it is a
   string, and its text equals the literal.
3. `match(operand, matcher)`. The operand is as for `equals`. The test is true when the node
   exists, it is a string, and the matcher of [IRX-001] matches it.
4. `not`, `and` and `or`.

The compiler builds the matcher of a `match` call at compile time. A pattern that is not an
I-Regexp is a compile error ([QRY-003]). RFC 9535 makes the result of `match()` false for such a
pattern. The engine gives an error, because a pattern that no I-Regexp allows is a defect of the
manifest, and a false result would hide it. No pattern of the pinned manifest is affected.

### 4. A hand-written parser gives a compile error with an offset

The parser is a recursive descent over the bytes of the text, with one function for each rule of
[QRY-001] and [QRY-002]. It decodes the escapes of a quoted string as RFC 9535 defines, including a
pair of `\u` escapes for a character outside the Basic Multilingual Plane. A lone surrogate is a
fault. The error type holds the byte offset and a message. A construct that RFC 9535 defines and
the engine does not compile, such as a slice, has a message that says it is not supported.

Alternative: a JSONPath library. No library works on `jsontree.Value`, gives the locations of
[JTR-004], and reads the tree once for a union. A library would also add a dependency.

### 5. Locations compare with the byte order of Go strings

`ComparePaths` compares two paths segment by segment. Two index segments compare as numbers. Two
name segments compare with the comparison of Go strings. The tree holds only Unicode scalar
values ([JTR-008]), and the order of the UTF-8 bytes of valid text is the order of the code points.
A comparison by UTF-16 units would put U+1F600 before U+FF5E, so the function does not use it
([CNS-026]). A path that is a prefix of the other comes first.

Two segments of different kinds at one position cannot be in two locations of one tree, because a
node is an array or an object. The function compares locations of one document. The location of a
node that a query selects in an array input is the location in the document ([CNS-024]). The
function panics for two segments of different kinds. A panic marks a bug of the caller, as the
constructors of `internal/oscalerr` do.

### 6. The I-Regexp mapping checks the syntax and writes a Go pattern

The mapping is a recursive descent over the ABNF in section 5 of RFC 9485. RFC 9485 recommends a
checking implementation and asks it to say so. This one checks. It writes a pattern for the
`regexp` package of Go. The rules are these:

1. The result is `\A(?:` and the pattern and `)\z`. This makes the match a full match, and keeps
   the alternation inside the group.
2. A normal character, a single-character escape and each character in a class are written as
   `\x{H}`, with H the hex code of the character that they stand for. An escape such as `\n`,
   `\(` or `\-` gives that one character. This makes `^`, `$` and each other character literal
   in Go. It matters because I-Regexp has no anchor and Go has.
3. `.` outside a class is written as `[^\n\r]`. The dot of Go matches U+000D.
4. `\p{X}` and `\P{X}` stay as they are. Go knows each category that RFC 9485 lists.
5. A quantifier stays as it is. The mapping gives an error for a text that conforms to RFC 9485
   and that the `regexp` package rejects: a reversed range such as `[z-a]`, a count with a minimum
   above its maximum, and nested counts whose product is over 1000, such as `(a{100}){11}`. The
   mapping does not repeat the rule of Go for nested counts. It passes the error of
   `regexp.Compile` on, with no offset, after its own syntax check has passed. The mapping reports
   a reversed range and a reversed count itself, with an offset.

RE2 matches in linear time, so a pattern cannot cause a backtracking blow-up. The tables of
Unicode are those of the Go release that builds the binding. RFC 9485 names no version.
`docs/regex.md` states these rules, and it states that the mapping is a checking implementation.

Alternative: a scan that rewrites two tokens, as `internal/schemacheck/regex.go` does for the
schema patterns. That scan passes a Go construct that I-Regexp does not allow, such as `(?:a)`, and
it leaves `^` and `$` as anchors. RFC 9485 gives a grammar that is small enough to check in full.

### 7. The benchmark uses a generated catalog

The NIST SP 800-53 rev5 catalog is not in the pinned archive, and a benchmark must not download a
file. The earlier benchmark of `internal/jsontree` makes a catalog-like document of a known size,
and the archived change `read-json-tree` chose that approach for the same reason. That generator
moves to `internal/benchdoc`, and both benchmarks use it. Issue [#9] names the real catalog, so this
is a substitution, and the proposal says so.

The benchmark does three things at 10 MB. It compiles each distinct document context query of the
manifest, and selects with each one. It selects with the union of them in one call. It also runs
the `target`, `key-fields` and `test` queries of each entry on `jsontree.Array{node}` for each
node that the document context queries of that entry select, as [CNS-007] states. Only the last
step runs filters and `match()`, because all of them are in those queries. Each run fails when its
time is over the budget. The budget is a constant in the benchmark file. A first
run sets it to 10 times the measured time, rounded up to a whole second. A slow runner then does
not fail it, and a quadratic engine does. A second benchmark runs one query at 1.25, 2.5, 5 and
10 MB with `b.SetBytes`. It fails when the time for each MB at 10 MB is over 4 times the time for
each MB at 1.25 MB.

CI does not run benchmarks. `DEVELOPING.md` gets the command, and the test of [QRY-008.01] runs in
CI.

## Risks / Trade-offs

1. [The generated catalog differs from the real catalog, so the time differs] → The generator has
   the same kinds of node and the same depth of groups. The budget has a factor of 10.
2. [A descendant name selector reads each node of the input, once for each distinct query] → The
   time is linear. If the benchmark fails the budget, add the name index of decision 2, alternative
   2. It does not change the interface or a spec.
3. [The order of a result is not promised] → `ComparePaths` is the only order. The tests sort
   before they compare, so a test never depends on the order.
4. [The benchmark is not in CI] → The test of [QRY-008.01] catches the repeat of work that made the
   pilot quadratic. The benchmark catches a constant factor, and a person runs it.
5. [A pattern with a count over 1000 is valid I-Regexp and gives an error] → No pattern of the
   pinned manifest has one. `docs/regex.md` states the limit.

[#9]: https://github.com/cairn-proofs/oscal-bindings-go/issues/9
[#10]: https://github.com/cairn-proofs/oscal-bindings-go/issues/10
[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[QRY-008]: specs/query-engine/spec.md#requirement-qry-008-the-work-of-a-query-is-linear-in-the-nodes-that-it-reaches
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order
[SRF-020]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-020-a-binding-that-runs-the-shipped-evaluator-keeps-its-files-unchanged-and-records-them
[JTR-004]: ../../specs/json-tree/spec.md#requirement-jtr-004-a-location-renders-as-an-rfc-9535-normalized-path
[JTR-007]: ../../specs/json-tree/spec.md#requirement-jtr-007-an-object-with-a-duplicate-key-is-a-parse-error
[JTR-008]: ../../specs/json-tree/spec.md#requirement-jtr-008-an-escape-of-a-lone-surrogate-is-a-parse-error
[JTR-009]: ../../specs/json-tree/spec.md#requirement-jtr-009-nesting-over-1000-levels-is-a-parse-error-that-carries-the-limit-property
[QRY-001]: specs/query-engine/spec.md#requirement-qry-001-the-engine-compiles-the-segments-and-selectors-that-the-manifest-uses
[QRY-002]: specs/query-engine/spec.md#requirement-qry-002-the-engine-compiles-the-filter-expressions-that-the-manifest-uses
[QRY-003]: specs/query-engine/spec.md#requirement-qry-003-the-engine-gives-a-compile-error-for-other-text
[QRY-006]: specs/query-engine/spec.md#requirement-qry-006-each-node-is-selected-once
[QRY-008.01]: specs/query-engine/spec.md#requirement-qry-008-the-work-of-a-query-is-linear-in-the-nodes-that-it-reaches
[IRX-001]: specs/iregexp-mapping/spec.md#requirement-irx-001-a-pattern-matches-only-the-full-string
