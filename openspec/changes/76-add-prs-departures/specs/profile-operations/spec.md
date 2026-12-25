# Spec Delta

## ADDED Requirements

### Requirement: PRO-005 A profile of another major version gives the resolution error first

When the `oscal-version` of the profile has a major number that is not the major number of the
active release, `ResolveProfile` SHALL report the resolution-error category of [ERR-009]
([PRR-041]). It SHALL report it before the first call of `resolver`, so the result does not depend
on an import.

#### Scenario: PRO-005.01 A profile of another major version with an import that is not JSON

- **WHEN** the active release is `1.2.3`, the `oscal-version` of the profile is `2.0.0`, and the
  resolver gives the bytes `not json` for its import
- **THEN** the operation gives an `*Error` in the category `ErrResolution`, `errors.Is(err,
  ErrParse)` is false, and the resolver gets no call

[ERR-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-009-error-categories-form-a-tree
[PRR-041]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-041-a-major-version-that-differs
