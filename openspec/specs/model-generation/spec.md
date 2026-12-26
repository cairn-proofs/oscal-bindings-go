# model-generation Specification

## Purpose

Defines how the Go binding makes Go types from the complete OSCAL schema and the naming manifest of the pinned spec
artifact. Covers the Go form of each kind of manifest entry, the guards of the generator, and the reproducible output.

## Requirements

### Requirement: MGN-001 Each manifest entry gives one exported Go type with its canonical name

The generated code SHALL hold one exported Go type for each entry of the naming manifest. The name of the type SHALL be
the canonical name of the entry ([GEN-005]). The generated code SHALL export no other type. The types SHALL be in the
package of the OSCAL major-version namespace `oscal/v1` ([VER-001]).

#### Scenario: MGN-001.01 Collision names come from the manifest

- **WHEN** the manifest names the two `control-implementation` definitions `ComponentDefinitionControlImplementation`
  and `SspControlImplementation`
- **THEN** the package exports Go types with exactly these two names

#### Scenario: MGN-001.02 No type outside the manifest

- **WHEN** a test lists the exported types of the generated code
- **THEN** the list equals the list of canonical names of the manifest

### Requirement: MGN-011 Go names of properties and enum values follow one fixed rule

The Go name of a property key or an enum value SHALL be its words in PascalCase, as the canonical names of the naming
manifest are. A word is a sequence of ASCII letters and digits. The first letter of a word SHALL be in upper case, and
the other letters SHALL be in lower case. The generator SHALL stop and write nothing when a name is empty, when two
field names of one struct are equal, or when two exported names of the package are equal.

#### Scenario: MGN-011.01 Property keys

- **WHEN** a struct has the properties `party-uuids` and `media-type`
- **THEN** the Go field names are `PartyUuids` and `MediaType`

#### Scenario: MGN-011.02 Enum value in upper case

- **WHEN** the enum `HashAlgorithm` has the value `SHA3-256`
- **THEN** the Go name of the value is `Sha3256`

#### Scenario: MGN-011.03 Two values with one Go name

- **WHEN** an enum has the values `a-b` and `a_b`
- **THEN** the generator reports both values and writes nothing

### Requirement: MGN-002 An object entry is a struct with one field for each property

The Go type of an entry of kind `object` or `document` SHALL be a struct with one field for each property of its schema
places. The JSON key of each field SHALL be the OSCAL property key. The type of the field of an optional property SHALL
have a zero value that shows that the property is absent. This zero value SHALL be different from each value that the
property can have.

#### Scenario: MGN-002.01 OSCAL property key

- **WHEN** the `rlink` object has the property `media-type`
- **THEN** its struct has a field whose JSON key is `media-type`

#### Scenario: MGN-002.02 Optional string property

- **WHEN** the generator writes the optional property `remarks`
- **THEN** the field type is a pointer to `string`, so that nil is absent and a pointer to the empty string is present

#### Scenario: MGN-002.03 Document wrapper fields

- **WHEN** the generator writes `CatalogDocument`
- **THEN** the struct has a field for the body field `catalog` and a field for the `$schema` directive

### Requirement: MGN-003 An enum entry is a named string type with a constant for each value

The Go type of an entry of kind `enum` SHALL be a named type with the base type `string`. The package SHALL have one
exported constant of that type for each value of the enum in the schema. The name of a constant SHALL be the type name,
then the Go name of the value ([MGN-011]). Thus a field of an open enum type can hold a value that is not in the enum
([PRS-009]).

#### Scenario: MGN-003.01 Constants of a closed enum

- **WHEN** the generator writes the closed enum `ParameterSelectionHowMany`
- **THEN** the package has the constants `ParameterSelectionHowManyOne` and `ParameterSelectionHowManyOneOrMore`, of
  that type

#### Scenario: MGN-003.02 Open enum type holds an off-list value

- **WHEN** a program sets a field of the open enum type `HashAlgorithm` to `HashAlgorithm("SHA-999")`
- **THEN** the field holds `SHA-999`

### Requirement: MGN-004 A union entry is an interface that only pointers to its branch types implement

The Go type of an entry of kind `union` or `document-union` SHALL be an interface type. Only pointers to the branch
types of a `union` entry SHALL implement its interface. Only pointers to the document wrappers SHALL implement the
interface of the `document-union` entry.

#### Scenario: MGN-004.01 Branches of a union

- **WHEN** the generator writes the union `Merge` with the branches `MergeWithFlat`, `MergeWithAsIs` and
  `MergeWithCustom`
- **THEN** `*MergeWithFlat`, `*MergeWithAsIs` and `*MergeWithCustom` implement `Merge`, and no other type of the
  package implements it

#### Scenario: MGN-004.02 Document union

- **WHEN** the generator writes `OscalDocument`
- **THEN** a pointer to each of the eight document wrapper types implements it, and no other type implements it

### Requirement: MGN-005 A single-or-many entry records the form of its value

The Go type of an entry of kind `single-or-many` SHALL hold the items. It SHALL also record whether the value is one
item or a list, so that serialization can write the same form.

#### Scenario: MGN-005.01 Fields of the single-or-many type

- **WHEN** the generator writes `MappingCollectionMappings`
- **THEN** the type holds a list of `Mapping` and a boolean that records the form

### Requirement: MGN-006 Datetime and number fields can hold each value as text

The type of a field of `DateTimeWithTimezoneDatatype` SHALL hold the text of the value. Thus the type can keep the
instant, the offset and each fraction digit ([PRS-008]). The type of a field whose schema type is `number` or `integer`
SHALL hold the text of the number. Thus each value that the schema accepts is in the range of the type.

#### Scenario: MGN-006.01 Datetime field

- **WHEN** the generator writes the `last-modified` property of `Metadata`
- **THEN** the field type is `string`

#### Scenario: MGN-006.02 Integer field

- **WHEN** the generator writes the `start` property of `PortRange`
- **THEN** the field type is `json.Number` of the Go package `encoding/json`

### Requirement: MGN-007 The generator stops on an invalid naming manifest and writes nothing

The generator SHALL check the naming manifest before it writes a file. It SHALL report all failures of a check
together, and stop and write nothing when a check fails. The checks run in this order:

1. The generator supports the `format` of `names.json`.
2. `names.json` conforms to `manifest/names.schema.json`.
3. The names are unique, each type reference names an entry, and `oscal-release` is the release of [PIN-001].
4. The recorded sha256 is the hash of the complete schema.

#### Scenario: MGN-007.01 Unsupported format version

- **WHEN** the `format` of `names.json` is a version that the generator does not support
- **THEN** the generator reports the format version, does not do the other checks, and writes nothing

#### Scenario: MGN-007.02 Manifest that fails its JSON Schema

- **WHEN** `names.json` holds a member that `names.schema.json` does not define, and a schema file name with a `/`
- **THEN** the generator reports both failures and writes nothing

#### Scenario: MGN-007.03 Manifest of another release

- **WHEN** the `oscal-release` of `names.json` is not the release of the pin
- **THEN** the generator reports both releases and writes nothing

### Requirement: MGN-012 The generator stops when the schema does not match the manifest

The generator SHALL check the schema against the naming manifest before it writes a file. It SHALL report all failures
of a check together. It SHALL stop and write nothing when one of these conditions is true:

1. The `sha256` of the schema is not the hash that the naming manifest records for the schema.
2. A pointer of the manifest does not resolve in the schema.
3. A schema place that needs a named type has no manifest entry.

#### Scenario: MGN-012.01 Schema of another release

- **WHEN** the schema is not the file whose hash the naming manifest records
- **THEN** the generator reports both hashes and writes nothing

#### Scenario: MGN-012.02 Two unresolved pointers

- **WHEN** two pointers of the manifest do not resolve in the schema
- **THEN** the generator reports both pointers and writes nothing

### Requirement: MGN-008 A manifest string goes into the code only as a name or an escaped literal

The generator SHALL write a string from the manifest or the schema into Go code in one of these two forms only:

1. An identifier that matches the pattern of `name` in `manifest/names.schema.json` of the pinned archive.
2. A Go string literal that the generator escapes.

#### Scenario: MGN-008.01 Enum value with a quote

- **WHEN** an enum value of the schema holds a `"` character
- **THEN** the generated constant is a valid Go string literal, and its value equals the enum value

### Requirement: MGN-009 The committed generated code equals the generator output

A check SHALL run the generator on the checked pinned archive. The check SHALL fail when the output is different from
the committed generated code. Two runs of the generator on the same inputs with the same Go toolchain SHALL give the
same bytes.

#### Scenario: MGN-009.01 Generated code edited by hand

- **WHEN** a commit changes a generated file by hand
- **THEN** the check fails and names the file

### Requirement: MGN-010 The package exports the OSCAL release

The package `oscal/v1` SHALL export the OSCAL release of [PIN-001], as [VER-002] requires.

#### Scenario: MGN-010.01 Release of the pinned artifact

- **WHEN** the pin names a version with the build metadata `oscal.1.2.3`
- **THEN** the package exports the release `1.2.3`

### Requirement: MGN-013 Each field of a generated struct has a getter that accepts a nil receiver

The generated code SHALL have one exported method for each field of each generated struct type. The
name of the method SHALL be `Get`, then the Go name of the field. The method SHALL have a pointer
receiver. When the receiver is nil, the method SHALL return the zero value of its result type and
SHALL NOT panic.

#### Scenario: MGN-013.01 Getter name

- **WHEN** the generator writes the struct `BackMatterResource`, which has the field `Title`
- **THEN** the type `*BackMatterResource` has the method `GetTitle`

#### Scenario: MGN-013.02 Chain through an absent object

- **WHEN** a program calls `GetBackMatter().GetResources()` on a `*Catalog` that has no
  back-matter
- **THEN** the call returns a nil slice and does not panic

### Requirement: MGN-014 A getter returns a scalar by value and an object by pointer

The result of a getter SHALL follow the Go type of its field:

1. A pointer to a scalar or to an enum: the scalar or the enum. A nil field gives its zero value.
2. A pointer to a struct: the pointer.
3. A struct: a pointer to the field.
4. Any other type: the field.

#### Scenario: MGN-014.01 Optional string

- **WHEN** a program calls `GetRemarks` on a `Property` whose field `Remarks` is nil
- **THEN** the result is the empty string

#### Scenario: MGN-014.02 Optional enum

- **WHEN** a program calls `GetRel` on a `Link` whose field `Rel` points to `LinkRel("other")`
- **THEN** the result is `LinkRel("other")`

#### Scenario: MGN-014.03 Required object

- **WHEN** a program calls `GetMetadata` on a `*Catalog`
- **THEN** the result is the address of the field `Metadata` of that catalog, so that a change
  through the result changes the catalog

#### Scenario: MGN-014.04 Optional object

- **WHEN** a program calls `GetBackMatter` on a `*Catalog`
- **THEN** the result is the value of the field `BackMatter`

#### Scenario: MGN-014.05 Slice, union and number

- **WHEN** a program calls the getter of a slice field, of a union field, or of a `json.Number`
  field
- **THEN** the result is the value of the field

### Requirement: MGN-015 The doc comment of a getter of an optional scalar tells absent from empty

The doc comment of the getter of a pointer to a scalar or to an enum SHALL state these two
facts:

1. The getter gives the same result for an absent member and for a present zero value.
2. A caller who must tell the two apart reads the field.

#### Scenario: MGN-015.01 Doc comment of GetRemarks

- **WHEN** a program reads the doc comment of `Property.GetRemarks`
- **THEN** the comment states that the result is the empty string when `Remarks` is nil, and
  that the field `Remarks` tells an absent value from an empty one

### Requirement: MGN-016 The generator stops when a getter name is not free

The generator SHALL stop and write nothing when the name of a getter equals the name of a field
of its type. It SHALL report each such name, with its type.

#### Scenario: MGN-016.01 Field with the name of a getter

- **WHEN** a struct has the properties `title` and `get-title`
- **THEN** the generator reports the name `GetTitle` and the struct, and writes nothing

[VER-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-001-bindings-are-namespaced-by-oscal-major-version
[VER-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-002-a-binding-has-exactly-one-active-oscal-release
[PRS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-008-parsing-keeps-the-instant-the-offset-and-the-fraction-digits-of-a-datetime
[PRS-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-009-parsing-keeps-a-value-of-an-open-enum-that-is-not-in-the-enum
[PIN-001]: ../spec-pin/spec.md#requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
[GEN-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/generated-models/spec.md#requirement-gen-005-a-binding-gives-each-type-the-canonical-name-that-the-manifest-records
[MGN-011]: #requirement-mgn-011-go-names-of-properties-and-enum-values-follow-one-fixed-rule
