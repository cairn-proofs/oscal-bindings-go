# Spec Delta

## MODIFIED Requirements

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

### Requirement: MGN-008 A manifest string goes into the code only as a name or an escaped literal

The generator SHALL write a string from the manifest or the schema into Go code in one of these two forms only:

1. An identifier that matches the pattern of `name` in `manifest/names.schema.json` of the pinned archive.
2. A Go string literal that the generator escapes.

#### Scenario: MGN-008.01 Enum value with a quote

- **WHEN** an enum value of the schema holds a `"` character
- **THEN** the generated constant is a valid Go string literal, and its value equals the enum value
