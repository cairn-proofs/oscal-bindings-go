# Spec Delta

## ADDED Requirements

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
