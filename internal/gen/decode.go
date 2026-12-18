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
)

// decodeStruct writes decodeT for an object type or a document type. The function reads a tree that passed the schema
// check, so a member that the type does not know is a defect, and the function panics [JCD-001].
func (e *emitter) decodeStruct(t *Type) error {
	name := t.Entry.Name
	e.use(importJSONTree)
	e.line(fmt.Sprintf("func decode%s(v jsontree.Value) %s {", name, name))
	e.line("\tvar r " + name)
	e.line("\tfor _, m := range readObject(v) {")
	e.line("\t\tswitch m.Key {")
	for _, f := range t.Fields {
		expr, err := e.decodeExpr(f.Type, "m.Value")
		if err != nil {
			return fmt.Errorf("entry %s, property %s: %w", name, f.Key, err)
		}
		ptr, err := e.fieldIsPointer(f)
		if err != nil {
			return fmt.Errorf("entry %s, property %s: %w", name, f.Key, err)
		}
		e.line("\t\tcase " + goString(f.Key) + ":")
		if ptr {
			e.line("\t\t\tx := " + expr)
			e.line("\t\t\tr." + f.GoName + " = &x")
		} else {
			e.line("\t\t\tr." + f.GoName + " = " + expr)
		}
	}
	e.line("\t\tdefault:")
	e.line(fmt.Sprintf("\t\t\tpanic(unknownKey(%s, m.Key))", goString(name)))
	e.line("\t\t}")
	e.line("\t}")
	e.line("\treturn r")
	e.line("}")
	e.line("")
	return nil
}

// fieldIsPointer reports whether the field has a pointer type. It follows the type that fieldType gives to the field.
func (e *emitter) fieldIsPointer(f Field) (bool, error) {
	if f.Required {
		return false, nil
	}
	switch f.Type.Kind {
	case RefSlice:
		return false, nil
	case RefScalar:
		return f.Type.Scalar != "json.Number", nil
	case RefNamed:
		t := e.model.Type(f.Type.Name)
		if t == nil {
			return false, fmt.Errorf("no entry named %s", f.Type.Name)
		}
		switch t.Entry.Kind {
		case "union", "document-union":
			return false, nil
		}
		return true, nil
	}
	return false, fmt.Errorf("unknown type reference")
}

// decodeExpr gives the expression that decodes the node held in the expression node into a value of type ref. The
// value is never a pointer.
func (e *emitter) decodeExpr(ref TypeRef, node string) (string, error) {
	switch ref.Kind {
	case RefScalar:
		switch ref.Scalar {
		case "string":
			return "readString(" + node + ")", nil
		case "bool":
			return "readBool(" + node + ")", nil
		case "json.Number":
			return "readNumber(" + node + ")", nil
		}
		return "", fmt.Errorf("the scalar type %q is not supported", ref.Scalar)
	case RefNamed:
		t := e.model.Type(ref.Name)
		if t == nil {
			return "", fmt.Errorf("no entry named %s", ref.Name)
		}
		switch t.Entry.Kind {
		case "enum":
			return ref.Name + "(readString(" + node + "))", nil
		case "object", "document", "single-or-many", "union", "document-union":
			return fmt.Sprintf("decode%s(%s)", ref.Name, node), nil
		}
		return "", fmt.Errorf("the kind %q of %s is not supported", t.Entry.Kind, ref.Name)
	case RefSlice:
		elem, err := e.elemType(*ref.Elem)
		if err != nil {
			return "", err
		}
		inner, err := e.decodeExpr(*ref.Elem, "v")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("readSlice(%s, func(v jsontree.Value) %s { return %s })", node, elem, inner), nil
	}
	return "", fmt.Errorf("unknown type reference")
}

// decodeUnion writes the decoder of a union. It tests the branches in manifest order and takes the first branch whose
// distinguishing property the object holds. An object that holds none is a value of the first branch [JCD-002].
func (e *emitter) decodeUnion(en *Entry) {
	e.use(importJSONTree)
	e.line(fmt.Sprintf("func decode%s(v jsontree.Value) %s {", en.Name, en.Name))
	e.line("\to := readObject(v)")
	for _, v := range en.Variants {
		e.line(fmt.Sprintf("\tif hasMember(o, %s) {", goString(v.Property)))
		e.line(fmt.Sprintf("\t\tx := decode%s(v)", v.Type))
		e.line("\t\treturn &x")
		e.line("\t}")
	}
	e.line(fmt.Sprintf("\tx := decode%s(v)", en.Variants[0].Type))
	e.line("\treturn &x")
	e.line("}")
	e.line("")
}

// decodeDocumentUnion writes the decoder of the document union. The key of the body selects the wrapper.
func (e *emitter) decodeDocumentUnion(en *Entry) error {
	e.use(importJSONTree)
	e.line(fmt.Sprintf("func decode%s(v jsontree.Value) %s {", en.Name, en.Name))
	e.line("\to := readObject(v)")
	for _, name := range en.Members {
		member := e.model.Type(name)
		if member == nil {
			return fmt.Errorf("entry %s: no entry named %s", en.Name, name)
		}
		e.line(fmt.Sprintf("\tif hasMember(o, %s) {", goString(member.Entry.BodyField)))
		e.line(fmt.Sprintf("\t\tx := decode%s(v)", name))
		e.line("\t\treturn &x")
		e.line("\t}")
	}
	e.line(fmt.Sprintf("\tpanic(%s)", goString("oscal: the decoder of "+en.Name+" found no document type")))
	e.line("}")
	e.line("")
	return nil
}

// decodeSingleOrMany writes the decoder of a single-or-many type. An array is a list, and each other node is one item
// [JCD-002].
func (e *emitter) decodeSingleOrMany(en *Entry) error {
	item := TypeRef{Kind: RefNamed, Name: en.Item}
	elem, err := e.elemType(item)
	if err != nil {
		return fmt.Errorf("entry %s: %w", en.Name, err)
	}
	expr, err := e.decodeExpr(item, "v")
	if err != nil {
		return fmt.Errorf("entry %s: %w", en.Name, err)
	}
	e.use(importJSONTree)
	e.line(fmt.Sprintf("func decode%s(v jsontree.Value) %s {", en.Name, en.Name))
	e.line("\tif _, ok := v.(jsontree.Array); ok {")
	e.line(fmt.Sprintf("\t\treturn %s{Items: readSlice(v, func(v jsontree.Value) %s { return %s })}", en.Name, elem, expr))
	e.line("\t}")
	e.line(fmt.Sprintf("\treturn %s{Items: []%s{%s}, Single: true}", en.Name, elem, expr))
	e.line("}")
	e.line("")
	return nil
}
