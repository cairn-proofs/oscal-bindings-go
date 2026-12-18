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
	"errors"
	"fmt"
	"testing"
)

var allCategories = []Category{
	ErrParse, ErrDocumentTypeMismatch, ErrNotFound, ErrAccess,
	ErrUnknownElementType, ErrLimitExceeded, ErrRead, ErrBuilder, ErrReference, ErrIntegrity, ErrResolution,
}

func TestCategoryTree(t *testing.T) {
	for _, c := range allCategories {
		for _, target := range allCategories {
			// An error is in its own category. The only other pair is a mismatch in the parse category [ERR-009].
			want := c == target || (c == ErrDocumentTypeMismatch && target == ErrParse)
			err := &Error{Category: c}
			if got := errors.Is(err, target); got != want {
				t.Errorf("errors.Is(%v, %v) = %v, want %v", c, target, got, want)
			}
			wrapped := fmt.Errorf("context: %w", fmt.Errorf("more context: %w", err))
			if got := errors.Is(wrapped, target); got != want {
				t.Errorf("errors.Is(wrapped %v, %v) = %v, want %v", c, target, got, want)
			}
		}
	}
}

func TestCategoryTestIgnoresNoCategory(t *testing.T) {
	err := &Error{}
	for _, target := range allCategories {
		if errors.Is(err, target) {
			t.Errorf("errors.Is(error without category, %v) = true, want false", target)
		}
	}
	if errors.Is(err, Category(0)) {
		t.Error("errors.Is(error without category, Category(0)) = true, want false")
	}
}

func TestCategoryNames(t *testing.T) {
	seen := map[string]Category{}
	for _, c := range allCategories {
		name := c.Error()
		if name == "" {
			t.Errorf("category %d has no name", int(c))
		}
		if other, ok := seen[name]; ok {
			t.Errorf("categories %d and %d have the name %q", int(other), int(c), name)
		}
		seen[name] = c
	}
	if got := Category(0).Error(); got != "unknown category 0" {
		t.Errorf("Category(0).Error() = %q", got)
	}
	if got := Category(99).Error(); got != "unknown category 99" {
		t.Errorf("Category(99).Error() = %q", got)
	}
}

func TestErrorText(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{"category only", &Error{Category: ErrParse}, "oscal: parse error"},
		{"message", &Error{Category: ErrNotFound, msg: "a.json"}, "oscal: not found: a.json"},
		{
			"entries",
			&Error{Category: ErrParse, Entries: []Failure{{Location: "$['a']", Message: "bad"}, {Location: "$['b']", Message: "worse"}}},
			"oscal: parse error: entries: 2, first at $['a']: bad",
		},
		{
			"incomplete entries",
			&Error{Category: ErrParse, Incomplete: true, Entries: []Failure{{Location: "$['a']", Message: "bad"}}},
			"oscal: parse error: entries: 1, first at $['a']: bad (list incomplete)",
		},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("%s: Error() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestNewCategoriesHaveNoParent(t *testing.T) { // ERR-014, ERR-015, ERR-016
	for c, text := range map[Category]string{
		ErrReference:  "reference error",
		ErrIntegrity:  "integrity error",
		ErrResolution: "resolution error",
	} {
		if got := c.Error(); got != text {
			t.Errorf("Category(%d).Error() = %q, want %q", int(c), got, text)
		}
		if got := parent(c); got != 0 {
			t.Errorf("parent(%v) = %v, want no parent", c, got)
		}
		for _, target := range allCategories {
			if target != c && errors.Is(&Error{Category: c}, target) {
				t.Errorf("errors.Is(%v, %v) = true, want false", c, target)
			}
		}
	}
}
