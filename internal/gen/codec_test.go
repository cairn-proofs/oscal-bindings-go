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
	"sort"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// pinnedModelAndSource builds the model of the pinned archive and gives the generated source.
func pinnedModelAndSource(t *testing.T) (*Model, *ast.File) {
	t.Helper()
	in := pinnedInputs(t)
	manifest, err := CheckManifest(in, specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	schema, err := ParseJSON(in.Schema)
	if err != nil {
		t.Fatal(err)
	}
	model, err := BuildModel(manifest, schema, specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	src, err := Emit(model)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "generated.go", src, 0)
	if err != nil {
		t.Fatalf("the generated code is not valid Go: %v", err)
	}
	return model, file
}

// methodReceivers returns the sorted names of the types that have a method with the given name.
func methodReceivers(file *ast.File, method string) []string {
	var names []string
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != method {
			continue
		}
		expr := fn.Recv.List[0].Type
		if star, ok := expr.(*ast.StarExpr); ok {
			expr = star.X
		}
		names = append(names, expr.(*ast.Ident).Name)
	}
	sort.Strings(names)
	return names
}

func TestEachStructAndSingleOrManyHasMarshalJSON(t *testing.T) { // JCD-007
	model, file := pinnedModelAndSource(t)
	var want []string
	for _, ty := range model.Types {
		switch ty.Entry.Kind {
		case "object", "document", "single-or-many":
			want = append(want, ty.Entry.Name)
		}
	}
	sort.Strings(want)
	if got := methodReceivers(file, "MarshalJSON"); !slices.Equal(got, want) {
		t.Errorf("MarshalJSON receivers differ from the struct types:\n got %d: %v\nwant %d: %v", len(got), got, len(want), want)
	}
}

func TestMarshalJSONHasAValueReceiver(t *testing.T) { // JCD-007
	_, file := pinnedModelAndSource(t)
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "MarshalJSON" {
			continue
		}
		if _, star := fn.Recv.List[0].Type.(*ast.StarExpr); star {
			t.Errorf("MarshalJSON of %v has a pointer receiver", fn.Recv.List[0].Type)
		}
	}
}

func TestEachObjectHasAnEncoder(t *testing.T) { // JCD-003
	model, file := pinnedModelAndSource(t)
	have := map[string]bool{}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil {
			have[fn.Name.Name] = true
		}
	}
	for _, ty := range model.Types {
		switch ty.Entry.Kind {
		case "object", "document", "union", "document-union", "single-or-many":
			if !have["encode"+ty.Entry.Name] {
				t.Errorf("no encoder for %s", ty.Entry.Name)
			}
		case "enum":
			if have["encode"+ty.Entry.Name] {
				t.Errorf("the enum %s has an encoder", ty.Entry.Name)
			}
		}
	}
}

// TestUnionBranchesDifferOnlyInTheDistinguishingProperty checks the premise of design decision 3 of the change
// generate-json-codec. An object that holds no distinguishing property decodes as the first branch and loses no member
// only when the branches of a union have the same fields, except for their own distinguishing property. A pin move that
// adds a branch with another field fails this test and names the union.
func TestUnionBranchesDifferOnlyInTheDistinguishingProperty(t *testing.T) { // JCD-002
	model, _ := pinnedModelAndSource(t)
	unions := 0
	for _, ty := range model.Types {
		if ty.Entry.Kind != "union" {
			continue
		}
		unions++
		var base []string
		for i, v := range ty.Entry.Variants {
			branch := model.Type(v.Type)
			if branch == nil {
				t.Fatalf("union %s: no entry named %s", ty.Entry.Name, v.Type)
			}
			var keys []string
			for _, f := range branch.Fields {
				if f.Key != v.Property {
					keys = append(keys, f.Key)
				}
			}
			sort.Strings(keys)
			if i == 0 {
				base = keys
				continue
			}
			if !slices.Equal(base, keys) {
				t.Errorf("union %s: the branch %s has the fields %v and the branch %s has the fields %v, apart from the distinguishing property",
					ty.Entry.Name, ty.Entry.Variants[0].Type, base, v.Type, keys)
			}
		}
	}
	if unions == 0 {
		t.Fatal("the manifest has no union")
	}
}

func TestExactlyTheDocumentWrappersHaveUnmarshalJSON(t *testing.T) { // JCD-006
	model, file := pinnedModelAndSource(t)
	var want []string
	for _, ty := range model.Types {
		if ty.Entry.Kind == "document" {
			want = append(want, ty.Entry.Name)
		}
	}
	sort.Strings(want)
	if len(want) != 8 {
		t.Fatalf("the manifest has %d document wrappers, the design expects 8", len(want))
	}
	got := methodReceivers(file, "UnmarshalJSON")
	if !slices.Equal(got, want) {
		t.Errorf("UnmarshalJSON receivers differ from the document wrappers:\n got %v\nwant %v", got, want)
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "UnmarshalJSON" {
			continue
		}
		if _, star := fn.Recv.List[0].Type.(*ast.StarExpr); !star {
			t.Errorf("UnmarshalJSON of %v has a value receiver", fn.Recv.List[0].Type)
		}
	}
}
