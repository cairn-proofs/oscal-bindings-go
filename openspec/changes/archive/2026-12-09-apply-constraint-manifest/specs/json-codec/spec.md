# Spec Delta

## MODIFIED Requirements

### Requirement: JCD-001 The parse path decodes a tree that passed the schema check

The parse path of a byte string SHALL be these steps, in this order. It SHALL stop at the first step
that fails:

1. Read the bytes into a tree.
2. Check the tree against the schema.
3. Check the tree against the constraint manifest ([CEV-005]).
4. Decode the tree into a typed document. The decoder does this step.

The error of a failed step SHALL be the parse error of [ERR-004]. Step 4 SHALL NOT fail for a tree
that passed step 3.

#### Scenario: JCD-001.01 Valid catalog

- **WHEN** the byte string is a valid catalog document
- **THEN** the parse path returns a typed document whose concrete type is the catalog document
  wrapper

#### Scenario: JCD-001.02 Unknown field

- **WHEN** the byte string has a member that the schema does not define ([PRS-004])
- **THEN** the parse path reports a parse error with the entries of the schema check

#### Scenario: JCD-001.03 A catalog that fails a constraint

- **WHEN** the byte string is a catalog that conforms to the schema, and a control in it holds a
  property of the OSCAL namespace with the name `priority`
- **THEN** the parse path reports a parse error with the entries of the constraint check, and it
  returns no typed document

#### Scenario: JCD-001.04 A catalog that fails the schema and a constraint

- **WHEN** the byte string is a catalog that fails the schema, and it also holds a property that an
  entry of the manifest rejects
- **THEN** the parse path stops at step 2, and no entry of the parse error carries a constraint
  identifier

[CEV-005]: ../constraint-evaluation/spec.md#requirement-cev-005-a-failure-is-an-entry-of-the-parse-error
[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[PRS-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-004-unknown-fields-are-rejected-during-parsing
