# Proposal

## Why

The pinned spec artifact `0.14.0+oscal.1.2.3` changes [CNS-018]: element validation applies each
entry of the constraint manifest that has element context queries for the type, also the `index`
and `index-has-key` entries. Today `ElementEntries` in `internal/constraint/manifest.go` leaves out
those two kinds. The corpus cases `element/system-implementation-duplicate-component-uuid` and
`element/system-implementation-dangling-depends-on` fail, and
`oscal/v1/testdata/conformance-expected-failures.txt` lists them for issue #79.

## What Changes

1. `ElementEntries` keeps an `index` or `index-has-key` entry that has element context queries for
   the type. The evaluator needs no other change: it already builds the index of each name from the
   entries that it gets, and a partial index gives no failure. The manifest has element context
   queries for 365 pairs of an `index` or `index-has-key` entry and a type, in 21 element types. The
   two partial entries have none.
2. **BREAKING** for a caller of `ValidateElement`, `NewHash`, `NewRlink` or `NewResource`: an element
   of one of those 21 types that holds a duplicate key or a reference to a key that the element
   does not hold is now invalid. Examples: a `system-implementation` with two components with the
   same `uuid`, and a `catalog` whose metadata links to a back-matter resource that the catalog does
   not hold. The builders build the types `hash`, `back-matter-resource-rlink` and
   `back-matter-resource`, which are not among the 21, so their results do not change. This follows
   the pinned contract.
3. The binding-local requirement CEV-010 drops the exclusion of the two kinds. Its scenario
   CEV-010.04 states that a catalog element with a link to a missing resource fails the
   `index-has-key` entry, and the new scenario CEV-010.05 states the failure of a duplicate
   component in a `system-implementation` element.
4. [BMB-002]: the case `build-rlink/hash-wrong-length` already passes, because `NewRlink` checks the
   rlink that it builds against the manifest. The build confirms it and changes no code for it.
5. [CNS-028] scenario CNS-028.04: `checkRemote` in `internal/constraint/remote.go` already adds the
   keys of the remote target nodes of an entry to the index of the name of that entry. A new test
   with `//spec:proves CNS-028.04` proves it. The code does not change.
6. The two cases and the comment line of #79 leave the record of expected failures. `corpus`,
   `badge` and `docs/conformance.md` show 0 expected failures.
7. The doc comments of `ElementEntries`, `buildElementEntries` and `ValidateElement`, and
   `.agents/summary/workflows.md` and `.agents/summary/components.md`, state the new rule.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `constraint-evaluation`: CEV-010 applies the `index` and `index-has-key` entries that have
   element context queries for the type. CEV-010.04 changes its outcome, and CEV-010.05 is new.

## Impact

1. Public behavior: `ValidateElement` returns more constraint failures for an element of the 21
   types. The signatures do not change.
2. Code: `internal/constraint/manifest.go` and the tests `internal/constraint/manifest_test.go`,
   `internal/constraint/element_test.go`, `internal/constraint/remote_test.go` and
   `internal/constraint/scale_test.go`. Doc comment of `ValidateElement` in `oscal/v1/element.go`.
3. Records: `oscal/v1/testdata/conformance-expected-failures.txt`, `openspec/traceability.json`
   (`corpus`, `badge`) and `docs/conformance.md`. The statuses of CNS-018, CNS-028 and BMB-002 are
   already `implemented`, because the operation entries `ValidateElement`, `CheckRemoteConstraints`
   and `NewRlink` cite them. The registered test adds evidence for CNS-028 and changes no status.
4. Limits: the work of the NIST SP 800-53 rev5 catalog as a `catalog` element grows from 40 to 62
   units for each node, the same as the work of the catalog as a document. The limit
   `constraint-work` is 2,000 units for each node, so `docs/limits.md` does not change.
5. No new dependency, and no change to the contract store.

[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[CNS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-028-check-the-entries-that-read-another-document
[BMB-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-002-build-a-back-matter-rlink-value
