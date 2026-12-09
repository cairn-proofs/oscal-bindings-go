# Proposal

## Why

A `Parse` of the NIST SP 800-53 rev5 catalog (10.4 MB) takes 1.31 s, and the check of the
constraint manifest is 1.10 s of that. The Python binding does the same check on the same catalog
in about 113 ms, on a different machine. The first measure of the Go binding used a generated
catalog that fails the schema, so the 3.6 s in the pull request of the change
`apply-constraint-manifest` did not describe a valid document.

A profile of the check gives three causes:

1. Each of the 319 entries reads the whole tree for its document context queries. The manifest has
   437 such queries, and 154 are distinct. 146 of the distinct queries have a descendant segment,
   so the check reads each node about 300 times.
2. Each run of a query makes an evaluator with its scratch lists, and the check runs a target
   query for each context node. This is 49% of the allocation, and the garbage collector takes
   about 30% of the processor time.
3. The evaluator copies each active descendant state into the set of each child and tests it
   there. With 146 descendant states, that is about 150 tests for each node.

The request in issue [#35] and the review of the pull request of `apply-constraint-manifest` ask
for a benchmark on a valid catalog of the size that issue [#9] names. The binding now has
`internal/cmd/bench` and `PERFORMANCE.md` for that. The scenario CEV-007.01 still names the
generated catalog, and it must name the NIST catalog.

## What Changes

1. `internal/query` adds `SelectKeysEach`. It reads the tree once with a union of queries, and it
   returns the nodes of each query ([QRY-012]).
2. The evaluator keeps a descendant state active for the whole subtree where it starts. It finds
   the states that a member selects by a lookup of the name. It gives its scratch lists back to a
   pool.
3. `internal/constraint` reads the tree once for the distinct document context queries of all
   entries. An entry takes the nodes of its queries from the result ([CEV-009]).
4. The scenario CEV-007.01 uses the NIST SP 800-53 rev5 catalog at a pinned commit. A new internal
   package `internal/nistcatalog` gives its bytes, checked by sha256, from a cache. The test needs
   network access on its first run, as the tests that need the pinned archive do.
5. `docs/limits.md`, `PERFORMANCE.md` and the comment of `WorkPerNode` state the measures of the
   NIST catalog.

The change does not change the work limit of 2,000 units for each node, the units, the order of the
failures, or the failures of any document. A test compares the failures of each JSON document of
the corpus with and without the shared read.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `query-engine`: a union of queries can give the nodes of each query in one read.
- `constraint-evaluation`: the entries share one read of the tree for their document context
  queries, and the scenario CEV-007.01 names the NIST catalog.

## Impact

1. `internal/query`, `internal/constraint`, `internal/cmd/bench`, and the new package
   `internal/nistcatalog`.
2. `oscal/v1` does not change. `openspec/traceability.json` does not change.
3. A `Parse` of the NIST catalog takes 0.36 s, and the manifest check takes 186 ms. A document of
   235 bytes takes 49 µs, not 211 µs.
4. The units of work of a normal catalog fall from about 300 to about 60 for each node, because
   the shared read counts each child once. The limit of 2,000 units for each node stays. The
   adversarial documents of [CEV-007.02] and [CEV-008.03] keep their results.

[#9]: https://github.com/cairn-proofs/oscal-bindings-go/issues/9
[#35]: https://github.com/cairn-proofs/oscal-bindings-go/issues/35
[QRY-012]: specs/query-engine/spec.md#requirement-qry-012-a-union-of-queries-gives-the-nodes-of-each-query-in-one-read
[CEV-009]: specs/constraint-evaluation/spec.md#requirement-cev-009-the-entries-share-one-read-of-the-tree-for-their-document-context-queries
[CEV-007.02]: ../../specs/constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[CEV-008.03]: ../../specs/constraint-evaluation/spec.md#requirement-cev-008-a-parse-error-carries-at-most-1000-entries
