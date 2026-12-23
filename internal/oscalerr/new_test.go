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
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func entries(n int) []Failure {
	out := make([]Failure, n)
	for i := range out {
		out[i] = Failure{Location: fmt.Sprintf("$['a'][%d]", i), Message: "bad"}
	}
	return out
}

func TestConstructorsGiveTheirCategory(t *testing.T) {
	cause := errors.New("cause")
	tests := []struct {
		name string
		err  *Error
		want Category
	}{
		{"NewParseError", NewParseError("x"), ErrParse},
		{"NewValidationError", NewValidationError(entries(1)), ErrParse},
		{"NewParseLimitError", NewParseLimitError("depth", nil), ErrParse},
		{"NewDocumentTypeMismatch", NewDocumentTypeMismatch("catalog"), ErrDocumentTypeMismatch},
		{"NewNotFound", NewNotFound("a.json", cause), ErrNotFound},
		{"NewReadError", NewReadError("a.json", cause), ErrRead},
		{"NewLimitExceeded", NewLimitExceeded("depth"), ErrLimitExceeded},
		{"NewAccessError", NewAccessError("x"), ErrAccess},
		{"NewUnknownElementType", NewUnknownElementType("x"), ErrUnknownElementType},
		{"NewBuilderError", NewBuilderError("x"), ErrBuilder},
		{"NewReferenceError", NewReferenceError("x"), ErrReference},
		{"NewResolutionError", NewResolutionError("x"), ErrResolution},
		{"NewIntegrityError", NewIntegrityError("x"), ErrIntegrity},
	}
	for _, tt := range tests {
		if tt.err.Category != tt.want {
			t.Errorf("%s: category = %v, want %v", tt.name, tt.err.Category, tt.want)
		}
		if !errors.Is(tt.err, tt.want) {
			t.Errorf("%s: errors.Is(err, %v) = false", tt.name, tt.want)
		}
		for _, other := range allCategories {
			if other == tt.want || (tt.want == ErrDocumentTypeMismatch && other == ErrParse) {
				continue
			}
			if errors.Is(tt.err, other) {
				t.Errorf("%s: errors.Is(err, %v) = true, want false", tt.name, other)
			}
		}
	}
}

func TestMessagesNameTheirValue(t *testing.T) {
	cause := errors.New("no such file")
	tests := []struct {
		name string
		err  *Error
		want []string
	}{
		{"mismatch", NewDocumentTypeMismatch("catalog"), []string{"catalog"}},
		{"not found", NewNotFound("/x/a.json", cause), []string{"/x/a.json", "no such file"}},
		{"read error", NewReadError("/x/dir", cause), []string{"/x/dir", "no such file"}},
		{"limit exceeded", NewLimitExceeded("depth"), []string{"depth"}},
		{"unknown element type", NewUnknownElementType("widget"), []string{"widget"}},
		{"not found without cause", NewNotFound("/x/a.json", nil), []string{"/x/a.json"}},
	}
	for _, tt := range tests {
		for _, w := range tt.want {
			if !strings.Contains(tt.err.Error(), w) {
				t.Errorf("%s: message %q does not contain %q", tt.name, tt.err.Error(), w)
			}
		}
	}
}

func TestLimitExceededCarriesTheLimit(t *testing.T) { // ERR-011.01
	err := NewLimitExceeded("element-depth")
	if err.Limit != "element-depth" {
		t.Errorf("Limit = %q, want %q", err.Limit, "element-depth")
	}
	if errors.Is(err, ErrParse) { // ERR-011.02
		t.Error("a limit-exceeded error is a parse error")
	}
}

func TestValidationErrorCarriesNoLimit(t *testing.T) { // ERM-002.01, ERR-010.02
	var err error = NewValidationError(entries(2))
	var got *Error
	if !errors.As(err, &got) {
		t.Fatal("errors.As failed")
	}
	if got.Limit != "" {
		t.Errorf("Limit = %q, want empty", got.Limit)
	}
	if got.Incomplete {
		t.Error("a validation error is incomplete")
	}
	if len(got.Entries) != 2 {
		t.Errorf("entries = %d, want 2", len(got.Entries))
	}
}

func TestLimitErrorWithEnoughEntriesIsIncomplete(t *testing.T) { // PRS-011.01, ERR-010.01
	for _, n := range []int{100, 250} {
		err := NewParseLimitError("entries", entries(n))
		if !err.Incomplete {
			t.Errorf("%d entries: Incomplete = false, want true", n)
		}
		if err.Limit != "entries" {
			t.Errorf("%d entries: Limit = %q, want %q", n, err.Limit, "entries")
		}
		if len(err.Entries) != n {
			t.Errorf("%d entries: got %d entries", n, len(err.Entries))
		}
	}
}

func TestLimitErrorWithoutEntriesIsNotIncomplete(t *testing.T) { // PRS-012.03
	for _, in := range [][]Failure{nil, {}} {
		err := NewParseLimitError("depth", in)
		if err.Incomplete {
			t.Error("Incomplete = true, want false")
		}
		if err.Limit != "depth" {
			t.Errorf("Limit = %q, want %q", err.Limit, "depth")
		}
	}
}

func TestConstructorsPanicOnBrokenRules(t *testing.T) {
	tests := []struct {
		name string
		call func()
	}{
		{"limit error with 1 entry", func() { _ = NewParseLimitError("depth", entries(1)) }},
		{"limit error with 99 entries", func() { _ = NewParseLimitError("depth", entries(99)) }},
		{"limit error with an empty limit", func() { _ = NewParseLimitError("", nil) }},
		{"limit error with an empty limit and 100 entries", func() { _ = NewParseLimitError("", entries(100)) }},
		{"limit exceeded with an empty limit", func() { _ = NewLimitExceeded("") }},
		{"validation error with nil entries", func() { _ = NewValidationError(nil) }},
		{"validation error with no entries", func() { _ = NewValidationError([]Failure{}) }},
		{"validation error with an empty location", func() {
			_ = NewValidationError([]Failure{{Location: "$['a']", Message: "x"}, {Message: "y"}})
		}},
		{"limit error with an empty location", func() {
			in := entries(100)
			in[57].Location = ""
			_ = NewParseLimitError("depth", in)
		}},
	}
	for _, tt := range tests {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", tt.name)
				}
			}()
			tt.call()
		}()
	}
}

func TestEntriesKeepTheirConstraintID(t *testing.T) { // ERM-003.03
	err := NewValidationError([]Failure{
		{Location: "$['a']", Message: "constraint", ConstraintID: "has-title"},
		{Location: "$['b']", Message: "schema"},
	})
	if got := err.Entries[0].ConstraintID; got != "has-title" {
		t.Errorf("constraint entry id = %q, want %q", got, "has-title")
	}
	if got := err.Entries[1].ConstraintID; got != "" {
		t.Errorf("schema entry id = %q, want empty", got)
	}
}

func TestErrorDoesNotShareTheEntriesOfTheCaller(t *testing.T) {
	in := entries(1)
	err := NewValidationError(in)
	in[0].Location = "$['changed']"
	if err.Entries[0].Location == "$['changed']" {
		t.Error("the error shares its entries with the caller")
	}
}

func TestReadAndNotFoundErrorsWrapTheirCause(t *testing.T) {
	cause := context.Canceled
	for name, err := range map[string]error{
		"read":      NewReadError("a.json", cause),
		"not found": NewNotFound("a.json", cause),
	} {
		if !errors.Is(err, context.Canceled) {
			t.Errorf("%s: errors.Is(err, context.Canceled) = false", name)
		}
	}
	if errors.Unwrap(NewReadError("a.json", nil)) != nil {
		t.Error("an error with no cause unwraps to a cause")
	}
	if errors.Is(NewReadError("a.json", cause), ErrNotFound) {
		t.Error("the cause changed the category")
	}
}
