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

package constraint

import (
	"bytes"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// manifestPath is the path of the manifest in the pinned archive.
func manifestPath() string { return "manifest/" + specpin.Release() + "/constraints.json" }

// compareCopy returns an error that names the copy when the copy has other bytes than its file in the archive.
func compareCopy(archive fs.FS, copy []byte) error {
	want, err := fs.ReadFile(archive, manifestPath())
	if err != nil {
		return fmt.Errorf("read %s from the archive: %w", manifestPath(), err)
	}
	if !bytes.Equal(copy, want) {
		return fmt.Errorf("the copy constraints.json differs from %s of the pinned archive", manifestPath())
	}
	return nil
}

func pinnedArchive(t *testing.T) fs.FS {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

// TestCopyHasTheBytesOfTheArchive tests [CEV-001.01].
func TestCopyHasTheBytesOfTheArchive(t *testing.T) {
	if err := compareCopy(pinnedArchive(t), manifestJSON); err != nil {
		t.Error(err)
	}
}

// TestCopyThatDiffersFails tests [CEV-001.02]: one changed byte fails the comparison.
func TestCopyThatDiffersFails(t *testing.T) {
	changed := bytes.Clone(manifestJSON)
	changed[len(changed)/2] ^= 1
	err := compareCopy(pinnedArchive(t), changed)
	if err == nil {
		t.Fatal("a copy with one changed byte passed the comparison")
	}
	if !strings.Contains(err.Error(), "constraints.json") {
		t.Errorf("the error does not name the copy: %v", err)
	}
}

// TestEntriesOfThePinnedManifest checks the entries that the code builds from the copy. A pin move that adds a kind or
// changes a count fails this test, and Entries panics for a kind that it does not know.
func TestEntriesOfThePinnedManifest(t *testing.T) {
	entries := Entries()
	counts := map[Kind]int{}
	noID, noContext, partial := 0, 0, map[Kind]int{}
	for _, e := range entries {
		counts[e.Kind]++
		if e.ID == "" {
			noID++
		}
		if e.Context == nil {
			noContext++
		}
		if e.Partial {
			partial[e.Kind]++
		}
		if e.Target == nil {
			t.Errorf("the entry %q has no target query", e.ID)
		}
	}
	wantCounts := map[Kind]int{
		AllowedValues: 194, IsUnique: 47, Matches: 24, IndexHasKey: 23, Index: 20, HasCardinality: 7, Expect: 5,
	}
	for kind, n := range wantCounts {
		if counts[kind] != n {
			t.Errorf("the manifest has %d entries of the kind %s, want %d", counts[kind], kind, n)
		}
	}
	if len(entries) != 320 {
		t.Errorf("the manifest has %d entries, want 320", len(entries))
	}
	if noID != 9 {
		t.Errorf("%d entries have no id, want 9", noID)
	}
	if noContext != 1 {
		t.Errorf("%d entries have no document context query, want 1", noContext)
	}
	if partial[Index] != 1 || partial[IndexHasKey] != 1 || len(partial) != 2 {
		t.Errorf("the entries with partial true are %v, want one index entry and one index-has-key entry", partial)
	}
}

// TestDeparturesOfThePinnedManifest checks that the manifest has 13 entries with a departure, and that each one has
// the form D- and three digits [PRS-029]. A pin move that changes the number or the form fails this test.
func TestDeparturesOfThePinnedManifest(t *testing.T) {
	departures := 0
	for _, e := range Entries() {
		if e.Departure == "" {
			continue
		}
		departures++
		if !departurePattern.MatchString(e.Departure) {
			t.Errorf("the entry %q has the departure %q", e.ID, e.Departure)
		}
	}
	if departures != 13 {
		t.Errorf("the manifest has %d entries with a departure, want 13", departures)
	}
}

// TestFailureCarriesTheDepartureOfItsEntry checks that a failure of oscal-component-prop-name carries the departure
// of that entry [PRS-029].
func TestFailureCarriesTheDepartureOfItsEntry(t *testing.T) {
	doc := `{"component-definition":{"components":[{"props":[{"name":"zz-invalid"}]}]}}`
	res, err := Default.Check(Entries(), tree(t, doc), big)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range res.Failures {
		if f.ID == "oscal-component-prop-name" {
			if f.Departure != "D-028" {
				t.Errorf("the departure of %s is %q, want D-028", f.ID, f.Departure)
			}
			return
		}
	}
	t.Fatalf("the failures %v hold no oscal-component-prop-name", res.Failures)
}

// TestEntriesIsBuiltOnce checks that Entries gives the same list at each call.
func TestEntriesIsBuiltOnce(t *testing.T) {
	a, b := Entries(), Entries()
	if &a[0] != &b[0] {
		t.Error("Entries builds its list at each call")
	}
}

// TestBuildEntriesPanics checks the failures of the build.
func TestBuildEntriesPanics(t *testing.T) {
	cases := map[string]string{
		"a kind that it does not know": `{"format":1,"entries":[{"kind":"new-kind","id":"x","target":["$[0]"]}]}`,
		"a query that does not compile": `{"format":1,"entries":[{"kind":"expect","id":"x","target":["$[0]"],` +
			`"test":"$[?@.a]"}]}`,
		"a format that it does not know": `{"format":2,"entries":[]}`,
		"a pattern that does not compile": `{"format":1,"entries":[{"kind":"matches","id":"x","target":["$[0]"],` +
			`"pattern":"(?:a)"}]}`,
		"a departure that is not D- and three digits": `{"format":1,"entries":[{"kind":"has-cardinality",` +
			`"id":"x","target":["$[0]"],"min-occurs":1,"departure":"X-1"}]}`,
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("buildEntries did not panic")
				}
			}()
			buildEntries([]byte(text))
		})
	}
}

// TestElementEntries counts the entries of three types. The type hash has five entries, the type property has none, and
// the type catalog has the 76 entries that name it, 20 of the kind index or index-has-key [CEV-010]. The 244 element
// types hold 365 pairs of an entry of the kind index or index-has-key and a type.
func TestElementEntries(t *testing.T) {
	for typeName, want := range map[string]int{"hash": 5, "property": 0, "catalog": 76, "no-such-element": 0} {
		entries := ElementEntries(typeName)
		if len(entries) != want {
			t.Errorf("ElementEntries(%q) has %d entries, want %d", typeName, len(entries), want)
		}
		for _, e := range entries {
			if e.Context == nil || len(e.ContextTexts) == 0 || &e.ContextTexts[0] != &e.ElementTexts[typeName][0] {
				t.Errorf("the entry %q has no element context queries of the type %q", e.ID, typeName)
			}
		}
	}
	indexes := 0
	for _, e := range ElementEntries("catalog") {
		if e.Kind == Index || e.Kind == IndexHasKey {
			indexes++
		}
	}
	if indexes != 20 {
		t.Errorf("ElementEntries(%q) has %d entries of the kind index or index-has-key, want 20", "catalog", indexes)
	}
	all := 0
	for _, typeName := range schemacheck.ElementTypes() {
		for _, e := range ElementEntries(typeName) {
			if e.Kind == Index || e.Kind == IndexHasKey {
				all++
			}
		}
	}
	if all != 365 {
		t.Errorf("the element types have %d entries of the kind index or index-has-key, want 365", all)
	}
	a, b := ElementEntries("hash"), ElementEntries("hash")
	if &a[0] != &b[0] {
		t.Error("ElementEntries builds its list at each call")
	}
}

// TestElementEntriesDoNotChangeTheManifestEntries checks that the entries of a type are copies. The document context
// queries of Entries stay as they are.
func TestElementEntriesDoNotChangeTheManifestEntries(t *testing.T) {
	before := make([][]string, 0)
	for _, e := range Entries() {
		before = append(before, e.ContextTexts)
	}
	ElementEntries("catalog")
	for i, e := range Entries() {
		if len(e.ContextTexts) != len(before[i]) || (len(before[i]) > 0 && &e.ContextTexts[0] != &before[i][0]) {
			t.Fatalf("entry %d lost its document context queries", i)
		}
	}
}

// TestStartDoesNotCompileElementQueries checks that buildEntries reads the element queries as text, and does not
// compile them. A manifest with an element query that does not compile builds, and the entries of that type panic.
func TestStartDoesNotCompileElementQueries(t *testing.T) {
	text := `{"format":1,"entries":[{"kind":"has-cardinality","id":"x","target":["$[0]"],"min-occurs":1,` +
		`"context":{"document":["$[0]"],"elements":{"thing":["$[?@.a"],"other":["$[0]"]}}}]}`
	built := buildEntries([]byte(text))
	if len(built[0].ElementTexts["thing"]) != 1 {
		t.Fatalf("the entry has the element texts %v", built[0].ElementTexts)
	}
	if got := buildElementEntries(built, "other"); len(got) != 1 {
		t.Errorf("the entries of other: %d, want 1", len(got))
	}
	defer func() {
		if recover() == nil {
			t.Error("buildElementEntries did not panic for a query that does not compile")
		}
	}()
	buildElementEntries(built, "thing")
}

// TestListFailureCarriesTheDepartureOfItsEntry checks that CheckList keeps the departure of each failure that it
// copies from the result of one item [PRS-029].
func TestListFailureCarriesTheDepartureOfItsEntry(t *testing.T) {
	item := tree(t, `{"uuid":"22222222-2222-4222-8222-222222222222","type":"software","title":"C",`+
		`"description":"D","props":[{"name":"zz-invalid","value":"v"}]}`)
	res, err := CheckList(Default, "defined-component", []jsontree.Value{item})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range res.Failures {
		if f.ID == "oscal-component-prop-name" {
			if f.Departure != "D-028" {
				t.Errorf("the departure of %s is %q, want D-028", f.ID, f.Departure)
			}
			return
		}
	}
	t.Fatalf("the failures %+v have no oscal-component-prop-name", res.Failures)
}
