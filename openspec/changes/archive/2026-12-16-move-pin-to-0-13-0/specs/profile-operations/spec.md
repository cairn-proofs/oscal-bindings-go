# Spec Delta

## MODIFIED Requirements

### Requirement: PRO-004 An import gives the error of ResolveImport

When the resolution of an import fails, `ResolveProfile` SHALL return the error that
`ResolveImport` returns for that import, with no change, also for an imported profile. After the
context is done, the operation SHALL NOT call the resolver. These are the exceptions:

1. A URI on the import chain ([PRR-042]).
2. A target that is schema-valid and fails only the constraint manifest. It resolves ([PRR-003]).
3. A target of another OSCAL major version ([PRR-041]).

#### Scenario: PRO-004.01 A target that is not JSON

- **WHEN** the resolver gives the bytes `not json` for the import of the profile
- **THEN** the operation gives an `*Error` in the category `ErrParse`, with the message that
  `ResolveImport` gives for that import

#### Scenario: PRO-004.02 A cancelled context in an imported profile

- **WHEN** profile A imports profile B, and the resolver returns `context.Canceled` for the import
  of profile B
- **THEN** the operation gives an `*Error` in the category `ErrRead`, and
  `errors.Is(err, context.Canceled)` is true

#### Scenario: PRO-004.03 A target that fails only the constraint manifest

- **WHEN** the resolver gives a catalog that is valid against the schema and fails the constraint
  manifest for the import of the profile
- **THEN** the operation gives the resolved catalog, and `ResolveImport` gives the category
  `ErrParse` for the same import

#### Scenario: PRO-004.04 A target that fails the schema

- **WHEN** the resolver gives a catalog with the `uuid` `not a uuid` for the import of the profile
- **THEN** the operation gives an `*Error` in the category `ErrParse`

#### Scenario: PRO-004.05 A context that is done

- **WHEN** the context is cancelled before the call
- **THEN** the operation gives an `*Error` in the category `ErrRead`, with
  `errors.Is(err, context.Canceled)` true, and the resolver gets no call

#### Scenario: PRO-004.06 A target of another major version

- **WHEN** the active release is `1.2.3`, and the resolver gives a catalog with the
  `oscal-version` `2.0.0` for the import of the profile
- **THEN** the operation gives an `*Error` in the category `ErrResolution`, `errors.Is(err,
  ErrParse)` is false, and `ResolveImport` gives the category `ErrParse` for the same import

[PRR-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-003-each-import-resolves-as-ref-010-states
[PRR-041]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-041-a-major-version-that-differs
[PRR-042]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-042-a-tracked-uri-of-the-chain
