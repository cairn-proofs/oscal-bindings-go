# Regular expressions

This file states how the binding maps each `pattern` of the OSCAL JSON Schema to the regular
expression engine of Go ([PRS-007]). The engine of Go is RE2. The code is in
`internal/schemacheck/regex.go`.

## Reference

1. The `pattern` of a schema of draft-07 is a regular expression of ECMA-262. The binding uses
   ECMA-262 as the reference for the meaning of each pattern.
2. OSCAL writes some patterns for an XSD engine, for example `\p{L}`. The binding reads `\p{L}` and
   `\p{N}` as the Unicode property classes that the patterns mean. RE2 matches a property class
   with no flag, so these two tokens need no mapping.
3. The XSD classes `\S` and the dot do not treat the characters U+00A0, U+FEFF, U+2028 and U+2029
   as ECMA-262 does. The corpus of the contract has no case that separates the two engines. The
   binding follows ECMA-262.

## The two rewrites

The binding rewrites two tokens outside a character class. It does not change a pattern that has
neither token.

1. `\S` becomes the complement of the white space of ECMA-262. This set is the characters TAB, VT,
   FF, SP, LF, CR, U+00A0, U+FEFF, U+2028, U+2029 and each character of the category Zs. The `\s`
   of RE2 lacks VT, U+00A0, U+FEFF, U+2028, U+2029 and the characters of Zs other than SP. The `\S`
   of RE2 therefore matches these characters, and the rewrite does not.
2. The dot becomes the complement of the line terminators of ECMA-262: LF, CR, U+2028 and U+2029.
   The dot of RE2 excludes only LF. The dot of RE2 therefore matches CR, U+2028 and U+2029, and the
   rewrite does not.

The characters that the rewrites affect are VT, CR, U+00A0, U+FEFF, U+2028 and U+2029, and the
characters of Zs other than SP. VT and U+00A0 and U+FEFF are white space for `\S` and not line
terminators for the dot. CR, U+2028 and U+2029 are line terminators for both tokens.

## Other constructs

1. The binding reports an error when a pattern has an escape of a letter that it does not know. It
   knows `\d`, `\D`, `\w`, `\W`, `\b`, `\B`, `\n`, `\r`, `\t`, `\f`, `\v`, `\p`, `\P` and `\S`
   outside a class. The binding reports an error for `\S` inside a class.
2. The binding reports an error for an empty class, `[]` or `[^]`.
3. The anchors `^` and `$` match at the start and at the end of the text only. This is the same
   in both engines.
4. RE2 matches a code point. ECMA-262 without the flag `u` matches a UTF-16 code unit. No pattern of
   the schema counts characters, so the two engines accept the same values.
5. A test compiles each pattern of the schema with the mapping. A new release of the schema with a
   construct that the mapping does not know fails that test.

## The patterns of the schema

The schema has 10 patterns. The place is the pointer of the schema that holds the pattern.

| Place | Rewrite |
|---|---|
| `#/definitions/Base64Datatype` | none |
| `#/definitions/DateDatatype` | none |
| `#/definitions/DateTimeWithTimezoneDatatype` | none |
| `#/definitions/DecimalDatatype` | none |
| `#/definitions/EmailAddressDatatype/allOf/1` | the dot |
| `#/definitions/MarkupLineDatatype` | none |
| `#/definitions/StringDatatype` | `\S` and the dot |
| `#/definitions/TokenDatatype` | none, uses `\p{L}` and `\p{N}` |
| `#/definitions/URIDatatype` | the dot |
| `#/definitions/UUIDDatatype` | none |

## I-Regexp

The function `match()` of a query and the `matches` entries of the constraint manifest use
I-Regexp patterns (RFC 9485). The code is in `internal/iregexp`. The requirements are IRX-001 to
IRX-005 in `openspec/specs/iregexp-mapping/spec.md`.

### The checking implementation

1. RFC 9485 recommends that an implementation checks its input. It asks the implementation to say
   so. The binding is a checking implementation.
2. The binding reads the whole syntax of section 5 of RFC 9485. It gives an error with the byte
   offset of the first fault for a text that does not conform. Examples are `\d`, `\w`, `(?:a)`,
   `a*?` and `[]`.
3. The binding then writes a pattern for the `regexp` package of Go, and compiles it. It gives an
   error for a conforming text that the `regexp` package rejects. That error has no offset.

### The five rules

The binding writes the Go pattern with these rules.

1. The result is `\A(?:` and the pattern and `)\z`. A match is then a full match, and the
   alternation stays inside the group.
2. A normal character, a single-character escape and each character in a class are written as
   `\x{H}`. H is the hex code of the character. Thus `^`, `$` and each other character are
   literal in Go. I-Regexp has no anchor, and Go has.
3. The dot outside a class is written as `[^\n\r]`. The dot of Go matches U+000D, and the dot of
   RFC 9485 does not.
4. `\p{X}` and `\P{X}` stay as they are. Go knows each category that RFC 9485 lists.
5. A quantifier stays as it is. The binding reports a reversed range, such as `[z-a]`, and a
   reversed count, such as `a{3,2}`, with an offset. For all other faults of the `regexp` package,
   it passes the error on with no offset. The binding does not repeat the rule of Go for nested
   counts.

### The limit for a count

The `regexp` package of Go limits a count to 1000. It also limits the product of nested counts to
1000. The pattern `(a{100}){10}` compiles. The patterns `a{1001}` and `(a{100}){11}` give an error.
RFC 9485 allows these counts. No pattern of the pinned manifest has one.

### The tables of Unicode

RFC 9485 names no version of Unicode. The binding uses the tables of the `unicode` package of the
Go release that builds it. The categories of `\p{X}` and the match of `.` follow these tables.
RE2 matches in linear time, so a pattern cannot cause a backtracking blow-up.

[PRS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-007-a-pattern-gives-the-same-result-in-each-regex-engine
