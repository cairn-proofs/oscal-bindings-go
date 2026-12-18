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

func pinnedModel(t *testing.T) *Model {
	t.Helper()
	in := pinnedInputs(t)
	m, err := CheckManifest(in, specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	schema, err := ParseJSON(in.Schema)
	if err != nil {
		t.Fatal(err)
	}
	model, err := BuildModel(m, schema, specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	return model
}

func TestPinnedModelBuilds(t *testing.T) {
	model := pinnedModel(t)
	if len(model.Types) != 244 {
		t.Errorf("types = %d, want 244", len(model.Types))
	}
}

func fieldOf(t *testing.T, model *Model, typeName, key string) Field {
	t.Helper()
	typ := model.Type(typeName)
	if typ == nil {
		t.Fatalf("no type %s", typeName)
	}
	for _, f := range typ.Fields {
		if f.Key == key {
			return f
		}
	}
	t.Fatalf("type %s has no property %s", typeName, key)
	return Field{}
}

func TestPinnedModelHas175EnumConstants(t *testing.T) { // design decision 6
	n := 0
	for _, typ := range pinnedModel(t).Types {
		n += len(typ.Consts)
	}
	if n != 175 {
		t.Errorf("enum constants = %d, want 175", n)
	}
}

func TestNonNegativeIntegerIsNotAnEnum(t *testing.T) { // MGN-012.02
	model := pinnedModel(t)
	// PortRange.start is a NonNegativeIntegerDatatype.
	f := fieldOf(t, model, "PortRange", "start")
	if f.Type.Kind != RefScalar || f.Type.Scalar != "json.Number" {
		t.Errorf("PortRange.start = %+v, want the scalar json.Number", f.Type)
	}
}

func TestUnresolvedPointersAreReportedTogether(t *testing.T) { // MGN-012.02
	in := editManifest(t, pinnedInputs(t), func(m map[string]any) {
		entryNamed(t, m, "Action")["sites"] = []any{"#/definitions/no-such-one"}
		entryNamed(t, m, "Activity")["sites"] = []any{"#/definitions/no-such-two"}
	})
	err := buildFrom(t, in)
	if err == nil {
		t.Fatal("BuildModel succeeded, want an error")
	}
	for _, want := range []string{"#/definitions/no-such-one", "#/definitions/no-such-two"} {
		if !contains(err, want) {
			t.Errorf("error does not name %s:\n%v", want, err)
		}
	}
}

func TestSchemaPlaceWithoutEntryStopsTheGenerator(t *testing.T) { // MGN-012
	in := editManifest(t, pinnedInputs(t), func(m map[string]any) {
		var kept []any
		for _, e := range entries(m) {
			if e["name"] != "Action" {
				kept = append(kept, e)
			}
		}
		m["types"] = kept
	})
	err := buildFrom(t, in)
	if err == nil {
		t.Fatal("BuildModel succeeded, want an error")
	}
	if !contains(err, "#/definitions/oscal-complete-oscal-metadata:action") {
		t.Errorf("error does not name the place of the missing entry:\n%v", err)
	}
}

func TestEnumWithoutEntryStopsTheGenerator(t *testing.T) { // MGN-012
	in := editManifest(t, pinnedInputs(t), func(m map[string]any) {
		var kept []any
		for _, e := range entries(m) {
			if e["name"] != "AddressType" {
				kept = append(kept, e)
			}
		}
		m["types"] = kept
	})
	err := buildFrom(t, in)
	if err == nil || !contains(err, "has no entry in the manifest") {
		t.Fatalf("BuildModel = %v, want the error for an enum without an entry", err)
	}
}

// buildFrom runs the checks and the walk on in.
func buildFrom(t *testing.T, in Inputs) error {
	t.Helper()
	m, err := CheckManifest(in, specpin.Release())
	if err != nil {
		t.Fatalf("CheckManifest: %v", err)
	}
	schema, err := ParseJSON(in.Schema)
	if err != nil {
		t.Fatal(err)
	}
	_, err = BuildModel(m, schema, specpin.Release())
	return err
}

func contains(err error, s string) bool {
	return err != nil && strings.Contains(err.Error(), s)
}
