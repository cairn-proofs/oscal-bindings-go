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
	"slices"
	"strconv"
	"testing"
)

func TestEnumValueWithQuoteAndBackslash(t *testing.T) { // MGN-008.01
	value := `a"b\c` + "\n"
	schema, err := ParseJSON([]byte(`{"definitions": {"x": {"enum": ["plain", ` + strconv.Quote(value) + `]}}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manifest{Entries: []*Entry{{Name: "Thing", Kind: "enum", Sites: []string{"#/definitions/x"}}}}
	model, err := BuildModel(m, schema, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	src, err := Emit(model)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "generated.go", src, 0)
	if err != nil {
		t.Fatalf("the generated code is not valid Go: %v\n%s", err, src)
	}
	got := map[string]string{}
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok && len(spec.Names) == 1 && len(spec.Values) == 1 {
			if lit, ok := spec.Values[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				got[spec.Names[0].Name] = s
			}
		}
		return true
	})
	// The name of the constant comes from the words of the value, never from the value text.
	if got["ThingPlain"] != "plain" || got["ThingABC"] != value {
		t.Errorf("constants = %q, want ThingABC to equal %q", got, value)
	}
}

func TestStructTagWithUnusualKeyIsValid(t *testing.T) { // MGN-008
	schema, err := ParseJSON([]byte(`{"definitions": {"x": {"type": "object", "properties": {
		"a\"b` + "`" + `c": {"type": "string"}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manifest{Entries: []*Entry{{Name: "X", Kind: "object", Sites: []string{"#/definitions/x"}}}}
	model, err := BuildModel(m, schema, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	src, err := Emit(model)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", src, 0); err != nil {
		t.Fatalf("the generated code is not valid Go: %v\n%s", err, src)
	}
}

// The generator writes the body field of a document as a Go string literal that unquotes to the field, and writes a
// value with a quote and a backslash as an escaped literal.
//
//spec:proves GEN-002.01
func TestBodyFieldIsAnEscapedStringLiteral(t *testing.T) {
	src, err := Emit(pinnedModel(t))
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "generated.go", src, 0)
	if err != nil {
		t.Fatalf("the generated code is not valid Go: %v", err)
	}
	var literals []string
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		if fn, ok := call.Fun.(*ast.Ident); !ok || fn.Name != "hasMember" {
			return true
		}
		if lit, ok := call.Args[1].(*ast.BasicLit); ok && lit.Kind == token.STRING {
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			literals = append(literals, s)
		}
		return true
	})
	if !slices.Contains(literals, "system-security-plan") {
		t.Errorf("the generated code has no string literal for the body field system-security-plan in %q", literals)
	}
	value := `a"b\c`
	if got, err := strconv.Unquote(goString(value)); err != nil || got != value {
		t.Errorf("goString(%q) = %s, which unquotes to %q, %v", value, goString(value), got, err)
	}
}
