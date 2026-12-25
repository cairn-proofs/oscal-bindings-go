# Spec Delta

## MODIFIED Requirements

### Requirement: JTR-009 Nesting over 1000 levels is a parse error that carries the limit property

The depth of an array or an object is 1 plus the number of arrays and objects that hold it. The
reader SHALL reject an input that has an array or an object with a depth over 1000. It SHALL find
that depth at the `[` or `{` that starts the array or object. The error SHALL be a parse error that
carries the limit property ([PRS-010], [ERR-010]).

#### Scenario: JTR-009.01 Depth 1000

- **WHEN** the input is 1000 nested arrays
- **THEN** the reader returns the tree of the document

#### Scenario: JTR-009.02 Depth 1001

- **WHEN** the input is 1001 nested arrays
- **THEN** the reader reports a parse error that carries the limit property

#### Scenario: JTR-009.03 Deep nesting of objects

- **WHEN** the input is 1001 nested objects
- **THEN** the reader reports a parse error that carries the limit property

#### Scenario: JTR-009.04 Deep input with no closing brackets

- **WHEN** the input is 100000 `[` and has no `]`
- **THEN** the reader reports a parse error that carries the limit property, and the process does
  not stop

#### Scenario: JTR-009.05 A bracket that starts no array

- **WHEN** the input is 1000 `[` followed by `1[`
- **THEN** the reader reports a parse error that does not carry the limit property

