// Package oscal holds the Go types of the OSCAL models.
//
// The generator internal/cmd/gen writes the file models_gen.go. It reads the complete OSCAL JSON Schema and the naming
// manifest of the pinned spec artifact. Do not edit models_gen.go.
//
// # OSCAL release
//
// The constant [OSCALRelease] holds the OSCAL release that the types model. The release is the build metadata of the
// pinned version of the spec artifact.
//
// # Namespace
//
// The import path ends in v1, the OSCAL major version. Types for OSCAL major version 2 are in the package oscal/v2 of
// the same module. The package name is oscal, so a caller writes oscal.CatalogDocument.
//
// # Go names
//
// The name of each type is the canonical name in the naming manifest. The name of each field is the OSCAL property key
// in PascalCase. The name of each enum constant is the name of the enum type, then the enum value in PascalCase.
//
// A word is a sequence of ASCII letters and digits. The first letter of a word is in upper case. The other letters are
// in lower case. For example, the property key party-uuids gives PartyUuids, and the value SHA3-256 of the enum
// [HashAlgorithm] gives HashAlgorithmSha3256.
//
// # Errors
//
// Each error that this package reports for an error situation of the contract has the dynamic type *[Error]. The
// category of the error is one of the eight constants [ErrParse], [ErrDocumentTypeMismatch], [ErrNotFound],
// [ErrAccess], [ErrUnknownElementType], [ErrLimitExceeded], [ErrRead] and [ErrBuilder].
//
// Test the category of an error with [errors.Is]. Do not compare an error with a category by ==. The test is true for
// an error in the category and for an error in a subcategory. Thus errors.Is(err, oscal.ErrParse) is true for an error
// in ErrDocumentTypeMismatch. The result does not change when the caller wraps the error with [fmt.Errorf] and %w.
//
// Read the limit property and the failure entries with [errors.As] to *[Error]. The field Limit is the name of the
// limit that stopped the operation, or the empty string. The field Entries lists the structured failures of a parse
// error. The field Incomplete is true when Entries does not list each failure. Each [Failure] has a location as an
// RFC 9535 Normalized Path, a message, and the id of the manifest entry for a constraint failure.
//
// # Use of encoding/json
//
// The types have JSON struct tags and no JSON methods. Thus encoding/json on these types does not conform to the OSCAL
// bindings contract yet. Do not use encoding/json to read or write an OSCAL document with these types. The operations
// that parse and serialize a document add the methods that conformance needs.
package oscal

//go:generate go run ../../internal/cmd/gen
