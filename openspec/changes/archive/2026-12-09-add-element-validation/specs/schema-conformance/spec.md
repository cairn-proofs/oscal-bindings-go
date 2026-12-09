# Spec Delta

## ADDED Requirements

### Requirement: SCC-006 An element is checked against the schema of its type

The check of an element SHALL use the schema that the naming manifest gives for its type, with the
rules of [SCC-003] to [SCC-005]. It SHALL also meet these conditions:

1. An open enum accepts a value that is valid for its base datatype ([PRS-009]).
2. For `oscal-document`, the root key selects the document type ([SCC-002]). A root with no such
   key, or with more than one, gives one failure at the element.
3. A location is a path in the array that holds only the element ([ELV-006]).

#### Scenario: SCC-006.01 An off-list value of an open enum

- **WHEN** the element type is `hash-algorithm` and the element is a string that the enum does not
  list
- **THEN** the element conforms to the schema

#### Scenario: SCC-006.02 A value outside a closed enum

- **WHEN** the element type is `parameter-selection-how-many` and the element is `seven`
- **THEN** the check gives one failure at `$[0]`

#### Scenario: SCC-006.03 A nested-union branch

- **WHEN** the element type is `parameter` and the `select` of the element sets `how-many` to
  `seven`
- **THEN** the check gives exactly one failure, at `$[0]['select']['how-many']`

#### Scenario: SCC-006.04 A list with a faulty item

- **WHEN** the element type is `mapping-collection-mappings` and the element is an array of two
  mappings, and the second mapping lacks `uuid`
- **THEN** the check gives exactly one failure, at `$[0][1]`

#### Scenario: SCC-006.05 A root with no document type

- **WHEN** the element type is `oscal-document` and the element is an object with the key `title`
- **THEN** the check gives one failure at `$[0]`

#### Scenario: SCC-006.06 A root with two document types

- **WHEN** the element type is `oscal-document` and the element is an object with the keys
  `catalog` and `profile`
- **THEN** the check gives one failure at `$[0]`

#### Scenario: SCC-006.07 A document type

- **WHEN** the element type is `catalog-document` and the element is a valid catalog document
- **THEN** the element conforms to the schema

### Requirement: SCC-007 An element that is not an object fails for an object type

For each element type that the naming manifest gives the kind `object` or `document`, and for
each union type, an element that is not a JSON object SHALL give one failure at the element, and
no other failure.

#### Scenario: SCC-007.01 A string for a union variant

- **WHEN** the element type is `parameter-with-select` and the element is a string
- **THEN** the check gives exactly one failure, at `$[0]`

#### Scenario: SCC-007.02 A number for a document type

- **WHEN** the element type is `catalog-document` and the element is the number 5
- **THEN** the check gives exactly one failure, at `$[0]`

#### Scenario: SCC-007.03 An array for an object type

- **WHEN** the element type is `hash` and the element is an array
- **THEN** the check gives exactly one failure, at `$[0]`

[PRS-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-009-enum-values-are-checked-by-the-kind-of-the-enum
[ELV-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-006-the-location-of-a-schema-failure-of-an-element-is-the-location-of-the-failing-node
[SCC-002]: #requirement-scc-002-an-input-with-root-keys-of-two-document-types-gives-a-parse-error-with-one-entry-at-the-root
[SCC-003]: #requirement-scc-003-one-entry-stands-for-one-fault
[SCC-004]: #requirement-scc-004-a-union-object-that-does-not-select-one-branch-gives-the-failures-of-one-branch
[SCC-005]: #requirement-scc-005-a-single-or-many-property-gives-the-failures-of-the-branch-of-its-kind
