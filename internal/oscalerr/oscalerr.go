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

// Package oscalerr holds the error model of the OSCAL bindings contract. The package oscal/v1 gives its types again
// as aliases. Components of this module that make errors import this package, because an internal package cannot import
// oscal/v1.
package oscalerr

import (
	"fmt"
	"strings"
)

// Category is a category of the error taxonomy of [ERR-001]. The zero value is no category.
//
// Each constant is also an error value. Test the category of an error with errors.Is, never with ==.
type Category int

// The eleven categories of [ERR-001]. ErrDocumentTypeMismatch is a subcategory of ErrParse [ERR-009]. ErrReference,
// ErrIntegrity and ErrResolution have no parent [ERR-014], [ERR-015], [ERR-016].
const (
	ErrParse Category = iota + 1
	ErrDocumentTypeMismatch
	ErrNotFound
	ErrAccess
	ErrUnknownElementType
	ErrLimitExceeded
	ErrRead
	ErrBuilder
	ErrReference
	ErrIntegrity
	ErrResolution
)

var categoryNames = [...]string{
	ErrParse:                "parse error",
	ErrDocumentTypeMismatch: "document-type mismatch",
	ErrNotFound:             "not found",
	ErrAccess:               "access error",
	ErrUnknownElementType:   "unknown element type",
	ErrLimitExceeded:        "limit exceeded",
	ErrRead:                 "read error",
	ErrBuilder:              "builder error",
	ErrReference:            "reference error",
	ErrIntegrity:            "integrity error",
	ErrResolution:           "resolution error",
}

// Error gives the name of the category.
func (c Category) Error() string {
	if c < 1 || int(c) >= len(categoryNames) {
		return fmt.Sprintf("unknown category %d", int(c))
	}
	return categoryNames[c]
}

// parent gives the parent of a category, or 0 when the category has none [ERR-009].
func parent(c Category) Category {
	if c == ErrDocumentTypeMismatch {
		return ErrParse
	}
	return 0
}

// Error is the error of each error situation of [ERR-001].
type Error struct {
	// Category is the category of the error.
	Category Category
	// Entries are the structured failure entries of a parse error [PRS-006].
	Entries []Failure
	// Incomplete is true when Entries does not list each failure [PRS-011], [PRS-012].
	Incomplete bool
	// Limit is the name of the limit that stopped the operation [ERR-010]. The empty string means that the error
	// carries no limit property.
	Limit string
	// Version is the version property of a parse error [PRS-027]: the declared version of the input and the active
	// release. Nil means that the error carries no version property.
	Version *VersionProperty

	msg   string
	cause error
}

// VersionProperty is the version property of a parse error [PRS-027]. A parse error carries it when the input has a
// declared version [PRS-025] that is not the active release.
type VersionProperty struct {
	// Declared is the declared version of the input, as the input writes it.
	Declared string
	// Release is the active release of the binding.
	Release string
}

// Failure is one structured entry of a parse error [PRS-006].
type Failure struct {
	// Location is the location of the failure as an RFC 9535 Normalized Path.
	Location string
	// Message describes the failure.
	Message string
	// ConstraintID is the id of the manifest entry of a constraint failure [PRS-015]. It is empty for each other
	// failure.
	ConstraintID string
	// Departure is the id of the departure of the contract from OSCAL [ERR-017], "D-" and three digits. An entry of
	// a parse error, and a failure that a report form returns, carries the departure of its failure [PRS-029],
	// [PRS-030]. Each other entry carries the empty string, which means that the entry has no departure.
	Departure string
}

// Error gives the text of the error: "oscal: ", the category, the message, and for an error with entries, the number of
// entries and the first entry.
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("oscal: ")
	b.WriteString(e.Category.Error())
	if e.msg != "" {
		b.WriteString(": ")
		b.WriteString(e.msg)
	}
	if n := len(e.Entries); n > 0 {
		first := e.Entries[0]
		fmt.Fprintf(&b, ": entries: %d, first at %s: %s", n, first.Location, first.Message)
		if e.Incomplete {
			b.WriteString(" (list incomplete)")
		}
	}
	return b.String()
}

// Unwrap gives the cause of a read error or a not-found error, or nil when the error has no cause. It lets
// errors.Is and errors.As reach the error that a caller's resolver returned, for example context.Canceled.
func (e *Error) Unwrap() error { return e.cause }

// Is reports whether target is the category of the error or an ancestor of that category [ERR-009]. The function
// errors.Is calls it at each step of the Unwrap chain.
func (e *Error) Is(target error) bool {
	t, ok := target.(Category)
	if !ok {
		return false
	}
	for c := e.Category; c != 0; c = parent(c) {
		if c == t {
			return true
		}
	}
	return false
}
