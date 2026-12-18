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
	"fmt"
	"strings"
)

// codec writes the encoder and the decoder of a type, and its JSON methods. The functions use the runtime in
// oscal/v1/codec.go. The requirements are the capability json-codec.
func (e *emitter) codec(t *Type) error {
	en := t.Entry
	switch en.Kind {
	case "object", "document":
		if err := e.encodeStruct(t); err != nil {
			return err
		}
		if err := e.decodeStruct(t); err != nil {
			return err
		}
		e.marshalJSON(en.Name)
		if en.Kind == "document" {
			e.unmarshalJSON(en)
		}
	case "union":
		e.decodeUnion(en)
		names := make([]string, len(en.Variants))
		for i, v := range en.Variants {
			names[i] = v.Type
		}
		e.encodeUnion(en.Name, names)
	case "document-union":
		if err := e.decodeDocumentUnion(en); err != nil {
			return err
		}
		e.encodeUnion(en.Name, en.Members)
	case "single-or-many":
		if err := e.decodeSingleOrMany(en); err != nil {
			return err
		}
		if err := e.encodeSingleOrMany(en); err != nil {
			return err
		}
		e.marshalJSON(en.Name)
	}
	return nil
}

// marshalJSON writes MarshalJSON with a value receiver, so that the method is in the method set of the value and of the
// pointer [JCD-007]. It returns the compact form.
func (e *emitter) marshalJSON(name string) {
	e.line(fmt.Sprintf("func (v %s) MarshalJSON() ([]byte, error) {", name))
	e.line(fmt.Sprintf("\treturn render(false, func(e *encoder) { encode%s(e, &v) })", name))
	e.line("}")
	e.line("")
}

// unmarshalJSON writes UnmarshalJSON of a document wrapper. The method runs the parse path on its input. For a document
// of another type it reports the document-type mismatch error of documentTypeMismatch, and the message names the body
// key of the receiver [JCD-006]. Only the document wrappers have this method, because the parse path is defined for a
// document: the root key selects the schema, and no element has a schema check yet.
func (e *emitter) unmarshalJSON(en *Entry) {
	e.line(fmt.Sprintf("func (v *%s) UnmarshalJSON(data []byte) error {", en.Name))
	e.line("	doc, err := parseDocument(data)")
	e.line("	if err != nil {")
	e.line("		return err")
	e.line("	}")
	e.line(fmt.Sprintf("	d, ok := doc.(*%s)", en.Name))
	e.line("	if !ok {")
	e.line(fmt.Sprintf("		return documentTypeMismatch(doc, %s)", goString(en.BodyField)))
	e.line("	}")
	e.line("	*v = *d")
	e.line("	return nil")
	e.line("}")
	e.line("")
}

// encodeStruct writes encodeT for an object type or a document type. Each field has the write rule of its position in
// the model [JCD-003]: a required field is always written, and an optional field is written when it has a value.
func (e *emitter) encodeStruct(t *Type) error {
	name := t.Entry.Name
	e.line(fmt.Sprintf("func encode%s(e *encoder, v *%s) {", name, name))
	e.line("\tif e.err != nil {")
	e.line("\t\treturn")
	e.line("\t}")
	e.line("\te.openObject()")
	for _, f := range t.Fields {
		present, value, err := e.fieldWrite(f)
		if err != nil {
			return fmt.Errorf("entry %s, property %s: %w", name, f.Key, err)
		}
		stmt, err := e.encodeStmt(f.Type, value)
		if err != nil {
			return fmt.Errorf("entry %s, property %s: %w", name, f.Key, err)
		}
		if present == "" {
			e.line("\te.key(" + goString(f.Key) + ")")
			e.line("\t" + stmt)
			continue
		}
		e.line("\tif " + present + " {")
		e.line("\t\te.key(" + goString(f.Key) + ")")
		e.line("\t\t" + stmt)
		e.line("\t}")
	}
	e.line("\te.closeObject()")
	e.line("}")
	e.line("")
	return nil
}

// fieldWrite gives the condition under which the field is written, and the expression of its value. The condition is
// empty for a field that is always written. The rules follow the type that fieldType gives to the field [MGN-002].
func (e *emitter) fieldWrite(f Field) (present, value string, err error) {
	x := "v." + f.GoName
	switch f.Type.Kind {
	case RefSlice:
		if f.Required {
			return "", x, nil
		}
		return "len(" + x + ") > 0", x, nil
	case RefScalar:
		if f.Required {
			return "", x, nil
		}
		if f.Type.Scalar == "json.Number" {
			return x + ` != ""`, x, nil
		}
		return x + " != nil", "*" + x, nil
	case RefNamed:
		t := e.model.Type(f.Type.Name)
		if t == nil {
			return "", "", fmt.Errorf("no entry named %s", f.Type.Name)
		}
		switch t.Entry.Kind {
		case "union", "document-union":
			// The field is an interface. A nil value of a required field is an error of the union encoder [JCD-005].
			if f.Required {
				return "", x, nil
			}
			return x + " != nil", x, nil
		}
		if f.Required {
			return "", x, nil
		}
		return x + " != nil", "*" + x, nil
	}
	return "", "", fmt.Errorf("unknown type reference")
}

// addr gives the address of the value that the expression x names. The expression is addressable.
func addr(x string) string {
	if rest, ok := strings.CutPrefix(x, "*"); ok {
		return rest
	}
	return "&" + x
}

// encodeStmt gives the statement that writes the value of type ref held in the addressable expression x.
func (e *emitter) encodeStmt(ref TypeRef, x string) (string, error) {
	switch ref.Kind {
	case RefScalar:
		switch ref.Scalar {
		case "string":
			return "e.str(" + x + ")", nil
		case "bool":
			return "e.boolean(" + x + ")", nil
		case "json.Number":
			return "e.num(string(" + x + "))", nil
		}
		return "", fmt.Errorf("the scalar type %q is not supported", ref.Scalar)
	case RefNamed:
		t := e.model.Type(ref.Name)
		if t == nil {
			return "", fmt.Errorf("no entry named %s", ref.Name)
		}
		switch t.Entry.Kind {
		case "enum":
			return "e.str(string(" + x + "))", nil
		case "object", "document", "single-or-many":
			return fmt.Sprintf("encode%s(e, %s)", ref.Name, addr(x)), nil
		case "union", "document-union":
			return fmt.Sprintf("encode%s(e, %s)", ref.Name, x), nil
		}
		return "", fmt.Errorf("the kind %q of %s is not supported", t.Entry.Kind, ref.Name)
	case RefSlice:
		elem, err := e.elemType(*ref.Elem)
		if err != nil {
			return "", err
		}
		inner, err := e.encodeStmt(*ref.Elem, "*x")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("encodeSlice(e, %s, func(e *encoder, x *%s) { %s })", x, elem, inner), nil
	}
	return "", fmt.Errorf("unknown type reference")
}

// encodeUnion writes the encoder of a union or of the document union. A nil value, and a type that is not a branch,
// is an error of the encoder [JCD-005].
func (e *emitter) encodeUnion(name string, branches []string) {
	e.line(fmt.Sprintf("func encode%s(e *encoder, v %s) {", name, name))
	e.line("\tswitch x := v.(type) {")
	for _, b := range branches {
		e.line("\tcase *" + b + ":")
		e.line("\t\tif x == nil {")
		e.line(fmt.Sprintf("\t\t\te.badUnion(%s, nil)", goString(name)))
		e.line("\t\t\treturn")
		e.line("\t\t}")
		e.line(fmt.Sprintf("\t\tencode%s(e, x)", b))
	}
	e.line("\tdefault:")
	e.line(fmt.Sprintf("\t\te.badUnion(%s, v)", goString(name)))
	e.line("\t}")
	e.line("}")
	e.line("")
}

// encodeSingleOrMany writes the encoder of a single-or-many type. It writes one item when Single is true, and a list
// otherwise [JCD-003].
func (e *emitter) encodeSingleOrMany(en *Entry) error {
	item := TypeRef{Kind: RefNamed, Name: en.Item}
	elem, err := e.elemType(item)
	if err != nil {
		return fmt.Errorf("entry %s: %w", en.Name, err)
	}
	one, err := e.encodeStmt(item, "v.Items[0]")
	if err != nil {
		return fmt.Errorf("entry %s: %w", en.Name, err)
	}
	many, err := e.encodeStmt(item, "*x")
	if err != nil {
		return fmt.Errorf("entry %s: %w", en.Name, err)
	}
	e.line(fmt.Sprintf("func encode%s(e *encoder, v *%s) {", en.Name, en.Name))
	e.line("\tif e.err != nil {")
	e.line("\t\treturn")
	e.line("\t}")
	e.line("\tif v.Single {")
	e.line("\t\tif len(v.Items) != 1 {")
	e.line(fmt.Sprintf("\t\t\te.failf(\"%s records one item and holds %%d items\", len(v.Items))", en.Name))
	e.line("\t\t\treturn")
	e.line("\t\t}")
	e.line("\t\t" + one)
	e.line("\t\treturn")
	e.line("\t}")
	e.line(fmt.Sprintf("\tencodeSlice(e, v.Items, func(e *encoder, x *%s) { %s })", elem, many))
	e.line("}")
	e.line("")
	return nil
}
