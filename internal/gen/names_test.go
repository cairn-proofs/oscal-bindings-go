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
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

func TestGoName(t *testing.T) { // MGN-011.01, MGN-011.02
	cases := map[string]string{
		"party-uuids": "PartyUuids",
		"media-type":  "MediaType",
		"SHA3-256":    "Sha3256",
		"$schema":     "Schema",
		"a-b":         "AB",
		"a_b":         "AB",
		"SHA-512/256": "Sha512256",
	}
	for in, want := range cases {
		got, err := GoName(in)
		if err != nil || got != want {
			t.Errorf("GoName(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
}

func TestGoNameRejectsEmptyName(t *testing.T) { // MGN-011
	for _, in := range []string{"", "-", "$_"} {
		if got, err := GoName(in); err == nil {
			t.Errorf("GoName(%q) = %q, want an error", in, got)
		}
	}
}

func TestFieldNameRejectsLeadingDigit(t *testing.T) {
	if _, err := fieldName("3d"); err == nil {
		t.Error("fieldName(3d) succeeded, want an error")
	}
}

func TestTwoValuesWithOneGoName(t *testing.T) { // MGN-011.03
	_, err := enumConstants("Thing", []string{"a-b", "a_b"})
	if err == nil {
		t.Fatal("enumConstants succeeded, want an error")
	}
	for _, want := range []string{`"a-b"`, `"a_b"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %s:\n%v", want, err)
		}
	}
}

func TestEnumConstantNames(t *testing.T) { // MGN-011.02, MGN-003
	consts, err := enumConstants("HashAlgorithm", []string{"SHA3-256"})
	if err != nil || len(consts) != 1 || consts[0].Name != "HashAlgorithmSha3256" || consts[0].Value != "SHA3-256" {
		t.Errorf("enumConstants = %+v, %v", consts, err)
	}
}

func TestEqualFieldNamesInOneStructStopTheGenerator(t *testing.T) { // MGN-011
	schema, err := ParseJSON([]byte(`{"definitions": {"x": {"type": "object", "properties": {
		"media-type": {"type": "string"}, "media_type": {"type": "string"}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manifest{Entries: []*Entry{{Name: "X", Kind: "object", Sites: []string{"#/definitions/x"}}}}
	_, err = BuildModel(m, schema, "1.2.3")
	if err == nil || !strings.Contains(err.Error(), "have the same Go name MediaType") {
		t.Fatalf("BuildModel = %v, want the error for equal field names", err)
	}
}

func TestEqualExportedNamesInThePackageStopTheGenerator(t *testing.T) { // MGN-011
	err := checkUnique(map[string][]string{"FooBar": {"type FooBar", "constant FooBar of enum Foo"}, "Ok": {"type Ok"}})
	if err == nil || !strings.Contains(err.Error(), "FooBar") || strings.Contains(err.Error(), "Ok") {
		t.Fatalf("checkUnique = %v", err)
	}
}

// The generator takes the name of each type from the manifest. A name that no naming rule gives for its schema place
// still becomes the name of the generated type, and the name that the rules of the generator would give does not.
//
//spec:proves GEN-005.02
func TestTypeNamesComeFromTheManifest(t *testing.T) {
	const renamed = "ManifestChosenName"
	in := editManifest(t, pinnedInputs(t), func(m map[string]any) {
		entryNamed(t, m, "Action")["name"] = renamed
	})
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
	if model.Type(renamed) == nil {
		t.Errorf("the model has no type %s", renamed)
	}
	if model.Type("Action") != nil {
		t.Error("the model has the type Action, which the manifest does not name")
	}
	src, err := Emit(model)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "type "+renamed+" struct") {
		t.Errorf("the generated code does not declare the type %s", renamed)
	}
}
