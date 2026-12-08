# iregexp-mapping Specification

## Purpose

Defines how this binding maps an I-Regexp of RFC 9485 to a Go regular expression, and the error
for a text that is not an I-Regexp. The `match` function of a query and the `matches` entries of
the constraint manifest use the mapping.

## Requirements

### Requirement: IRX-001 A pattern matches only the full string

The mapping SHALL give a matcher that reports a match for a string only when the pattern of
RFC 9485 matches the whole string ([CNS-010]). A part of the string that the pattern matches is not
a match.

#### Scenario: IRX-001.01 A part of the string

- **WHEN** the pattern is `[0-9]{3}`
- **THEN** the string `123` matches, and the strings `1234` and `a123` do not match

#### Scenario: IRX-001.02 An alternation

- **WHEN** the pattern is `a|bc`
- **THEN** the strings `a` and `bc` match, and the strings `abc` and `ab` do not match

#### Scenario: IRX-001.03 The empty pattern

- **WHEN** the pattern is the empty text
- **THEN** only the empty string matches

### Requirement: IRX-002 The dot does not match a line feed or a carriage return

The character `.` outside a class SHALL match each character except U+000A and U+000D. A
character is a Unicode scalar value.

#### Scenario: IRX-002.01 A carriage return

- **WHEN** the pattern is `a.b` and the string is `a` U+000D `b`
- **THEN** the string does not match

#### Scenario: IRX-002.02 A pattern that lists the two characters

- **WHEN** the pattern is `#(.|\n|\r)*` and the string is `#x` U+000D U+000A `y`
- **THEN** the string matches

#### Scenario: IRX-002.03 A character outside the Basic Multilingual Plane

- **WHEN** the pattern is `a.b` and the string is `a` U+1F600 `b`
- **THEN** the string matches

### Requirement: IRX-003 The characters `^` and `$` match only themselves

RFC 9485 has no anchor. A `^` or a `$` outside a class SHALL match only that character.

#### Scenario: IRX-003.01 A dollar sign

- **WHEN** the pattern is `a$`
- **THEN** the string `a$` matches, and the string `a` does not match

#### Scenario: IRX-003.02 A circumflex

- **WHEN** the pattern is `^a`
- **THEN** the string `^a` matches, and the string `a` does not match

### Requirement: IRX-004 Escapes, classes and categories have the meaning of RFC 9485

A single-character escape, a class expression, a range and a category escape SHALL have the meaning
that RFC 9485 gives. A category escape `\p{C}` or `\P{C}` names a general category of Unicode.

#### Scenario: IRX-004.01 An escaped bracket and a dash at the end of a class

- **WHEN** the pattern is `[a-c\]-]+`
- **THEN** the string `a]-b` matches

#### Scenario: IRX-004.02 A category escape

- **WHEN** the pattern is `\p{Lu}`
- **THEN** the string `É` matches, and the string `e` does not match

#### Scenario: IRX-004.03 A complement category escape

- **WHEN** the pattern is `\P{Nd}`
- **THEN** the string `x` matches, and the string `7` does not match

#### Scenario: IRX-004.04 A quantity with no upper bound

- **WHEN** the pattern is `a{2,}`
- **THEN** the string `aa` matches, and the string `a` does not match

### Requirement: IRX-005 A text that is not an I-Regexp gives an error

The mapping SHALL give an error for a text that does not conform to the syntax of RFC 9485. The
error SHALL give the byte offset of the first fault. The mapping SHALL also give an error for a
conforming text that Go cannot compile, and it gives no matcher for either text. The Go engine
rejects a reversed range, a count with a minimum above its maximum, and nested counts over 1000.

#### Scenario: IRX-005.01 Syntax of other dialects

- **WHEN** the pattern is one of `\d`, `\w`, `\pL`, `(?:a)`, `a*?`, `[]`, `[^]`, `a|*` and `a{,2}`
- **THEN** the mapping gives an error for each

#### Scenario: IRX-005.02 A bracket that is not closed

- **WHEN** the pattern is `[ab`
- **THEN** the mapping gives an error with the offset 3

#### Scenario: IRX-005.03 A count over the limit

- **WHEN** the pattern is `a{1001}` or `(a{100}){11}`
- **THEN** the mapping gives an error for each

#### Scenario: IRX-005.04 A range or a count with reversed bounds

- **WHEN** the pattern is `[z-a]` or `a{3,2}`
- **THEN** the mapping gives an error for each

#### Scenario: IRX-005.05 The patterns of the manifest

- **WHEN** the mapping reads each `pattern` of a `matches` entry in
  `manifest/<release>/constraints.json` of the pinned archive
- **THEN** each pattern maps to a matcher

[CNS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-010-a-matches-entry-checks-the-full-value-against-its-pattern
