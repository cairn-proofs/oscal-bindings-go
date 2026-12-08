# json-tree Specification

## Purpose

Defines the tree that the JSON reader makes from the bytes of a document, the location of each node
of the tree, the inputs that the reader rejects, and the limit on nesting depth. Schema validation,
constraint evaluation and the typed decoder all run on this tree.

## Requirements

### Requirement: JTR-001 The tree keeps the order of members and the text of numbers

The tree SHALL have six kinds of node: null, boolean, number, string, array and object. These rules
apply:

1. A number node SHALL keep the text of the number as the input wrote it.
2. An array node SHALL keep its items in input order.
3. An object node SHALL keep its members in input order.

#### Scenario: JTR-001.01 The text of a number

- **WHEN** the input has the numbers `1.0`, `1e2` and `-0`
- **THEN** the number nodes have the text `1.0`, `1e2` and `-0`

#### Scenario: JTR-001.02 The order of members

- **WHEN** the input is `{"b":1,"a":2}`
- **THEN** the object node lists the member `b` before the member `a`

### Requirement: JTR-002 A walk gives the location of each node

A location SHALL be a list of steps. A step is a member name or an array index. The location of the
root node is the empty list. The location of a member of an object is the location of the object
followed by the name of the member. The location of an item of an array is the location of the array
followed by the index of the item. A walk of the tree SHALL give the location of each node, in
pre-order and in input order.

#### Scenario: JTR-002.01 The locations of an object and its members

- **WHEN** the input is `{"a":[true]}` and the caller walks the tree
- **THEN** the walk gives the locations of three nodes in this order: the empty list, the member
  `a`, and the member `a` followed by the index 0

### Requirement: JTR-003 A member name renders with the escapes of RFC 9535

The text of a member name in a Normalized Path ([CNS-024]) SHALL be the name in single quotes, with
these changes:

1. `'` becomes `\'`, and `\` becomes `\\`.
2. The characters U+0008, U+000C, U+000A, U+000D and U+0009 become `\b`, `\f`, `\n`, `\r` and `\t`.
3. Each other character from U+0000 to U+001F becomes `\u00` and two lower-case hex digits.
4. Each other character stays as it is.

#### Scenario: JTR-003.01 Quote and backslash in a name

- **WHEN** a member name is `it's a\b`
- **THEN** its text is `'it\'s a\\b'`

#### Scenario: JTR-003.02 Control characters in a name

- **WHEN** a member name has the characters U+000A, U+0001 and U+001F
- **THEN** its text is `'\n\u0001\u001f'`

#### Scenario: JTR-003.03 Characters that stay as they are

- **WHEN** a member name has the characters `/`, `"`, U+007F and U+00E9
- **THEN** its text has each of them as the character itself

### Requirement: JTR-004 A location renders as an RFC 9535 Normalized Path

The text of a location SHALL be its Normalized Path of [CNS-024]. These rules apply:

1. The empty location renders as `$`.
2. A member step renders as `[` and the text of the name of [JTR-003] and `]`.
3. An index step renders as `[n]`, with n in decimal digits and with no leading zero.

#### Scenario: JTR-004.01 A member and an item

- **WHEN** a location is the member `catalog`, the member `controls` and the index 0
- **THEN** its text is `$['catalog']['controls'][0]`

#### Scenario: JTR-004.02 The root

- **WHEN** a location is the empty list
- **THEN** its text is `$`

### Requirement: JTR-005 The reader makes the tree from the bytes of a JSON document

The reader SHALL return the tree of an input that is a JSON text of RFC 8259 and that no rule of
this capability rejects. It SHALL decode each escape in a string. An escape of a high surrogate that
an escape of a low surrogate immediately follows SHALL give one character. Only space, tab, line
feed and carriage return are white space.

#### Scenario: JTR-005.01 A surrogate pair

- **WHEN** a string in the input is `"\ud83d\ude00"`
- **THEN** the string node holds the one character U+1F600

#### Scenario: JTR-005.02 White space around the document

- **WHEN** the input is a valid document with line feeds before and after it
- **THEN** the reader returns the tree of the document

### Requirement: JTR-006 Input that is not valid UTF-8 or not valid JSON is a parse error

The reader SHALL report a parse error for each of these inputs. The error SHALL NOT be a
lower-level decoding error.

1. Bytes that are not valid UTF-8 ([PRS-001.03]).
2. Text that is not valid JSON, and text after the JSON text. A byte order mark at the start is such
   text.
3. A number outside the number grammar of RFC 8259, for example `01`, `+1`, `1.`, `.5` and `NaN`.
4. A raw control character in a string.

#### Scenario: JTR-006.01 Invalid UTF-8

- **WHEN** the input has the byte `0xFF` inside a string
- **THEN** the reader reports a parse error

#### Scenario: JTR-006.02 Text after the document

- **WHEN** the input is `{} {}`
- **THEN** the reader reports a parse error

#### Scenario: JTR-006.03 A number outside the grammar

- **WHEN** the input is `[01]`
- **THEN** the reader reports a parse error

#### Scenario: JTR-006.04 A byte order mark

- **WHEN** the input is a valid document with the bytes `EF BB BF` before it
- **THEN** the reader reports a parse error

### Requirement: JTR-007 An object with a duplicate key is a parse error

The reader SHALL report a parse error for an object that has two members with the same key. Two keys
are the same when their characters are the same after the decoding of escapes.

#### Scenario: JTR-007.01 Two members with the same key

- **WHEN** the input is `{"a":1,"a":2}`
- **THEN** the reader reports a parse error

#### Scenario: JTR-007.02 A key that an escape spells

- **WHEN** the input is `{"a":1,"\u0061":2}`
- **THEN** the reader reports a parse error

#### Scenario: JTR-007.03 The same key in two objects

- **WHEN** the input is `[{"a":1},{"a":2}]`
- **THEN** the reader returns the tree of the document

### Requirement: JTR-008 An escape of a lone surrogate is a parse error

The reader SHALL report a parse error for a string that has an escape of a high surrogate that no
escape of a low surrogate immediately follows, or an escape of a low surrogate that no escape of a
high surrogate immediately precedes. A string node then always holds a sequence of Unicode scalar
values.

#### Scenario: JTR-008.01 A lone high surrogate

- **WHEN** a string in the input is `"\ud800"`
- **THEN** the reader reports a parse error

#### Scenario: JTR-008.02 A lone low surrogate

- **WHEN** a string in the input is `"\ude00"`
- **THEN** the reader reports a parse error

#### Scenario: JTR-008.03 A high surrogate with a wrong successor

- **WHEN** a string in the input is `"\ud800\u0041"`
- **THEN** the reader reports a parse error

#### Scenario: JTR-008.04 A character between the two escapes

- **WHEN** a string in the input is `"\ud800x\udc00"`
- **THEN** the reader reports a parse error

### Requirement: JTR-009 Nesting over 1000 levels is a parse error that carries the limit property

The depth of an array or an object is 1 plus the number of arrays and objects that hold it. The
reader SHALL reject an input that has an array or an object with a depth over 1000. It SHALL find
that depth at the `[` or `{` that starts the array or object. The error SHALL be a parse error that
carries the limit property ([PRS-010], [ERR-010], [ERR-004]).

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

### Requirement: JTR-010 The reader reports the first fault of an input

A fault is a place in the input where the input breaks a rule of this capability that rejects
input. The place of a duplicate key ([JTR-007]) is the second of the two keys. The place of a depth
over 1000 ([JTR-009]) is the `[` or `{` that starts the array or object. The reader SHALL read the
input in order and report the first fault. The error of a fault that is not of [JTR-009] SHALL NOT
carry the limit property ([ERR-010]).

#### Scenario: JTR-010.01 A grammar fault before the nesting limit

- **WHEN** the input is `[01,` followed by 1001 `[`
- **THEN** the reader reports a parse error that does not carry the limit property

#### Scenario: JTR-010.02 A fault after the nesting limit

- **WHEN** the input is 1001 `[` followed by the byte `0xFF`
- **THEN** the reader reports a parse error that carries the limit property

#### Scenario: JTR-010.03 A duplicate key before the nesting limit

- **WHEN** the input is `{"a":1,"a":` followed by 1000 `[`
- **THEN** the reader reports a parse error that does not carry the limit property

[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[ERR-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-010-an-error-can-carry-portable-properties
[PRS-001.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-001-parse-an-oscal-document-from-text-or-bytes
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[JTR-003]: #requirement-jtr-003-a-member-name-renders-with-the-escapes-of-rfc-9535
[JTR-007]: #requirement-jtr-007-an-object-with-a-duplicate-key-is-a-parse-error
[JTR-009]: #requirement-jtr-009-nesting-over-1000-levels-is-a-parse-error-that-carries-the-limit-property
