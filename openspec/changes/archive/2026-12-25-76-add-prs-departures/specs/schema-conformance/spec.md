# Spec Delta

## MODIFIED Requirements

### Requirement: SCC-001 The checked schema and the naming manifest are those of the pinned archive

The binding SHALL hold a copy of the complete schema and a copy of the naming manifest of the pinned
spec artifact. Each copy SHALL have the bytes of its file in that artifact. The check SHALL use the
copy of the schema as the schema, with the corrections of [PRS-028], [PRS-032] and [PRS-033] in
memory, and the copy of the manifest for the distinguishing properties of the unions and for the
kind of each enum. A correction SHALL NOT change the bytes of the copy.

#### Scenario: SCC-001.01 The copies have the bytes of the archive

- **WHEN** the binding is built from the pinned spec artifact
- **THEN** the copy of the schema and the copy of the manifest each have the bytes of their file in
  the artifact

#### Scenario: SCC-001.02 A copy that differs from its file

- **WHEN** a copy has other bytes than its file in the pinned spec artifact
- **THEN** a test of the binding fails and names the copy

[PRS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-028-a-date-pattern-accepts-a-leap-day-from-1904-to-1996-and-each-offset-up-to-14-hours
[PRS-032]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-032-an-object-holds-each-flag-that-the-metaschema-requires
[PRS-033]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-033-a-base64-value-is-a-valid-encoding-of-rfc-4648

## ADDED Requirements

### Requirement: SCC-008 The departures of a schema fault come from a copy of the requirement index

The binding SHALL hold a copy of `openspec/requirements.json` of the pinned spec artifact. The
copy SHALL have the bytes of its file in that artifact. For [PRS-030], the check SHALL read the
`departures` of each requirement from the copy.

#### Scenario: SCC-008.01 The copy has the bytes of the archive

- **WHEN** the binding is built from the pinned spec artifact
- **THEN** the copy of the requirement index has the bytes of its file in the artifact

#### Scenario: SCC-008.02 A copy that differs from its file

- **WHEN** the copy of the requirement index has other bytes than its file in the pinned spec
  artifact
- **THEN** a test of the binding fails and names the copy

### Requirement: SCC-009 Each rule of the check that departs from OSCAL names one requirement

For [PRS-030], each rule of this list SHALL name its requirement:

1. RFC 3986 for a URI: [PRS-017].
2. No control character in an email address: [PRS-018].
3. RFC 3339 for a date-time: [PRS-019].
4. The corrected date patterns: [PRS-028].
5. A member that [PRS-032] requires: [PRS-032].
6. RFC 4648 for a base64 value: [PRS-033].
7. The major number of the declared version: [PRS-026].

No other rule names a requirement. The value of a missing member is its object.

#### Scenario: SCC-009.01 A requirement that the copy of the index does not hold

- **WHEN** the copy of the requirement index holds no entry for a requirement of the list
- **THEN** a test of the binding fails and names the requirement

#### Scenario: SCC-009.02 A missing member of an object that the vendored schema also rejects

- **WHEN** a catalog holds a party with a `type`, no `uuid`, and the email address `a b`, which
  the pattern of `EmailAddressDatatype` rejects
- **THEN** the entry at the party for the missing `uuid` carries no departure

#### Scenario: SCC-009.03 A missing member of an object that the vendored schema accepts

- **WHEN** a catalog holds a party with a `type` and no `uuid`, and has no other fault
- **THEN** the entry at the party carries the first `id`, in `id` order, of the `departures` that
  the copy of the requirement index holds for [PRS-032]

[PRS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[PRS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-018-an-email-address-holds-no-control-character
[PRS-019]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-019-a-date-time-value-matches-the-grammar-of-rfc-3339
[PRS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-026-a-document-of-another-oscal-major-version-is-a-parse-error
[PRS-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-030-a-schema-fault-of-a-rule-that-departs-from-oscal-carries-its-departure
