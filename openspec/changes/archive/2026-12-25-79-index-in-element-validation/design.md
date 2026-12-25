# Design

## Context

See [proposal.md, Why](proposal.md#why) for the motivation. The facts below come from the
repository at commit `6c00431` and from the pinned archive `0.14.0+oscal.1.2.3`.

1. `buildElementEntries` in `internal/constraint/manifest.go` skips an entry when it has no element
   context queries for the type, or when its kind is `Index` or `IndexHasKey`. `ElementEntries`
   caches its result for each type. `CheckElement` and `CheckList` in
   `internal/constraint/element.go` call `Run` and `RunWith` with that list.
2. The group `indexes` in `internal/constraint/groups.go` builds the index of each name from the
   `index` entries of the list that it gets, and checks the `index-has-key` entries of the list
   against it. An `index-has-key` entry whose index is partial gives no failure. This is the same
   code for a document and for an element.
3. The manifest `internal/constraint/constraints.json` has 43 entries of the two kinds (20 `index`,
   23 `index-has-key`). 41 of them have element context queries, for 365 pairs of an entry and a
   type in 21 element types. The two entries with no element context queries are the partial
   entries `oscal-ssp-by-component-uuid-index` (`index`) and `oscal-by-component-uuid-index`
   (`index-has-key`). For each type, each `index-has-key` entry with element context queries has
   one or more `index` entries of its name with element context queries for the same type.
4. The builders check their results as the types `hash`, `back-matter-resource-rlink` and
   `back-matter-resource`. None of these is among the 21 types. The type `responsible-party` of
   CEV-010.02 is not among them either.
5. `checkRemote` in `internal/constraint/remote.go` reads the keys of a resolved target with
   `remoteTargetKeys(e, ...)`, that is with the remote target queries of the entry `e` of the link,
   and adds them to `remoteKeys[e.IndexName]`. A location that two entries select reaches the
   resolver once, and each entry reads its own keys from the one target.
6. An experiment on a copy of the checkout removed the kind condition from `buildElementEntries`
   and ran `go test ./...`. Apart from `TestRepositoryHeaders`, which needs the Git checkout that the
   copy lacked, only these tests failed: `TestElementEntries` (the count 56 and the
   kind check), `TestElementIndexEntries` (CEV-010.04),
   `TestElementDifferentialWithTheDocument` (the document side leaves out the index entries), and
   `TestConformance` for the two listed cases, which now pass. No other corpus case changed.
7. The same experiment measured the work of [CEV-007] with no limit, on the NIST SP 800-53 rev5
   catalog document of 184,785 nodes: 7,571,837 units (40 for each node) as a `catalog` element before the
   change, 11,480,544 units (62 for each node) after it, and 11,480,544 units as a document. The
   element gives no failure.

## Goals / Non-Goals

**Goals:**

1. Element validation applies each entry that has element context queries for the type, of each
   kind ([CNS-018]), and the two listed cases pass.
2. A test proves [CNS-028] scenario CNS-028.04 with `//spec:proves CNS-028.04`.
3. The records state 0 expected failures.

**Non-Goals:**

1. No change to the evaluator, to `CheckList`, to `checkRemote` or to the builders. Context items 2,
   4 and 5 show that they already give the contract results.
2. No change to `docs/limits.md`. Context item 7 shows that the element work stays far below the
   limit of 2,000 units for each node, and the text of the limit has no number that the change
   makes wrong.

## Decisions

### 1. Keep the index entries in ElementEntries

`buildElementEntries` keeps each entry that has element context queries for the type, of each kind.
Source: [CNS-018] and item 1 of the work of issue #79 ("Remove any exclusion of these entries by
kind"). The manifest decides which entries run, so the code adds no list of its own.

The alternative was a second list of index entries for an element, evaluated after the other
entries. It adds code and gives the same result, because the group `indexes` already works on any
list of entries (context item 2).

The doc comment of `ElementEntries` loses "and its kind is not index or index-has-key" and states
that an `index` entry and an `index-has-key` entry apply as each other entry, with the keys of the
target nodes in the element. The doc comment of `buildElementEntries` stays.

Error handling does not change. `ElementEntries` panics when an element query does not compile, as
today. The element queries of the 41 entries are bytes of the pinned archive, and decision 4 adds a
test that builds the entries of each of the 244 element types, so a query that does not compile
fails `go test` and never reaches a caller.

### 2. Change CEV-010.04 in place, and add CEV-010.05

The text of CEV-010 drops the exclusion of the two kinds and states that an index holds the keys of
the target nodes in the element ([spec delta](specs/constraint-evaluation/spec.md)). The old
outcome of CEV-010.04, no failure for an `index-has-key` entry in a `catalog` element, is false
after the change.

CEV-010.04 keeps its heading "An index entry" and gets the outcome that the change gives: one
failure of `oscal-metadata-link-reference-index-back-matter-resource` at
`$[0]['metadata']['links'][0]`. Source: the specs rule of this project that a scenario is not
renamed or removed in a change, and needs a manual step after the archive for that. The heading
still names what the scenario tests, so no rename is needed. CEV-010.05 is new and states the
duplicate component of a `system-implementation` element. CEV-010.02 does not change: the type
`responsible-party` has no `index-has-key` entry with element context queries (context item 4).

The alternative was to remove CEV-010.04 and retire its identifier in `openspec/spec-ids.yaml`. That
needs the manual step after the archive, and gives no gain for a reader.

### 3. CNS-028.04 needs only a test

Context item 5 shows that `checkRemote` already adds the keys of a remote node to the index of the
name of the entry that selects it. Source: the open point of issue #79, which states that item 3
adds only the test when the code already keys a remote node by the name of its index.

The test `TestCheckRemoteTwoIndexNames` in `internal/constraint/remote_test.go` follows
`TestCheckRemoteResolvesOneLocationOnce`. It calls `checkRemote(Default, entries, root,
resolver.resolve, false, WorkPerNode)` with four entries that `build` compiles, in this order:

1. `index` `a-index`, name `a`, partial, context `$['doc']`, target `$[0]['a'][*]`, key field
   `$[0]['k']`, remote link `$[0]['links'][*]`, remote target `$[0]['a'][*]`.
2. `index` `b-index`, name `b`, the same, with `b` in place of `a` in the target and the remote
   target.
3. `index-has-key` `a-ref`, name `a`, partial, context `$['doc']`, target `$[0]['refs'][*]`, key
   field `$[0]`.
4. `index-has-key` `b-ref`, name `b`, the same as `a-ref`.

The root is `{"doc":{"links":[{"href":"https://example.org/ssp.json"}],"refs":["k"]}}`, and the
resolver gives `{"root":{"a":[],"b":[{"k":"k"}]}}`. The test checks that the error is nil, that the
failures are exactly `a-ref $['doc']['refs'][0]`, and that the resolver ran once. Its doc comment
ends with an empty comment line and `//spec:proves CNS-028.04`, as the section "The requirement
statuses" of `DEVELOPING.md` states. The status of CNS-028 stays `implemented`, because the
operation entry `CheckRemoteConstraints` already cites it.

### 4. Tests of the element entries

1. `TestElementEntries` in `internal/constraint/manifest_test.go`: the count of `catalog` becomes 76,
   the check that fails for a kind `Index` or `IndexHasKey` goes, and the test counts 20 entries of
   those kinds in `ElementEntries("catalog")`. A new loop calls `ElementEntries` for each name of
   `schemacheck.ElementTypes()` and sums the entries of those kinds. The sum is 365. The doc comment
   states the counts.
2. `TestElementIndexEntries` in `internal/constraint/element_test.go` proves the new CEV-010.04: the
   element gives exactly `oscal-metadata-link-reference-index-back-matter-resource
   $[0]['metadata']['links'][0]`. It keeps the check that the document gives the failure of that
   id.
3. `TestElementTwoComponentsWithOneIdentifier` proves CEV-010.05 with a `system-implementation`
   element of one user and two components with the `uuid`
   `22222222-2222-4222-8222-222222222222`, each with `type`, `title`, `description` and `status`.
   It gives exactly `oscal-system-implementation-component-uuid-index $[0]['components'][1]`.
4. `TestElementDifferentialWithTheDocument`: the document side uses the entries of `Entries()`
   with `Partial` false, in place of the entries that are not of the two kinds. The function
   `documentWithoutIndexes` becomes `documentWithoutPartialEntries`. Reason: the two partial
   entries are the only entries of the two kinds with no element context queries (context item 3),
   because the remote part of their index is outside any element. The test keeps its count of 240
   cases.
5. `TestWorkLimitCatalogElement` in `internal/constraint/scale_test.go` follows
   `TestWorkLimitCatalog`. It calls `CheckElement(Default, "catalog", value)`, where `value` is the
   value of the member `catalog` of the NIST catalog tree, and checks that the error is nil, that
   the result has no failure, and that the call takes less than `timeLimit`. Source: item 6 of the
   work of issue #79, which asks to check the limit `constraint-work` for element validation.

Each test is a unit test of `internal/constraint` and reads only the pinned archive and the NIST
catalog cache, as the tests next to it do.

### 5. BMB-002 needs no change

The case `build-rlink/hash-wrong-length` passes today:
`go test ./oscal/v1 -run '^TestConformance$/^build-rlink$/^hash-wrong-length$' -v` prints
`--- PASS: TestConformance/build-rlink/hash-wrong-length`. Context item 4 shows that the change does
not reach the builders. Source: item 2 of the work of issue #79 asks to check the case, not to change
code.

### 6. Documentation

1. The doc comment of `ValidateElement` in `oscal/v1/element.go` replaces "A constraint that needs a
   node outside the element, such as a reference to a party that the element does not hold, is not
   checked." with two sentences: an index holds the keys of the nodes in the element, so a
   duplicate key or a reference to a key that the element does not hold fails when the manifest
   gives that entry element context queries for the type; an entry with no element context queries
   for the type, such as the reference of a `responsible-party` element to a party, is not checked.
2. `.agents/summary/workflows.md` (the paragraph after the `ValidateElement` diagram) and
   `.agents/summary/components.md` (item 2, `manifest.go`) lose "leaves out `index` and
   `index-has-key` entries" and state that the index entries apply with the keys of the element.
3. `README.md` says that `ValidateElement` checks "the constraints that the element can decide",
   which stays true, so it does not change.

### 7. Records

`oscal/v1/testdata/conformance-expected-failures.txt` loses the line
`# #79 Apply the index entries of the manifest in element validation.` and the two ids, and keeps
its three header comment lines. Then the steps of the section "The corpus result" of
`DEVELOPING.md` refresh `corpus`, `badge` and `docs/conformance.md`. The result is
`corpus.expected` `[]`, the badge `0.14.0+oscal.1.2.3 | 96% implemented | 100% pass`, and the line
`3. Expected failures: 0` in `docs/conformance.md`. The binding checker writes the badge with no
`(N expected failures)` part when the list is empty. Then `go run ./internal/cmd/reqstatus` runs;
CNS-018, CNS-028 and BMB-002 are `implemented` before and after.

## Risks / Trade-offs

1. [An element of one of the 21 types that a caller validated as valid is now invalid] → This is
   the contract of [CNS-018]. The proposal marks it **BREAKING**, and the release notes of the next
   release state it.
2. [A list element of a single-or-many type would get an index for each item, not for the list] →
   [CEV-011] evaluates each item on its own array, as [CNS-023] states for a list of items. The one
   single-or-many type of `internal/schemacheck/names.json`, `mapping-collection-mappings`, has an
   item type that is not among the 21 types, so `CheckList` gets no entry of the two kinds today.
3. [More work for each element] → The NIST catalog as an element uses 62 units for each node, the
   same as the document (context item 7). Decision 4 adds a test that the catalog element stays
   within the limit and the time limit of the tests.

## Migration Plan

No migration. The change is in one package and its tests. A revert of the commit restores the old
behavior.

[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[CNS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-023-the-context-nodes-of-a-list-of-items-are-those-of-each-item
[CNS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-028-check-the-entries-that-read-another-document
[CEV-007]: ../../specs/constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[CEV-011]: ../../specs/constraint-evaluation/spec.md#requirement-cev-011-an-element-of-a-single-or-many-type-is-evaluated-item-by-item
