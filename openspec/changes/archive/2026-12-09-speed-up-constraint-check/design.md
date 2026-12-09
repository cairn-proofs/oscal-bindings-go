# Design

## Context

The check of the manifest costs 1.10 s of the 1.31 s of a `Parse` of the NIST SP 800-53 rev5
catalog. `PERFORMANCE.md` has the profile. The cost has three causes: each entry reads the whole
tree for its context, each run of a query allocates its scratch lists, and the evaluator copies
each active descendant state into the set of each child.

The change keeps the semantics of the evaluator, the units of [CEV-007] and the order of the
failures. It changes how many times the tree is read, and how a descendant segment finds its nodes.

## Goals / Non-Goals

**Goals:**

1. A `Parse` of the NIST catalog takes less than half of its present time.
2. The failures of each document stay the same.

**Non-Goals:**

1. A change of the limit of 2,000 units for each node. Issue [#35] tracks the open question of the
   limit.
2. A change of the generated catalog of `internal/benchdoc`. The benchmarks of `internal/jsontree`
   and `internal/query` use it, and they do not check it against the schema.

## Decisions

### 1. One read for the distinct document context queries

`Compile` already builds one automaton for a union of queries, with one accept state for each
query. The accept state now holds the number of its query. `SelectKeysEach` runs the union and
adds each selected node to the list of the queries whose accept states hold it.

`Check` collects the distinct texts of the document context queries of all entries, in the order
of their first use, and compiles one union. The compiled union is cached by its texts, so a call of
`Check` does not compile it again. The `Entry` has a new member `ContextTexts`. An entry that has
none, such as an entry that a test builds, runs its own `Context`. This keeps the fallback that the
tests use.

An entry with one text takes the list of that text. An entry with more than one text joins the
lists, and removes a node that two lists hold, with a set of keys. The units of the selected nodes
stay: each use of a list by an entry adds the length of the list. Only the reads change, because
the shared read counts each child once.

Alternative: a cache of the result of each text, with one read for each distinct text. It gives 154
reads, not 1. The measure of the union alone was 174 ms for 154 queries, against 397 ms for 154
separate reads.

Alternative: a numbered walk with an index of the nodes by member name, as the Python binding
does. It stores a record for each node, and it changes what a read of a child means in [CEV-007].
The union needs neither.

### 2. A descendant state stays active for its subtree

A descendant state that arrives at a node is active until the visit of that node ends. A child
takes the next state of an active state with a name selector by a lookup of the name of the child
in a table that `Compile` builds. It tests the active states with another selector one by one,
because a filter must run on the child. An active state is not copied into the set of each child.
A node is visited when its set is not empty or a descendant state is active.

The reads count the children that the evaluator enumerates, as before, so [QRY-008] and the tests
of the reads stay valid. The differential test of the automaton against a reference evaluator
checks the change on 2,000 generated trees that have descendant segments and unions.

### 3. A pool of evaluators

A compiled query keeps a `sync.Pool` of evaluators. A call takes one, and gives it back without
the result and the table. The scratch lists keep their capacity. A call that selects a few nodes
then allocates no scratch list. A query can run on several goroutines at one time, as the
comment of `Select` states, and a pool does not break that.

### 4. The tests

1. `TestEachAgainstSeparateRuns`, `TestEachReadsTheTreeOnce` and `TestEachNilRoot` check
   [QRY-012].
2. `TestSharedContextsReadTheTreeOnce` and `TestSharedContextsGiveTheSameFailures` check
   [CEV-009]. The second test strips `ContextTexts` from a copy of the entries, so the copy runs
   the old path, and it compares the failures of both for each JSON document of the corpus.
3. `TestWorkLimitCatalog` reads the NIST catalog from `internal/nistcatalog`. `TestMeasureTheWork`
   uses it for the first row of its table.

### 5. The NIST catalog

`internal/nistcatalog` holds the commit, the sha256 and the URL of the file at that commit, as the
Python binding pins it. `Bytes` reads the user cache directory first, downloads the file when it is
missing, and fails when the hash is not the pinned hash. `internal/cmd/bench` uses it too.

## Risks / Trade-offs

1. [The lists of all distinct queries are in memory during the check] → A node is in the lists of
   at most the queries that end in its name. A list holds 24 bytes for each node. The peak heap
   tests of [CEV-007.02] and [CEV-008.03] pass.
2. [The units of a normal catalog fall from 301 to 62 for each node] → The limit stays 2,000, and
   it still stops the documents that cost more than 2,000 units for each node. The adversarial
   documents of the tests give the same results. The factor between a normal catalog and the limit
   grows from six to more than 30. Issue [#35] holds the question whether 2,000 is the right value.
3. [A test needs the network for the NIST catalog] → The tests that need the pinned archive have
   the same need on their first run, and CI has network access.

[#35]: https://github.com/cairn-proofs/oscal-bindings-go/issues/35
[CEV-007]: specs/constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[CEV-009]: specs/constraint-evaluation/spec.md#requirement-cev-009-the-entries-share-one-read-of-the-tree-for-their-document-context-queries
[QRY-012]: specs/query-engine/spec.md#requirement-qry-012-a-union-of-queries-gives-the-nodes-of-each-query-in-one-read
[QRY-008]: ../../specs/query-engine/spec.md#requirement-qry-008-the-work-of-a-query-is-linear-in-the-nodes-that-it-reaches
