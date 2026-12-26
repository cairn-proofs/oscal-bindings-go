# Regular expressions

This file states how the binding maps each `pattern` of the OSCAL JSON Schema to the regular
expression engine of Go ([PRS-007]). The engine of Go is RE2. The code is in
`internal/schemacheck/regex.go`.

## Reference

1. OSCAL defines the datatypes of its metaschema in XML Schema. The file `metaschema-datatypes.xsd`
   of the release holds the patterns. The binding uses XML Schema as the reference for the meaning
   of each pattern of the schema.
2. In XML Schema, the class `\s` holds TAB, LF, CR and SPACE, the class `\S` is its complement, and
   the dot matches each character but LF and CR. The anchors `^` and `$` match only at the start and
   at the end of the text.
3. RE2 reads `\s`, the dot, `^` and `$` differently. The binding maps the two tokens that differ.
   The anchors need no mapping: RE2 without the flag `m` matches them only at the ends of the text.

## The two rewrites

The binding rewrites two tokens outside a character class. It does not change a pattern that has
neither token.

1. `\S` becomes `[^\t\n\r ]`, and `\s` becomes `[\t\n\r ]`. The `\s` of RE2 also holds FF, so it
   matches FF where XML Schema does not.
2. The dot becomes `[^\n\r]`. The dot of RE2 matches CR, and the dot of XML Schema does not.

The characters that the rewrites affect are FF and CR. FF is white space for RE2 and not for XML
Schema. CR is not a line terminator for the dot of RE2.

## Other constructs

1. The binding reports an error when a pattern has an escape of a letter that it does not know. It
   knows `\n`, `\r`, `\t`, `\p`, `\P`, `\s` and `\S` outside a class. The binding reports an error
   for `\s` and `\S` inside a class.
2. The binding reports an error for an empty class, `[]` or `[^]`.
3. The anchors `^` and `$` match at the start and at the end of the text only. This is the same
   in XML Schema and in RE2.
4. RE2 matches a code point, and XML Schema matches a character. No pattern of the schema counts
   characters, so the two engines accept the same values.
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

## Matchers written by hand

The schema check runs the patterns of `TokenDatatype` and `StringDatatype` on most strings of a
document. For these two patterns it calls a function written by hand, and not the engine of Go.
The engine is slow for `TokenDatatype`, because its classes `\p{L}` and `\p{N}` keep the engine
off its one-pass path.

1. Each function accepts the strings that the engine accepts for the mapping of its pattern. The
   test `TestHandMatchersAgreeWithTheEngine` and the fuzz test `FuzzHandMatchers` in
   `internal/schemacheck/handmatch_test.go` compare the two.
2. The function for `TokenDatatype` uses `unicode.IsLetter` and `unicode.IsNumber`. These read
   the same tables of the `unicode` package as `\p{L}` and `\p{N}` of the engine.
3. The schema check still compiles both patterns with the mapping, so a pattern that the mapping
   does not know is still an error.
4. A test fails when the schema has no pattern with the text of a function, so a new release of
   the schema does not leave a function unused.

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
