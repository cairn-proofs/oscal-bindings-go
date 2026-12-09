# Proposal

## Why

Issue [#11], a part of [#1], adds the operations that check a standalone element and list the
element types. A caller then checks a fragment, for example an observation or a back-matter block,
without a whole document. Today the package has no such operation. The 15 corpus cases of the
operations `validate-element` and `element-types` are in the record of expected failures.

Issue [#10] added the constraint evaluator. It uses the document context queries only. The
manifest also holds the element context queries of each type. Element validation needs them
([CNS-018], [CNS-023]).

## What Changes

1. The package `oscal/v1` exports `ElementTypes`. It returns the 244 element-type names, in
   code-point order ([ELV-002]). Each name is the kebab-case form of a canonical name of the
   naming manifest.
2. The package exports `ValidateElement` and `ElementResult`. `ValidateElement` takes an
   element-type name and the JSON bytes of one element. It returns a result with the failures
   ([ELV-001], [ELV-005], [ELV-006]).
3. A name that the binding does not know gives the unknown-element-type error ([ELV-003],
   [ERR-008]). Bytes that are not JSON give a parse error with no entry.
4. The schema check can check an element of any of the 244 types. It uses the schema of the type,
   the rules for enums and the rule for nested unions that the parse path uses. Each failure has
   its location in the array that holds only the element ([PRS-009], [PRS-014], [PRS-021]).
5. The constraint evaluator can evaluate an element. It runs the element context queries of the
   type, and it does not run `index` and `index-has-key` entries. For an element of a
   single-or-many type, it evaluates each item with the queries of the item type ([CNS-018],
   [CNS-023], [CNS-024]).
6. The three limits of `docs/limits.md` apply to element validation. An element over
   `json-depth` or `constraint-work` gives a limit-exceeded error, not a parse error. An element
   over `constraint-failures` gives an invalid result that names the limit and states that its
   list is incomplete ([ELV-004], [ERR-011]). The binding adds no new limit.
7. The adapter of the conformance runner calls `ElementTypes` and `ValidateElement`. The record
   of expected failures loses the 15 case ids.
8. Godoc, `README.md` and `docs/limits.md` describe the new operations. The record
   `openspec/traceability.json` gets an entry for each new exported identifier.

The two `validate-element` cases with `expected-constraints` that issue [#10] left open
(`element/hash-wrong-length` and `element/mapping-collection-mappings-list`) pass with this
change.

## Capabilities

### New Capabilities

- `element-operations`: the Go form of `ValidateElement`, `ElementResult` and `ElementTypes`, the
  errors of `ValidateElement`, and the limits that apply to it.

### Modified Capabilities

- `schema-conformance`: the check of an element against the schema of its type.
- `constraint-evaluation`: the evaluation of the element context queries of a type, the item
  queries of a single-or-many type, and the limits for an element.

## Impact

1. `internal/schemacheck` gets the list of element types, with the schema site of each type, and a
   check of one element. `internal/constraint` gets the element context queries and a check of one
   element. Neither package imports `oscal/v1`.
2. `oscal/v1` gets a new file for `ElementTypes` and `ValidateElement`. `oscal/v1/errors.go` does
   not change.
3. `oscal/v1/conformance_test.go` gets the bodies of `ValidateElement` and `ElementTypes`.
   `oscal/v1/testdata/conformance-expected-failures.txt` loses 15 ids and the part of its comment
   that names them.
4. `openspec/traceability.json`: the requirements [ELV-001] to [ELV-006], [CNS-007], [CNS-018],
   [CNS-023] and [CNS-024] get the status `implemented`. The `badge` text is refreshed.
5. `docs/limits.md` lists `ValidateElement` in the operations of the three limits. The files
   `README.md`, `oscal/v1/doc.go`, `.agents/summary/` and the section "Binding notes" of
   `AGENTS.md` lose the sentence that says the package has no element operation.
6. A new prefix `EOP` in `openspec/spec-ids.yaml`. `CEV` and `SCC` get new `next` values. No new
   dependency.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#10]: https://github.com/cairn-proofs/oscal-bindings-go/issues/10
[#11]: https://github.com/cairn-proofs/oscal-bindings-go/issues/11
[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[CNS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-023-the-element-queries-of-a-single-or-many-type-are-those-of-its-item-type
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[ELV-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-001-validate-a-standalone-element-against-a-named-type
[ELV-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-002-element-type-names-are-kebab-case-and-derived-from-the-type-names
[ELV-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-003-an-unknown-element-type-is-reported-not-silently-accepted
[ELV-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-004-a-binding-can-limit-the-resources-that-element-validation-uses
[ELV-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-005-element-validation-applies-the-constraints-that-the-element-can-decide
[ELV-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-006-the-location-of-a-schema-failure-of-an-element-is-the-location-of-the-failing-node
[ERR-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-008-an-element-type-that-the-binding-does-not-recognize-is-an-unknown-element-type-error
[ERR-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-011-an-element-over-a-documented-limit-is-a-limit-exceeded-error
[PRS-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-009-enum-values-are-checked-by-the-kind-of-the-enum
[PRS-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-014-a-distinguishing-property-selects-the-nested-union-branch-of-parse-failures
[PRS-021]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-021-a-fault-of-the-schema-has-the-location-of-its-failing-node
