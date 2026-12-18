# Spec Delta

## ADDED Requirements

### Requirement: ROP-012 An operation reads a YAML target only when the program imports oscal/v1/yaml

This rule applies to each operation that reads a target, and to `ResolveProfile`. When the program
imports the package `oscal/v1/yaml`, the operation SHALL parse a target whose first byte selects
YAML ([REF-009]) with the steps of `yaml.Parse`. It SHALL use an `rlink` or a `base64` object with
a YAML type ([REF-014]) as a candidate ([REF-006]). When the program does not import that package,
the operation SHALL act as a binding that offers no YAML.

#### Scenario: ROP-012.01 A YAML target with the import

- **WHEN** the program imports `oscal/v1/yaml`, and the resolver gives the bytes of a valid catalog
  in YAML for the `href` of the import of a profile
- **THEN** `ResolveImport` returns a `*CatalogDocument` that is equal to the result of
  `yaml.Parse` on those bytes, and no error

#### Scenario: ROP-012.02 A YAML rlink before a base64 object with the import

- **WHEN** the program imports `oscal/v1/yaml`, and a resource has an `rlink` with the media type
  `application/yaml` and a `base64` object with no media type
- **THEN** the operation calls the resolver for the `href` of the `rlink`

#### Scenario: ROP-012.03 A YAML target that the YAML reader rejects

- **WHEN** the program imports `oscal/v1/yaml`, and the bytes of the target hold two YAML documents
- **THEN** the operation reports the parse-error category

#### Scenario: ROP-012.04 A YAML target without the import

- **WHEN** the program does not import `oscal/v1/yaml`, and the bytes of the target start with
  `catalog:`
- **THEN** the operation reports the parse-error category, and its message names the package
  `oscal/v1/yaml`

#### Scenario: ROP-012.05 Only a YAML rlink without the import

- **WHEN** the program does not import `oscal/v1/yaml`, and the only `rlink` of a resource has the
  media type `application/oscal.catalog+yaml`
- **THEN** the operation reports the reference-error category, and does not call the resolver

#### Scenario: ROP-012.06 A program without the import links no YAML parser

- **WHEN** a program imports `oscal/v1` only
- **THEN** no package of the module `go.yaml.in/yaml/v4` is in its build

[REF-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-006-the-binding-reads-the-first-candidate-of-a-resource
[REF-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-009-the-first-byte-selects-json-or-yaml
[REF-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-014-a-media-type-names-json-or-yaml
