# Spec Delta

## MODIFIED Requirements

### Requirement: CEV-010 The evaluator evaluates the element context queries of a type

The evaluator SHALL give the failures of an element of a named type. For each entry of each kind,
it SHALL run the element context queries of that type on the array that holds only the element
([CNS-007]), and then follow [CEV-003] and [CEV-004]. An entry with no element context query for
the type SHALL give no failure ([CNS-018]). An index holds the keys of the target nodes in the
element. The location of a failure is its Normalized Path in that array ([CNS-024]).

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

- **WHEN** the evaluator checks a `catalog` element whose metadata holds a link with the `rel`
  `reference` and the `href` `#missing`, and the element holds no back-matter resource
- **THEN** it gives one failure with the `id`
  `oscal-metadata-link-reference-index-back-matter-resource` and the location
  `$[0]['metadata']['links'][0]`

#### Scenario: CEV-010.05 Two components with one identifier

- **WHEN** the evaluator checks a `system-implementation` element that holds two components with
  the same `uuid`
- **THEN** it gives one failure with the `id` `oscal-system-implementation-component-uuid-index`
  and the location `$[0]['components'][1]`
