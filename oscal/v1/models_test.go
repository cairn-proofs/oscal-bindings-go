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
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/gen"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// generatedFile parses models_gen.go.
func generatedFile(t *testing.T) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "models_gen.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// manifestNames returns the canonical names of the pinned manifest.
func manifestNames(t *testing.T) []string {
	t.Helper()
	src, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	fsys, err := src.Open()
	if err != nil {
		t.Fatal(err)
	}
	in, err := gen.ReadInputs(fsys, specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	root, err := gen.ParseJSON(in.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range root.Get("types").Elems {
		names = append(names, e.Get("name").String())
	}
	sort.Strings(names)
	return names
}

func TestExportedTypesEqualTheManifestNames(t *testing.T) { // MGN-001.02
	var got []string
	for _, decl := range generatedFile(t).Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			if name := spec.(*ast.TypeSpec).Name; name.IsExported() {
				got = append(got, name.Name)
			}
		}
	}
	sort.Strings(got)
	if want := manifestNames(t); !slices.Equal(got, want) {
		t.Errorf("exported types differ from the manifest names: got %d, want %d", len(got), len(want))
	}
}

// TestCollisionNamesExist checks that the package exports both Go names that the manifest gives the colliding
// control-implementation definitions.
//
//spec:proves GEN-005.01
func TestCollisionNamesExist(t *testing.T) { // MGN-001.01
	_ = reflect.TypeFor[ComponentDefinitionControlImplementation]()
	_ = reflect.TypeFor[SspControlImplementation]()
}

func field(t *testing.T, typ reflect.Type, name string) reflect.StructField {
	t.Helper()
	f, ok := typ.FieldByName(name)
	if !ok {
		t.Fatalf("%s has no field %s", typ, name)
	}
	return f
}

func TestPropertyKeyIsTheJSONKey(t *testing.T) { // MGN-002.01
	f := field(t, reflect.TypeFor[BackMatterResourceRlink](), "MediaType")
	if got := f.Tag.Get("json"); got != "media-type,omitempty" {
		t.Errorf("json tag = %q, want media-type,omitempty", got)
	}
}

func TestOptionalStringIsAPointer(t *testing.T) { // MGN-002.02
	f := field(t, reflect.TypeFor[Action](), "Remarks")
	if f.Type != reflect.TypeFor[*string]() {
		t.Errorf("Action.Remarks has type %s, want *string", f.Type)
	}
	if got := field(t, reflect.TypeFor[Action](), "Uuid").Type; got != reflect.TypeFor[string]() {
		t.Errorf("Action.Uuid has type %s, want string", got)
	}
}

func TestDocumentWrapperFields(t *testing.T) { // MGN-002.03
	typ := reflect.TypeFor[CatalogDocument]()
	if typ.NumField() != 2 {
		t.Fatalf("CatalogDocument has %d fields, want 2", typ.NumField())
	}
	if f := field(t, typ, "Schema"); f.Tag.Get("json") != "$schema,omitempty" {
		t.Errorf("Schema tag = %q", f.Tag.Get("json"))
	}
	if f := field(t, typ, "Catalog"); f.Type != reflect.TypeFor[Catalog]() || f.Tag.Get("json") != "catalog" {
		t.Errorf("Catalog field = %s %q", f.Type, f.Tag.Get("json"))
	}
}

func TestClosedEnumConstants(t *testing.T) { // MGN-003.01
	one, many := ParameterSelectionHowManyOne, ParameterSelectionHowManyOneOrMore
	if one != "one" || many != "one-or-more" {
		t.Errorf("constants = %q, %q", one, many)
	}
}

func TestOpenEnumHoldsAnOffListValue(t *testing.T) { // MGN-003.02
	h := Hash{Algorithm: HashAlgorithm("SHA-999")}
	if h.Algorithm != "SHA-999" {
		t.Errorf("Algorithm = %q", h.Algorithm)
	}
	if HashAlgorithmSha3256 != "SHA3-256" {
		t.Errorf("HashAlgorithmSha3256 = %q", HashAlgorithmSha3256)
	}
}

// receivers returns the receiver type names of the methods with the given name in models_gen.go.
func receivers(t *testing.T, method string) []string {
	t.Helper()
	var out []string
	for _, decl := range generatedFile(t).Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != method {
			continue
		}
		star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
		if !ok {
			t.Errorf("method %s has a value receiver", method)
			continue
		}
		out = append(out, star.X.(*ast.Ident).Name)
	}
	sort.Strings(out)
	return out
}

func TestUnionBranchesImplementTheInterface(t *testing.T) { // MGN-004.01
	merge := reflect.TypeFor[Merge]()
	for _, typ := range []reflect.Type{
		reflect.TypeFor[*MergeWithFlat](), reflect.TypeFor[*MergeWithAsIs](), reflect.TypeFor[*MergeWithCustom](),
	} {
		if !typ.Implements(merge) {
			t.Errorf("%s does not implement Merge", typ)
		}
		if typ.Elem().Implements(merge) {
			t.Errorf("%s implements Merge", typ.Elem())
		}
	}
	want := []string{"MergeWithAsIs", "MergeWithCustom", "MergeWithFlat"}
	if got := receivers(t, "isMerge"); !slices.Equal(got, want) {
		t.Errorf("types with isMerge = %v, want %v", got, want)
	}
}

func TestDocumentUnion(t *testing.T) { // MGN-004.02
	doc := reflect.TypeFor[OscalDocument]()
	for _, typ := range []reflect.Type{
		reflect.TypeFor[*AssessmentPlanDocument](), reflect.TypeFor[*AssessmentResultsDocument](),
		reflect.TypeFor[*CatalogDocument](), reflect.TypeFor[*ComponentDefinitionDocument](),
		reflect.TypeFor[*MappingCollectionDocument](), reflect.TypeFor[*PlanOfActionAndMilestonesDocument](),
		reflect.TypeFor[*ProfileDocument](), reflect.TypeFor[*SystemSecurityPlanDocument](),
	} {
		if !typ.Implements(doc) {
			t.Errorf("%s does not implement OscalDocument", typ)
		}
		if typ.Elem().Implements(doc) {
			t.Errorf("%s implements OscalDocument", typ.Elem())
		}
	}
	if got := receivers(t, "isOscalDocument"); len(got) != 8 {
		t.Errorf("types with isOscalDocument = %v, want 8 types", got)
	}
}

func TestSingleOrManyFields(t *testing.T) { // MGN-005.01
	typ := reflect.TypeFor[MappingCollectionMappings]()
	if typ.NumField() != 2 {
		t.Fatalf("%s has %d fields, want 2", typ, typ.NumField())
	}
	if got := field(t, typ, "Items").Type; got != reflect.TypeFor[[]Mapping]() {
		t.Errorf("Items has type %s, want []Mapping", got)
	}
	if got := field(t, typ, "Single").Type; got != reflect.TypeFor[bool]() {
		t.Errorf("Single has type %s, want bool", got)
	}
}

func TestDatetimeIsAString(t *testing.T) { // MGN-006.01
	if got := field(t, reflect.TypeFor[Metadata](), "LastModified").Type; got != reflect.TypeFor[string]() {
		t.Errorf("Metadata.LastModified has type %s, want string", got)
	}
}

func TestIntegerIsAJSONNumber(t *testing.T) { // MGN-006.02
	if got := field(t, reflect.TypeFor[PortRange](), "Start").Type; got != reflect.TypeFor[json.Number]() {
		t.Errorf("PortRange.Start has type %s, want json.Number", got)
	}
}

func TestReleaseIsThePinRelease(t *testing.T) { // MGN-010.01
	if OSCALRelease != specpin.Release() {
		t.Errorf("OSCALRelease = %q, want %q", OSCALRelease, specpin.Release())
	}
}

// The import path of the package ends in the major version of OSCALRelease, so a refresh to a later 1.x release keeps
// the namespace.
//
//spec:proves VER-001.01
func TestNamespaceIsTheOSCALMajorVersion(t *testing.T) {
	major, _, _ := strings.Cut(OSCALRelease, ".")
	if got := reflect.TypeFor[Catalog]().PkgPath(); !strings.HasSuffix(got, "/oscal/v"+major) {
		t.Errorf("the package path is %s, want a path that ends in /oscal/v%s", got, major)
	}
}

func TestCommittedCodeEqualsGeneratorOutput(t *testing.T) { // MGN-009.01
	src, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	fsys, err := src.Open()
	if err != nil {
		t.Fatal(err)
	}
	in, err := gen.ReadInputs(fsys, specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	first, err := gen.Generate(in, specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	second, err := gen.Generate(in, specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Models, second.Models) || !bytes.Equal(first.Accessors, second.Accessors) {
		t.Error("two runs of the generator gave different bytes")
	}
	for _, f := range []struct {
		name string
		want []byte
	}{
		{"models_gen.go", first.Models},
		{"accessors_gen.go", first.Accessors},
	} {
		committed, err := os.ReadFile(f.name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(f.want, committed) {
			t.Errorf("%s is different from the generator output. Run go generate ./oscal/v1", f.name)
		}
	}
}
