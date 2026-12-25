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

package oscal

import "github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"

// Category is a category of the error taxonomy of the bindings contract. Each constant of this type is also an error
// value. Test the category of an error with [errors.Is], for example errors.Is(err, oscal.ErrParse). Do not compare an
// error with a category by ==, because the dynamic type of an error is *Error.
//
// The test is true for an error in the category, and for an error in a descendant of the category. Thus the test for
// ErrParse is also true for an error in ErrDocumentTypeMismatch. The result does not change when the caller wraps the
// error with [fmt.Errorf] and %w.
type Category = oscalerr.Category

// Error is the type of each error that this package reports for an error situation of the contract. Get it with
// [errors.As] to read the limit property and the failure entries. It has these fields:
//
//  1. Category is the category of the error. Test it with [errors.Is].
//  2. Entries are the structured failure entries of a parse error. A parse error for a document that fails the schema
//     or the constraint manifest has one entry for each failure, except as Incomplete states. Each other error has no
//     entry.
//  3. Incomplete is true when Entries does not list each failure, because a documented limit stopped the parse.
//  4. Limit is the name of the limit that stopped the operation. The empty string means that the error carries no limit
//     property.
//  5. Version is the version property of a parse error, or nil when the error carries none [PRS-027]. A parse error
//     for an input that has a declared version, the oscal-version of its metadata, other than the text of the active
//     release carries it, for example the error for a document of another major version [PRS-026]. The input must be
//     JSON that no limit stopped. The property holds the declared version and the active release. A parse error for an
//     input that is not JSON, for an input with no declared version, and for a limit carries none. An error of
//     [ResolveProfile] for another major version is in the category [ErrResolution] and carries none.
//
// The error has an Unwrap method. For a read error or a not-found error it gives the error that the resolver or the file
// system returned, and for each other error it gives nil.
type Error = oscalerr.Error

// VersionProperty is the version property of an [Error]. It has these fields:
//
//  1. Declared is the declared version of the input, as the input writes it.
//  2. Release is the active release of the binding, for example 1.2.3.
type VersionProperty = oscalerr.VersionProperty

// Failure is one structured entry of the Entries of an [Error]. It has these fields:
//
//  1. Location is the location of the failure as an RFC 9535 Normalized Path in the input, for example
//     $['catalog']['controls'][0]. It is never empty.
//  2. Message describes the failure.
//  3. ConstraintID is the id of the manifest entry of a constraint failure. It is the empty string for a schema
//     failure and for each other failure.
//  4. Departure is the id of the departure of the contract from OSCAL [ERR-017], "D-" and three digits. An entry of
//     a parse error, and a failure that a report form returns, carries the departure of its failure [PRS-029],
//     [PRS-030]. It is the empty string when its failure has no departure.
type Failure = oscalerr.Failure

// The eleven categories of the error taxonomy. Use [errors.Is] to test them.
const (
	// ErrParse is the category of an input that is not a valid document. This includes input that is not valid
	// JSON, is not valid UTF-8, does not conform to the schema, or does not meet the constraint manifest.
	ErrParse = oscalerr.ErrParse
	// ErrDocumentTypeMismatch is the category of a document of another type than the typed parser expects. It is a
	// subcategory of ErrParse. The message names the expected document type.
	ErrDocumentTypeMismatch = oscalerr.ErrDocumentTypeMismatch
	// ErrNotFound is the category of a file path that does not exist. It is not a parse error. The message names the
	// path.
	ErrNotFound = oscalerr.ErrNotFound
	// ErrAccess is the category of a type-restricted accessor that is called on a document type that it does not
	// support.
	ErrAccess = oscalerr.ErrAccess
	// ErrUnknownElementType is the category of an element-validation call that names an element type that the binding
	// does not recognize.
	ErrUnknownElementType = oscalerr.ErrUnknownElementType
	// ErrLimitExceeded is the category of an element over a documented limit. It is not a parse error. The error
	// carries the limit property.
	ErrLimitExceeded = oscalerr.ErrLimitExceeded
	// ErrRead is the category of a file path that cannot be read, for example a directory, a file without read
	// permission, or a loop of symbolic links. It is not a parse error and not a not-found error. The message names
	// the path.
	ErrRead = oscalerr.ErrRead
	// ErrBuilder is the category of invalid input to a back-matter builder. It is not a parse error.
	ErrBuilder = oscalerr.ErrBuilder
	// ErrReference is the category of a reference in a document that the operation cannot follow, for example an import
	// whose href is relative when the caller gives no base URI. It has no parent category: it is not a parse error and
	// not a not-found error. ResolveImport, ResolveDocumentLink and ResolveLink report it.
	ErrReference = oscalerr.ErrReference
	// ErrIntegrity is the category of a target whose bytes do not match the hash that the reference states, or whose
	// hash has an algorithm that the binding does not support. It has no parent category: it is not a parse error and
	// not a reference error. ResolveImport and ResolveDocumentLink report it.
	ErrIntegrity = oscalerr.ErrIntegrity
	// ErrResolution is the category of a profile that cannot be resolved, for example a profile that imports itself. It
	// has no parent category: it is not a parse error and not a reference error. ResolveProfile reports it.
	ErrResolution = oscalerr.ErrResolution
)
