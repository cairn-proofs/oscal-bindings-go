# Spec Delta

## MODIFIED Requirements

### Requirement: EOP-004 An unknown type and bytes that are not JSON are errors

`ValidateElement` SHALL return an error, and no result, in these two situations:

1. The type is not in the list of [EOP-001]. The error has the category `ErrUnknownElementType`
   ([ELV-003]). The function checks the type before it reads the bytes.
2. The bytes are not valid UTF-8, or they are not one valid JSON value. The error has the category
   `ErrParse` and carries no entry.

#### Scenario: EOP-004.01 An unknown type

- **WHEN** `ValidateElement` receives the type `no-such-element` and the bytes of a valid property
- **THEN** the error has the category `ErrUnknownElementType`

#### Scenario: EOP-004.02 An unknown type and bad bytes

- **WHEN** `ValidateElement` receives the type `no-such-element` and the bytes `{`
- **THEN** the error has the category `ErrUnknownElementType`

#### Scenario: EOP-004.03 Bytes that are not JSON

- **WHEN** `ValidateElement` receives the type `property` and the bytes `{`
- **THEN** the error has the category `ErrParse`, and it carries no entry

