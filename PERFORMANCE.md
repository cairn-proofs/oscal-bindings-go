# Performance of oscal-bindings-go

This file holds the performance numbers of the project. A pull request that changes a number updates this file in the
same change. Other files point here.

Times depend on the machine, so compare a time only with a run from the same machine. The allocation numbers do not move
with the machine. The measures are from an Intel Core Ultra 7 165H, Go 1.27.4, spec artifact 0.11.0+oscal.1.2.3. The large
document is the NIST SP 800-53 rev5 catalog at commit `78650f02ad93` of `usnistgov/oscal-content` (10.4 MB, 184,785 nodes).
It has no schema failure and no constraint failure.

## Contents

1. [Parse, validity check and serialization](#parse-validity-check-and-serialization)
2. [The cost of the constraint check](#the-cost-of-the-constraint-check)
3. [How to measure](#how-to-measure)

## Parse, validity check and serialization

| Case | Time | Allocated | Retained |
|---|---:|---:|---:|
| `Parse`, `minimal-catalog` (235 B) | 49 µs | 56 KB | 0.6 KB |
| `Parse`, `catalog` (15.5 KB) | 0.37 ms | 293 KB | 17 KB |
| `Parse`, `system-security-plan` (21.6 KB) | 0.67 ms | 524 KB | 24 KB |
| `Parse`, NIST catalog | 0.36 s | 218 MB | 8.8 MB |
| `Valid`, NIST catalog | 0.35 s | 213 MB | - |
| `Serialize`, NIST catalog (compact, 4.7 MB) | 18 ms | 25 MB | - |

The peak memory from the system for the whole run is about 165 MB.

The stages of a `Parse` of the NIST catalog:

| Stage | Time | Allocated |
|---|---:|---:|
| Read the bytes into a tree | 37 ms | 31 MB |
| Check the tree against the schema | 118 ms | 98 MB |
| Check the tree against the constraint manifest | 186 ms | 84 MB |

The manifest check is about half of the time of a `Parse`. It is 301 units of `constraint-work` for each node before the
change below, and 62 units for each node after it.

## The cost of the constraint check

The check runs the 319 entries of the manifest. Each entry selects its context nodes with its document context queries,
and then runs its target queries on each context node. The first version gave these costs for the NIST catalog
(184,785 nodes):

1. The manifest has 437 document context queries in its entries. 154 of them are distinct, and 146 of the distinct ones
   have a descendant segment (`..`). Each entry ran its queries on its own, and a descendant segment reads every node
   under its start. So the check read each node about 300 times. A profile put about 78% of the check in the selection
   of the context nodes.
2. Each run of a query made an evaluator with its scratch lists. A target query runs on each context node, so the
   allocation was 49% of all bytes that the check allocated, and the garbage collector took about 30% of the processor
   time. A document of 8 nodes took 0.34 ms and 467 KB, mostly for this.
3. The evaluator copied each active descendant state into the set of each child, and it tested each of them. With 146
   descendant states, that is about 150 tests for each node.

Three changes removed most of that cost:

1. The check reads the tree one time with the distinct document context queries of all entries, as one union
   (`SelectKeysEach`, [QRY-012] and [CEV-009]). An entry takes the nodes of its queries from the result.
2. A descendant state stays active for the whole subtree where it starts. The evaluator finds the states that a member
   selects by a lookup of its name, and it does not copy or test the states that cannot select it.
3. A query gives its evaluator back to a pool, so a run that selects a few nodes allocates no scratch lists.

| Measure, NIST catalog | Before | After |
|---|---:|---:|
| `Parse` | 1.31 s | 0.36 s |
| Manifest check | 1,103 ms | 186 ms |
| Allocated by `Parse` | 401 MB | 218 MB |
| Allocated by the manifest check | 267 MB | 84 MB |
| `Parse`, `minimal-catalog` | 211 µs, 464 KB | 49 µs, 56 KB |
| `Parse`, `system-security-plan` | 3.1 ms | 0.67 ms |

The Python binding does the same check on the same catalog in about 113 ms, on a different machine.

## How to measure

1. `go run ./internal/cmd/bench` prints the results as Markdown. It reads the documents of the corpus of the pinned
   archive and the NIST catalog. It downloads the catalog once, checks its sha256, and keeps it in the user cache
   directory. Each case checks its own outcome before it is timed.
2. `go run ./internal/cmd/bench -json tmp/base.json` also writes the results as JSON. Run it on `main`, switch to the
   branch, and run `go run ./internal/cmd/bench -baseline tmp/base.json` to add the change of each row.
3. `go run ./internal/cmd/bench -quick` is a short run that checks that the command works. It gives no numbers to keep.
4. Timing is not a test. `go test -v -run TestMeasureTheWork ./internal/constraint` prints the units of work of the
   adversarial documents that `constraint-work` bounds. See `docs/limits.md`.
