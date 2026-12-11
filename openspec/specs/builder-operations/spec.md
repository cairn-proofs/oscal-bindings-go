# builder-operations Specification

## Purpose

Defines the Go form of the back-matter builders. Covers the builders of a hash, an rlink and a
resource, their options and the identifier of a resource. Also covers their errors and limits.

## Requirements

### Requirement: BOP-001 NewHash builds a hash

The package SHALL export the type `HashOption`, the option `WithAlgorithm(HashAlgorithm)` and
`NewHash(value string, opts ...HashOption) (Hash, error)` for the hash builder of [BMB-001]:

1. With no `WithAlgorithm` option, the algorithm of the result is `SHA-256`.
2. A value of `HashAlgorithm` that is not one of its constants is accepted when the schema
   accepts it.

#### Scenario: BOP-001.01 The default algorithm

- **WHEN** a caller calls `NewHash` with a value of 64 hexadecimal digits and no option
- **THEN** the error is nil, and the result has the algorithm `HashAlgorithmSha256` and that value

#### Scenario: BOP-001.02 A constant of HashAlgorithm

- **WHEN** a caller calls `NewHash` with a value of 128 hexadecimal digits and
  `WithAlgorithm(HashAlgorithmSha512)`
- **THEN** the error is nil, and the result has the algorithm `SHA-512`

#### Scenario: BOP-001.03 An algorithm that is not a constant

- **WHEN** a caller calls `NewHash` with a value of 64 hexadecimal digits and
  `WithAlgorithm("SHA-999")`
- **THEN** the error is nil, and the result has the algorithm `SHA-999`

### Requirement: BOP-002 NewRlink builds an rlink

The package SHALL export the type `RlinkOption`, the options `WithMediaType(string)` and
`WithHashes(...Hash)`, and `NewRlink(href string, opts ...RlinkOption) (BackMatterResourceRlink,
error)` for the rlink builder of [BMB-002]. An option that the caller does not give leaves its field
of the result nil.

#### Scenario: BOP-002.01 Only a reference

- **WHEN** a caller calls `NewRlink` with the `href` `https://example.org/a.pdf` and no option
- **THEN** the error is nil, `MediaType` and `Hashes` of the result are nil, and the JSON of the
  result has the member `href` only

#### Scenario: BOP-002.02 A media type and a hash

- **WHEN** a caller calls `NewRlink` with an `href`, `WithMediaType("application/pdf")` and
  `WithHashes(h)`, where `h` is a valid hash
- **THEN** the error is nil, and the result has the `href`, the media type `application/pdf` and
  the one hash `h`

### Requirement: BOP-003 NewResource builds a resource

The package SHALL export the type `ResourceOption`, the options `WithTitle(string)`,
`WithDescription(string)`, `WithRlinks(...BackMatterResourceRlink)`, `WithIdentifier(string)`,
`WithKey(string)` and `WithDocumentIDs(...DocumentId)`, and `NewResource(opts ...ResourceOption)
(BackMatterResource, error)` for [BMB-003]. An option that the caller does not give leaves its
field nil. With no identifier and no key, `Uuid` is a random UUID version 4.

#### Scenario: BOP-003.01 A generated identifier

- **WHEN** a caller calls `NewResource` two times with `WithTitle("Access Control Policy")` only
- **THEN** each `Uuid` is a UUID version 4 in lowercase that matches the UUID datatype of the
  schema, and the two values are different

#### Scenario: BOP-003.02 An identifier and a title

- **WHEN** a caller calls `NewResource` with
  `WithIdentifier("0c6b8f1e-4a2d-4b7e-9c3f-5d6e7f8a9b0c")` and `WithTitle("Access Control Policy")`
- **THEN** the error is nil, `Uuid` is that identifier, and `Description`, `Rlinks` and
  `DocumentIds` are nil

### Requirement: BOP-004 A key gives a UUID version 5

When the caller gives `WithKey` and no `WithIdentifier`, `NewResource` SHALL set `Uuid` to the
UUID version 5 of [BMB-004], in lowercase. The key is used as the caller gives it. The builder
does not change its case, its white space or its Unicode form.

#### Scenario: BOP-004.01 The derived identifier

- **WHEN** a caller calls `NewResource` with the key of [BMB-004.01] and no other option
- **THEN** `Uuid` is the identifier that [BMB-004.01] states

#### Scenario: BOP-004.02 Two keys that differ in case

- **WHEN** a caller calls `NewResource` with `WithKey("https://example.org/A")`, and then with
  `WithKey("https://example.org/a")`
- **THEN** the two values of `Uuid` are different, and each is a UUID version 5 in lowercase

### Requirement: BOP-005 The options and the result

The builders of [BOP-001], [BOP-002] and [BOP-003] SHALL apply the options in order:

1. A nil option has no effect.
2. A later option of one kind replaces an earlier option of the same kind.

The result SHALL share no memory with the arguments. A later change to a slice that the caller
gave does not change the result.

#### Scenario: BOP-005.01 A nil option

- **WHEN** a caller calls `NewHash` with a valid value and the option `nil`
- **THEN** the error is nil, and the algorithm of the result is `SHA-256`

#### Scenario: BOP-005.02 Two options of one kind

- **WHEN** a caller calls `NewResource` with `WithTitle("A")` and then `WithTitle("B")`
- **THEN** the title of the result is `B`

#### Scenario: BOP-005.03 A change to a slice of the caller

- **WHEN** a caller calls `NewRlink` with `WithHashes(hashes...)`, and then changes the `Value` of
  `hashes[0]`
- **THEN** the hash of the result has the value that the caller gave first

### Requirement: BOP-006 Invalid input gives a builder error

For invalid input, each builder of [BOP-001], [BOP-002] and [BOP-003] SHALL return its zero value
and an `*Error` in the category `ErrBuilder` ([ERR-013]). It has no entry and no limit property.
Its message names the first failure. Input is invalid when:

1. A string is not valid UTF-8.
2. A list has no item.
3. The input breaks a rule of [BMB-003] or [BMB-004].
4. `ValidateElement` finds a failure in the result, with the type `hash`,
   `back-matter-resource-rlink` or `back-matter-resource`.

#### Scenario: BOP-006.01 An algorithm that the schema rejects

- **WHEN** a caller calls `NewHash` with a valid value and `WithAlgorithm(" SHA-256")`
- **THEN** the result is the zero `Hash`, the error has the category `ErrBuilder`, and a test for
  the category `ErrParse` is false

#### Scenario: BOP-006.02 A constraint failure

- **WHEN** a caller calls `NewHash` with a value of 63 hexadecimal digits and no option
- **THEN** the error has the category `ErrBuilder`, it carries no entry, and its message holds the
  location `$[0]['value']`

#### Scenario: BOP-006.03 An empty list

- **WHEN** a caller calls `NewResource` with `WithRlinks()` and no other option
- **THEN** the error has the category `ErrBuilder`

#### Scenario: BOP-006.07 An empty list of hashes

- **WHEN** a caller calls `NewRlink` with a valid `href` and `WithHashes()`
- **THEN** the error has the category `ErrBuilder`

#### Scenario: BOP-006.08 An empty list of document identifiers

- **WHEN** a caller calls `NewResource` with `WithDocumentIDs()` and no other option
- **THEN** the result is the zero `BackMatterResource`, and the error has the category `ErrBuilder`

#### Scenario: BOP-006.09 An empty list of hashes in a nested rlink

- **WHEN** a caller calls `NewResource` with `WithRlinks` and an rlink whose `Hashes` is an empty list that
  is not nil
- **THEN** the result is the zero `BackMatterResource`, and the error has the category `ErrBuilder`

#### Scenario: BOP-006.04 A key and an identifier

- **WHEN** a caller calls `NewResource` with `WithKey("k")` and a valid `WithIdentifier`
- **THEN** the error has the category `ErrBuilder`

#### Scenario: BOP-006.05 A key that is not valid UTF-8

- **WHEN** a caller calls `NewResource` with `WithKey("\xff")`
- **THEN** the error has the category `ErrBuilder`

#### Scenario: BOP-006.06 A title that is not valid UTF-8

- **WHEN** a caller calls `NewResource` with `WithTitle("\xff")`
- **THEN** the error has the category `ErrBuilder`

### Requirement: BOP-007 The limits of the binding apply to the builders

The limits `constraint-work` and `constraint-failures` of `docs/limits.md` SHALL apply to each
builder of [BOP-001], [BOP-002] and [BOP-003], and no other limit applies:

1. Over `constraint-work`: an `ErrLimitExceeded` error with that limit property ([ERR-011]). It is
   not a builder error.
2. Over 1,000 constraint failures: the builder error of [BOP-006].

#### Scenario: BOP-007.01 A resource over the work limit

- **WHEN** the evaluation of the constraints of the result of `NewResource` uses more work than
  `constraint-work` allows
- **THEN** the error has the category `ErrLimitExceeded` and the limit property `constraint-work`,
  and a test for the category `ErrBuilder` is false

[BMB-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-001-build-a-back-matter-hash-value
[BMB-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-002-build-a-back-matter-rlink-value
[BMB-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-003-build-a-back-matter-resource-value
[BMB-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-004-a-key-gives-the-resource-identifier
[ERR-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-011-an-element-over-a-documented-limit-is-a-limit-exceeded-error
[ERR-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-013-invalid-input-to-a-back-matter-builder-is-a-builder-error
[BMB-004.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#scenario-bmb-00401-a-key-gives-the-derived-identifier
[BOP-001]: #requirement-bop-001-newhash-builds-a-hash
[BOP-002]: #requirement-bop-002-newrlink-builds-an-rlink
[BOP-003]: #requirement-bop-003-newresource-builds-a-resource
[BOP-006]: #requirement-bop-006-invalid-input-gives-a-builder-error
