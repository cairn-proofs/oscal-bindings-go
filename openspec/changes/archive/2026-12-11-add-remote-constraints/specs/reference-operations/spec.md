# Spec Delta

## ADDED Requirements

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

[CNS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-028-check-the-entries-that-read-another-document
[REF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-002-the-caller-gives-the-base-uri-of-a-document
[ROP-006]: #requirement-rop-006-a-missing-argument-is-an-error-with-no-category
[CEV-004]: ../constraint-evaluation/spec.md#requirement-cev-004-the-failures-are-in-the-order-of-their-locations
[CEV-007]: ../constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
