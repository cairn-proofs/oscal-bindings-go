# reference-operations Specification

## Purpose

Defines the Go form of reference resolution. Covers the resolver type and the operations that
resolve an import reference, a document link and a link to a back-matter resource. Also covers the
location of a reference, the errors for a bad argument, the hash algorithms that the binding
checks, and the check of the constraints that read another document.

## Requirements

### Requirement: ROP-001 A Resolver function reads each target

The package SHALL export the type `Resolver`, which is `func(ctx context.Context, uri string)
(data []byte, retrievalURI string, err error)`, for the resolver of [REF-001]. An operation SHALL
give its own `ctx` to each call. For an `err` that is not nil, the operation SHALL report:

1. The not-found category, when `errors.Is(err, ErrNotFound)` is true.
2. The read-error category, for each other `err`.

The message SHALL hold the URI and the text of `err`.

#### Scenario: ROP-001.01 A category value as the error

- **WHEN** the resolver returns the error `ErrNotFound` for the URI
  `https://example.org/c/catalog.json`
- **THEN** the operation gives an `*Error` in the category `ErrNotFound`, and its message holds
  that URI

#### Scenario: ROP-001.02 A wrapped read error

- **WHEN** the resolver returns `fmt.Errorf("denied: %w", ErrRead)`
- **THEN** the operation gives an `*Error` in the category `ErrRead`, and its message holds
  `denied`

#### Scenario: ROP-001.03 An error with no category

- **WHEN** the resolver returns `context.Canceled`
- **THEN** the operation gives an `*Error` in the category `ErrRead`

#### Scenario: ROP-001.04 The context of the caller

- **WHEN** the caller gives an operation a context that holds a value
- **THEN** each call of the resolver receives a context that holds that value

### Requirement: ROP-002 A location is a Normalized Path in the written document

An operation of this capability SHALL take an import reference or a link as a location. The
location is an RFC 9535 Normalized Path in the JSON that `Serialize` writes for the document:

1. The location of an import reference names its `href`.
2. The location of a link names the `link` object.

A location that is not a Normalized Path, or that names no node of the document, SHALL report the
access-error category of [ERR-001].

#### Scenario: ROP-002.01 A query that is not a Normalized Path

- **WHEN** the location is `$.profile.imports[0].href`
- **THEN** the operation reports the access-error category, and does not call the resolver

#### Scenario: ROP-002.02 A location with no node

- **WHEN** a profile has one import, and the location is `$['profile']['imports'][1]['href']`
- **THEN** the operation reports the access-error category, and does not call the resolver

### Requirement: ROP-003 ResolveImport resolves an import reference

The package SHALL export `ResolveImport(ctx context.Context, doc OscalDocument, reference, baseURI
string, resolver Resolver) (OscalDocument, string, error)` for [REF-010]. `reference` is a
location of [ROP-002]. An empty `baseURI` is no base URI. The results are the target and its base
URI, where the empty string is no base URI. After the check of [REF-002], a location of another
node than an import reference SHALL report the access-error category.

#### Scenario: ROP-003.01 A profile imports a catalog

- **WHEN** the `href` of the import of a profile is `https://example.org/c/catalog.json`, the
  caller gives no base URI, and the resolver gives the bytes of a valid catalog with that URI as
  the retrieval URI
- **THEN** the error is nil, the target is a `*CatalogDocument`, and the base URI is
  `https://example.org/c/catalog.json`

#### Scenario: ROP-003.02 The location of the import object

- **WHEN** the location is `$['profile']['imports'][0]`, which names the import and not its `href`
- **THEN** the operation reports the access-error category, and does not call the resolver

#### Scenario: ROP-003.03 A base64 target with no base URI

- **WHEN** the caller gives no base URI, and the import reads the `base64` object of a resource
  of the profile
- **THEN** the error is nil, and the base URI of the target is the empty string

#### Scenario: ROP-003.04 The check of the base URI comes first

- **WHEN** the base URI is `p/profile.json`, and the location is `$['profile']['metadata']`
- **THEN** the operation reports the reference-error category

### Requirement: ROP-004 ResolveDocumentLink resolves a document link

The package SHALL export `ResolveDocumentLink(ctx context.Context, doc OscalDocument, link,
baseURI string, resolver Resolver) (OscalDocument, string, error)` for [REF-016]. `link` is a
location of [ROP-002]. `baseURI` and the results have the form that [ROP-003] states.

#### Scenario: ROP-004.01 A leveraged authorization links a system security plan

- **WHEN** the caller gives no base URI, the location names the `link` with the `rel`
  `system-security-plan` of a leveraged authorization, its `href` is
  `https://example.org/l/ssp.json`, and the resolver gives the bytes of a valid system security
  plan with that URI as the retrieval URI
- **THEN** the error is nil, the target is a `*SystemSecurityPlanDocument`, and the base URI is
  `https://example.org/l/ssp.json`

### Requirement: ROP-005 ResolveLink returns a copy of the resource

The package SHALL export `ResolveLink(doc OscalDocument, link string) (BackMatterResource,
error)` for [REF-011]. `link` is a location of [ROP-002]. The result SHALL share no memory with
`doc`. On an error, the result SHALL be the zero value.

#### Scenario: ROP-005.01 The result is a copy

- **WHEN** the caller sets the `Title` of the result of `ResolveLink` to a new value
- **THEN** the resource in the back-matter of `doc` keeps its title

#### Scenario: ROP-005.02 An error gives the zero value

- **WHEN** the location names a link with the `rel` `implements-policy` of a component
- **THEN** the operation reports the access-error category, and the result is the zero
  `BackMatterResource`

### Requirement: ROP-006 A missing argument is an error with no category

Before each other step, an operation SHALL give an error with no category of [ERR-001] when one
of these conditions is true:

1. `doc` is nil, or a nil pointer to a document wrapper.
2. `resolver` is nil, for `ResolveImport` and `ResolveDocumentLink`.

A document that `Serialize` cannot write SHALL give the error of `Serialize`.

#### Scenario: ROP-006.01 A nil resolver

- **WHEN** the caller gives a nil `resolver` to `ResolveImport`, with the base URI
  `p/profile.json`
- **THEN** the error is not nil, and a test for each category is false

#### Scenario: ROP-006.02 A nil document

- **WHEN** the caller gives a nil `*ProfileDocument` to `ResolveLink`
- **THEN** the error is not nil, and a test for each category is false

### Requirement: ROP-007 An href that is not a URI reference is a reference error

An operation can follow the `href` of an import reference, of a link or of an `rlink`. When that
`href` does not match the production `URI-reference` of RFC 3986, the operation SHALL report the
reference-error category of [ERR-001]. It SHALL not call the resolver for that `href`. A document
that `Parse` returns has no such `href`.

#### Scenario: ROP-007.01 An href with a space

- **WHEN** a caller builds a profile whose import has the `href` `catalog file.json`, and gives
  the base URI `https://example.org/p/profile.json`
- **THEN** `ResolveImport` reports the reference-error category, and does not call the resolver

### Requirement: ROP-008 The binding checks the eight algorithms of HashAlgorithm

For [REF-008], the binding SHALL support each algorithm that a constant of `HashAlgorithm` names:
`SHA-224`, `SHA-256`, `SHA-384`, `SHA-512`, `SHA3-224`, `SHA3-256`, `SHA3-384` and `SHA3-512`. The
`algorithm` of a hash SHALL be equal to the text of the constant. Each other algorithm is an
algorithm that the binding does not support in [REF-008].

#### Scenario: ROP-008.01 A SHA3-512 hash that differs

- **WHEN** the candidate `rlink` has a `SHA3-512` hash, and the resolver gives other bytes
- **THEN** the operation reports the integrity-error category

#### Scenario: ROP-008.02 An algorithm that the binding does not support

- **WHEN** the candidate `rlink` has only a hash with the algorithm `SHA-999`
- **THEN** the operation reports the integrity-error category, and the message names `SHA-999`

#### Scenario: ROP-008.03 One of two hashes differs

- **WHEN** the candidate `rlink` has a `SHA-256` hash that matches the bytes and a `SHA-512` hash
  that differs
- **THEN** the operation reports the integrity-error category

### Requirement: ROP-009 CheckRemoteConstraints checks the entries that read another document

The package SHALL export `CheckRemoteConstraints(ctx context.Context, doc OscalDocument, baseURI
string, resolver Resolver, strict bool) ([]Failure, error)` for [CNS-028]. An empty `baseURI` is
no base URI. The checks of [ROP-006] come first, and `resolver` is required. Each failure SHALL
carry the `id` of its entry as `ConstraintID`, and its location as a Normalized Path in the JSON
that `Serialize` writes for `doc`. The failures SHALL be in the order of [CEV-004].

#### Scenario: ROP-009.01 A nil resolver

- **WHEN** the caller gives a nil `resolver` to `CheckRemoteConstraints`, with the base URI
  `p/ssp.json`
- **THEN** the error is not nil, and a test for each category is false

#### Scenario: ROP-009.02 A reference that no document satisfies

- **WHEN** the first `by-component` of the first implemented requirement of a system security
  plan has a `provided-by` link whose `uuid` neither the plan nor the leveraged system security
  plan holds, and the resolver gives that leveraged plan
- **THEN** the error is nil, and the result holds one `Failure` with the `ConstraintID`
  `oscal-by-component-uuid-index` and the location
  `$['system-security-plan']['control-implementation']['implemented-requirements'][0]['by-components'][0]['links'][0]`,
  and its message names that `id`

#### Scenario: ROP-009.03 A reference that the leveraged plan satisfies

- **WHEN** a `provided-by` link names a `by-component` that only the leveraged system security
  plan holds, and the resolver gives that leveraged plan
- **THEN** the error is nil, and the result has the length 0

### Requirement: ROP-010 CheckRemoteConstraints checks the document against the schema

After the check of [REF-002], `CheckRemoteConstraints` SHALL check the JSON that `Serialize`
writes for `doc` against the schema, with the rules of the parse path. A `doc` that does not
conform SHALL give the parse error of that check, with its failure entries. The operation SHALL
then not call the resolver.

#### Scenario: ROP-010.01 A document with a bad uuid

- **WHEN** the caller builds a `*SystemSecurityPlanDocument` whose `uuid` is `x`, and gives it
  to `CheckRemoteConstraints`
- **THEN** the operation reports the parse-error category with an entry at the location
  `$['system-security-plan']['uuid']`, and it does not call the resolver

### Requirement: ROP-011 CheckRemoteConstraints stops for the work limit and for a done context

`CheckRemoteConstraints` SHALL stop and return no failure when one of these conditions is true:

1. The work of the constraint evaluation passes the limit `constraint-work` of [CEV-007]. The
   error is in the category `ErrLimitExceeded` with that limit, and it is not a parse error.
2. `ctx` is done before or during a call of the resolver. The error is in the category `ErrRead`, and it
   wraps the error of `ctx`. This is also true when `strict` is false.

#### Scenario: ROP-011.01 A cancelled context in the non-strict mode

- **WHEN** a system security plan has one document link, the caller cancels `ctx` before the
  call, and `strict` is false
- **THEN** the operation reports the read-error category, `errors.Is(err, context.Canceled)` is
  true, and it does not call the resolver

#### Scenario: ROP-011.02 Work over the limit

- **WHEN** the work of the constraint evaluation of the check passes the limit `constraint-work`
- **THEN** the operation reports the limit-exceeded category with the limit `constraint-work`,
  and a test for the parse-error category is false

#### Scenario: ROP-011.03 A context that ends during the last call of the resolver

- **WHEN** a system security plan has one document link, the resolver cancels `ctx` and returns
  its error, and `strict` is false
- **THEN** the operation reports the read-error category and `errors.Is(err, context.Canceled)`
  is true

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

[CEV-004]: ../constraint-evaluation/spec.md#requirement-cev-004-the-failures-are-in-the-order-of-their-locations
[CEV-007]: ../constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[CNS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-028-check-the-entries-that-read-another-document
[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[REF-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-001-a-resolver-from-the-caller-reads-each-target
[REF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-002-the-caller-gives-the-base-uri-of-a-document
[REF-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-006-the-binding-reads-the-first-candidate-of-a-resource
[REF-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-008-the-binding-checks-each-hash-of-an-rlink
[REF-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-009-the-first-byte-selects-json-or-yaml
[REF-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-010-resolve-an-import-reference
[REF-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-011-resolve-a-link-to-a-back-matter-resource
[REF-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-014-a-media-type-names-json-or-yaml
[REF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-016-resolve-a-document-link
[ROP-002]: #requirement-rop-002-a-location-is-a-normalized-path-in-the-written-document
[ROP-003]: #requirement-rop-003-resolveimport-resolves-an-import-reference
[ROP-006]: #requirement-rop-006-a-missing-argument-is-an-error-with-no-category

### Requirement: ROP-013 No failure of CheckRemoteConstraints carries a departure

No failure that `CheckRemoteConstraints` returns SHALL carry a departure. Its `Departure` SHALL be
the empty string, because the failure is not an entry of a parse error. A parse error that the
operation returns carries its departures as each parse error does.

#### Scenario: ROP-013.01 A failure of a remote index entry

- **WHEN** the result of [ROP-009.02] holds its one `Failure`
- **THEN** the `Departure` of that failure is the empty string

[ROP-009.02]: #scenario-rop-00902-a-reference-that-no-document-satisfies
