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

package profile

import (
	"strings"
	"testing"
)

func bodyOf(t *testing.T, text, key string) *object {
	t.Helper()
	root := parseObject(t, text)
	body, ok := root.object(key)
	if !ok {
		t.Fatalf("the document has no %s body", key)
	}
	return body
}

func makeImported(catalog, node *object, importIndex int) *imported {
	return &imported{
		catalog:   catalog,
		selection: newSelection(catalog, node),
		loose:     collectLoose(catalog, importIndex),
		groups:    collectGroups(catalog),
	}
}

func TestGlob(t *testing.T) {
	tests := []struct {
		pattern, id string
		want        bool
	}{
		{"ac-*", "ac-1", true},
		{"ac-*", "au-1", false},
		{"ac-?", "ac-1", true},
		{"ac-?", "ac-10", false},
		{"a?c", "aéc", true},
		{"*", "", true},
		{"", "", true},
		{"", "a", false},
	}
	for _, tt := range tests {
		if got := glob(tt.pattern, tt.id); got != tt.want {
			t.Errorf("glob(%q, %q) = %v, want %v", tt.pattern, tt.id, got, tt.want)
		}
	}
}

func TestSelectionExcludeChildKeepsParent(t *testing.T) { // PRR-009.02
	catalog := bodyOf(t, catalogJSON("C", `"controls":[{"id":"ac-2","controls":[{"id":"ac-2.1"}]}]`), "catalog")
	node := parseObject(t, `{"include-all":{},"exclude-controls":[{"with-ids":["ac-2.1"]}]}`)
	item := makeImported(catalog, node, 0)
	result := merge(&object{}, []*imported{item})
	requireIDs(t, result.body.objects("controls"), "ac-2")
	parent := result.body.objects("controls")[0]
	if len(parent.objects("controls")) != 0 {
		t.Fatal("the excluded child is in the result")
	}
}

func TestSelectionIncludesAncestor(t *testing.T) { // PRR-010.03
	catalog := bodyOf(t, catalogJSON("C", `"controls":[{"id":"ac-2","controls":[{"id":"ac-2.1"}]}]`), "catalog")
	node := parseObject(t, `{"include-controls":[{"with-ids":["ac-2.1"]}]}`)
	item := makeImported(catalog, node, 0)
	result := merge(&object{}, []*imported{item})
	requireIDs(t, result.body.objects("controls"), "ac-2")
	requireIDs(t, result.body.objects("controls")[0].objects("controls"), "ac-2.1")
}

func TestAsIsKeepsGroupParam(t *testing.T) { // PRR-011.03
	catalog := bodyOf(t, catalogJSON("C", `"groups":[{"id":"g1","params":[{"id":"gp"}],"controls":[{"id":"ac-1"}]}]`), "catalog")
	profile := bodyOf(t, profileJSON("00000000-0000-4000-8000-000000000001", `{"href":"https://example.org/c.json","include-all":{}}`, `"merge":{"as-is":true}`), "profile")
	node := profile.objects("imports")[0]
	item := makeImported(catalog, node, 0)
	result := merge(profile, []*imported{item})
	if len(result.body.objects("params")) != 0 {
		t.Fatal("the group param is also under the catalog")
	}
	groups := result.body.objects("groups")
	requireIDs(t, groups, "g1")
	requireIDs(t, groups[0].objects("params"), "gp")
}

func TestAsIsMovesIncludedChildOfExcludedParent(t *testing.T) { // PRR-014.02
	catalog := bodyOf(t, catalogJSON("C", `"controls":[{"id":"ac-2","controls":[{"id":"ac-2.1"}]}]`), "catalog")
	profile := bodyOf(t, profileJSON("00000000-0000-4000-8000-000000000001", `{"href":"https://example.org/c.json","include-controls":[{"with-ids":["ac-2.1"]}],"exclude-controls":[{"with-ids":["ac-2"]}]}`, `"merge":{"as-is":true}`), "profile")
	node := profile.objects("imports")[0]
	item := makeImported(catalog, node, 0)
	result := merge(profile, []*imported{item})
	requireIDs(t, result.body.objects("controls"), "ac-2.1")
}

func TestAsIsKeepsParentOfKeptSubgroup(t *testing.T) { // PRR-014.06
	catalog := bodyOf(t, catalogJSON("C", `"groups":[{"id":"parent","groups":[{"id":"child","props":[{"name":"keep","value":"always"}]}]}]`), "catalog")
	profile := bodyOf(t, profileJSON("00000000-0000-4000-8000-000000000001", `{"href":"https://example.org/c.json","include-all":{}}`, `"merge":{"as-is":true}`), "profile")
	node := profile.objects("imports")[0]
	item := makeImported(catalog, node, 0)
	result := merge(profile, []*imported{item})
	groups := result.body.objects("groups")
	requireIDs(t, groups, "parent")
	requireIDs(t, groups[0].objects("groups"), "child")
}

func TestCustomInsertSelectsChildWithoutAncestor(t *testing.T) { // PRR-016.02
	catalog := bodyOf(t, catalogJSON("C", `"controls":[{"id":"ac-2","controls":[{"id":"ac-2.1"}]}]`), "catalog")
	profile := bodyOf(t, profileJSON("00000000-0000-4000-8000-000000000001", `{"href":"https://example.org/c.json","include-all":{}}`, `"merge":{"custom":{"insert-controls":[{"include-controls":[{"with-ids":["ac-2.1"]}]}]}}`), "profile")
	node := profile.objects("imports")[0]
	item := makeImported(catalog, node, 0)
	result := merge(profile, []*imported{item})
	requireIDs(t, result.body.objects("controls"), "ac-2.1")
}

func TestCustomGroupCopiesEachIncludedGroupWithTheID(t *testing.T) { // PRR-032.03
	first := bodyOf(t, catalogJSON("A", `"groups":[{"id":"g1","title":"S1","class":"c1","props":[{"name":"n","value":"p-a"}],"controls":[{"id":"ac-1"}]}]`), "catalog")
	second := bodyOf(t, catalogJSON("B", `"groups":[{"id":"g1","title":"S2","props":[{"name":"n","value":"p-b"}],"controls":[{"id":"ac-9"}]}]`), "catalog")
	profile := bodyOf(t, profileJSON("00000000-0000-4000-8000-000000000001",
		`{"href":"https://example.org/a.json","include-all":{}},{"href":"https://example.org/b.json","include-all":{}}`,
		`"merge":{"custom":{"groups":[{"id":"g1","title":"Custom","props":[{"name":"n","value":"p-c"}]}]}}`), "profile")
	imports := profile.objects("imports")
	result := merge(profile, []*imported{makeImported(first, imports[0], 0), makeImported(second, imports[1], 1)})
	groups := result.body.objects("groups")
	requireIDs(t, groups, "g1")
	if title, _ := groups[0].str("title"); title != "S2" {
		t.Errorf("title = %q, want S2", title)
	}
	if class, _ := groups[0].str("class"); class != "c1" {
		t.Errorf("class = %q, want c1", class)
	}
	var values []string
	for _, prop := range groups[0].objects("props") {
		value, _ := prop.str("value")
		values = append(values, value)
	}
	if strings.Join(values, ",") != "p-c,p-a,p-b" {
		t.Errorf("props = %q, want p-c, p-a, p-b", values)
	}
}

func TestInsertControlsUsesCodePointOrder(t *testing.T) { // PRR-033.04
	catalog := bodyOf(t, catalogJSON("C", `"controls":[{"id":"\uE000"},{"id":"\uD800\uDC00"}]`), "catalog")
	profile := bodyOf(t, profileJSON("00000000-0000-4000-8000-000000000001", `{"href":"https://example.org/c.json","include-all":{}}`, `"merge":{"custom":{"insert-controls":[{"include-all":{},"order":"ascending"}]}}`), "profile")
	node := profile.objects("imports")[0]
	item := makeImported(catalog, node, 0)
	result := merge(profile, []*imported{item})
	requireIDs(t, result.body.objects("controls"), "\uE000", "\U00010000")
}

func TestAsIsKeepsGroupsFromDifferentImports(t *testing.T) { // PRR-044.01
	catalog := bodyOf(t, catalogJSON("C", `"groups":[{"id":"g1","controls":[{"id":"ac-1"}]}]`), "catalog")
	profile := bodyOf(t, profileJSON("00000000-0000-4000-8000-000000000001", `{"href":"https://example.org/c.json","include-all":{}}`, `"merge":{"as-is":true}`), "profile")
	node := profile.objects("imports")[0]
	first := makeImported(catalog, node, 0)
	second := makeImported(catalog, node, 1)
	result := merge(profile, []*imported{first, second})
	requireIDs(t, result.body.objects("groups"), "g1", "g1")
}
