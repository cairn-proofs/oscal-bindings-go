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
	"go/format"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/headers"
)

// getterPrefix starts the name of each getter.
const getterPrefix = "Get"

// EmitAccessors writes the Go source of accessors_gen.go: the getter of each field of each struct type ([MGN-013]). It
// stops, and writes nothing, when the name of a getter equals the name of a field of its type ([MGN-016]).
func EmitAccessors(model *Model) ([]byte, error) {
	if err := checkGetterNames(model); err != nil {
		return nil, err
	}
	e := &emitter{model: model}
	// The empty line after the license header keeps the header from becoming a doc comment.
	e.buf.WriteString(headers.Render(headers.Slash))
	e.line("")
	e.line(Header)
	e.line("")
	e.line("package " + PackageName)
	e.line("")
	body := &emitter{model: model}
	for _, t := range model.Types {
		var err error
		switch t.Entry.Kind {
		case "object", "document":
			err = body.getters(t)
		case "single-or-many":
			err = body.singleOrManyGetters(t)
		}
		if err != nil {
			return nil, err
		}
	}
	e.imports(body.used)
	e.buf.Write(body.buf.Bytes())
	src, err := format.Source(e.buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated code: %w", err)
	}
	return src, nil
}

// checkGetterNames reports each getter whose name equals the name of a field of its type ([MGN-016]). Two getters of one
// type cannot have one name, because [MGN-011] stops on two fields with one name.
func checkGetterNames(model *Model) error {
	var problems []error
	for _, t := range model.Types {
		fields := map[string]string{} // Go name -> property key
		for _, f := range t.Fields {
			fields[f.GoName] = f.Key
		}
		for _, f := range t.Fields {
			name := getterPrefix + f.GoName
			if key, clash := fields[name]; clash {
				problems = append(problems, fmt.Errorf(
					"entry %s: the getter %s of the property %q has the name of the field of the property %q",
					t.Entry.Name, name, f.Key, key))
			}
		}
	}
	return errors.Join(problems...)
}

// getterKind is the result rule of a getter. The rules are the four of [MGN-014].
type getterKind int

const (
	getValue   getterKind = iota // the field is a value that has no better zero value: return the field
	getDeref                     // a pointer to a scalar or an enum: return the value, or its zero value when nil
	getPointer                   // a pointer to a struct: return the pointer
	getAddress                   // a struct: return the address of the field
)

// getter describes one getter of a struct type.
type getter struct {
	typ     string     // the name of the receiver type
	field   string     // the Go name of the field
	kind    getterKind // the result rule
	result  string     // the Go type of the result
	zero    string     // the Go zero value of the result type, as source text
	scalar  bool       // the result is a scalar or an enum that the field holds by pointer
	zeroDoc string     // the zero value as the doc comment names it
}

// getterOf classifies a field with the same switch on the type reference, the kind of the entry and the flag Required
// that fieldType and fieldWrite use ([MGN-014]).
func (e *emitter) getterOf(typeName string, f Field) (getter, error) {
	g := getter{typ: typeName, field: f.GoName}
	ft, err := e.fieldType(f)
	if err != nil {
		return g, fmt.Errorf("entry %s, property %s: %w", typeName, f.Key, err)
	}
	g.kind, g.result = getValue, ft
	switch f.Type.Kind {
	case RefSlice:
		// A slice has a nil zero value, so the getter returns the field.
	case RefScalar:
		if strings.HasPrefix(ft, "*") {
			g.kind, g.result, g.scalar = getDeref, ft[1:], true
		}
	case RefNamed:
		t := e.model.Type(f.Type.Name)
		switch t.Entry.Kind {
		case "enum":
			if strings.HasPrefix(ft, "*") {
				g.kind, g.result, g.scalar = getDeref, ft[1:], true
			}
		case "object", "document", "single-or-many":
			if f.Required {
				g.kind, g.result = getAddress, "*"+ft
			} else {
				g.kind = getPointer
			}
		}
	}
	g.zero, g.zeroDoc = e.zeroValue(f, g)
	return g, nil
}

// zeroValue gives the zero value of the result type of a getter, as source text and as the doc comment names it.
func (e *emitter) zeroValue(f Field, g getter) (src, doc string) {
	switch {
	case g.kind == getPointer || g.kind == getAddress, f.Type.Kind == RefSlice:
		return "nil", "nil"
	case f.Type.Kind == RefScalar && f.Type.Scalar == "bool":
		return "false", "false"
	case f.Type.Kind == RefScalar:
		return `""`, `""`
	}
	// A named type: an enum is a string. A union and a document union are interfaces.
	if e.model.Type(f.Type.Name).Entry.Kind == "enum" {
		return `""`, `""`
	}
	return "nil", "nil"
}

// getters writes the getter of each field of a struct type.
func (e *emitter) getters(t *Type) error {
	var problems []error
	for _, f := range t.Fields {
		g, err := e.getterOf(t.Entry.Name, f)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		e.getter(g)
	}
	return errors.Join(problems...)
}

// getter writes one getter. The receiver is named x and may be nil ([MGN-013]).
func (e *emitter) getter(g getter) {
	name := getterPrefix + g.field
	switch g.kind {
	case getDeref:
		e.line(fmt.Sprintf("// %s returns the value of %s, or %s when %s is nil or x is nil.", name, g.field, g.zeroDoc, g.field))
		if g.zeroDoc == "false" {
			e.line(fmt.Sprintf("// It returns false for an absent value and for a false value. Read %s to tell them apart.", g.field))
		} else {
			e.line(fmt.Sprintf("// It returns %s for an absent value and for an empty value. Read %s to tell them apart.", g.zeroDoc, g.field))
		}
	case getAddress:
		e.line(fmt.Sprintf("// %s returns a pointer to %s, or nil when x is nil.", name, g.field))
	default:
		e.line(fmt.Sprintf("// %s returns the value of %s, or %s when x is nil.", name, g.field, g.zeroDoc))
	}
	e.line(fmt.Sprintf("func (x *%s) %s() %s {", g.typ, name, g.result))
	e.line("	if x == nil {")
	e.line("		return " + g.zero)
	e.line("	}")
	switch g.kind {
	case getDeref:
		e.line("	if x." + g.field + " == nil {")
		e.line("		return " + g.zero)
		e.line("	}")
		e.line("	return *x." + g.field)
	case getAddress:
		e.line("	return &x." + g.field)
	default:
		e.line("	return x." + g.field)
	}
	e.line("}")
	e.line("")
}

// singleOrManyGetters writes GetItems and GetSingle of a single-or-many type, which have fixed fields. Without them a
// chain of getters stops at a single-or-many field ([MGN-013]).
func (e *emitter) singleOrManyGetters(t *Type) error {
	item, err := e.elemType(TypeRef{Kind: RefNamed, Name: t.Entry.Item})
	if err != nil {
		return err
	}
	e.getter(getter{typ: t.Entry.Name, field: "Items", kind: getValue, result: "[]" + item, zero: "nil", zeroDoc: "nil"})
	e.getter(getter{typ: t.Entry.Name, field: "Single", kind: getValue, result: "bool", zero: "false", zeroDoc: "false"})
	return nil
}
