# Performance of oscal-bindings-go

This file holds the performance numbers of the project. A pull request that changes a number updates this file in the
same change. Other files point here.

Times depend on the machine, so compare a time only with a run from the same machine. The allocation numbers do not move
with the machine. The measures are from an Intel Core Ultra 7 165H, Go 1.27.4, spec artifact 0.11.0+oscal.1.2.3. The large
document is the NIST SP 800-53 rev5 catalog at commit `78650f02ad93` of `usnistgov/oscal-content` (10.4 MB, 184,785 nodes).
It has no schema failure and no constraint failure.

## Contents

1. [Parse, validity check and serialization](#parse-validity-check-and-serialization)
2. [Why the constraint check is the largest cost](#why-the-constraint-check-is-the-largest-cost)
3. [How to measure](#how-to-measure)

## Parse, validity check and serialization

| Case | Time | Allocated | Retained |
|---|---:|---:|---:|
| `Parse`, `minimal-catalog` (235 B) | 0.2 ms | 464 KB | 0.6 KB |
| `Parse`, `system-security-plan` (21.6 KB) | 3.1 ms | 1.7 MB | 24 KB |
| `Parse`, NIST catalog | 1.31 s | 401 MB | 8.8 MB |
| `Valid`, NIST catalog | 1.29 s | 396 MB | - |
| `Serialize`, NIST catalog (compact, 4.7 MB) | 19 ms | 25 MB | - |

The peak memory from the system for the whole run is about 150 MB.

The stages of a `Parse` of the NIST catalog:

| Stage | Time | Allocated |
|---|---:|---:|
| Read the bytes into a tree | 39 ms | 31 MB |
| Check the tree against the schema | 125 ms | 98 MB |
| Check the tree against the constraint manifest | 1,103 ms | 267 MB |

The manifest check is about 85% of the time of a `Parse`.

## Why the constraint check is the largest cost

The check runs the 319 entries of the manifest. Each entry first selects its context nodes with its document context
query. The NIST catalog gives these facts:

1. The manifest has 437 document context queries in its entries. 154 of them are distinct, and 146 of the distinct ones
   have a descendant segment (`..`).
2. The evaluator runs each query on its own. A descendant segment reads every node under its start. So the evaluation
   reads each of the 184,785 nodes about 300 times. The count is 55.6 million units of work, 301 for each node, at about
   19 ns for each unit.
3. A profile puts about 78% of the check in the selection of the context nodes. The selection of the target nodes is
   about 16%. The garbage collector takes about 15% of the processor time of the whole run.
4. The check also has a fixed cost for each call. A document of 8 nodes takes 0.34 ms and 467 KB, in 4,708 allocations.
   That is about 1 KB and 15 allocations for each of the 319 entries. A `Parse` of a document of 235 bytes takes 0.2 ms,
   and most of that is this cost.

The Python binding does the same check on the same catalog in about 113 ms, on a different machine. It numbers the nodes
in one walk, records only the nodes that have a name that a descendant segment uses (100 names), and finds the nodes of a
segment by binary search. No design change of this kind has been made in this binding yet.

## How to measure

1. `go run ./internal/cmd/bench` prints the results as Markdown. It reads the documents of the corpus of the pinned
   archive and the NIST catalog. It downloads the catalog once, checks its sha256, and keeps it in the user cache
   directory. Each case checks its own outcome before it is timed.
2. `go run ./internal/cmd/bench -json tmp/base.json` also writes the results as JSON. Run it on `main`, switch to the
   branch, and run `go run ./internal/cmd/bench -baseline tmp/base.json` to add the change of each row.
3. `go run ./internal/cmd/bench -quick` is a short run that checks that the command works. It gives no numbers to keep.
4. Timing is not a test. `go test -v -run TestMeasureTheWork ./internal/constraint` prints the units of work of the
   adversarial documents that `constraint-work` bounds. See `docs/limits.md`.
