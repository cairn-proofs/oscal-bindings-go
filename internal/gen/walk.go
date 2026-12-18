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

package gen

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// RefKind is the kind of a TypeRef.
type RefKind int

// The kinds of TypeRef.
const (
	RefScalar RefKind = iota // a Go built-in type or json.Number
	RefNamed                 // the type of a manifest entry
	RefSlice                 // a slice of Elem
)

// TypeRef is the type of a field.
type TypeRef struct {
	Kind   RefKind
	Scalar string   // RefScalar: "string", "bool" or "json.Number"
	Name   string   // RefNamed: the name of the entry
	Elem   *TypeRef // RefSlice
}

// Field is one field of a struct type.
type Field struct {
	Key      string
	GoName   string
	Required bool
	Type     TypeRef
}

// Type is one manifest entry with the data that the generator takes from the schema.
type Type struct {
	Entry  *Entry
	Fields []Field // kinds object and document
	Consts []Const // kind enum
}

// Model is the input of the code writer.
type Model struct {
	Release string
	Types   []*Type // in name order
	byName  map[string]*Type
}

// Type returns the type with the given canonical name, or nil.
func (m *Model) Type(name string) *Type { return m.byName[name] }

// BuildModel does the schema checks of [MGN-012] and the guards of [MGN-011]. It returns the types of the manifest with
// their fields and constants.
func BuildModel(m *Manifest, schema *Value, release string) (*Model, error) {
	w := &walker{schema: schema, sites: map[string]*Entry{}}

	// Step 5 of the generator: resolve each pointer and map each site to its entry.
	if err := w.resolveSites(m); err != nil {
		return nil, err
	}

	// Step 6: walk the schema from each object site.
	model := &Model{Release: release, byName: map[string]*Type{}}
	var problems []error
	for _, e := range m.Entries {
		t := &Type{Entry: e}
		var err error
		switch e.Kind {
		case "object", "document":
			t.Fields, err = w.fields(e)
		case "enum":
			t.Consts, err = w.enumConsts(e)
		case "union":
			err = w.checkUnion(m, e)
		case "document-union":
			err = checkDocumentUnion(m, e)
		}
		if err != nil {
			problems = append(problems, err)
		}
		model.Types = append(model.Types, t)
		model.byName[e.Name] = t
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	sort.Slice(model.Types, func(i, j int) bool { return model.Types[i].Entry.Name < model.Types[j].Entry.Name })
	if err := checkPackageNames(model); err != nil {
		return nil, err
	}
	return model, nil
}

type walker struct {
	schema *Value
	sites  map[string]*Entry // pointer to the entry that holds it
}

func (w *walker) resolveSites(m *Manifest) error {
	var problems []error
	for _, e := range m.Entries {
		for _, p := range e.Sites {
			if _, ok := ResolvePointer(w.schema, p); !ok {
				problems = append(problems, fmt.Errorf("entry %s: the pointer %s does not resolve in the schema", e.Name, p))
				continue
			}
			if prev, dup := w.sites[p]; dup {
				problems = append(problems, fmt.Errorf("the pointer %s is in more than one entry: %s and %s",
					p, prev.Name, e.Name))
				continue
			}
			w.sites[p] = e
		}
	}
	return errors.Join(problems...)
}

func (w *walker) node(p string) *Value {
	v, _ := ResolvePointer(w.schema, p)
	return v
}

// fields returns the fields of an object or document entry. An entry with more than one site has the fields of all its
// sites. A field is required when each site requires it.
func (w *walker) fields(e *Entry) ([]Field, error) {
	var problems []error
	var fields []Field
	index := map[string]int{}
	seen := map[string]int{}
	requiredIn := map[string]int{}
	for _, site := range e.Sites {
		node := w.node(site)
		if node.Kind != KindObject {
			problems = append(problems, fmt.Errorf("entry %s: the site %s is not a schema object", e.Name, site))
			continue
		}
		required := map[string]bool{}
		if req := node.Get("required"); req != nil {
			for _, r := range req.Elems {
				required[r.Text] = true
			}
		}
		props := node.Get("properties")
		if props == nil {
			continue
		}
		for _, member := range props.Members {
			ref, err := w.resolveType(site + "/properties/" + EscapePointerToken(member.Key))
			if err != nil {
				problems = append(problems, fmt.Errorf("entry %s, property %s: %w", e.Name, member.Key, err))
				continue
			}
			i, ok := index[member.Key]
			if !ok {
				index[member.Key] = len(fields)
				fields = append(fields, Field{Key: member.Key, Type: ref})
			} else if !reflect.DeepEqual(fields[i].Type, ref) {
				problems = append(problems, fmt.Errorf("entry %s, property %s: the sites give different types", e.Name, member.Key))
			}
			seen[member.Key]++
			if required[member.Key] {
				requiredIn[member.Key]++
			}
		}
	}
	names := map[string]string{} // Go name to key
	for i := range fields {
		f := &fields[i]
		f.Required = requiredIn[f.Key] == len(e.Sites)
		name, err := fieldName(f.Key)
		if err != nil {
			problems = append(problems, fmt.Errorf("entry %s: %w", e.Name, err))
			continue
		}
		if prev, dup := names[name]; dup {
			problems = append(problems, fmt.Errorf("entry %s: the properties %q and %q have the same Go name %s",
				e.Name, prev, f.Key, name))
			continue
		}
		names[name] = f.Key
		f.GoName = name
	}
	if e.Kind == "document" {
		if _, ok := index[e.BodyField]; !ok {
			problems = append(problems, fmt.Errorf("entry %s: the body field %q is not a property of the document", e.Name, e.BodyField))
		}
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	return fields, nil
}

func (w *walker) enumConsts(e *Entry) ([]Const, error) {
	var values []string
	have := map[string]bool{}
	var problems []error
	for _, site := range e.Sites {
		node := w.node(site)
		list := node.Get("enum")
		if list == nil || list.Kind != KindArray {
			problems = append(problems, fmt.Errorf("entry %s: the site %s has no enum", e.Name, site))
			continue
		}
		for _, v := range list.Elems {
			if v.Kind != KindString {
				problems = append(problems, fmt.Errorf("entry %s: the site %s has an enum value that is not a string", e.Name, site))
				continue
			}
			if !have[v.Text] {
				have[v.Text] = true
				values = append(values, v.Text)
			}
		}
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	return enumConstants(e.Name, values)
}

func (w *walker) checkUnion(m *Manifest, e *Entry) error {
	var problems []error
	for _, v := range e.Variants {
		for _, other := range m.Entries {
			if other.Name == v.Type && other.Kind != "object" {
				problems = append(problems, fmt.Errorf("union %s: the branch type %s has the kind %s, not object", e.Name, v.Type, other.Kind))
			}
		}
	}
	return errors.Join(problems...)
}

func checkDocumentUnion(m *Manifest, e *Entry) error {
	var problems []error
	for _, name := range e.Members {
		for _, other := range m.Entries {
			if other.Name == name && other.Kind != "document" {
				problems = append(problems, fmt.Errorf("document union %s: the member %s has the kind %s, not document", e.Name, name, other.Kind))
			}
		}
	}
	return errors.Join(problems...)
}

// checkPackageNames reports each exported name that the generated package would declare more than once.
func checkPackageNames(m *Model) error {
	declared := map[string][]string{"OSCALRelease": {"the release constant"}}
	for _, t := range m.Types {
		declared[t.Entry.Name] = append(declared[t.Entry.Name], "type "+t.Entry.Name)
		for _, c := range t.Consts {
			declared[c.Name] = append(declared[c.Name], "constant "+c.Name+" of enum "+t.Entry.Name)
		}
	}
	return checkUnique(declared)
}

// resolveType gives the Go type of the schema node at pointer p.
func (w *walker) resolveType(p string) (TypeRef, error) {
	return w.resolveDepth(p, 0)
}

const maxRefDepth = 32

func (w *walker) resolveDepth(p string, depth int) (TypeRef, error) {
	if depth > maxRefDepth {
		return TypeRef{}, fmt.Errorf("more than %d references in a chain at %s", maxRefDepth, p)
	}
	node := w.node(p)
	if node == nil {
		return TypeRef{}, fmt.Errorf("the pointer %s does not resolve in the schema", p)
	}
	if node.Kind != KindObject {
		return TypeRef{}, fmt.Errorf("the place %s is not a schema object", p)
	}

	// A node that is a site of an entry has the type of the entry.
	if e := w.sites[p]; e != nil {
		return TypeRef{Kind: RefNamed, Name: e.Name}, nil
	}

	// An enum is the child of an anyOf or an allOf, next to a datatype.
	for _, combinator := range []string{"anyOf", "allOf"} {
		list := node.Get(combinator)
		if list == nil || list.Kind != KindArray {
			continue
		}
		for i, child := range list.Elems {
			childPointer := fmt.Sprintf("%s/%s/%d", p, combinator, i)
			if e := w.sites[childPointer]; e != nil && e.Kind == "enum" {
				return TypeRef{Kind: RefNamed, Name: e.Name}, nil
			}
			if child.Get("enum") != nil {
				return TypeRef{}, fmt.Errorf("the enum at %s has no entry in the manifest", childPointer)
			}
		}
	}
	if node.Get("enum") != nil {
		return TypeRef{}, fmt.Errorf("the enum at %s has no entry in the manifest", p)
	}

	// A reference leads to a site of an entry, an alias or a datatype.
	if ref := node.Get("$ref"); ref != nil {
		if ref.Kind != KindString || !strings.HasPrefix(ref.Text, "#") {
			return TypeRef{}, fmt.Errorf("the reference at %s is not a local pointer", p)
		}
		return w.resolveDepth(ref.Text, depth+1)
	}

	switch typeOf(node) {
	case "array":
		if node.Get("items") == nil {
			return TypeRef{}, fmt.Errorf("the array at %s has no items", p)
		}
		elem, err := w.resolveDepth(p+"/items", depth+1)
		if err != nil {
			return TypeRef{}, err
		}
		return TypeRef{Kind: RefSlice, Elem: &elem}, nil
	case "string":
		return TypeRef{Kind: RefScalar, Scalar: "string"}, nil
	case "boolean":
		return TypeRef{Kind: RefScalar, Scalar: "bool"}, nil
	case "integer", "number":
		return TypeRef{Kind: RefScalar, Scalar: "json.Number"}, nil
	}

	// A datatype with constraints, for example NonNegativeIntegerDatatype: allOf of a datatype and a constraint.
	if list := node.Get("allOf"); list != nil && list.Kind == KindArray && len(list.Elems) > 0 && node.Get("properties") == nil {
		return w.resolveDepth(p+"/allOf/0", depth+1)
	}

	return TypeRef{}, fmt.Errorf("the schema place %s needs a named type and has no entry in the manifest", p)
}

func typeOf(node *Value) string {
	if t := node.Get("type"); t != nil && t.Kind == KindString && node.Get("properties") == nil && node.Get("anyOf") == nil {
		return t.Text
	}
	return ""
}
