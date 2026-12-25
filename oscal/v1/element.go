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

import (
	"errors"
	"slices"

	"github.com/cairn-proofs/oscal-bindings-go/internal/constraint"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

// ElementResult is the result of [ValidateElement] for an element that was read [ELV-001]. It has these fields:
//
//  1. Valid is true only when Failures is empty and Incomplete is false.
//  2. Failures lists the failures of the element, as [Failure] values. A failure of the constraint manifest has its id in
//     ConstraintID. A failure of the schema has an empty ConstraintID. The element is checked against the schema first,
//     and against the constraint manifest only when it conforms to the schema, so Failures never holds both kinds.
//  3. Incomplete is true when a documented limit stopped the list.
//  4. Limit is the name of that limit, or the empty string.
//
// No failure carries a departure: the Departure of each failure is the empty string [EOP-006].
//
// The Location of each failure is an RFC 9535 Normalized Path in the array that holds only the element, so it starts with
// $[0] [ELV-006]. For the element type mapping-collection-mappings, the location of a failure in the item i of a list
// starts with $[0][i].
type ElementResult struct {
	Valid      bool
	Failures   []Failure
	Incomplete bool
	Limit      string
}

// ElementTypes returns the names of the element types that [ValidateElement] accepts, in code-point order [ELV-002].
// There is one name for each type of the model, 244 in all. The name is the kebab-case form of the Go type name, for
// example hash-algorithm for [HashAlgorithm] and back-matter for [BackMatter]. Each call returns a new slice.
func ElementTypes() []string { return slices.Clone(schemacheck.ElementTypes()) }

// ValidateElement checks one OSCAL element against the element type that elementType names [ELV-001]. The argument data
// is the JSON text of the element. For a type that is a single-or-many property, such as mapping-collection-mappings,
// the element is one item or a list of items.
//
// The element must conform to the schema of its type, with the rules that [Parse] applies to a document. If it does,
// the element is checked against the constraints of the manifest that the element can decide [ELV-005]. An index holds
// the keys of the nodes in the element, so a duplicate key or a reference to a key that the element does not hold fails
// when the manifest gives that entry element context queries for the type. An entry with no element context queries for
// the type, such as the reference of a responsible-party element to a party, is not checked.
//
// An element that is not valid is a result, not an error. The function returns an error in these cases:
//
//  1. elementType is not in [ElementTypes]: an *[Error] in the category [ErrUnknownElementType]. The function checks the
//     type before it reads data [ELV-003].
//  2. data is not valid UTF-8 or not one valid JSON value: an *[Error] in the category [ErrParse] with no entry.
//  3. The element nests deeper than the limit json-depth, or the check of the constraints passes the limit
//     constraint-work: an *[Error] in the category [ErrLimitExceeded] with the limit property. It is not a parse error
//     [ELV-004].
//
// The limit constraint-failures does not give an error. The result holds the first 1,000 failures of the constraints,
// Incomplete is true, and Limit is constraint-failures. The schema check has no limit on its failures. docs/limits.md
// describes the three limits. Because of that, a caller that passes untrusted data should bound len(data) first: a few
// hundred thousand unknown members take seconds and one failure each in memory (issue #34).
func ValidateElement(elementType string, data []byte) (ElementResult, error) {
	_, result, err := validateElement(elementType, data)
	return result, err
}

// validateElement is the shared check of [ValidateElement] and the builders of back-matter elements. It returns the
// parsed tree of data, so that a builder can decode the value that the check accepted. An invalid element is a result,
// not an error.
func validateElement(elementType string, data []byte) (jsontree.Value, ElementResult, error) {
	kind, item, ok := schemacheck.ElementInfo(elementType)
	if !ok {
		return nil, ElementResult{}, oscalerr.NewUnknownElementType(elementType)
	}
	tree, err := jsontree.Parse(data)
	if err != nil {
		var perr *oscalerr.Error
		if errors.As(err, &perr) && perr.Limit == jsontree.DepthLimit {
			return nil, ElementResult{}, oscalerr.NewLimitExceeded(jsontree.DepthLimit)
		}
		return nil, ElementResult{}, err
	}
	failures, err := schemacheck.CheckElement(elementType, tree)
	if err != nil {
		return nil, ElementResult{}, err
	}
	if len(failures) > 0 {
		return tree, ElementResult{Failures: failures}, nil
	}
	var res constraint.Result
	switch list, isList := tree.(jsontree.Array); {
	case kind == "single-or-many" && isList:
		res, err = constraint.CheckList(constraintEvaluator, item, list)
	case kind == "single-or-many":
		res, err = constraint.CheckElement(constraintEvaluator, item, tree)
	default:
		res, err = constraint.CheckElement(constraintEvaluator, elementType, tree)
	}
	if errors.Is(err, constraint.ErrWorkLimit) {
		return nil, ElementResult{}, oscalerr.NewLimitExceeded(constraint.WorkLimitName)
	}
	if err != nil {
		return nil, ElementResult{}, err
	}
	out := ElementResult{Failures: resultEntriesOf(res.Failures), Incomplete: res.Incomplete}
	if res.Incomplete {
		out.Limit = constraint.FailureLimitName
	}
	out.Valid = len(out.Failures) == 0 && !out.Incomplete
	return tree, out, nil
}
