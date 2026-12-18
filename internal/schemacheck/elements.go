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
	"errors"
	"fmt"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// elementType is what the checker knows of one type of names.json [SCC-006].
type elementType struct {
	// canonical is the canonical name of the type.
	canonical string
	// kind is the kind of the type in names.json.
	kind string
	// site is the first site of the type. The sites of a type that has more than one hold the same schema.
	site string
	// item is the element-type name of the item type. It is set for the kind single-or-many.
	item string
}

// elementName gives the element-type name of a canonical name: the text in kebab case, with a hyphen before each
// capital letter [ELV-002].
func elementName(canonical string) string {
	var b strings.Builder
	for i, r := range canonical {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// addElement adds a type of names.json to the table of the element types.
func (m *model) addElement(t namesEntry) error {
	if len(t.Sites) == 0 {
		return fmt.Errorf("names.json: the type %s has no site", t.Name)
	}
	name := elementName(t.Name)
	if _, dup := m.elements[name]; dup {
		return fmt.Errorf("names.json: two types have the element-type name %s", name)
	}
	et := elementType{canonical: t.Name, kind: t.Kind, site: t.Sites[0]}
	if t.Item != "" {
		et.item = elementName(t.Item)
	}
	m.elements[name] = et
	return nil
}

// ElementTypes returns the element-type names of the types of the naming manifest, in code-point order [EOP-001]. The
// caller must not change the slice.
func ElementTypes() []string { return loaded().model.names }

// ElementInfo gives the kind of an element type and, for the kind single-or-many, the element-type name of its item
// type. The item is empty for each other kind. ok is false for a name that is not in ElementTypes.
func ElementInfo(name string) (kind, item string, ok bool) {
	et, ok := loaded().model.elements[name]
	return et.kind, et.item, ok
}

// elementSchema is the compiled schema of one element type.
type elementSchema struct {
	// schema is the schema that the check uses. It is nil for oscal-document, which uses the wrapper of the root key.
	schema *jsonschema.Schema
	// needsObject is true when the schema of the site does not state the type object, so the check gives the failure
	// for a value that is not an object itself [SCC-007].
	needsObject bool
}

// compileElements compiles the schema of each element type on the compiler of the checker [SCC-006]. The site decides
// which schema a type uses:
//
//  1. An open enum uses the holder of its site, the node that holds the anyOf. The branch of the enum alone rejects a
//     value off the list, and the contract accepts it [PRS-009].
//  2. A closed enum, an object, a union, a document and a single-or-many type use their site. The holders of the model
//     key the branch rules by the pointer of the node that holds the anyOf, so the rules apply with no change.
//  3. A type whose site does not state the type object gets needsObject. The site of a variant of a union and the site
//     of a document is a branch of an anyOf or oneOf, and the keyword is on the parent.
//  4. oscal-document has the site #, and the check selects the wrapper by the root key.
func (ck *checker) compileElements(compiler *jsonschema.Compiler) error {
	ck.elements = make(map[string]*elementSchema, len(ck.model.elements))
	for name, et := range ck.model.elements {
		es := &elementSchema{}
		ck.elements[name] = es
		if et.kind == "document-union" {
			continue
		}
		pointer := et.site
		if et.kind == "enum" && ck.model.holders[parentOf(pointer)].kind == kindOpenEnum {
			pointer = parentOf(pointer)
		}
		compiled, err := compiler.Compile(schemaResource + pointer)
		if err != nil {
			return fmt.Errorf("compile the element type %s: %w", name, err)
		}
		es.schema = compiled
		switch et.kind {
		case "object", "document", "union":
			raw, _ := lookup(ck.schema, pointer).(map[string]any)
			es.needsObject = raw["type"] != "object"
		}
	}
	return nil
}

// parentOf removes the last two steps of a pointer to a branch of an anyOf. It returns the pointer unchanged when it
// does not end with /anyOf/N.
func parentOf(pointer string) string {
	if match := branchSite.FindStringSubmatch(pointer); match != nil {
		return match[1]
	}
	return pointer
}

// CheckElement checks an element against the schema of the element type typeName. It returns the failures, in the
// order of their locations, and nil for an element that conforms. Each location is a path in the array that holds only
// the element, so it starts with $[0] [SCC-006]. A typeName that is not in ElementTypes is an error of the caller.
func CheckElement(typeName string, element jsontree.Value) ([]oscalerr.Failure, error) {
	ck := loaded()
	es, ok := ck.elements[typeName]
	if !ok {
		return nil, fmt.Errorf("schemacheck: %q is not an element type", typeName)
	}
	root := jsontree.Array{element}
	at := jsontree.Path{{Index: 0, IsIndex: true}}.String()
	schema := es.schema
	switch {
	case schema == nil: // oscal-document
		keys := ck.documentKeys(element)
		if len(keys) != 1 {
			message := "element names no OSCAL document type"
			if len(keys) > 1 {
				message = "element names more than one OSCAL document type: " + strings.Join(keys, ", ")
			}
			return []oscalerr.Failure{{Location: at, Message: message}}, nil
		}
		schema = ck.wrappers[ck.model.wrappers[keys[0]]]
	case es.needsObject:
		if _, isObject := element.(jsontree.Object); !isObject {
			return []oscalerr.Failure{{Location: at, Message: "got " + kindOf(element) + ", want object"}}, nil
		}
	}
	verr := schema.Validate(convert(element))
	if verr == nil {
		return nil, nil
	}
	var ve *jsonschema.ValidationError
	if !errors.As(verr, &ve) {
		panic(fmt.Sprintf("schemacheck: the library gave an error that is not a validation error: %v", verr))
	}
	return ck.entries(root, []string{"0"}, ve), nil
}

// kindOf names the JSON kind of a value.
func kindOf(v jsontree.Value) string {
	switch v.(type) {
	case jsontree.Null:
		return "null"
	case jsontree.Bool:
		return "boolean"
	case jsontree.Number:
		return "number"
	case jsontree.String:
		return "string"
	case jsontree.Array:
		return "array"
	}
	return "object"
}
