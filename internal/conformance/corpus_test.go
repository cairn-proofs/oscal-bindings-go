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

package conformance

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

func loadPinnedCorpus(t testing.TB) *Corpus {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := LoadCorpus(archive, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return corpus
}

func TestLoadCorpus(t *testing.T) {
	corpus := loadPinnedCorpus(t)
	if got := len(corpus.Cases); got != 632 {
		t.Errorf("cases = %d, want 632", got)
	}
	if len(corpus.Categories) == 0 {
		t.Error("the corpus has no categories")
	}
	if !corpus.UUIDPattern.MatchString("51beb3e9-30bb-535f-ba49-e68d4661aaa9") || corpus.UUIDPattern.MatchString("not-a-uuid") {
		t.Errorf("unexpected UUID pattern %s", corpus.UUIDPattern)
	}
	for _, c := range corpus.Cases {
		if c.Input == "" {
			continue
		}
		// The cases of a file operation name a path that does not exist, and a directory.
		if strings.HasSuffix(c.Operation, "-file") || c.InputForm == "path" && c.ExpectedCategory != "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(corpus.Dir, filepath.FromSlash(c.Input))); err != nil {
			t.Errorf("case %s: %v", c.ID, err)
		}
	}
}

func TestCaseExpectedFields(t *testing.T) {
	c := mustCase(t, `{"id":"x","operation":"parse","input":"a","expected-category":"parse-error","expected-constraints":[],"expected-future":1}`)
	want := []string{"expected-category", "expected-constraints", "expected-future"}
	if len(c.ExpectedFields) != len(want) {
		t.Fatalf("ExpectedFields = %v, want %v", c.ExpectedFields, want)
	}
	for i := range want {
		if c.ExpectedFields[i] != want[i] {
			t.Fatalf("ExpectedFields = %v, want %v", c.ExpectedFields, want)
		}
	}
	if c.ExpectedConstraints == nil {
		t.Error("an empty expected-constraints list reads as nil")
	}
	if mustCase(t, `{"id":"x","operation":"parse"}`).ExpectedConstraints != nil {
		t.Error("an absent expected-constraints reads as non-nil")
	}
	withPairs := mustCase(t, `{"id":"x","operation":"parse","expected-constraints":[{"id":"a","location":"$['b']"}]}`)
	if want := (ExpectedConstraint{ID: "a", Location: "$['b']"}); len(withPairs.ExpectedConstraints) != 1 || withPairs.ExpectedConstraints[0] != want {
		t.Errorf("ExpectedConstraints = %v, want [%v]", withPairs.ExpectedConstraints, want)
	}
	if mustCase(t, `{"id":"x","operation":"parse","expected-locations":[]}`).ExpectedLocations == nil {
		t.Error("an empty expected-locations list reads as nil")
	}
	if mustCase(t, `{"id":"x","operation":"parse"}`).ExpectedLocations != nil {
		t.Error("an absent expected-locations reads as non-nil")
	}
	if mustCase(t, `{"id":"x","operation":"parse"}`).ExpectedDepartures != nil {
		t.Error("an absent expected-departures reads as non-nil")
	}
	if mustCase(t, `{"id":"x","operation":"parse","expected-departures":[]}`).ExpectedDepartures == nil {
		t.Error("an empty expected-departures list reads as nil")
	}
	withDepartures := mustCase(t, `{"id":"x","operation":"parse","expected-departures":[{"location":"$['b']","departure":"a departure"}]}`)
	if want := (ExpectedDeparture{Location: "$['b']", Departure: "a departure"}); len(withDepartures.ExpectedDepartures) != 1 || withDepartures.ExpectedDepartures[0] != want {
		t.Errorf("ExpectedDepartures = %v, want [%v]", withDepartures.ExpectedDepartures, want)
	}
}

// The expected files of the corpus are the canonical form of their input, so the helper must read each of them, and
// must give them again unchanged.
func TestCanonicalOfTheExpectedFiles(t *testing.T) {
	corpus := loadPinnedCorpus(t)
	checked := 0
	for _, c := range corpus.Cases {
		if c.Expected == "" || c.Operation == "element-types" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(corpus.Dir, filepath.FromSlash(c.Expected)))
		if err != nil {
			t.Fatal(err)
		}
		got, err := canonical.JSON(data)
		if err != nil {
			t.Errorf("case %s: %v", c.ID, err)
			continue
		}
		again, err := canonical.JSON(got)
		if err != nil || string(again) != string(got) {
			t.Errorf("case %s: the canonical form is not stable", c.ID)
		}
		checked++
	}
	if checked == 0 {
		t.Error("no expected file checked")
	}
}

// A case keeps the identifiers of its requirements field in order.
func TestCaseRequirements(t *testing.T) {
	corpus := loadPinnedCorpus(t)
	var found bool
	for _, c := range corpus.Cases {
		if c.ID != "round-trip/catalog" {
			continue
		}
		found = true
		if !slices.Contains(c.Requirements, "PRS-001.01") {
			t.Errorf("Requirements of %s = %v, want PRS-001.01 in it", c.ID, c.Requirements)
		}
	}
	if !found {
		t.Error("the pinned corpus has no case round-trip/catalog")
	}
	if mustCase(t, `{"id":"x","operation":"parse"}`).Requirements != nil {
		t.Error("an absent requirements field reads as non-nil")
	}
}

// A case is skipped only when it has "yaml": false, because this binding offers YAML (CFR-001.05, CFR-001.06,
// CFR-001.07).
func TestCaseSkipped(t *testing.T) {
	tests := []struct {
		name string
		json string
		want bool
	}{
		{"yaml operation CFR-001.05", `{"id":"x","operation":"yaml-parse"}`, false},
		{"yaml true CFR-001.06", `{"id":"x","operation":"parse","yaml":true}`, false},
		{"no yaml field", `{"id":"x","operation":"parse"}`, false},
		{"yaml false CFR-001.07", `{"id":"x","operation":"parse","yaml":false}`, true},
		{"yaml false and a yaml operation", `{"id":"x","operation":"yaml-parse","yaml":false}`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustCase(t, tt.json).Skipped(); got != tt.want {
				t.Errorf("Skipped() = %v, want %v", got, tt.want)
			}
		})
	}
}

// The yaml field reads as nil for an absent field, and as a pointer to the value otherwise. The field
// expected-absent-keys is kept, also when it is empty.
func TestCaseYAMLFields(t *testing.T) {
	if c := mustCase(t, `{"id":"x","operation":"parse"}`); c.YAML != nil || c.ExpectedAbsentKeys != nil {
		t.Errorf("absent fields read as YAML %v and keys %v, want nil", c.YAML, c.ExpectedAbsentKeys)
	}
	if c := mustCase(t, `{"id":"x","operation":"parse","yaml":true}`); c.YAML == nil || !*c.YAML {
		t.Errorf("yaml true reads as %v", c.YAML)
	}
	if c := mustCase(t, `{"id":"x","operation":"parse","yaml":false}`); c.YAML == nil || *c.YAML {
		t.Errorf("yaml false reads as %v", c.YAML)
	}
	if c := mustCase(t, `{"id":"x","operation":"yaml-round-trip","expected-absent-keys":["a","b"]}`); !slices.Equal(c.ExpectedAbsentKeys, []string{"a", "b"}) {
		t.Errorf("expected-absent-keys reads as %v", c.ExpectedAbsentKeys)
	}
	if c := mustCase(t, `{"id":"x","operation":"yaml-round-trip","expected-absent-keys":[]}`); c.ExpectedAbsentKeys == nil {
		t.Error("an empty expected-absent-keys reads as nil")
	}
}

// ReadCases gives the cases of the pinned archive from memory, and LoadCorpus gives the same cases.
func TestReadCases(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	cases, err := ReadCases(archive)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(cases); got != 632 {
		t.Errorf("cases = %d, want 632", got)
	}
	corpus := loadPinnedCorpus(t)
	if len(corpus.Cases) != len(cases) || corpus.Cases[0].ID != cases[0].ID {
		t.Error("LoadCorpus and ReadCases give different cases")
	}
}
