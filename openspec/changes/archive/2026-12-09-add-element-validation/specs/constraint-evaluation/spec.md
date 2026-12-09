# Spec Delta

## ADDED Requirements

### Requirement: CEV-010 The evaluator evaluates the element context queries of a type

The evaluator SHALL give the failures of an element of a named type. For each entry, it SHALL run
the element context queries of that type on the array that holds only the element ([CNS-007]), and
it SHALL then follow the rules of [CEV-003] and [CEV-004]. An entry that has no element context
query for the type, an `index` entry and an `index-has-key` entry SHALL give no failure for the
element ([CNS-018]). The location of a failure is its Normalized Path in that array ([CNS-024]).

#### Scenario: CEV-010.01 A hash with the wrong length

- **WHEN** the evaluator checks a `hash` element with the algorithm `SHA-256` and a value of 63
  hexadecimal digits
- **THEN** it gives one failure with the `id` `oscal-check-hash-length-SHA2-3-256` and the location
  `$[0]['value']`

#### Scenario: CEV-010.02 A reference that the element cannot decide

- **WHEN** the evaluator checks a `responsible-party` element whose party identifier names no party
  in the element
- **THEN** it gives no failure

#### Scenario: CEV-010.03 An entry with no query for the type

- **WHEN** the evaluator checks a `property` element with the name `sort-id`, and the entry on
  `property` lists only the name `marking` and has no element context query for the type
  `property`
- **THEN** it gives no failure

#### Scenario: CEV-010.04 An index entry

- **WHEN** the evaluator checks a `catalog` element that holds a reference that no index entry
  of the manifest resolves
- **THEN** it gives no failure for an `index` entry or for an `index-has-key` entry

### Requirement: CEV-011 An element of a single-or-many type is evaluated item by item

For an element of a type of the kind `single-or-many`, the evaluator SHALL use the element context
queries of the item type ([CNS-023]). A list SHALL be evaluated item by item, each item on an
array that holds only that item. The location of a failure in the item `i` is `$[0][i]` followed by
the part of its location in that array after `$[0]`. A single item is evaluated at `$[0]`.

#### Scenario: CEV-011.01 A failure in the second item

- **WHEN** the evaluator checks an element of the type `mapping-collection-mappings` that is a
  list of two mappings, and the second mapping holds a property with the name `bogus`
- **THEN** it gives one failure with the `id` `oscal-metadata-prop-name-values` and the location
  `$[0][1]['props'][0]['name']`

#### Scenario: CEV-011.02 One item that is not in a list

- **WHEN** the evaluator checks an element of the type `mapping-collection-mappings` that is one
  mapping that holds a property with the name `bogus`
- **THEN** the location of the failure is `$[0]['props'][0]['name']`

#### Scenario: CEV-011.03 An empty list

- **WHEN** the evaluator checks an element of the type `mapping-collection-mappings` that is an
  empty list
- **THEN** it gives no failure

### Requirement: CEV-012 The limits of the work and of the failures apply to an element

The work of the evaluation of an element SHALL have the limit of [CEV-007], counted on the array
that holds the element. For a list of items, each item has its own array and its own limit. The
evaluator SHALL return at most 1,000 failures for one element, in the order of [CEV-004], and it
SHALL state that its list is incomplete when there are more ([CEV-008]).

#### Scenario: CEV-012.01 More failures than the limit

- **WHEN** the evaluator checks a `control` element that holds 2,000 properties that
  `oscal-control-prop-name` rejects
- **THEN** it returns 1,000 failures, the first 1,000 in the order of [CEV-004], and it states that
  its list is incomplete

#### Scenario: CEV-012.02 Failures of two items over the limit

- **WHEN** the evaluator checks a list of two mappings, and each mapping holds 600 properties that
  `oscal-metadata-prop-name-values` rejects
- **THEN** it returns 1,000 failures, the 600 of the first item and the first 400 of the second
  item, and it states that its list is incomplete

#### Scenario: CEV-012.03 Work over the limit

- **WHEN** the evaluator checks a `control` element that nests controls as deep as the JSON reader
  accepts, and the innermost control holds 2,000 parts
- **THEN** the evaluator reports that the work is over the limit and returns no failure

#### Scenario: CEV-012.04 Exactly 1,000 failures, and one more

- **WHEN** the evaluator checks a list of two mappings, and the first mapping holds 1,000
  properties that `oscal-metadata-prop-name-values` rejects, and the second mapping holds one
- **THEN** it returns 1,000 failures, the 1,000 of the first item, and it states that its list is
  incomplete

#### Scenario: CEV-012.05 Exactly 1,000 failures

- **WHEN** the evaluator checks the same list, and the second mapping holds none
- **THEN** it returns the 1,000 failures, and it does not state that its list is incomplete

[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[CNS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-023-the-element-queries-of-a-single-or-many-type-are-those-of-its-item-type
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
