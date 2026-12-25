# element-operations Specification

## Purpose
Defines the Go form of the public operations that check a standalone OSCAL element and list the
element types. Covers the list of element types, the result of the check, the function that
checks an element, its errors, and the limits that apply to the check.

## Requirements

### Requirement: EOP-001 ElementTypes lists the element types

The package SHALL export `ElementTypes() []string` for the operation of [ELV-002]. It SHALL return
the element-type name of each type of the naming manifest, and no other name, in code-point
order. Each call SHALL return a new slice.

#### Scenario: EOP-001.01 The list

- **WHEN** a caller calls `ElementTypes`
- **THEN** the list has 244 names, it starts with `action`, it ends with `threat-id-system`, and
  it holds `back-matter`, `hash-algorithm` and `parameter`

#### Scenario: EOP-001.02 The caller changes the list

- **WHEN** a caller changes the first item of the result of `ElementTypes`, and then calls
  `ElementTypes` again
- **THEN** the second result has the name `action` as its first item

### Requirement: EOP-002 ElementResult holds the verdict and the failures

The package SHALL export the type `ElementResult` with these fields:

1. `Valid`: true only when `Failures` is empty and `Incomplete` is false.
2. `Failures`: a list of `Failure`. A failure of the constraint manifest has its `id` in
   `ConstraintID` ([ELV-005]). A failure of the schema has none.
3. `Incomplete`: true when a documented limit stopped the list.
4. `Limit`: the name of that limit, or the empty string.

#### Scenario: EOP-002.01 A schema failure

- **WHEN** a result is for a `parameter-selection` element whose `how-many` is `seven`
- **THEN** `Valid` is false, `Failures` has one failure with the location `$[0]['how-many']` and an
  empty `ConstraintID`, and `Incomplete` is false

#### Scenario: EOP-002.02 A constraint failure

- **WHEN** a result is for a `hash` element with the algorithm `SHA-256` and a value of 63
  hexadecimal digits
- **THEN** `Failures` has one failure with the `ConstraintID` `oscal-check-hash-length-SHA2-3-256`
  and the location `$[0]['value']`

#### Scenario: EOP-002.03 A valid element

- **WHEN** a result is for a valid element
- **THEN** `Valid` is true, `Failures` is empty, `Incomplete` is false, and `Limit` is empty

### Requirement: EOP-003 ValidateElement checks one element from JSON bytes

The package SHALL export `ValidateElement(elementType string, data []byte) (ElementResult, error)`
for the operation of [ELV-001]. The argument `data` is the JSON text of one element of the type
that `elementType` names. An element that is not valid gives a result and no error. The function
returns an error only as the requirements below state.

#### Scenario: EOP-003.01 A valid element

- **WHEN** `ValidateElement` receives the type `observation` and the bytes of a valid observation
- **THEN** the result is valid, it has no failure, and the error is nil

#### Scenario: EOP-003.02 An invalid element

- **WHEN** `ValidateElement` receives the type `hash` and the bytes of a hash with the algorithm
  `SHA-256` and a value of 63 hexadecimal digits
- **THEN** the result is not valid, and the error is nil

#### Scenario: EOP-003.03 A list element

- **WHEN** `ValidateElement` receives the type `mapping-collection-mappings` and the bytes of a
  list of two valid mappings
- **THEN** the result is valid

### Requirement: EOP-004 An unknown type and bytes that are not JSON are errors

`ValidateElement` SHALL return an error, and no result, in these two situations:

1. The type is not in the list of [EOP-001]. The error has the category `ErrUnknownElementType`
   ([ELV-003]). The function checks the type before it reads the bytes.
2. The bytes are not valid UTF-8, or they are not one valid JSON value. The error has the category
   `ErrParse` and carries no entry.

#### Scenario: EOP-004.01 An unknown type

- **WHEN** `ValidateElement` receives the type `no-such-element` and the bytes of a valid property
- **THEN** the error has the category `ErrUnknownElementType`

#### Scenario: EOP-004.02 An unknown type and bad bytes

- **WHEN** `ValidateElement` receives the type `no-such-element` and the bytes `{`
- **THEN** the error has the category `ErrUnknownElementType`

#### Scenario: EOP-004.03 Bytes that are not JSON

- **WHEN** `ValidateElement` receives the type `property` and the bytes `{`
- **THEN** the error has the category `ErrParse`, and it carries no entry

### Requirement: EOP-005 The limits of the binding apply to ValidateElement

Each limit of `docs/limits.md` that names `ValidateElement` SHALL apply to it, and no other limit
applies ([ELV-004]):

1. Over `json-depth`: an `ErrLimitExceeded` error with that limit property ([ERR-011]). It is not
   a parse error.
2. Over `constraint-work`: an `ErrLimitExceeded` error with that limit property.
3. Over 1,000 constraint failures: a result with the first 1,000, `Incomplete` true and `Limit`
   `constraint-failures`.

#### Scenario: EOP-005.01 An element nested over the depth limit

- **WHEN** `ValidateElement` receives the type `property` and an element that nests arrays deeper
  than `json-depth`
- **THEN** the error has the category `ErrLimitExceeded` and the limit property `json-depth`, and
  a test for the category `ErrParse` is false

#### Scenario: EOP-005.02 An element over the work limit

- **WHEN** the evaluation of the constraints of an element uses more work than `constraint-work`
  allows
- **THEN** the error has the category `ErrLimitExceeded` and the limit property `constraint-work`

#### Scenario: EOP-005.03 More failures than the limit

- **WHEN** the caller validates a `control` element that holds 2,000 properties that
  `oscal-control-prop-name` rejects
- **THEN** `Failures` has 1,000 failures, the first 1,000 in the order of [CEV-004], `Incomplete`
  is true, and `Limit` is `constraint-failures`

#### Scenario: EOP-005.04 Many schema failures

- **WHEN** the caller validates a `control` element that has 10,000 faults of the schema
- **THEN** `Failures` has one failure for each fault, `Incomplete` is false, and `Limit` is empty

[CEV-004]: ../constraint-evaluation/spec.md#requirement-cev-004-the-failures-are-in-the-order-of-their-locations
[ELV-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-001-validate-a-standalone-element-against-a-named-type
[ELV-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-002-element-type-names-are-kebab-case-and-derived-from-the-type-names
[ELV-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-003-an-unknown-element-type-is-reported-not-silently-accepted
[ELV-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-004-a-binding-can-limit-the-resources-that-element-validation-uses
[ELV-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/element-validation/spec.md#requirement-elv-005-element-validation-applies-the-constraints-that-the-element-can-decide
[ERR-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-011-an-element-over-a-documented-limit-is-a-limit-exceeded-error

### Requirement: EOP-006 No failure of an element carries a departure

No failure in the `Failures` of an `ElementResult` SHALL carry a departure. Its `Departure` SHALL
be the empty string, because a failure of an element is not an entry of a parse error.

#### Scenario: EOP-006.01 A failure of a rule with a departure

- **WHEN** a result is for a `parameter` element with a `label` and no `id`
- **THEN** `Failures` has one failure with the location `$[0]`, and its `Departure` is the empty
  string
