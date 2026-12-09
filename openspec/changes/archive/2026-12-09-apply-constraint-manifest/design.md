# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. Five facts of the current code and the
pinned manifest shape this design:

1. `checkDocument` in `oscal/v1/codec.go` reads the bytes and checks the schema. `Parse`,
   `ParseFile`, the typed parsers and `Valid` all call it. One call site therefore decides the
   verdict of each operation.
2. `internal/query` has `Compile(texts ...string)` and `Select(root)`. A union selects each node
   once. A node carries its `jsontree.Path`. `ComparePaths` orders two locations ([CNS-026]). A
   query runs on any `jsontree.Value`, so a query that runs on an array that holds one node is
   `Select(jsontree.Array{node})`. That array copies no subtree.
3. `internal/iregexp` gives a Go regular expression that matches a full string.
4. The pinned manifest has 319 entries. The kinds are `allowed-values` (194), `is-unique` (47),
   `matches` (24), `index-has-key` (22), `index` (20), `has-cardinality` (7) and `expect` (5).
   Nine `allowed-values` entries have no `id`. Each entry has a `reportable` member, and 86 have it
   false. The code ignores `reportable` and evaluates each entry, as the evaluator of the archive
   does. With this rule, the 239 `parse` cases of the corpus give the expected failures. The
   evaluator of the archive returns a failure with no `id` for an entry that has no `id`. This code
   returns none, because the manifest guarantees that such an entry cannot fail on a document that
   conforms to the schema: the schema enforces the enums of these entries. One entry has no document
   context query. Two entries have `partial` true: one `index` entry and one `index-has-key`
   entry. Each key field has one target query. Each index name belongs to one entry.
5. `oscalerr.Failure` already has the member `ConstraintID`. The runner of the conformance corpus
   compares the pairs of `ConstraintID` and `Location` as a multiset.

The pinned archive also ships a verified evaluator in `evaluator/go/` ([SRF-020]). Issue [#16]
decides whether the binding runs it. This design does not use it.

## Goals / Non-Goals

**Goals:**

1. One call in the parse path gives the verdict of the manifest for each operation.
2. Code that has the shape of the Dafny specification, so that issue [#16] can replace a group of
   kinds with the verified function of that group through an adapter.
3. A run time on a catalog of 10 MB inside the budget of issue [#9].

**Non-Goals:**

1. Element context queries, an element operation, [CNS-018] and [CNS-023]. Issue [#11] adds them.
2. The `remote` member of an entry and the operation of [CNS-028]. Issue [#30] adds them.
3. A change to `internal/iregexp`, or to the behavior of `Select` in `internal/query`.
4. A limit on the bytes of the input (decision 12).
5. A change to the schema check, including its memory and its time for adversarial input
   (decision 12, item 5).

## Decisions

### 1. One package `internal/constraint`, and one interface

The package imports `internal/jsontree`, `internal/query` and `internal/iregexp`. It does not
import `oscal/v1`. It has these parts:

```go
type Failure struct {
    ID       string
    Location jsontree.Path
}

type Limits struct {
    Work     int64 // units of work ([CEV-007])
    Failures int   // failures to return ([CEV-008])
}

type Result struct {
    Failures   []Failure // at most Limits.Failures, in the order of [CEV-004]
    Incomplete bool      // there were more failures
}

type Evaluator interface {
    // Check returns ErrWorkLimit when its work passes Limits.Work.
    Check(entries []Entry, root jsontree.Value, limits Limits) (Result, error)
}

func Entries() []Entry // the entries of the copy of the manifest, built once
func Run(ev Evaluator, entries []Entry, root jsontree.Value) (Result, error)
var Default Evaluator
var ErrWorkLimit error
const WorkLimitName = "constraint-work"
const FailureLimitName = "constraint-failures"
const FailureLimit = 1000
```

An `Entry` holds the kind, the `id`, `partial`, the name of the index, the bounds,
the values, the compiled queries and the compiled pattern. `Entries` reads the copy of the
manifest ([CEV-001]), builds each entry and compiles its queries. An entry with an empty list of
document context queries gets no context query, because `query.Compile` gives an error for no
text. A failure of the build is a bug of the binding, so it panics, as `schemacheck` does for its
schema. The result is immutable, so `Check` is safe for concurrent use.

`Check` returns the failures in the order of [CEV-004]. It makes the order itself. A group of kinds
does not promise an order.

The interface takes the entries, as issue [#10] asks. `Run` counts the nodes of the tree, computes
the limits (decisions 10 and 11) and calls the evaluator. The parse path passes `Entries()` and
`Default`. A
test passes a fake evaluator ([CEV-002.01]).

### 2. The code has the steps of the Dafny specification

Issue [#10] describes `Spec.dfy` of the contract store as steps: the context nodes of an entry,
the target nodes of each context node, deduplication by location, and the rule of each kind. The
code has the same steps as small functions:

1. `contextNodes(e, root)` runs the union of the document context queries on the tree, as a
   keyed run of decision 9. It gives the context nodes with their keys, or none when the list is
   empty ([CEV-003]).
2. `targetNodes(q, ctx)` runs a target query on `jsontree.Array{ctx.Value}`. The location of a node
   is the path of `ctx` followed by the path of the node without its first step `$[0]` ([CNS-024]).
   The code reads one context node at a time, and it drops the selections of that context node
   before it reads the next one. It uses the keyed selection of decision 9. A node has a key, and
   its location is built only on demand.
3. A set of the node keys that an entry has seen gives each node once when two context nodes select
   it ([CNS-017.03]). A group builds the location of a node only when it keeps the node for a
   failure. The group `has-cardinality` does not use the set. It counts the target nodes of each
   context node, and a target node under two nested context nodes counts for each of them
   ([CNS-011]).
4. One function for each group of kinds, with the six groups of the evaluator of the archive:
   `allowed-values`, `has-cardinality`, `is-unique`, `index` with `index-has-key`, `expect`, and
   `matches`. A group takes its entries and the tree, and returns failures.

`Default.Check` calls the six functions, joins the lists and sorts the result. A verified function
of issue [#16] takes a `Spec.Json` value and gives failures with full locations. It replaces one of
the six through an adapter that converts the tree, and that interns the locations of its failures.
It runs outside the limits of decisions 10 and 11 until that issue decides how to count its work.
The adapter is the work of that issue.

Alternative: one function that loops over the entries and switches on the kind. It joins the
index and the has-key rules with the other kinds, and a verified group could not replace one
group.

### 3. A node has no identity, so the code uses a key of its location

A `Value` of a slice type cannot be a map key. Two selections are the same node when they have the
same location ([CNS-024]). The code gives each location a key in a table of one `Check` call
(decision 9). The code finds a node that two context nodes select with a set of these keys. A set
of location texts would cost the length of a location for each node, and a location of a deep node
is long. The code does not compare each node with each other node, and it does not scan a list to
find a node ([CEV-006]).

A nested context makes the same node a selection of each ancestor context. A descendant target
query from each of 80 nested controls selects the parts of the innermost control 80 times. If the
code held all selections, its memory would grow with the depth times the nodes. The code holds the
selections of one context node at a time, so the memory is the distinct nodes plus the selections
of one context node ([CEV-006.02]).

A group that needs an order compares keys with `Table.Compare`, which gives the order of
`ComparePaths` and builds no location ([QRY-011]). The sort of the failures costs `n log n`
comparisons for `n` failures, and each comparison reads at most the steps of two locations. The
work limit counts those steps (decision 10).

### 4. The rule of each group

1. `allowed-values`. Each entry of the manifest takes part ([CEV-003]). For each entry, the code
   finds the target nodes of its context nodes, one context node at a time, and keeps each node
   once. It then groups the pairs of a node and an entry by the key of the node. The pairs of one
   key are the applicable set of that node ([CNS-008]). The node fails when an entry of the set has
   `allow-other` false and no entry of the set lists the value. It then gives one failure for each
   closed entry of the set. An entry with no `id` gives no failure. The value is the string at the
   node. A node that holds no string has no value, and it is equal to no listed value. The
   comparison is `==` on Go strings ([CNS-025]).
2. `has-cardinality`. For each context node, the count is the number of its target nodes. The
   context node fails when the count is below `min-occurs` or above `max-occurs`. The location of
   the failure is that of the context node ([CNS-011], [CNS-017]).
3. `is-unique`. For each context node, the code finds its target nodes and their keys, and groups
   the nodes by key. The first node of a group by location, found with `Table.Compare`, gives no
   failure. Each other node gives one failure ([CNS-013]). The code does not sort the group.
4. `index` and `index-has-key`. The code builds one index for each index name from all `index`
   entries of that name, over the whole document. Each node is in the index once ([CNS-014]). The
   first node of a key by location, found with `Table.Compare`, gives no failure. Each other node
   gives one failure, with the `id` of the first entry in the manifest that selects the node. The
   pinned manifest has no name with two `index` entries, so this rule is not used today. An
   `index-has-key` entry gives one failure for each key of a target node that its index does not
   hold. It gives no failure when an `index` entry of its name has `partial` true ([CNS-015]).
5. `expect`. A target node passes when the test query, run on `jsontree.Array{node}`, selects a
   node ([CNS-016]).
6. `matches`. A target node passes when it is a string and the pattern of the entry matches it in
   full. Each other target node gives one failure ([CNS-010]). The pattern is compiled with
   `iregexp.Compile` when the entries are built.

The key of a node is the list of the values of the key fields. A key field runs on
`jsontree.Array{node}`. It gives one value for each node that it selects. A field that selects no
value gives null. When the field has a prefix, a value that does not start with it gives null,
and another value loses the prefix. A node has one key for each combination of the values of its
fields, and it has no key when all values are null ([CNS-012]). The manifest has no key field that
selects several values for an `index` or an `is-unique` entry, so each node has one key there.
The rule is the same for each kind, so the code needs no special case.

A node of two context nodes gives one failure for one key ([CNS-017]). The code removes a failure
that has the same entry, location and key as an earlier failure. The key text is the list of the
values, each with a length, so two lists never give the same text.

### 5. The parse path

`checkDocument` runs the evaluator after `schemacheck.Check`:

```go
res, err := constraint.Run(constraint.Default, constraint.Entries(), tree)
if errors.Is(err, constraint.ErrWorkLimit) {
    return nil, oscalerr.NewParseLimitError(constraint.WorkLimitName, nil)
}
if res.Incomplete {
    return nil, oscalerr.NewParseLimitError(constraint.FailureLimitName, entriesOf(res.Failures))
}
if len(res.Failures) > 0 {
    return nil, oscalerr.NewValidationError(entriesOf(res.Failures))
}
```

`entriesOf` makes one `oscalerr.Failure` for each failure. The `Location` is `Path.String()`. The
`ConstraintID` is the `id`. The `Message` is `constraint <id> fails`. The check runs only when the
schema check passed ([PRS-015]). A schema failure therefore carries no entry with a
`ConstraintID`, and the same call gives `Valid` the verdict false ([CEV-005]).

The binding documents a limit that counts failures (decision 11), so a parse error carries at most
1,000 entries ([PRS-011]). A parse error that the work limit stopped carries no entry
([PRS-012]). `Valid` returns false for each of these errors, as it does for `json-depth`
([CEV-007.03]).

The typed parsers and `ParseFile` need no change, because each calls `checkDocument`.

### 6. The record of expected failures and the traceability record

The adapter calls the public API only, so it needs no code. The record of expected failures loses
the 239 `parse/` ids and the comment about them. A run that still lists a case that passes fails,
so the removal is the check.

The status of a requirement in `openspec/traceability.json` is `implemented` when this change
implements each rule that the requirement states. These requirements become `implemented`:
[CNS-006], [CNS-008], [CNS-010] to [CNS-017], [CNS-025] and [CNS-026]. [CNS-007], [CNS-018],
[CNS-023] and [CNS-024] state a rule for an element, so they stay `not-implemented` until issue
[#11]. [CNS-027] to [CNS-030] stay until issue [#30]. [CNS-015] keeps its exception for an
operation that a later requirement defines, so it is `implemented` now. [CNS-007] and [CNS-024]
state the element rule in the same requirement, so they are not. The traceability test does not
change, because the change adds no exported identifier.

### 7. Tests

1. Unit tests build entries from JSON text and run a group on a small tree. They cover each
   scenario of [CNS-008] to [CNS-017], [CNS-025] and [CNS-026] that a group decides, and each
   scenario of the new requirements.
2. A test for each rule of [CNS-017]: the location of a failure for a target node and for a
   context node of `has-cardinality`, one failure for one location and one key, and the scenarios
   of [CNS-017.03] and [CNS-024.01].
3. A document with nested controls and parts, so that an implementation with no deduplication
   fails for each kind. The corpus covers deduplication only for `allowed-values`: the cases
   `parse/nested-control-part-name` and `parse/nested-control-part-name-three-levels` fail without
   it. The new test checks one failure for each part and each entry, for controls nested to depth
   four.
4. A test that reads the manifest of the archive and checks the number of entries of each kind. It
   fails when a pin move adds a kind that no group handles.
5. `TestConformance` runs the 239 cases. Each case passes, and the record has no `parse/` id.
6. A benchmark in `internal/constraint` runs `Check` on the generated catalog of 10 MB of
   `internal/benchdoc`. It has a time budget. The budget is 30 seconds, the budget of
   `internal/query`. The first run records the measured time in the comment of the constant, as
   `internal/query` does.

CI does not run benchmarks. The test of [CEV-006.01] runs in CI.

### 8. The copy of the manifest

The file `internal/constraint/constraints.json` is a byte copy of `manifest/1.2.3/constraints.json`
and `go:embed` reads it. A test opens the pinned archive with `specartifact.Pinned` and compares
the bytes ([CEV-001.01]). The pin move of `DEVELOPING.md` gets a step that copies the file, and
`AGENTS.md` names the file in the gotcha about copies that nobody edits.

### 9. The query engine gives keys of a location table

The cost of a selection has two parts: the copy of the relative path of each node, and the text
of its location as a set key. For nested contexts, each of the two grows with the depth of the
node, so the work grows with the square of the depth ([QRY-009]).

`internal/query` gets a table of locations. The table holds each distinct location once, as a
parent key and one step, and a map finds the child key of a parent key and a step. One table
serves one call of `Check`, and one goroutine. The existing `Select` does not change, and its
callers do not change. The table gives three things:

1. A keyed run of a query on the tree. For each selected node it returns the value and a key. Two
   selections of one location in one table have the same key. A method of the table builds the
   full location of a key. The code calls it only for a node that gives a failure that it keeps.
   The code runs the document context queries this way, so a context node has a key and no copied
   path ([QRY-009]).
2. A keyed run from a start node that has a key ([QRY-010]). The run is on an array that holds the
   start node, as the code of decision 2 runs a target query, so a manifest query that begins with
   `$[0]` names the start node. The key of a selected node is the key of the start node followed
   by the steps after `$[0]`.
3. A comparison of two keys ([QRY-011]). It gives the order of `ComparePaths`, and it walks the
   parent links of the two keys. It builds no location. A group finds the first node of a key, and
   the sort of the failures, with this comparison.

The table counts the reads of its runs. A read is the same event that `selectCounting` counts for
the tests of [QRY-008]: a child that a run tests or enters in an enumeration, a child that it
finds by a lookup, and a step of a comparison, a match call or an existence test in a filter. The
sketch is: `Table`, `Key`, `Ref{Value, Key}`, `(*Table).Intern`, `(*Table).Path`,
`(*Table).Compare`, `(*Table).Reads` and `Query.SelectKeys`. The names are the choice of the
implementer.

Alternative: key a node by the address of its slice data. A scalar has no such address, and the
design would rely on how `jsontree` stores a value.

### 10. The work limit

The input of `Parse` is untrusted. The JSON reader accepts nesting to depth 1000, which is about
495 nested controls, and each nested control is a context node. The work of `Check` then grows
with the depth times the nodes, and the size of the document does not bound it. [PRS-010] lets the
binding document a resource limit. This change documents one, `constraint-work` ([CEV-007]):

1. The unit is one child that a query reads. A node that a query selects adds 32 units. A step
   that a comparison of two locations reads adds one. The table of decision 9 counts the reads of
   every query that the evaluation runs, and the steps of its comparisons. The evaluator counts
   the selections of every query.
2. The limit is 2,000 units for each node of the tree. `Run` counts the nodes of the tree once.
   `Default.Check` compares its count with the limit after each run of a query, and after each
   4,096 comparisons. Over the limit, it drops its partial result and returns `ErrWorkLimit`.
3. The measure grows with the document, because a catalog of any size has about the same work for
   each node. A fixed limit for all documents would reject a large normal catalog, or accept a
   deep small hostile document at a cost that is too high.
4. `docs/limits.md` gets the entry `constraint-work` with its name, value, measure and operations,
   and a test reads the file, as `internal/jsontree/limits_test.go` does.
5. Issue [#16] decides how a verified group reports its work.

The prototype gave these measures. The work per node is the count of units divided by the nodes of
the tree, and the time is that of the prototype without a limit:

| Document | Nodes | Work per node | Time |
|---|---|---|---|
| Catalog of 10 MB | 516,581 | 278 | 4.8 s |
| 3 nested controls, 2,000 parts | 10,034 | 345 | 0.08 s |
| 80 nested controls, 2,000 parts | 10,573 | 1,362 | 0.3 s |
| 400 nested controls, 2,000 parts | 12,813 | 4,846 | 1.2 s |
| 400 nested controls, 20,000 parts | 102,813 | 5,700 | 18 s |

The prototype counted the reads of all queries, and the selections of target queries only. With
the selections of all queries, the first row is 313 units for each node. Task 4.7 measures each
row again with the definition of [CEV-007]. The time is between 19 and 34 nanoseconds for each
unit in all five rows. A normal catalog uses
about 300 units for each node. The limit of 2,000 leaves a factor of six for a normal catalog, and
it stops a document with more than about 100 to 150 nested controls, depending on the shape of
the parts. A limit of 1,000 would halve the worst case and stop a document with more than about 50
nested controls. The documents of the corpus use at most 380 units for each node. The first row of
the table is the generated catalog of `internal/benchdoc`. It does not pass the schema check, so
the parse path does not reach the evaluator for it, and a test runs `Run` on it.

Alternative: a limit on the bytes of the input. It bounds the size but not the depth times the
size, so a small document with deep nesting still costs too much. Decision 12 says who bounds the
size.

### 11. The failure limit

A parse error that carries each failure holds one location for each failure. The memory of that
error grows with the failures times their depth, and a document of 10 MB can have more than a
million failures. [PRS-011] lets the binding document a limit on the entries ([CEV-008]):

1. The limit is `constraint-failures`, with the value 1,000. It counts the structured entries of
   the parse error, and it applies to the operations that run the parse path.
2. A group keeps each failure as a short record: the index of its entry, the key of its node
   (decision 9) and the key of the failure. It builds no location. `Default.Check` removes the
   duplicates, sorts the records by location with `Table.Compare` and by entry order, and builds
   the locations of the first 1,000 records. The memory of the records grows with the nodes and
   the entries, as the memory of the tree does.
3. `Result.Incomplete` is true when the records are more than 1,000. The parse error then carries
   the 1,000 entries, names the limit, and states that its list is incomplete ([PRS-011],
   [PRS-012]). 1,000 is over the minimum of 100 that [PRS-012] sets.
4. The 1,000 entries are the first 1,000 in the order of [CEV-004]. A document with 1,000 failures
   or fewer gets each of them. No case of the corpus expects more than 10 entries, so the cases do
   not change.
5. A value of 100 would give a smaller error and less to the caller. The owner chose 1,000.
6. The error that carries 1,000 locations holds about 10 MB at depth 1,000 (a review measured
   8.4 MB at depth 800), and less than 1 MB at depth 10.

### 12. No limit on the bytes of the input

[PRS-010] lets the binding limit the bytes of the input. The binding sets none. The caller knows
its memory and its documents, so the caller sets the limit:

1. A library cannot know the memory budget of the process that uses it. Each value is too high for
   one caller and too low for another, and a caller cannot raise it. The largest real document
   that the sibling bindings measure is the NIST SP 800-53 rev5 catalog, 10.4 MB of JSON.
2. The caller sets the limit before the parse at no cost. `Parse` and `ParseString` take bytes that
   the caller already holds, so the caller caps the read, for example with `io.LimitReader` or
   `http.MaxBytesReader`. For `ParseFile`, the caller reads the size with `os.Stat` first. A pipe
   or a file under `/proc` reports size 0, so a caller with such an input reads it through
   `io.LimitReader` and calls `Parse`. A file that grows between the check and the read is a
   known gap of that check. The typed parsers are the same case as `Parse`. A caller of
   `json.Unmarshal` or of a `json.Decoder` on a document wrapper caps the bytes or the stream
   before the call, because `json.Decoder` buffers the whole value first.
3. The TypeScript binding and the Python binding set no limit on the bytes and no limit on the
   entries of a parse error.
4. This change bounds what it adds, relative to the input: the work of the constraint check
   (decision 10) and the entries that it gives (decision 11). With a limit B on the bytes from the
   caller, the constraint check costs at most about 10 microseconds for each byte, at 6.5 bytes
   for each node. A node of 4 bytes, for example an item of a list of short strings, gives about
   17 microseconds. `docs/limits.md` states this. Task 4.7 measures it again.
5. This change does not change the schema check. For adversarial input, the schema check has
   costs that a limit on the bytes does not bound. They exist today. Issue [#34] tracks them, and
   `docs/limits.md` states them as facts. The measures are from scratch copies:
   - The memory grows with the faults times their depth, because the JSON Schema library
     (`github.com/santhosh-tekuri/jsonschema/v6`, version 6.0.3) copies the location of each
     error and returns the tree of all errors. 490 nested groups with faulty `props` took 518 MB
     for 18 KB, and 2.5 GB for 42 KB. At depth 4, 200,000 faults in 2.6 MB took 323 MB.
   - The time is quadratic for an object with many unknown members: 100,000 members in 1.1 MB
     took 10.7 seconds.
   - The parse error of the schema check has no limit on its entries.

## Risks / Trade-offs

1. [The 239 cases do not cover each rule] → The corpus covers deduplication only for
   `allowed-values`. Decision 7 adds tests for the deduplication of the other kinds and for each
   rule of [CNS-017].
2. [The run time is over the budget, because each of the 319 entries runs its queries on the whole
   tree] → The step `entries` of `BenchmarkManifest` in `internal/query` already runs the context,
   target, key-field and test queries of each entry. Its measured time is 3.0 seconds. The rules of
   the kinds add a sort and a map. If the benchmark of this change fails the budget, the code
   memoizes the context nodes of each distinct list of document context queries for one call of
   `Check`. This lowers the count of reads of [CEV-007], so the measure of decision 10 is made
   again and the requirement changes if its values change.
3. [A target node holds no string, and the contract does not state the result for it] → The code
   follows the evaluator of the archive: the node has no value. A key field gives null for it, and
   no listed value is equal to it. The evaluator does not panic. The pinned contract is silent on
   this case. Store issue [#203] reports it.
4. [The input is untrusted, and a descendant target query selects a node once for each ancestor
   context node] → Decision 9 removes the cost of a copy and of a location text for each selection.
   The count of selections stays the depth times the nodes, so decision 10 limits the work. At the
   limit, one node of the tree costs at most about 70 microseconds, so a hostile document stops
   after about 35 seconds at the density of the generated catalog (19 bytes for each node), and
   after about 105 seconds at 6.5 bytes for each node, where a normal catalog of 10 MB takes about 5
   seconds. The binding sets no limit on the bytes, so the absolute time is the cost of one byte
   times the size that the caller accepts (decision 12). A node of 4 bytes costs about 17
   microseconds for each byte, and a document of 10 MB then takes about 170 seconds. The weight of
   32 and the cost of a unit come from a prototype. Task 4.7 measures them again. The owner of this
   repository chose the value of 2,000 with this table.
5. [A pin move adds a kind or a member that this code does not read] → The test of decision 7,
   item 4, fails, and `Entries` panics for a kind that it does not know.
6. [The memory of the failures] → A location of a deep node has one step for each level, so a
   result that holds each failure with its location grows with the failures times their depth, and
   the work limit does not count it. A prototype that did this held 1.6 GB for 200,000 failing
   parts at depth 60. Decision 11 keeps each failure as a short record until the sort, and builds
   the locations of the first 1,000 only. [CEV-008.03] is the test. The limit of decision 11
   applies to the entries of constraint failures. The schema check has no such limit, and its
   memory and time for adversarial input are outside this change (decision 12, item 5).

[#9]: https://github.com/cairn-proofs/oscal-bindings-go/issues/9
[#10]: https://github.com/cairn-proofs/oscal-bindings-go/issues/10
[#11]: https://github.com/cairn-proofs/oscal-bindings-go/issues/11
[#16]: https://github.com/cairn-proofs/oscal-bindings-go/issues/16
[#30]: https://github.com/cairn-proofs/oscal-bindings-go/issues/30
[CEV-001]: specs/constraint-evaluation/spec.md#requirement-cev-001-the-evaluated-manifest-is-the-one-of-the-pinned-archive
[CEV-001.01]: specs/constraint-evaluation/spec.md#requirement-cev-001-the-evaluated-manifest-is-the-one-of-the-pinned-archive
[CEV-002.01]: specs/constraint-evaluation/spec.md#requirement-cev-002-one-interface-evaluates-the-entries-on-a-tree
[CEV-003]: specs/constraint-evaluation/spec.md#requirement-cev-003-an-entry-with-no-id-or-no-context-node-gives-no-failure
[CEV-004]: specs/constraint-evaluation/spec.md#requirement-cev-004-the-failures-are-in-the-order-of-their-locations
[CEV-005]: specs/constraint-evaluation/spec.md#requirement-cev-005-a-failure-is-an-entry-of-the-parse-error
[CEV-006]: specs/constraint-evaluation/spec.md#requirement-cev-006-the-work-of-an-evaluation-does-not-compare-each-node-with-each-other-node
[QRY-009]: specs/query-engine/spec.md#requirement-qry-009-a-query-can-select-nodes-as-keys-of-a-location-table
[CEV-007]: specs/constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[CEV-008]: specs/constraint-evaluation/spec.md#requirement-cev-008-a-parse-error-carries-at-most-1000-entries
[CEV-008.03]: specs/constraint-evaluation/spec.md#requirement-cev-008-a-parse-error-carries-at-most-1000-entries
[CEV-007.03]: specs/constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
[CEV-006.01]: specs/constraint-evaluation/spec.md#requirement-cev-006-the-work-of-an-evaluation-does-not-compare-each-node-with-each-other-node
[CEV-006.02]: specs/constraint-evaluation/spec.md#requirement-cev-006-the-work-of-an-evaluation-does-not-compare-each-node-with-each-other-node
[CNS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-006-a-binding-evaluates-the-queries-of-the-manifest-as-rfc-9535-defines
[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[CNS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-008-an-allowed-values-entry-checks-the-value-against-its-applicable-set
[CNS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-010-a-matches-entry-checks-the-full-value-against-its-pattern
[CNS-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-011-a-has-cardinality-entry-counts-the-target-nodes-of-each-context-node
[CNS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-012-a-key-is-the-list-of-the-values-of-the-key-fields
[CNS-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-013-an-is-unique-entry-fails-for-target-nodes-with-the-same-key
[CNS-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-014-an-index-holds-the-keys-of-each-index-entry-with-the-same-name
[CNS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-015-an-index-has-key-entry-fails-for-a-key-that-is-not-in-the-index
[CNS-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-016-an-expect-entry-fails-for-a-target-node-that-its-test-does-not-select
[CNS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-017-a-document-meets-the-manifest-when-no-entry-fails-for-it
[CNS-017.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-017-a-document-meets-the-manifest-when-no-entry-fails-for-it
[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[CNS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-023-the-element-queries-of-a-single-or-many-type-are-those-of-its-item-type
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-024.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-025]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-025-an-allowed-values-entry-compares-values-character-for-character
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order
[CNS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-028-check-the-entries-that-read-another-document
[PRS-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-011-a-binding-can-limit-the-structured-entries-of-a-parse-error
[PRS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-015-a-constraint-failure-is-a-parse-failure-that-names-its-constraint
[SRF-020]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-020-a-binding-that-runs-the-shipped-evaluator-keeps-its-files-unchanged-and-records-them
[#203]: https://github.com/cairn-proofs/oscal-bindings-specs/issues/203
[CNS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-027-an-index-entry-that-reads-another-document-holds-the-queries-of-that-part
[CNS-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-030-an-unresolved-document-link-gives-no-failure-or-an-error-in-strict-mode
[QRY-010]: specs/query-engine/spec.md#requirement-qry-010-a-keyed-run-can-start-at-a-node-that-has-a-key
[QRY-011]: specs/query-engine/spec.md#requirement-qry-011-the-table-compares-two-keys-as-the-function-of-qry-007-compares-locations
[#34]: https://github.com/cairn-proofs/oscal-bindings-go/issues/34
