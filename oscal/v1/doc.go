// Copyright 2026 Always August, LLC
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package oscal is an OSCAL library for Go: typed models, and operations that parse, validate and serialize OSCAL JSON.
//
// The generator internal/cmd/gen writes the files models_gen.go and accessors_gen.go. It reads the complete OSCAL JSON
// Schema and the naming manifest of the pinned spec artifact. Do not edit either file.
//
// # OSCAL release
//
// The constant [OSCALRelease] holds the OSCAL release that the types model. The release is the build metadata of the
// pinned version of the spec artifact. The constant [SpecArtifactVersion] holds the version of the pinned spec
// artifact.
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
// # Optional fields
//
// An optional field of a model type is a pointer, a slice or an interface, so that a parse and a serialize give the same
// document. A pointer is nil when the member is absent. Each field of each struct type has a getter, such as GetRemarks
// for the field Remarks. A getter accepts a nil receiver and never panics. Use a getter to read a value, and chain
// getters through optional objects with no nil check:
//
//	n := len(catalog.GetBackMatter().GetResources()) // 0 when catalog has no back-matter
//	remarks := catalog.GetMetadata().GetRemarks()    // "" when remarks is absent
//
// The result of a getter follows the type of its field:
//
//  1. A pointer to a scalar or to an enum: the value, or its zero value when the pointer is nil.
//  2. A pointer to a struct: the pointer, which is nil when the member is absent.
//  3. A struct: a pointer to the field.
//  4. Any other type: the field.
//
// The getter of an optional scalar gives the same result for an absent member and for a present zero value, such as an
// empty string. Read the field to tell the two apart. For example, an absent end of a result means that the period is
// open, so read the field End of the [Result] and test it against nil.
//
// Set an optional field with new and an expression. The expression new("text") is a *string that points to a copy of
// the text, and new(LinkRel("other")) is a *LinkRel:
//
//	link := oscal.Link{Href: "#a", Rel: new(oscal.LinkRel("other"))}
//
// # Operations
//
// These functions read, check and write an OSCAL JSON document:
//
//  1. [Parse] reads a document from bytes. [ParseString] reads a document from text. [ParseFile] reads a document from
//     a file path. Each returns an [OscalDocument] value. Use a type switch to read the document type.
//  2. [ParseAssessmentPlan], [ParseAssessmentResults], [ParseCatalog], [ParseComponentDefinition],
//     [ParseMappingCollection], [ParsePlanOfActionAndMilestones], [ParseProfile] and [ParseSystemSecurityPlan] read a
//     document of one known type from bytes. Each returns the wrapper of its type. A valid document of another type
//     gives an error in the category [ErrDocumentTypeMismatch]. The example of [ParseCatalog] stands for the eight
//     functions, which have the same form.
//  3. [ParseReport] reads a document from bytes, [ParseReportString] reads it from text, and [ParseReportFile]
//     reads it from a file path. The typed report forms, such as [ParseCatalogReport], do the same for one known type.
//     Each returns the document and the constraint failures of a document that fails only the constraint manifest.
//     Any other failure gives the error of the parse operation.
//  4. [Valid] reports whether bytes are a valid document. It returns a boolean and never reports an error.
//  5. [Serialize] writes a document. The default output is the pretty form. The option [Compact] selects the compact
//     form.
//  6. [ValidateElement] checks the JSON bytes of one element against an element type, and returns an [ElementResult].
//     [ElementTypes] lists the 244 element-type names. A location in the result starts with $[0], because the
//     element is the one item of an array.
//  7. [Facade] gives one set of accessors over the eight document types. [NewFacade] wraps a document, and
//     [ParseFacade], [ParseFacadeString] and [ParseFacadeFile] read a document and wrap it. A facade gives the wrapper,
//     the [DocumentBody], the [Metadata], the OSCAL version and the uuid. Its method AssessmentPeriod gives the start
//     and the end of the assessment period of an Assessment Plan or of Assessment Results, and a nil value for an
//     empty bound.
//  8. [NewHash], [NewRlink] and [NewResource] build and check a hash, an rlink and a resource. Each takes options,
//     such as [WithAlgorithm], [WithMediaType], [WithHashes] and [WithKey]. Invalid input gives [ErrBuilder].
//  9. [ResolveImport] resolves an import reference, [ResolveDocumentLink] resolves a document link, and [ResolveLink]
//     returns a copy of the back-matter resource that a link names. The caller gives a [Resolver] for the targets. The
//     package offers no resolver, so the caller decides which URI schemes to read. A location is an RFC 9535
//     Normalized Path in the JSON that [Serialize] writes. The parse limits apply to each target.
//  10. [ResolveProfile] resolves a profile and its imports to a catalog. The caller gives a [Resolver] for the targets
//     and the timestamp text for `last-modified`. The result has a schema check. A circular import or a resolved
//     catalog that does not conform gives [ErrResolution].
//  11. [CheckRemoteConstraints] checks the constraints that read another document [CNS-028]. It resolves the document
//     links that the manifest selects through the caller's [Resolver], adds the keys of the target nodes to the index,
//     and returns the failures of the index-has-key entries. With strict false, an unresolved link leaves its index
//     incomplete and gives no failure. With strict true, the first unresolved link gives its error. The operation
//     checks the document against the schema before it calls the resolver.
//
// The parse path checks a document that conforms to the schema against the constraint manifest. A document that fails a
// constraint is a parse error with one entry for each failure. [Valid] returns false for it. The parse path uses the
// document context queries of the manifest. [ValidateElement] uses the element context queries of the type, and it
// does not run the index entries.
//
// # Errors
//
// Each error that this package reports for an error situation of the contract has the dynamic type *[Error]. The
// category of the error is one of the eleven constants [ErrParse], [ErrDocumentTypeMismatch], [ErrNotFound],
// [ErrAccess], [ErrUnknownElementType], [ErrLimitExceeded], [ErrRead], [ErrBuilder], [ErrReference], [ErrIntegrity] and
// [ErrResolution].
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
// The generated struct types write OSCAL JSON through encoding/json. The document wrapper types read OSCAL JSON through
// encoding/json. The other types do not read it. These rules apply:
//
//  1. json.Unmarshal into a document wrapper, such as [CatalogDocument], runs the parse path. The parse path reads the
//     bytes into a tree, checks the tree against the schema, and decodes the tree. A document of another type gives an
//     error in the category [ErrDocumentTypeMismatch]. A document that fails the schema gives an *[Error] with the
//     failure entries.
//  2. json.Marshal of a generated struct type, or of a pointer to it, writes OSCAL JSON. The output has the OSCAL
//     property keys and no null. A single-or-many value has the form that its field Single records. A datetime and a
//     number keep their text. json.Marshal writes the characters <, > and & as \u003c, \u003e and \u0026. The
//     document stays the same.
//  3. json.Marshal returns an error for a value that no OSCAL JSON text can represent. This includes a nil union that
//     the output needs, a number text that is not a JSON number, a string that is not valid UTF-8, and output that nests
//     more than 1000 levels.
//  4. encoding/json checks the syntax of its input before it calls the parse path. For input that is not valid JSON,
//     and for nesting over 10000 levels, json.Unmarshal returns its own error. That error is not a parse error of this
//     package. The public parse operations do not have this step. They report input that is not valid JSON, and
//     nesting over 10000 levels, as a parse error.
//  5. The parse path stops a constraint check that passes the limit constraint-work, and it reports at most 1000 entries
//     for the limit constraint-failures. docs/limits.md describes both limits.
//  6. The types that are not document wrappers have no UnmarshalJSON method. Do not read an element, such as a
//     [Metadata], with json.Unmarshal. It drops each unknown member and reads a single-or-many value in a wrong form.
package oscal

//go:generate go run ../../internal/cmd/gen
