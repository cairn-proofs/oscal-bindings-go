# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. These facts of the current code and of the
pinned archive shape the design:

1. `checkDocument` in `oscal/v1/codec.go` reads the bytes, checks the schema with
   `schemacheck.Check`, and runs `constraint.Run`. `schemacheck.Check` selects one of eight compiled
   wrapper schemas by the root key. It builds the failure entries from the error tree of the JSON
   Schema library, with the branch rules of `walkAnyOf`.
2. `names.json` has 244 types. Each type has a `kind` and `sites`. A site is a pointer into the
   complete schema. The kinds are `object` (177), `enum` (44), `union` (13), `document` (8),
   `single-or-many` (1) and `document-union` (1). The kebab-case form of the 244 names, with a
   hyphen before each capital letter, is the list in `expected/element-types.json` of the corpus.
3. A type with more than one site has the same schema at each site. The ten such types are eight
   enum types and the two object types `MergeCombine` and `MetadataPartyExternalId`. The
   sites of an open enum are a branch `.../anyOf/N` of the property that uses the enum. The sites
   of a closed enum are a branch `.../allOf/1`. A site of a `union` type is the node that holds the
   `anyOf`.
4. `constraints.json` has 319 entries. Each entry has `context.elements`, an object that maps an
   element-type name to a list of queries. 171 type names occur as keys over all entries. The
   single-or-many type `mapping-collection-mappings` is a key, with the queries
   `$..['props'][*]` and `$[0]['props'][*]`. [CNS-023] says that the queries of the item type
   apply instead.
5. `internal/constraint` reads `context.document` only. Its steps (`shareContexts`, `contextNodes`,
   `targetNodes` and the six groups) take the root tree and the `ContextTexts` of each entry. They
   do not depend on the root being a document. `Default.Check` already sorts the failures, removes
   duplicates and enforces the limits.
6. `jsontree.Parse` returns a parse error that carries the limit `json-depth` for a nesting over
   1000. `oscalerr.NewLimitExceeded` and `oscalerr.NewUnknownElementType` exist.
7. The adapter of the conformance runner calls `ValidateElement(text, elementType)` and
   `ElementTypes()`. The runner compares `expected-locations` and `expected-constraints` with the
   failures, and compares the list of types with `expected/element-types.json`.

## Goals / Non-Goals

**Goals:**

1. One path for an element that gives the same schema failures and the same constraint failures as
   a document gives for the same node, with the location `$[0]...`.
2. No new code that evaluates a constraint kind. The element path reuses the six groups of
   `internal/constraint`.
3. A cost for an element that is in proportion to its size, with the limits of the parse path.

**Non-Goals:**

1. A builder, a facade, an operation on YAML, or an element that is a Go value. Other issues own
   them.
2. A change to the code of the six groups, to `internal/query`, or to `Default.Check`.
3. A fix for the cost of the schema check for adversarial input. `docs/limits.md` states this gap
   and issue [#34] tracks it.

## Decisions

### 1. The input is JSON bytes, and the result is a struct

`ValidateElement(elementType string, data []byte) (ElementResult, error)` follows `Parse`, which
takes bytes. The generated element types have `MarshalJSON` and no `UnmarshalJSON`, so a typed
value would first be marshaled and then read again. The corpus gives each element as text, so the
adapter passes `[]byte(text)`. A caller that holds a typed value calls `json.Marshal` first.

`ElementResult` has `Valid`, `Failures`, `Incomplete` and `Limit` ([EOP-002]). The contract says
that a result states validity and lists failures ([ELV-001]), and the adapter returns the limit
name next to the failures. `Failures` is a list of the existing type `Failure`, so a constraint
failure has `ConstraintID` and a schema failure has none ([ELV-005]).

Alternative: return `*Error` for an invalid element, as `Parse` does. [ELV-001] says that an
invalid element is a result, and [ERR-011] says that a limit is an error. A function that mixes
both in one error type hides the difference.

Bytes that are not JSON give an `ErrParse` error with no entry. The contract does not say what
`ValidateElement` does for such bytes. `jsontree.Parse` gives this error already, and no
other category fits.

### 2. The registry of element types is in `internal/schemacheck`

`schemacheck` already reads `names.json` once, and it holds the sites. It gets one more reader:

1. `ElementTypes() []string` returns the sorted kebab-case names. The conversion puts a hyphen
   before each capital letter and lowercases the text. A test checks the result against
   `expected/element-types.json` of the archive.
2. An unexported table maps a name to its canonical name, its kind, its first site and, for the
   single-or-many type, its item type.
3. `ElementInfo(name string) (kind, item string, ok bool)` reads the table. `ok` is false for a name
   that is not in the list. `item` is the element-type name of the item type for the single-or-many
   type, and empty for each other type. `ValidateElement` uses it for the unknown-type check and for
   the choice between one item and a list. `internal/constraint` takes the item type name from its
   caller and reads no names.

`oscal/v1` exports `ElementTypes` and returns `slices.Clone` of the list ([EOP-001]).

### 3. The schema of each type compiles when the checker loads

`load()` in `schemacheck` compiles the eight wrapper schemas on the compiler that it already holds.
It also compiles the schema of each of the 244 types on that compiler, and keeps the results in a
map from the element-type name to the schema. The extra compile costs about 1 ms on top of the
26 ms of `load()`, so the package needs no lazy compile, no mutex and no concurrency test. The
checker stays immutable after `load()`, and a schema that does not compile panics at load, as the
wrapper schemas do.

The site is chosen by the kind:

1. Types with several sites use the first site, because the schemas are equal (context item 3). A
   test resolves every site of every type and compares the raw schemas, so a pin move that breaks
   the equality fails the test.
2. An open enum uses the holder of its site, the node that holds the `anyOf`, and not the enum
   branch. The enum branch alone rejects a value off the list, and [PRS-009] accepts it.
3. A closed enum, an object, a union and a `single-or-many` type use the site as it is. The
   existing `holders` table keys the branch rules by the pointer of the node that holds the
   `anyOf`, so the rules of `walkAnyOf` apply with no change.
4. The site of 28 object types (the variants of a union) and of the 8 document types is a branch
   of an `anyOf` or of the root `oneOf`. The keyword `type: object` is on the parent, so the
   branch alone accepts a string, a number or an array. For these 36 types the registry marks the
   site as having no `type`. A value that is not an object then gives one failure at `$[0]`, and
   no other check runs ([SCC-007]).
5. A `document` type uses its `#/oneOf/N` site. The type `oscal-document` has the site `#`. A check
   of the whole `oneOf` would give the failures of all eight branches, so for this type the check
   selects the wrapper by the root key, as `Check` does. A root with no document key, or with more
   than one, gives one failure at `$[0]` and not an error, because an invalid element is a result.
   `CheckElement` builds this failure itself. It does not reuse the failure of `Check`, whose
   location is `$`.

Alternative: compile the schema of a type on its first use. Rejected: the compile of all 244 types
is cheap, and the lazy form needs a mutex because the compiler is not safe for concurrent use.

### 4. The schema check puts the element at `$[0]`

The builder of the failure entries resolves the location of the library in a tree
(`resolve(root, e.InstanceLocation)`). For an element, the tree it resolves in is
`jsontree.Array{element}`, and the instance location that the library gives for the element gets
the step `0` in front. Then `Path.String` gives `$[0]...` with no other change. The library
validates the element itself, so the schema needs no array wrapper.

### 5. The constraint evaluator gets entries for a type

`rawEntry` reads `context.elements`. `Entry` gets `ElementTexts map[string][]string`. A new
function in `internal/constraint` builds the entries of one type on first use:

1. It keeps an entry that is not `index` or `index-has-key` and has queries for the type.
2. It copies the entry and sets `Context` and `ContextTexts` to the compiled queries of the type.
3. It caches the list for the type in a `sync.Map`. Queries compile only for a type that a caller
   uses, so the start of the package does not change.

The functions of this decision take an `Evaluator` as their first argument and call its `Check` with
explicit `Limits`. `Run` fixes the failure budget at 1,000, and a list needs the budget that is
left, so `Run` stays for the document path and a new function `RunWith(ev, entries, root, failures)`
gives the budget. The evaluator then runs on `jsontree.Array{element}` with this list. The queries
that start with `$[0]` select the element or its children. The queries that start with `$..` select
nodes in the element. A target query runs on the array of one context node, as for a document
([CNS-007]), so the locations are `$[0]...` with no other code ([CNS-024]). [CEV-003] already gives
no failure for an entry with no `id`.

The limit of the work is `2000` times the nodes of the array, from the `Run` function that exists.
The array adds one node. The limit of the failures is 1,000 ([CEV-012]).

Alternative: add a `Mode` to `Evaluator.Check` and let each group choose its context queries.
Rejected: it changes the six groups, and a verified group of issue [#16] would need the same
change.

### 6. A list is evaluated item by item

For the type `mapping-collection-mappings` the type name for the queries is the item type
`mapping`, and not the key `mapping-collection-mappings` of the manifest ([CNS-023]). A function
`CheckList` of `internal/constraint` calls the evaluator for each item on `jsontree.Array{item}`,
and then rewrites the location of each failure: the first step `0` becomes the two steps `0` and
`i`. It gives each item the failure budget that is left, 1,000 minus the failures collected, and the
budget can be 0. An item that gives a failure over the budget makes the result incomplete, so a
list with exactly 1,000 failures is complete and a list with 1,001 is not ([CEV-012]). Each item
has the budget of the work of its own array, so the total work of a list stays in proportion to its
nodes. The failures of the items
are in the order of the locations, because the index of the item decides the order first.

`ValidateElement` finds a list with the check `element is jsontree.Array` for the type that the
registry marks as `single-or-many`. A single item uses `Check` at `$[0]`.

### 7. The flow of `ValidateElement`

1. Look up the type. An unknown type gives `NewUnknownElementType` ([EOP-004]).
2. `jsontree.Parse(data)`. An error with the limit `json-depth` becomes
   `NewLimitExceeded("json-depth")`. Another error is returned as it is ([EOP-004], [EOP-005]).
3. Check the schema. Failures give a result with `Valid` false and no constraint check ([ELV-005]).
4. Evaluate the constraints. `ErrWorkLimit` gives `NewLimitExceeded("constraint-work")`. A result
   with `Incomplete` gives `Valid` false, `Incomplete` true and `Limit` `constraint-failures`.
   Other failures give `Valid` false.
5. No failure gives `Valid` true.

`ValidateElement` passes the variable `constraintEvaluator` of `codec.go` to the functions of
decisions 5 and 6, so one test replacement (the helper in `oscal/v1/constraint_test.go`) covers the
parse path and the element path.

### 8. The limits are the three of the parse path

`docs/limits.md` adds `ValidateElement` to the operations of `json-depth`, `constraint-work` and
`constraint-failures`, and states how each limit appears for an element: two errors and one result.
`json-depth` is a parse error for `Parse` and a limit-exceeded error for `ValidateElement`, because
[ERR-011] says that an element over a limit is not a parse error. The schema check has no limit on
its failures, as for `Parse`, and `docs/limits.md` already states this gap.

### 9. Traceability

`ElementTypes` and `ValidateElement` get entries in `openspec/traceability.json`. `ElementTypes`
cites [ELV-002]. `ValidateElement` cites [ELV-001], [ELV-003] to [ELV-006], [CNS-007], [CNS-018],
[CNS-023], [CNS-024], [ERR-008], [ERR-011] and [PRS-009]. `ElementResult` cites [ELV-001]. These
requirements get the status `implemented`, the ones that are `not-implemented` today. PRS-017.08
and PRS-009.03 already follow from the schema check, and a test names them.

## Risks / Trade-offs

1. [A name of the kebab-case rule is wrong for a future manifest] → The test against
   `expected/element-types.json` fails at a pin move.
2. [The load of the checker costs more time] → The 244 compiles cost about 1 ms on top of the
   26 ms that `load()` costs today. Task 1.2 measures it again.
3. [A list of many items runs the evaluator many times] → Each run has the cost of its item, and
   the total work stays in proportion to the nodes. A test for 2,000 items checks the time.
4. [The first site of a type could differ from another site after a pin move] → The test of
   decision 3 compares the raw schemas of all sites.
5. [The element path and the parse path drift apart] → The same schema walker and the same groups
   serve both, and the corpus runs both.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#16]: https://github.com/cairn-proofs/oscal-bindings-go/issues/16
[#34]: https://github.com/cairn-proofs/oscal-bindings-go/issues/34
[SCC-007]: specs/schema-conformance/spec.md#requirement-scc-007-an-element-that-is-not-an-object-fails-for-an-object-type
[CEV-003]: specs/constraint-evaluation/spec.md#requirement-cev-003-an-entry-with-no-id-or-no-context-node-gives-no-failure
[CEV-012]: specs/constraint-evaluation/spec.md#requirement-cev-012-the-limits-of-the-work-and-of-the-failures-apply-to-an-element
[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[CNS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-023-the-element-queries-of-a-single-or-many-type-are-those-of-its-item-type
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[EOP-001]: specs/element-operations/spec.md#requirement-eop-001-elementtypes-lists-the-element-types
[EOP-002]: specs/element-operations/spec.md#requirement-eop-002-elementresult-holds-the-verdict-and-the-failures
[EOP-004]: specs/element-operations/spec.md#requirement-eop-004-an-unknown-type-and-bytes-that-are-not-json-are-errors
[EOP-005]: specs/element-operations/spec.md#requirement-eop-005-the-limits-of-the-binding-apply-to-validateelement
[ELV-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-001-validate-a-standalone-element-against-a-named-type
[ELV-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-005-element-validation-applies-the-constraints-that-the-element-can-decide
[ERR-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-011-an-element-over-a-documented-limit-is-a-limit-exceeded-error
[PRS-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-009-enum-values-are-checked-by-the-kind-of-the-enum
[ELV-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-002-element-type-names-are-kebab-case-and-derived-from-the-type-names
[ELV-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-003-an-unknown-element-type-is-reported-not-silently-accepted
[ELV-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-006-the-location-of-a-schema-failure-of-an-element-is-the-location-of-the-failing-node
[ELV-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-004-a-binding-can-limit-the-resources-that-element-validation-uses
[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[ERR-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-008-an-element-type-that-the-binding-does-not-recognize-is-an-unknown-element-type-error
