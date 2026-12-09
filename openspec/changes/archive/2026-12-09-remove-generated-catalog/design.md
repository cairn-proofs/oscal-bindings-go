# Design

## Context

The generated catalog gave a document of a chosen size to the benchmarks. Its shape was written by
hand and never checked. The corpus and the NIST catalog give real, valid documents.

## Goals / Non-Goals

**Goals:**

1. No test or benchmark reads a document that fails the schema.
2. A scaling benchmark still has one shape at four sizes.

**Non-Goals:**

1. A scale document in the corpus. Issue 205 of the contract store asks for adversarial
   documents. A binding keeps its own time and memory budgets.

## Decisions

### 1. The corpus for correctness, the NIST catalog for scale

A test of selection runs on each JSON document of the corpus and on the NIST catalog. The corpus
has 455 JSON documents of the eight document types, so its queries select nodes in different
shapes. The NIST catalog has the size of a real catalog. A test that counts the queries which
select a node requires at least 100 of the 557 distinct queries.

### 2. Prefixes of the groups for scaling

`Scaled` takes the first top-level groups of the NIST catalog, until their size reaches the
fraction of the size of all groups. The other members of the catalog stay in each prefix, so the
smallest catalog is about 0.7 MB and the largest is the whole catalog in compact form, 4.9 MB. A
prefix of the groups is a valid catalog. The benchmark compares the time for each MB at the
smallest and the largest size, as before.

### 3. The budget

The budget of `BenchmarkManifest` is 10 times the slowest step, rounded up to a whole second.
The slowest step takes 1.13 s on the NIST catalog, so the budget is 12 s.

## Risks / Trade-offs

1. [A scaling benchmark reads 4.9 MB, not 10 MB] → The compact form of the catalog is 4.9 MB. The
   test of linear time needs a ratio of sizes, and 0.7 MB to 4.9 MB gives a ratio of 7.
