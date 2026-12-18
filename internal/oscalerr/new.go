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

package oscalerr

import (
	"fmt"
	"slices"
)

// maxEntries is the number of entries from which a parse error that a limit stopped carries the entries it has
// [PRS-012]. A parse error that a limit stopped carries no entry, or 100 entries or more.
const maxEntries = 100

// checkEntries panics when an entry has an empty location [PRS-006]. A panic marks a bug in the binding, not a bad
// input.
func checkEntries(entries []Failure) {
	for i, f := range entries {
		if f.Location == "" {
			panic(fmt.Sprintf("oscalerr: entry %d has an empty location", i))
		}
	}
}

// NewParseError makes a parse error with no entries, for example for input that is not valid JSON.
func NewParseError(msg string) *Error {
	return &Error{Category: ErrParse, msg: msg}
}

// NewValidationError makes a parse error with the failure entries of a document and no limit. It panics when entries is
// empty or an entry has an empty location.
func NewValidationError(entries []Failure) *Error {
	if len(entries) == 0 {
		panic("oscalerr: a validation error needs at least one entry")
	}
	checkEntries(entries)
	return &Error{Category: ErrParse, Entries: slices.Clone(entries)}
}

// NewParseLimitError makes a parse error that the limit named limit stopped. The error is incomplete when entries is not
// empty. It panics when limit is empty, when entries has from 1 to 99 items [PRS-012], or when an entry has an empty
// location.
func NewParseLimitError(limit string, entries []Failure) *Error {
	if limit == "" {
		panic("oscalerr: a limit error needs the name of the limit")
	}
	if n := len(entries); n > 0 && n < maxEntries {
		panic(fmt.Sprintf("oscalerr: a limit error has no entry or %d entries or more, not %d", maxEntries, n))
	}
	checkEntries(entries)
	return &Error{
		Category:   ErrParse,
		Entries:    slices.Clone(entries),
		Incomplete: len(entries) > 0,
		Limit:      limit,
		msg:        "limit " + limit + " stopped the parse",
	}
}

// NewDocumentTypeMismatch makes a document-type mismatch error. The message names the expected document type.
func NewDocumentTypeMismatch(expected string) *Error {
	return &Error{Category: ErrDocumentTypeMismatch, msg: "expected document type " + expected}
}

// NewNotFound makes a not-found error. The message names the path and gives the text of cause. The error wraps cause.
func NewNotFound(path string, cause error) *Error {
	return &Error{Category: ErrNotFound, msg: pathMessage(path, cause), cause: cause}
}

// NewReadError makes a read error. The message names the path and gives the text of cause. The error wraps cause.
func NewReadError(path string, cause error) *Error {
	return &Error{Category: ErrRead, msg: pathMessage(path, cause), cause: cause}
}

// pathMessage puts the path between double quotes, so that an empty path or a path with spaces is readable in the
// message. The quotes add no escape: the message holds the path text unchanged, and a test for the path text finds it.
func pathMessage(path string, cause error) string {
	quoted := `"` + path + `"`
	if cause == nil {
		return quoted
	}
	return quoted + ": " + cause.Error()
}

// NewLimitExceeded makes a limit-exceeded error that carries the limit named limit [ERR-011]. It panics when limit is
// empty.
func NewLimitExceeded(limit string) *Error {
	if limit == "" {
		panic("oscalerr: a limit error needs the name of the limit")
	}
	return &Error{Category: ErrLimitExceeded, Limit: limit, msg: "limit " + limit + " exceeded"}
}

// NewAccessError makes an access error [ERR-007].
func NewAccessError(msg string) *Error {
	return &Error{Category: ErrAccess, msg: msg}
}

// NewUnknownElementType makes an unknown-element-type error. The message names the element type [ERR-008].
func NewUnknownElementType(name string) *Error {
	return &Error{Category: ErrUnknownElementType, msg: "unknown element type " + name}
}

// NewBuilderError makes a builder error [ERR-013].
func NewBuilderError(msg string) *Error {
	return &Error{Category: ErrBuilder, msg: msg}
}

// NewReferenceError makes a reference error [ERR-014].
func NewReferenceError(msg string) *Error {
	return &Error{Category: ErrReference, msg: msg}
}

// NewResolutionError makes a resolution error [ERR-016].
func NewResolutionError(msg string) *Error {
	return &Error{Category: ErrResolution, msg: msg}
}

// NewIntegrityError makes an integrity error [ERR-015].
func NewIntegrityError(msg string) *Error {
	return &Error{Category: ErrIntegrity, msg: msg}
}
