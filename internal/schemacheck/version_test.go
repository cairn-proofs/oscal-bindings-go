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

package schemacheck

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// catalogOfVersion makes a catalog that conforms to the schema, except for the given oscal-version. The text extra
// follows the members of the catalog and starts with a comma, or is empty.
func catalogOfVersion(version, extra string) string {
	return `{"catalog":{` + catalogUUID + `,"metadata":{"title":"t","last-modified":"2024-01-02T03:04:05Z",` +
		`"version":"1","oscal-version":"` + version + `"}` + extra + `}}`
}

// TestMajorNumber tests the major number of a value [PRS-025.01] and a value with no major number [PRS-025.02].
//
//spec:proves PRS-025.01 PRS-025.02
func TestMajorNumber(t *testing.T) {
	cases := []struct {
		text  string
		major int
		ok    bool
	}{
		{"1.0.0-rc2", 1, true},
		{"1.2", 1, true},
		{"2", 2, true},
		{"2.0.0-rc1", 2, true},
		{"10.0.0", 10, true},
		{"0.9.0", 0, true},
		{"007", 7, true},
		{"abc", 0, false},
		{"", 0, false},
		{" 1.0.0", 0, false},
		{"v1.0.0", 0, false},
		{"\u0661.0.0", 0, false},
		{"99999999999999999999999.0.0", math.MaxInt, true},
	}
	for _, c := range cases {
		major, ok := MajorNumber(c.text)
		if major != c.major || ok != c.ok {
			t.Errorf("MajorNumber(%q) = %d, %v, want %d, %v", c.text, major, ok, c.major, c.ok)
		}
	}
}

// TestDeclaredVersion tests the declared version of a document with revisions [PRS-025.03] and the inputs that have
// no declared version.
//
//spec:proves PRS-025.03
func TestDeclaredVersion(t *testing.T) {
	withRevisions := `{"catalog":{` + catalogUUID + `,"metadata":{"title":"t","last-modified":"2024-01-02T03:04:05Z",` +
		`"version":"1","oscal-version":"1.2.3","revisions":[{"oscal-version":"2.0.0"}]}}}`
	body, version, ok := DeclaredVersion(mustTree(t, withRevisions))
	if body != "catalog" || version != "1.2.3" || !ok {
		t.Errorf("DeclaredVersion = %q, %q, %v, want catalog, 1.2.3, true", body, version, ok)
	}
	body, version, ok = DeclaredVersion(mustTree(t, `{"profile":{"metadata":{"oscal-version":"2.0.0"}}}`))
	if body != "profile" || version != "2.0.0" || !ok {
		t.Errorf("DeclaredVersion = %q, %q, %v, want profile, 2.0.0, true", body, version, ok)
	}
	for name, text := range map[string]string{
		"two document types":      `{"catalog":{"metadata":{"oscal-version":"1.2.3"}},"profile":{"metadata":{"oscal-version":"1.2.3"}}}`,
		"no document type":        `{"other":{"metadata":{"oscal-version":"1.2.3"}}}`,
		"a body that is an array": `{"catalog":[]}`,
		"no metadata":             `{"catalog":{}}`,
		"a metadata that is null": `{"catalog":{"metadata":null}}`,
		"no oscal-version":        `{"catalog":{"metadata":{}}}`,
		"a number version":        `{"catalog":{"metadata":{"oscal-version":2}}}`,
		"a root that is an array": `[{"catalog":{"metadata":{"oscal-version":"1.2.3"}}}]`,
	} {
		if body, version, ok := DeclaredVersion(mustTree(t, text)); ok {
			t.Errorf("%s: DeclaredVersion = %q, %q, true, want false", name, body, version)
		}
	}
}

// TestMajorNumberRule tests that Check gives one entry at the oscal-version for a document of another major version
// [PRS-026.01] [PRS-026.02], and none for the same major number or for a value with no major number [PRS-026.03]
// [PRS-026.04].
func TestMajorNumberRule(t *testing.T) {
	const location = "$['catalog']['metadata']['oscal-version']"
	for _, version := range []string{"2.0.0", "0.9.0", "10.0.0", "2.0.0-rc1", "2"} {
		t.Run("another major number "+version, func(t *testing.T) {
			entries := failures(t, catalogOfVersion(version, ""))
			if len(entries) != 1 || entries[0].Location != location {
				t.Fatalf("got %+v, want one entry at %s", entries, location)
			}
			want := "the oscal-version " + version + " has the major number "
			if !strings.HasPrefix(entries[0].Message, want) || !strings.Contains(entries[0].Message, "the active release 1.2.3 has the major number 1") {
				t.Errorf("message = %q", entries[0].Message)
			}
		})
	}
	for _, version := range []string{"1.0.0", "1.1.3", "1.3.0", "1.0.0-rc2", "1.0.0-milestone1", "1.2", "abc"} {
		t.Run("no failure for "+version, func(t *testing.T) {
			if err := Check(mustTree(t, catalogOfVersion(version, ""))); err != nil {
				t.Errorf("Check returned %v, want nil", err)
			}
		})
	}
}

// TestMajorNumberRuleIgnoresRevisions tests that a revisions entry of another major version is no fault.
func TestMajorNumberRuleIgnoresRevisions(t *testing.T) {
	doc := catalogWith(`,"revisions":[{"version":"0.9","oscal-version":"2.0.0"}]`, "")
	if err := Check(mustTree(t, doc)); err != nil {
		t.Errorf("Check returned %v, want nil", err)
	}
}

// TestMajorNumberRuleWithOtherFaults tests that the entry of the rule joins the entries of the schema in the order of
// their locations.
func TestMajorNumberRuleWithOtherFaults(t *testing.T) {
	doc := `{"catalog":{` + catalogUUID + `,"metadata":{"title":"t","last-modified":"2024-01-02T03:04:05Z",` +
		`"version":"1","oscal-version":"2.0.0","unknown":1},"extra":true}}`
	got := locations(failures(t, doc))
	want := []string{
		"$['catalog']",
		"$['catalog']['metadata']",
		"$['catalog']['metadata']['oscal-version']",
	}
	if !slices.Equal(got, want) {
		t.Errorf("locations = %q, want %q", got, want)
	}
}

// TestMajorNumberRuleAtOneLocation tests that a value that the schema rejects and that has another major number gives
// one entry at its location.
func TestMajorNumberRuleAtOneLocation(t *testing.T) {
	for _, version := range []string{"2.0.0 ", "2.0.0"} {
		doc := catalogOfVersion(version, "")
		entries := failures(t, doc)
		if len(entries) != 1 || entries[0].Location != "$['catalog']['metadata']['oscal-version']" {
			t.Errorf("%q: got %+v, want one entry at the oscal-version", version, entries)
		}
	}
}

// TestCheckElementHasNoMajorNumberRule tests that the rule does not apply to an element [PRS-026].
func TestCheckElementHasNoMajorNumberRule(t *testing.T) {
	failures, err := CheckElement("metadata", mustTree(t,
		`{"title":"t","last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"2.0.0"}`))
	if err != nil || len(failures) != 0 {
		t.Errorf("CheckElement returned %+v, %v, want no failure", failures, err)
	}
}

// TestVersionProperty tests the version property of a tree [PRS-027]: the declared version and the active release when
// they differ, and nil for the active release and for a tree with no declared version.
func TestVersionProperty(t *testing.T) {
	got := VersionProperty(mustTree(t, catalogOfVersion("1.2.2", "")))
	if got == nil || got.Declared != "1.2.2" || got.Release != "1.2.3" {
		t.Errorf("VersionProperty = %+v, want declared 1.2.2 and release 1.2.3", got)
	}
	for name, text := range map[string]string{
		"the active release":  catalogOfVersion("1.2.3", ""),
		"no declared version": `{"catalog":{"metadata":{}}}`,
		"no document type":    `{"other":{"metadata":{"oscal-version":"1.2.2"}}}`,
	} {
		if got := VersionProperty(mustTree(t, text)); got != nil {
			t.Errorf("%s: VersionProperty = %+v, want nil", name, got)
		}
	}
}
