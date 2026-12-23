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

package conformance

import (
	"errors"
	"fmt"
	"slices"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// categoryByName maps each name of the categories list of cases.json to its constant. The names of the corpus are not
// the texts of the constants.
var categoryByName = map[string]oscalerr.Category{
	"parse-error":            oscalerr.ErrParse,
	"document-type-mismatch": oscalerr.ErrDocumentTypeMismatch,
	"not-found":              oscalerr.ErrNotFound,
	"access-error":           oscalerr.ErrAccess,
	"unknown-element-type":   oscalerr.ErrUnknownElementType,
	"read-error":             oscalerr.ErrRead,
	"builder-error":          oscalerr.ErrBuilder,
	"reference-error":        oscalerr.ErrReference,
	"integrity-error":        oscalerr.ErrIntegrity,
	"resolution-error":       oscalerr.ErrResolution,
}

// parentOf holds the one parent edge of the category tree [ERR-009], as the corpus README states it. The categories
// reference-error, integrity-error and resolution-error have no parent [ERR-014], [ERR-015], [ERR-016]. The runner is the
// test oracle, so it does not take the tree from the binding.
var parentOf = map[string]string{
	"document-type-mismatch": "parse-error",
}

// checkCategory tests the category tree for err. A test for a category must be true when the category is expected or an
// ancestor of expected, and false for each other name of categories. It returns an error that describes the first
// difference.
func checkCategory(categories []string, expected string, err error) error {
	if _, ok := categoryByName[expected]; !ok {
		return fmt.Errorf("expected category %q has no entry in the category map", expected)
	}
	if err == nil {
		return fmt.Errorf("expected category %s, got no error", expected)
	}
	inTree := map[string]bool{}
	for name := expected; name != ""; name = parentOf[name] {
		inTree[name] = true
	}
	for _, name := range categories {
		category, ok := categoryByName[name]
		if !ok {
			return fmt.Errorf("category %q of the corpus has no entry in the category map", name)
		}
		if got := errors.Is(err, category); got != inTree[name] {
			//nolint:errorlint // %v keeps the adapter error out of the chain, so the failure never matches ErrNotImplemented.
			return fmt.Errorf("expected category %s: errors.Is(err, %s) is %t, want %t; error: %v",
				expected, name, got, inTree[name], err)
		}
	}
	for name := range inTree {
		if !slices.Contains(categories, name) {
			return fmt.Errorf("category %q is not in the categories list of the corpus", name)
		}
	}
	return nil
}
