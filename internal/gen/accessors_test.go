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
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// parseSource parses generated Go source.
func parseSource(t *testing.T, name string, src []byte) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		t.Fatalf("%s is not valid Go: %v", name, err)
	}
	return file
}

// wantResult gives the result type that the getter of a field must have, from the type expression of the field. It is
// a second statement of the four rules of [MGN-014] that does not use the classification of the generator.
func wantResult(expr ast.Expr, structs map[string]bool) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		if id, ok := star.X.(*ast.Ident); ok && !structs[id.Name] {
			return id.Name // a pointer to a scalar or to an enum
		}
		return types.ExprString(expr) // a pointer to a struct
	}
	if id, ok := expr.(*ast.Ident); ok && structs[id.Name] {
		return "*" + id.Name // a struct
	}
	return types.ExprString(expr)
}

// Each field of each struct type has exactly one getter, and the result type of the getter follows the field type.
func TestEachFieldHasOneGetterWithTheExpectedResult(t *testing.T) { // MGN-013, MGN-014
	model := pinnedModel(t)
	modelsSrc, err := Emit(model)
	if err != nil {
		t.Fatal(err)
	}
	accessorsSrc, err := EmitAccessors(model)
	if err != nil {
		t.Fatal(err)
	}
	models := parseSource(t, "models_gen.go", modelsSrc)
	accessors := parseSource(t, "accessors_gen.go", accessorsSrc)

	structs := map[string]bool{}
	fields := map[string]map[string]ast.Expr{} // struct -> field -> type expression
	for _, decl := range models.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			structs[ts.Name.Name] = true
			fields[ts.Name.Name] = map[string]ast.Expr{}
			for _, f := range st.Fields.List {
				for _, n := range f.Names {
					fields[ts.Name.Name][n.Name] = f.Type
				}
			}
		}
	}

	got := map[string]string{} // "Struct.Field" -> result type
	for _, decl := range accessors.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			continue
		}
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			t.Errorf("accessors_gen.go has a declaration that is not a function: %T", decl)
			continue
		}
		star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
		if !ok {
			t.Errorf("%s has a receiver that is not a pointer", fn.Name.Name)
			continue
		}
		key := star.X.(*ast.Ident).Name + "." + strings.TrimPrefix(fn.Name.Name, getterPrefix)
		if _, dup := got[key]; dup {
			t.Errorf("%s has more than one getter", key)
		}
		if len(fn.Type.Params.List) != 0 || len(fn.Type.Results.List) != 1 {
			t.Errorf("%s: a getter has no parameter and one result", key)
			continue
		}
		got[key] = types.ExprString(fn.Type.Results.List[0].Type)
	}

	var total int
	for typ, fs := range fields {
		for name, expr := range fs {
			total++
			key := typ + "." + name
			result, ok := got[key]
			if !ok {
				t.Errorf("%s has no getter", key)
				continue
			}
			if want := wantResult(expr, structs); result != want {
				t.Errorf("the getter of %s gives %s, want %s", key, result, want)
			}
		}
	}
	if len(got) != total {
		t.Errorf("accessors_gen.go has %d getters for %d fields", len(got), total)
	}
}

func TestNoGetterNameIsAFieldName(t *testing.T) { // MGN-016
	if err := checkGetterNames(pinnedModel(t)); err != nil {
		t.Errorf("the pinned model has a getter with the name of a field: %v", err)
	}
}

func TestGetterNameEqualToFieldStopsTheGenerator(t *testing.T) { // MGN-016.01
	schema, err := ParseJSON([]byte(`{"definitions": {"x": {"type": "object", "properties": {
		"title": {"type": "string"}, "get-title": {"type": "string"}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manifest{Entries: []*Entry{{Name: "X", Kind: "object", Sites: []string{"#/definitions/x"}}}}
	model, err := BuildModel(m, schema, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	src, err := EmitAccessors(model)
	if err == nil {
		t.Fatal("EmitAccessors gave no error for a getter with the name of a field")
	}
	if src != nil {
		t.Errorf("EmitAccessors wrote source with an error: %s", src)
	}
	for _, want := range []string{"GetTitle", "entry X"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error %q does not name %q", err, want)
		}
	}
}
