# profile-operations Specification

## Purpose

Defines the Go form of profile resolution. Covers the signature of `ResolveProfile`, the form of the
timestamp, the errors for a missing argument and the errors that an import gives.

## Requirements

### Requirement: PRO-001 ResolveProfile resolves a profile to a catalog

The package SHALL export `ResolveProfile(ctx context.Context, doc OscalDocument, baseURI string,
resolver Resolver, timestamp string) (*CatalogDocument, error)` for [PRR-001]. An empty `baseURI`
is no base URI. The operation SHALL give `ctx` to each call of `resolver`, and SHALL report an
error of `resolver` as [ROP-001] states. The result SHALL share no memory with `doc`. On an error,
the result SHALL be nil.

#### Scenario: PRO-001.01 A profile imports a catalog

- **WHEN** the caller gives a profile whose one import has the `href`
  `https://example.org/c/catalog.json`, the base URI `https://example.org/p/profile.json`, the
  timestamp `2026-01-02T00:00:00Z`, and a resolver that gives a valid catalog with the control
  `ac-1` for that URI
- **THEN** the error is nil, and the result is a `*CatalogDocument` that holds the control `ac-1`

#### Scenario: PRO-001.02 The result is a copy

- **WHEN** the caller sets the `Title` of the metadata of the result to a new value
- **THEN** the metadata of `doc` keeps its title

#### Scenario: PRO-001.03 A wrapped read error

- **WHEN** the resolver returns `fmt.Errorf("denied: %w", ErrRead)` for the import
- **THEN** the operation gives an `*Error` in the category `ErrRead`, its message holds `denied`,
  and the result is nil

#### Scenario: PRO-001.04 The context of the caller

- **WHEN** profile A imports profile B, profile B imports a catalog, and the caller gives a
  context that holds a value
- **THEN** each of the two calls of the resolver receives a context that holds that value

### Requirement: PRO-002 A missing argument is an error with no category

Before each other step, `ResolveProfile` SHALL give an error with no category of [ERR-001] when
one of these conditions is true:

1. `doc` is nil, or a nil pointer to a document wrapper.
2. `resolver` is nil.

A document that `Serialize` cannot write SHALL give the error of `Serialize`.

#### Scenario: PRO-002.01 A nil resolver

- **WHEN** the caller gives a nil `resolver`, with the base URI `p/profile.json`
- **THEN** the error is not nil, a test for each category is false, and the result is nil

#### Scenario: PRO-002.02 A nil document

- **WHEN** the caller gives a nil `*ProfileDocument`
- **THEN** the error is not nil, and a test for each category is false

### Requirement: PRO-003 The timestamp is the text of last-modified

The `last-modified` of the result SHALL be `timestamp`, with no change. A `timestamp` that does not
conform to the definition `DateTimeWithTimezoneDatatype` of the vendored schema gives a catalog
that does not conform. After the checks of [PRR-001], the operation SHALL then report the
resolution-error category of [ERR-009], as [PRR-002] states, and SHALL NOT call the resolver.

#### Scenario: PRO-003.01 A timestamp with no timezone

- **WHEN** the timestamp is `2026-01-02T00:00:00`
- **THEN** the operation reports the resolution-error category, and does not call the resolver

#### Scenario: PRO-003.02 The text of the timestamp

- **WHEN** the timestamp is `2026-01-02T00:00:00.500+00:00`
- **THEN** the `LastModified` of the metadata of the result is `2026-01-02T00:00:00.500+00:00`

#### Scenario: PRO-003.03 The check of the base URI comes first

- **WHEN** the base URI is `p/profile.json`, and the timestamp is `2026-01-02`
- **THEN** the operation reports the reference-error category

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

[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-009-error-categories-form-a-tree
[PRR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-001-resolve-a-profile-to-a-catalog
[PRR-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-002-the-resolved-catalog-is-schema-valid
[PRR-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-003-each-import-resolves-as-ref-010-states
[PRR-041]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-041-a-major-version-that-differs
[PRR-042]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/profile-resolution/spec.md#requirement-prr-042-a-tracked-uri-of-the-chain
[ROP-001]: ../reference-operations/spec.md#requirement-rop-001-a-resolver-function-reads-each-target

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

