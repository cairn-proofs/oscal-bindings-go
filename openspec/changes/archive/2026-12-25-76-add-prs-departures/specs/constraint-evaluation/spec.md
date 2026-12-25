# Spec Delta

## ADDED Requirements

### Requirement: CEV-013 An entry of the parse error carries the departure of its manifest entry

An entry of [CEV-005] SHALL carry the value of the member `departure` of its manifest entry as its
departure ([PRS-029]). An entry whose manifest entry has no `departure` SHALL carry no departure.

#### Scenario: CEV-013.01 A manifest entry with a departure

- **WHEN** the parse path receives a component definition that conforms to the schema, and the
  first property of its first component has a name that `oscal-component-prop-name` rejects
- **THEN** the entry with the `id` `oscal-component-prop-name` carries the `departure` of that
  entry in the copy of the manifest

#### Scenario: CEV-013.02 A manifest entry without a departure

- **WHEN** the parse path receives a catalog that conforms to the schema, and the first property
  of the first control has a name that `oscal-control-prop-name` rejects
- **THEN** the entry with the `id` `oscal-control-prop-name` carries no departure

[CEV-005]: #requirement-cev-005-a-failure-is-an-entry-of-the-parse-error
[PRS-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-029-a-constraint-failure-carries-the-departure-of-its-manifest-entry
