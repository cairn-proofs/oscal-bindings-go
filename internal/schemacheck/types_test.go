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
	"sync"
	"testing"
)

// walk follows the steps from c. A step "[]" is Item, and each other step is the name of a member.
func walk(c Cursor, steps ...string) Cursor {
	for _, s := range steps {
		if s == "[]" {
			c = c.Item()
		} else {
			c = c.Member(s)
		}
	}
	return c
}

func TestTypesAtKnownLocations(t *testing.T) {
	tests := []struct {
		name  string
		steps []string
		want  ScalarTypes
	}{
		{"root", nil, 0},
		{"schema directive", []string{"$schema"}, String},
		{"metadata version", []string{"catalog", "metadata", "version"}, String},
		{"metadata title", []string{"catalog", "metadata", "title"}, String},
		{
			"port range start",
			[]string{
				"system-security-plan", "system-implementation", "components", "[]", "protocols", "[]", "port-ranges", "[]", "start",
			},
			Number,
		},
		{"merge as-is", []string{"profile", "merge", "as-is"}, Boolean},
		{"enumerated string", []string{"profile", "modify", "alters", "[]", "adds", "[]", "position"}, String},
		{"array of objects", []string{"catalog", "groups"}, 0},
		{"object", []string{"catalog", "metadata"}, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := walk(Root(), tc.steps...).Types(); got != tc.want {
				t.Errorf("Types = %03b, want %03b", got, tc.want)
			}
		})
	}
}

func TestUndefinedMemberIsTheEmptyCursor(t *testing.T) {
	meta := walk(Root(), "catalog", "metadata")
	if meta == (Cursor{}) {
		t.Fatal("the metadata cursor is empty")
	}
	for _, c := range []Cursor{
		meta.Member("no-such-member"),
		Root().Member("no-such-document"),
		walk(Root(), "catalog", "metadata", "version").Item(),
		walk(Root(), "catalog", "metadata", "title", "x", "y"),
	} {
		if c != (Cursor{}) {
			t.Errorf("cursor %v, want the empty cursor", c)
		}
	}
	empty := Cursor{}
	if empty.Types() != 0 || empty.Member("catalog") != empty || empty.Item() != empty {
		t.Error("the empty cursor is not closed under its steps")
	}
}

func TestSingleOrManyFollowsTheObjectAndTheArray(t *testing.T) {
	many := walk(Root(), "mapping-collection", "mappings")
	// The object branch gives the members of one mapping, and the array branch gives its items.
	asObject := many.Member("method")
	asArray := many.Item().Member("method")
	if asObject == (Cursor{}) || asObject.Types() != String {
		t.Errorf("Member of the single-or-many property: types %03b", asObject.Types())
	}
	if asObject != asArray {
		t.Errorf("object branch %v and array branch %v differ", asObject, asArray)
	}
}

func TestEqualSetsShareOneCursor(t *testing.T) {
	// Both documents reference the same definition of the metadata.
	cat := walk(Root(), "catalog", "metadata")
	prof := walk(Root(), "profile", "metadata")
	if cat == (Cursor{}) || cat != prof {
		t.Errorf("catalog metadata %v and profile metadata %v, want one non-empty cursor", cat, prof)
	}
}

func TestTypeTableIsSafeForConcurrentUse(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := walk(Root(), "catalog", "metadata", "version").Types(); got != String {
				t.Errorf("Types = %03b, want String", got)
			}
		}()
	}
	wg.Wait()
}

func TestTypeTableBuildsFromTheSchema(t *testing.T) {
	tab := typeTable()
	if len(tab.cursors) < 100 {
		t.Errorf("the table has %d cursors, want at least 100", len(tab.cursors))
	}
	if tab.cursors[0].types != 0 || tab.cursors[0].item != 0 || len(tab.cursors[0].members) != 0 {
		t.Error("the cursor 0 is not the empty set")
	}
}
