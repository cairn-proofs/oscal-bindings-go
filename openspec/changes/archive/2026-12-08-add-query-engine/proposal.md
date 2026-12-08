# Proposal

## Why

Issue [#9], a part of [#1], adds the query engine for the constraint manifest. The manifest holds
6,025 queries, and 557 of them are distinct. The issue counts 6,023 and 556, and does not count the
two queries of the `remote` member of one entry. A binding evaluates the queries and does not
implement Metapath ([CNS-006]). The constraint kinds of issue [#10] need the engine. Issue [#10]
depends on this change.

The pilot of the Dafny checker was quadratic. It took more than 9 minutes on a catalog of 10 MB.
The engine must not repeat work.

## What Changes

1. A new internal package `internal/query` compiles a query and selects nodes from a tree
   ([JTR-001]). The package has one interface. The interface takes the tree and returns the nodes
   with their locations ([JTR-004]).
2. The engine supports the syntax that the pinned manifest uses: name, index and wildcard
   selectors, child and descendant segments, and filters. A filter has `==`, `&&`, `||`, `!`,
   parentheses, existence tests and `match()`. The engine gives a compile error for any other
   syntax. A test compiles each distinct query of the manifest.
3. The engine gives each node once. A union of queries gives each node once ([CNS-006]). Two
   selections are the same node when their locations are the same ([CNS-024]).
4. The engine reads the tree in one pass for a query or for a union of queries. It does not scan a
   list to find a node.
5. One function orders two locations ([CNS-026]). Issue [#10] sorts nodes of the same key with it.
6. A new internal package `internal/iregexp` maps an I-Regexp (RFC 9485) to a Go regular
   expression that matches a full string ([CNS-010]). The function `match()` uses it. Issue [#10]
   uses it for the `matches` kind. `docs/regex.md` states the mapping next to the mapping of the
   schema patterns.
7. A benchmark runs the queries of the manifest on a generated catalog of 10 MB. The benchmark has
   a time budget. Issue [#9] names the NIST SP 800-53 rev5 catalog. The pinned archive does not
   hold it, and a benchmark must not download it. The change `read-json-tree` made the same
   substitution for the benchmark of the reader.

The pinned manifest uses no bracket union, no slice, no negative index, no shorthand such as
`.name`, no `!=`, no `<`, and no function other than `match()`. The engine gives a compile error
for each of them.

This change adds no exported identifier to `oscal/v1`. `openspec/traceability.json` does not
change. The requirements [CNS-006], [CNS-007], [CNS-010], [CNS-024] and [CNS-026] keep the status
`not-implemented`. Issue [#10] adds the public operation that makes them observable.

## Capabilities

### New Capabilities

- `query-engine`: the supported query syntax, the nodes that a query selects, the one-node-once
  rule, the location of each node, the order of locations, and the limit on repeated work.
- `iregexp-mapping`: the Go regular expression that an I-Regexp gives, and the error for a text
  that is not an I-Regexp.

### Modified Capabilities

None. The requirements of `json-tree` do not change.

## Impact

1. New packages `internal/query` and `internal/iregexp`. Both are internal. `internal/query`
   imports `internal/jsontree` and `internal/iregexp`.
2. A new internal package `internal/benchdoc` holds the generator of a catalog-like document. The
   benchmark of `internal/jsontree` and the new benchmark both use it, so the generator moves out
   of `internal/jsontree/bench_test.go`.
3. `docs/regex.md` gets a section for the I-Regexp mapping. `.agents/summary/components.md` and
   `.agents/summary/index.md` list the new packages. `AGENTS.md` changes only in its section
   "Binding notes".
4. Two new prefixes in `openspec/spec-ids.yaml`: `QRY` and `IRX`.
5. No new dependency. No change to the conformance record.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#9]: https://github.com/cairn-proofs/oscal-bindings-go/issues/9
[#10]: https://github.com/cairn-proofs/oscal-bindings-go/issues/10
[CNS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-006-a-binding-evaluates-the-queries-of-the-manifest-as-rfc-9535-defines
[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[CNS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-010-a-matches-entry-checks-the-full-value-against-its-pattern
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order
[JTR-001]: ../../specs/json-tree/spec.md#requirement-jtr-001-the-tree-keeps-the-order-of-members-and-the-text-of-numbers
[JTR-004]: ../../specs/json-tree/spec.md#requirement-jtr-004-a-location-renders-as-an-rfc-9535-normalized-path
