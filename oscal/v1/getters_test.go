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
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"
)

func TestGetterName(t *testing.T) { // MGN-013.01
	m, ok := reflect.TypeFor[*BackMatterResource]().MethodByName("GetTitle")
	if !ok {
		t.Fatal("*BackMatterResource has no method GetTitle")
	}
	res := &BackMatterResource{Title: new("Policy")}
	if got := m.Func.Call([]reflect.Value{reflect.ValueOf(res)})[0].String(); got != "Policy" {
		t.Errorf("GetTitle = %q, want %q", got, "Policy")
	}
}

func TestGetterChainThroughAbsentObject(t *testing.T) { // MGN-013.02
	c := &Catalog{}
	if got := c.GetBackMatter().GetResources(); got != nil {
		t.Errorf("GetBackMatter().GetResources() = %v, want nil", got)
	}
	var none *Catalog
	if got := none.GetBackMatter().GetResources(); got != nil {
		t.Errorf("the chain from a nil *Catalog gave %v, want nil", got)
	}
}

func TestGetterOfOptionalString(t *testing.T) { // MGN-014.01
	if got := (&Property{}).GetRemarks(); got != "" {
		t.Errorf("GetRemarks of a nil field = %q, want the empty string", got)
	}
	if got := (&Property{Remarks: new("")}).GetRemarks(); got != "" {
		t.Errorf("GetRemarks of an empty value = %q, want the empty string", got)
	}
	if got := (&Property{Remarks: new("r")}).GetRemarks(); got != "r" {
		t.Errorf("GetRemarks = %q, want %q", got, "r")
	}
}

func TestGetterOfOptionalEnum(t *testing.T) { // MGN-014.02
	l := &Link{Rel: new(LinkRel("other"))}
	if got := l.GetRel(); got != LinkRel("other") {
		t.Errorf("GetRel = %q, want %q", got, "other")
	}
	if got := (&Link{}).GetRel(); got != "" {
		t.Errorf("GetRel of a nil field = %q, want the empty string", got)
	}
}

func TestGetterOfRequiredObjectIsTheAddress(t *testing.T) { // MGN-014.03
	c := &Catalog{}
	if c.GetMetadata() != &c.Metadata {
		t.Error("GetMetadata is not the address of the field Metadata")
	}
	c.GetMetadata().Title = "changed"
	if c.Metadata.Title != "changed" {
		t.Error("a change through the result of GetMetadata did not change the catalog")
	}
}

func TestGetterOfOptionalObjectIsTheField(t *testing.T) { // MGN-014.04
	c := &Catalog{}
	if c.GetBackMatter() != nil {
		t.Error("GetBackMatter of a nil field is not nil")
	}
	c.BackMatter = &BackMatter{}
	if c.GetBackMatter() != c.BackMatter {
		t.Error("GetBackMatter is not the value of the field BackMatter")
	}
}

func TestGetterOfSliceUnionAndNumber(t *testing.T) { // MGN-014.05
	c := &Catalog{Controls: []Control{{Id: "a"}}}
	if got := c.GetControls(); len(got) != 1 || got[0].Id != "a" {
		t.Errorf("GetControls = %v, want the slice of the field", got)
	}
	merge := &MergeWithAsIs{}
	if got := (&Profile{Merge: merge}).GetMerge(); got != Merge(merge) {
		t.Errorf("GetMerge = %v, want the value of the field", got)
	}
	if got := (&Profile{}).GetMerge(); got != nil {
		t.Errorf("GetMerge of a nil field = %v, want nil", got)
	}
	if got := (&PortRange{Start: "80"}).GetStart(); got != "80" {
		t.Errorf("GetStart = %q, want %q", got, "80")
	}
}

func TestGetterOfRequiredEnum(t *testing.T) {
	if got := (&Hash{Algorithm: HashAlgorithmSha512}).GetAlgorithm(); got != HashAlgorithmSha512 {
		t.Errorf("GetAlgorithm = %q, want %q", got, HashAlgorithmSha512)
	}
	var none *Hash
	if got := none.GetAlgorithm(); got != "" {
		t.Errorf("GetAlgorithm of a nil *Hash = %q, want the empty string", got)
	}
}

func TestGetterChainThroughSingleOrMany(t *testing.T) {
	mc := &MappingCollection{Mappings: MappingCollectionMappings{Items: []Mapping{{Uuid: "u"}}, Single: true}}
	items := mc.GetMappings().GetItems()
	if len(items) != 1 || items[0].Uuid != "u" {
		t.Errorf("GetMappings().GetItems() = %v, want the one mapping", items)
	}
	if !mc.GetMappings().GetSingle() {
		t.Error("GetSingle is false, want true")
	}
	var none *MappingCollection
	if none.GetMappings().GetItems() != nil || none.GetMappings().GetSingle() {
		t.Error("the chain from a nil *MappingCollection did not give the zero values")
	}
}

// TestGetterDocCommentTellsAbsentFromEmpty reads accessors_gen.go and checks the doc comment of each getter of a field
// that is a pointer to a scalar or to an enum.
func TestGetterDocCommentTellsAbsentFromEmpty(t *testing.T) { // MGN-015.01
	models := generatedFile(t)
	structs := map[string]map[string]ast.Expr{} // struct -> field -> type expression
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
			fields := map[string]ast.Expr{}
			for _, f := range st.Fields.List {
				for _, n := range f.Names {
					fields[n.Name] = f.Type
				}
			}
			structs[ts.Name.Name] = fields
		}
	}
	acc, err := parser.ParseFile(token.NewFileSet(), "accessors_gen.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var checked int
	for _, decl := range acc.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || !strings.HasPrefix(fn.Name.Name, "Get") {
			continue
		}
		typ := fn.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident).Name
		field := strings.TrimPrefix(fn.Name.Name, "Get")
		star, ok := structs[typ][field].(*ast.StarExpr)
		if !ok {
			continue
		}
		id, ok := star.X.(*ast.Ident)
		if !ok {
			continue
		}
		if _, isStruct := structs[id.Name]; isStruct {
			continue // a pointer to an object
		}
		checked++
		doc := ""
		if fn.Doc != nil {
			doc = fn.Doc.Text()
		}
		if !strings.Contains(doc, "when "+field+" is nil") ||
			!strings.Contains(doc, "for an absent value and for") ||
			!strings.Contains(doc, "Read "+field+" to tell them apart.") {
			t.Errorf("%s.%s has this doc comment: %q", typ, fn.Name.Name, doc)
		}
	}
	if checked == 0 {
		t.Error("the test found no getter of an optional scalar or enum")
	}
}
