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

package schemacheck

import (
	"maps"
	"strings"
	"sync"
)

// Names of the markup datatypes in the definitions of the schema.
const (
	markupLineDatatype      = "MarkupLineDatatype"
	markupMultilineDatatype = "MarkupMultilineDatatype"
)

// definitionsPrefix starts the $ref of a definition of the schema.
const definitionsPrefix = "#/definitions/"

// markupClassification holds the names of the properties of the schema by their type. A name is in markup when a
// definition gives the property a markup type, and in other when a definition gives it another type.
type markupClassification struct {
	markup, other map[string]bool
}

// classified is the classification of the properties of the pinned schema. It is built on first use and is read-only.
var classified = sync.OnceValue(func() markupClassification {
	return classifyProperties(loaded().schema)
})

// MarkupMembers gives the names of the properties whose schema type resolves to MarkupLineDatatype or
// MarkupMultilineDatatype, which are the OSCAL types MarkupLine and MarkupMultiline [PRR-038]. The set is the same for
// each definition, because the name of a property decides its type in the pinned schema: a test fails when a schema
// gives one name a markup type in one definition and another type in another. The caller can change the returned map.
func MarkupMembers() map[string]bool {
	return maps.Clone(classified().markup)
}

// classifyProperties walks the properties of each definition of the raw schema and sorts the names by the type that
// the definition gives them. A definition can hold its properties in the branches of an anyOf, oneOf or allOf, as the
// definition of a parameter does, so the walk reads the branches too. Without them, the markup members label and usage
// of a parameter would be left out [PRR-038].
func classifyProperties(schema any) markupClassification {
	c := markupClassification{markup: map[string]bool{}, other: map[string]bool{}}
	root, _ := schema.(map[string]any)
	definitions, _ := root["definitions"].(map[string]any)
	for _, definition := range definitions {
		classifyNode(definitions, definition, &c)
	}
	return c
}

// classifyNode sorts the names of the properties of the schema node, and of each branch of its anyOf, oneOf and allOf,
// into c. A node that is not an object, such as a boolean schema, has no property.
func classifyNode(definitions map[string]any, node any, c *markupClassification) {
	schema, _ := node.(map[string]any)
	if schema == nil {
		return
	}
	properties, _ := schema["properties"].(map[string]any)
	for name, property := range properties {
		if resolvesToMarkup(definitions, property, map[string]bool{}) {
			c.markup[name] = true
		} else {
			c.other[name] = true
		}
	}
	for _, keyword := range []string{"anyOf", "oneOf", "allOf"} {
		branches, _ := schema[keyword].([]any)
		for _, branch := range branches {
			classifyNode(definitions, branch, c)
		}
	}
}

// resolvesToMarkup reports whether the schema node resolves to a markup datatype. It follows a $ref to a definition, the
// items of an array and each branch of anyOf, oneOf and allOf. A node that holds a branch that resolves to a markup
// datatype resolves to one. The set seen holds the definitions that the walk has entered, so a cycle of references ends.
func resolvesToMarkup(definitions map[string]any, node any, seen map[string]bool) bool {
	schema, _ := node.(map[string]any)
	if schema == nil {
		return false
	}
	if ref, ok := schema["$ref"].(string); ok {
		name, found := strings.CutPrefix(ref, definitionsPrefix)
		switch {
		case name == markupLineDatatype || name == markupMultilineDatatype:
			return true
		case !found || seen[name]:
			return false
		}
		seen[name] = true
		if resolvesToMarkup(definitions, definitions[name], seen) {
			return true
		}
	}
	if resolvesToMarkup(definitions, schema["items"], seen) {
		return true
	}
	for _, keyword := range []string{"anyOf", "oneOf", "allOf"} {
		branches, _ := schema[keyword].([]any)
		for _, branch := range branches {
			if resolvesToMarkup(definitions, branch, seen) {
				return true
			}
		}
	}
	return false
}
