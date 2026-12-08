## MODIFIED Requirements

### Requirement: SCC-002 An input with root keys of two document types gives a parse error with one entry at the root

A root key is a member name of an object that is the body field of a document wrapper.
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

### Requirement: SCC-005 A single-or-many property gives the failures of the branch of its kind

A property of the single-or-many kind holds one item or a list of items. The check SHALL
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

[PRS-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-013-the-root-key-selects-the-document-type-of-the-parse-failures
