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
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

const (
	catalogUUID  = `"uuid":"2f6e5c2a-6b0e-4b8e-9a3e-1c7d0b5f4a10"`
	metadataBody = `"title":"t","last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"1.2.3"`
)

// catalogWith makes a catalog document. The text metadataExtra follows the required members of the metadata, and
// catalogExtra follows the metadata. Each text starts with a comma, or is empty.
func catalogWith(metadataExtra, catalogExtra string) string {
	return `{"catalog":{` + catalogUUID + `,"metadata":{` + metadataBody + metadataExtra + `}` + catalogExtra + `}}`
}

// failures returns the entries of the parse error that Check gives for the document.
func failures(t *testing.T, doc string) []oscalerr.Failure {
	t.Helper()
	return parseError(t, Check(mustTree(t, doc))).Entries
}

// locations returns the location of each entry.
func locations(entries []oscalerr.Failure) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Location
	}
	return out
}

// wantEntries checks the locations of the entries, and the text that each message holds.
func wantEntries(t *testing.T, entries []oscalerr.Failure, locs []string, messages ...string) {
	t.Helper()
	if !slices.Equal(locations(entries), locs) {
		t.Fatalf("locations = %q, want %q (entries: %+v)", locations(entries), locs, entries)
	}
	for i, m := range messages {
		if !strings.Contains(entries[i].Message, m) {
			t.Errorf("message %d = %q, want it to hold %q", i, entries[i].Message, m)
		}
	}
}

const metadata = "$['catalog']['metadata']"

// TestDirectiveMemberIsNotARootKey tests [SCC-002.02].
func TestDirectiveMemberIsNotARootKey(t *testing.T) {
	doc := `{"$schema":"http://example.org/s.json","catalog":{` + catalogUUID + `}}`
	wantEntries(t, failures(t, doc), []string{"$['catalog']"}, "metadata")
}

// TestTwoMissingProperties tests [SCC-003.01].
func TestTwoMissingProperties(t *testing.T) {
	doc := `{"catalog":{` + catalogUUID + `,"metadata":{"last-modified":"2024-01-02T03:04:05Z","oscal-version":"1.2.3"}}}`
	wantEntries(t, failures(t, doc), []string{metadata, metadata}, "title", "version")
}

// TestTwoUnknownProperties tests [SCC-003.02].
func TestTwoUnknownProperties(t *testing.T) {
	doc := catalogWith(`,"links":[{"href":"#a","media_type":"x","x":1}]`, "")
	link := metadata + "['links'][0]"
	wantEntries(t, failures(t, doc), []string{link, link}, "media_type", `"x"`)
}

// TestMissingAndUnknownProperty tests [SCC-003.03].
func TestMissingAndUnknownProperty(t *testing.T) {
	doc := catalogWith(`,"links":[{"media_type":"x"}]`, "")
	link := metadata + "['links'][0]"
	wantEntries(t, failures(t, doc), []string{link, link}, "href", "media_type")
}

// TestValueThatBreaksSeveralRules tests [SCC-003.04].
func TestValueThatBreaksSeveralRules(t *testing.T) {
	doc := catalogWith(`,"parties":[{"uuid":"9d8c7b6a-5e4f-4a3b-8c2d-1e0f9a8b7c65","type":"person",`+
		`"email-addresses":["a@b\n"]}]`, "")
	wantEntries(t, failures(t, doc), []string{metadata + "['parties'][0]['email-addresses'][0]"})
}

// TestOpenEnumValueThatFailsTheBaseDatatype tests [SCC-003.05].
func TestOpenEnumValueThatFailsTheBaseDatatype(t *testing.T) {
	doc := catalogWith("", `,"back-matter":{"resources":[{"uuid":"7b1c3d52-8e4f-4a6b-9c0d-2e5f6a7b8c91",`+
		`"rlinks":[{"href":"#a","hashes":[{"algorithm":" SHA-256","value":"ab"}]}]}]}`)
	wantEntries(t, failures(t, doc), []string{"$['catalog']['back-matter']['resources'][0]['rlinks'][0]['hashes'][0]['algorithm']"})
}

// TestArrayThatTheSchemaRejects tests [SCC-003.06].
func TestArrayThatTheSchemaRejects(t *testing.T) {
	doc := catalogWith("", `,"controls":[]`)
	wantEntries(t, failures(t, doc), []string{"$['catalog']['controls']"})
}

// TestDocumentWithManyFaults tests [SCC-003.07]: the entries have no limit.
func TestDocumentWithManyFaults(t *testing.T) {
	var props []string
	for range 150 {
		props = append(props, `{"name":"n"}`)
	}
	doc := catalogWith(`,"props":[`+strings.Join(props, ",")+`]`, "")
	entries := failures(t, doc)
	if len(entries) != 150 {
		t.Fatalf("got %d entries, want 150", len(entries))
	}
	for i, e := range entries {
		if want := fmt.Sprintf("%s['props'][%d]", metadata, i); e.Location != want {
			t.Fatalf("entry %d is at %s, want %s", i, e.Location, want)
		}
		if !strings.Contains(e.Message, "value") {
			t.Errorf("entry %d message = %q, want it to name value", i, e.Message)
		}
	}
}

// TestOneFaultGivesOneEntry tests [PRS-013.01].
func TestOneFaultGivesOneEntry(t *testing.T) {
	doc := catalogWith("", `,"back-matter":{"resources":[{"uuid":"7b1c3d52-8e4f-4a6b-9c0d-2e5f6a7b8c91",`+
		`"rlinks":[{"href":"#a","media_type":"text/plain"}]}]}`)
	wantEntries(t, failures(t, doc), []string{"$['catalog']['back-matter']['resources'][0]['rlinks'][0]"}, "media_type")
}

// TestOrderOfEntriesIsStable checks the order of the entries of one object with five unknown names. The order is the
// order of the members in the input, and it is the same in each run. The library lists unknown names from a map.
func TestOrderOfEntriesIsStable(t *testing.T) {
	doc := catalogWith(`,"links":[{"href":"#a","e":1,"d":1,"c":1,"b":1,"a":1}]`, "")
	link := metadata + "['links'][0]"
	for run := range 20 {
		entries := failures(t, doc)
		wantEntries(t, entries, []string{link, link, link, link, link})
		for i, name := range []string{"e", "d", "c", "b", "a"} {
			if want := fmt.Sprintf("unknown property %q", name); entries[i].Message != want {
				t.Fatalf("run %d: message %d = %q, want %q", run, i, entries[i].Message, want)
			}
		}
	}
}

// TestOrderOfEntriesIsThePreOrderOfTheTree checks that entries of a parent come before entries of its children, and
// that entries follow the order of the members and the items.
func TestOrderOfEntriesIsThePreOrderOfTheTree(t *testing.T) {
	doc := `{"catalog":{` + catalogUUID + `,"metadata":{"links":[{"href":"#a","z":1}],"last-modified":"2024-01-02T03:04:05Z",` +
		`"oscal-version":"1.2.3","props":[{"name":"n"}]}}}`
	want := []string{metadata, metadata, metadata + "['links'][0]", metadata + "['props'][0]"}
	wantEntries(t, failures(t, doc), want, "title", "version", "z", "value")
}
