# schema-conformance Specification

## Purpose

Defines the rules of the schema check of this binding where the contract leaves a choice: the source
of the checked schema, the failures of an input with root keys of two document types, the entry that
stands for one fault, and the branch of a union or of a single-or-many property that the check
reports.

## Requirements

### Requirement: SCC-001 The checked schema and the naming manifest are those of the pinned archive

The binding SHALL hold a copy of the complete schema and a copy of the naming manifest of the pinned
spec artifact. Each copy SHALL have the bytes of its file in that artifact. The check SHALL use the
copy of the schema as the schema, and the copy of the manifest for the distinguishing properties of
the unions and for the kind of each enum.

#### Scenario: SCC-001.01 The copies have the bytes of the archive

- **WHEN** the binding is built from the pinned spec artifact
- **THEN** the copy of the schema and the copy of the manifest each have the bytes of their file in
  the artifact

#### Scenario: SCC-001.02 A copy that differs from its file

- **WHEN** a copy has other bytes than its file in the pinned spec artifact
- **THEN** a test of the binding fails and names the copy

### Requirement: SCC-002 An input with root keys of two document types gives a parse error with one entry at the root

A root key is a member name of an object that is the body field of a document wrapper ([MDL-002]).
The member `$schema` is not a root key. [PRS-013] sets no rule for the failures of an object whose
root keys name two or more document types. The check SHALL report a parse error for such an object.
The error SHALL carry exactly one entry, at the root. The message of the entry SHALL state that the
input names more than one OSCAL document type.

#### Scenario: SCC-002.01 Two root keys

- **WHEN** the input is an object that has the members `catalog` and `profile`
- **THEN** the check reports a parse error that carries exactly one entry, at `$`, and the message
  of the entry states that the input names more than one OSCAL document type

#### Scenario: SCC-002.02 The directive member is not a root key

- **WHEN** the input is an object that has the members `$schema` and `catalog`, and the `catalog`
  member has one fault
- **THEN** the check reports a parse error that carries exactly one entry

### Requirement: SCC-003 One entry stands for one fault

The check SHALL give one entry for each fault ([PRS-013.01]). The location of an entry is as
[ERM-003] states. A fault is one of these:

1. A property that the schema requires and an object lacks. The entry is at the object. Its message
   names the property.
2. A property that the schema does not define and an object holds. The entry is at the object. Its
   message names the property.
3. A value that the schema rejects, whatever number of rules it breaks. The entry is at the value.

#### Scenario: SCC-003.01 Two missing properties of one object

- **WHEN** the metadata of a catalog lacks `title` and `version`
- **THEN** the parse error carries two entries, both at `$['catalog']['metadata']`, and their
  messages name `title` and `version`

#### Scenario: SCC-003.02 Two unknown properties of one object

- **WHEN** a link of a catalog holds the unknown properties `media_type` and `x`
- **THEN** the parse error carries two entries, both at the link, and their messages name
  `media_type` and `x`

#### Scenario: SCC-003.03 A missing property and an unknown property

- **WHEN** a link of a catalog has no `href` and holds the unknown property `media_type`
- **THEN** the parse error carries two entries, both at the link

#### Scenario: SCC-003.04 A value that breaks several rules

- **WHEN** a party of a catalog has the email address `a@b` followed by a line feed character
- **THEN** the parse error carries exactly one entry, and it is at that email address

#### Scenario: SCC-003.05 A value of an open enum that fails the base datatype

- **WHEN** the `algorithm` of a hash is ` SHA-256` with a leading space
- **THEN** the parse error carries exactly one entry, and it is at the `algorithm`

#### Scenario: SCC-003.06 An array that the schema rejects

- **WHEN** the `controls` of a catalog is an empty array
- **THEN** the parse error carries exactly one entry, and it is at the `controls`

#### Scenario: SCC-003.07 A document with many faults

- **WHEN** the metadata of a catalog has 150 `props` items, and each item lacks the `value`
- **THEN** the parse error carries 150 entries, and it states no limit

#### Scenario: SCC-003.08 The location of a rejected closed-enum value

- **WHEN** the `how-many` of the first parameter selection of a catalog is `seven`
- **THEN** the parse error carries exactly one entry, and its location is
  `$['catalog']['params'][0]['select']['how-many']`

### Requirement: SCC-004 A union object that does not select one branch gives the failures of one branch

[PRS-014] covers an object that holds the distinguishing property of exactly one branch of a union.
The check SHALL report the failures of one branch only for another object of a union. The branch is
the first of these candidates in the order of the branches in the schema:

1. When the object holds the distinguishing property of one branch or more, the candidates are
   these branches.
2. When the object holds no distinguishing property, the candidates are all branches.

#### Scenario: SCC-004.01 An object that holds the property of each branch

- **WHEN** a group of a catalog holds a `title`, a valid `groups` and a valid `controls`
- **THEN** the parse error carries exactly one entry, and it is at the group

#### Scenario: SCC-004.02 An object that holds no distinguishing property

- **WHEN** a group of a catalog holds a `title` and the unknown property `x`
- **THEN** the parse error carries exactly one entry, and it is at the group

### Requirement: SCC-005 A single-or-many property gives the failures of the branch of its kind

A property of the single-or-many kind ([MDL-012]) holds one item or a list of items. The check SHALL
report the failures of one branch only:

1. For an object, the branch is the item.
2. For an array, the branch is the list.
3. For any other value, the branch is the item.

#### Scenario: SCC-005.01 One item with a fault

- **WHEN** the `mappings` of a mapping collection is one object that lacks `uuid`
- **THEN** the parse error carries exactly one entry, and it is at that object

#### Scenario: SCC-005.02 A list with a faulty item

- **WHEN** the `mappings` of a mapping collection is an array of one object that lacks `uuid`
- **THEN** the parse error carries exactly one entry, and it is at that object

#### Scenario: SCC-005.03 A value of another kind

- **WHEN** the `mappings` of a mapping collection is a string
- **THEN** the parse error carries exactly one entry, and it is at the `mappings`

[ERM-003]: ../error-values/spec.md#requirement-erm-003-a-failure-entry-identifies-its-location-with-an-rfc-9535-normalized-path
[MDL-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/model-derivation/spec.md#requirement-mdl-002-document-wrapper-names-derive-from-each-wrappers-single-body-field
[MDL-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/model-derivation/spec.md#requirement-mdl-012-a-property-that-holds-one-item-or-a-list-of-items-is-a-single-or-many-type
[PRS-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-013.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
[PRS-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.10.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-014-a-distinguishing-property-selects-the-nested-union-branch-of-parse-failures
