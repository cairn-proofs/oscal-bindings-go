# Performance of oscal-bindings-go

This file holds the performance numbers of the project. A pull request that changes a number updates this file in the
same change. Other files point here.

Times depend on the machine, so compare a time only with a run from the same machine. The allocation numbers do not move
with the machine. The measures are from an Intel Core Ultra 7 165H, Go 1.27.4, spec artifact 0.11.0+oscal.1.2.3. The large
document is the NIST SP 800-53 rev5 catalog at commit `78650f02ad93` of `usnistgov/oscal-content` (10.4 MB, 184,785 nodes).
It has no schema failure and no constraint failure.

## Contents

1. [Parse, validity check and serialization](#parse-validity-check-and-serialization)
2. [The constraint check](#the-constraint-check)
3. [Resolve many references of one document](#resolve-many-references-of-one-document)
4. [How to measure](#how-to-measure)

## Parse, validity check and serialization

| Case | Time | Allocated | Retained |
|---|---:|---:|---:|
| `Parse`, `minimal-catalog` (235 B) | 49 µs | 56 KB | 0.6 KB |
| `Parse`, `catalog` (15.5 KB) | 0.36 ms | 285 KB | 17 KB |
| `Parse`, `system-security-plan` (21.6 KB) | 0.62 ms | 490 KB | 24 KB |
| `Parse`, NIST catalog | 0.33 s | 208 MB | 8.8 MB |
| `Valid`, NIST catalog | 0.32 s | 203 MB | - |
| `Serialize`, NIST catalog (compact, 4.7 MB) | 19 ms | 25 MB | - |

The peak memory from the system for the whole run is about 163 MB.

The stages of a `Parse` of the NIST catalog:

| Stage | Time | Allocated |
|---|---:|---:|
| Read the bytes into a tree | 37 ms | 31 MB |
| Check the tree against the schema | 116 ms | 98 MB |
| Check the tree against the constraint manifest | 147 ms | 73 MB |

The manifest check is about 45% of the time of a `Parse` of the catalog, and it costs 62 units of `constraint-work` for
each node (see [limits.md](limits.md#constraint-work)).

## The constraint check

The check runs the 319 entries of the manifest on a tree that passed the schema check:

1. It reads the tree once with the 154 distinct document context queries of all entries, as one union. An entry takes the
   context nodes of its queries from that read.
2. For each entry, it runs the target queries on each context node. A descendant segment keeps its state active for the
   subtree where it starts, and the evaluator finds the nodes that a segment with a name selector selects by a lookup of
   the member name. A query gives its evaluator back to a pool, so a run that selects a few nodes allocates no scratch
   lists.
3. A key field and an `expect` test select values with no location, and a node that can fail gets its location from
   the table, where the table finds a child by its parent and its position.
4. It groups the failures, sorts them by location and builds the locations of the first 1,000.

For the NIST catalog, the check takes 147 ms and allocates 73 MB.

## Resolve many references of one document

`ResolveImport`, `ResolveDocumentLink` and `ResolveLink` keep nothing between calls. Each call writes the document with
`Serialize` in the compact form and reads the JSON again. `ResolveLink` also selects the links of the whole document.
One call therefore costs time and memory in proportion to the size of the document, and N calls on one document cost N
times that size. For the NIST catalog, one call costs about as much as one serialization and one read of the JSON; this
document gives no number for the call. A caller that resolves many references of one large document can first resolve
the references that it needs and then read the results, or split the document. The package offers no cache of the tree.

## How to measure

1. `go run ./internal/cmd/bench` prints the results as Markdown. It reads the documents of the corpus of the pinned
   archive and the NIST catalog. It downloads the catalog once, checks its sha256, and keeps it in the user cache
   directory. Each case checks its own outcome before it is timed.
2. `go run ./internal/cmd/bench -json tmp/base.json` also writes the results as JSON. Run it on `main`, switch to the
   branch, and run `go run ./internal/cmd/bench -baseline tmp/base.json` to add the change of each row.
3. `go run ./internal/cmd/bench -quick` is a short run that checks that the command works. It gives no numbers to keep.
4. Timing is not a test. `go test -v -run TestMeasureTheWork ./internal/constraint` prints the units of work of the
   adversarial documents that `constraint-work` bounds. See `docs/limits.md`.
