# Proposal

## Why

The generated catalog of `internal/benchdoc` is not a valid OSCAL catalog. It writes `groups` and
`controls` in one group, and the pinned schema allows only one of them. No test checked it against
the schema, so the benchmarks of `internal/jsontree` and `internal/query`, the tests of selection,
and the scenarios QRY-012 and CEV-009 read a document that `Parse` rejects. The change
`speed-up-constraint-check` replaced the generated catalog in the scenario CEV-007.01 with the
NIST SP 800-53 rev5 catalog, and issue [#35] and its review asked for the same everywhere.

The corpus of the pinned archive holds copies of the NIST example documents, and it fits the tests
of correctness. Of the 557 distinct queries of the manifest, 135 select a node in the corpus and 25
in the NIST catalog. The corpus does not fit a test of scale: its largest document has 21 KB.

## What Changes

1. The tests of selection read each JSON document of the corpus and the NIST catalog.
2. The benchmarks of scaling read prefixes of the groups of the NIST catalog (`Scaled` in
   `internal/nistcatalog`), in proportion 1/8, 1/4, 1/2 and all. Each prefix is a valid catalog.
3. The package `internal/benchdoc` is deleted.
4. The scenarios QRY-012.01, QRY-012.02 and CEV-009.01 name the corpus and the NIST catalog, not a
   generated catalog.

The change adds no behavior of the code. The tests run on more documents, and on valid ones.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `query-engine`: the scenarios of QRY-012 name the documents that they run on.
- `constraint-evaluation`: the scenario CEV-009.01 names the documents that it runs on.

## Impact

1. `internal/query`, `internal/constraint`, `internal/jsontree` and `internal/nistcatalog` change
   in their tests and benchmarks. `internal/benchdoc` is gone.
2. `BenchmarkManifest` takes 1.13 s for its slowest step on the NIST catalog, and the budget is
   12 s, not 30 s.
3. The tests and the benchmarks need the NIST catalog, which `internal/nistcatalog` downloads once.
   They already need the pinned archive.

[#35]: https://github.com/cairn-proofs/oscal-bindings-go/issues/35
