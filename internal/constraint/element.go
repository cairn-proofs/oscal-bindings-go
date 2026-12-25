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

package constraint

import (
	"fmt"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

// checkType returns an error when name is not an element type of the naming manifest. A misspelled type must not look
// like an element with no failures.
func checkType(name string) error {
	if _, _, ok := schemacheck.ElementInfo(name); !ok {
		return fmt.Errorf("constraint: %q is not an element type", name)
	}
	return nil
}

// CheckElement gives the failures of an element of the type typeName [CEV-010]. The evaluator runs the element context
// queries of the type, which ElementEntries gives, on the array that holds only the element. A location is a path in
// that array, so it starts with $[0] [CNS-024]. The limits are those of Run [CEV-012]. For a type of the kind
// single-or-many, the caller gives the item type, and CheckList for a list [CEV-011]. A typeName that is not an element
// type is an error of the caller.
func CheckElement(ev Evaluator, typeName string, element jsontree.Value) (Result, error) {
	if err := checkType(typeName); err != nil {
		return Result{}, err
	}
	return Run(ev, ElementEntries(typeName), jsontree.Array{element})
}

// CheckList gives the failures of a list of items of the type itemType, for an element of a single-or-many type
// [CEV-011]. It evaluates each item on its own array, so the work limit applies to each item [CEV-012]. The location of
// a failure in the item i is $[0][i] followed by the part of its location in the array of the item after $[0]. An item
// gets the failure budget that the earlier items left, and the result is incomplete when an item has more failures than
// its budget. The failures are in the order of the items, and in the order of [CEV-004] in an item.
func CheckList(ev Evaluator, itemType string, items jsontree.Array) (Result, error) {
	if err := checkType(itemType); err != nil {
		return Result{}, err
	}
	entries := ElementEntries(itemType)
	var out Result
	for i, item := range items {
		res, err := RunWith(ev, entries, jsontree.Array{item}, FailureLimit-len(out.Failures))
		if err != nil {
			return Result{}, err
		}
		for _, f := range res.Failures {
			path := jsontree.Path{{Index: 0, IsIndex: true}, {Index: i, IsIndex: true}}
			if len(f.Location) > 1 {
				path = append(path, f.Location[1:]...)
			}
			out.Failures = append(out.Failures, Failure{ID: f.ID, Location: path, Departure: f.Departure})
		}
		if res.Incomplete {
			out.Incomplete = true
			break
		}
	}
	return out, nil
}
