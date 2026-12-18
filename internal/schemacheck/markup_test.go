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
	"maps"
	"slices"
	"testing"
)

// TestMarkupMembers checks the names of the properties whose type is a markup type in the pinned schema.
func TestMarkupMembers(t *testing.T) {
	// label and usage are members of a parameter, whose definition holds its properties in the branches of an anyOf.
	want := []string{"adjustment-justification", "caption", "choice", "description", "label", "mapping-description",
		"prose", "purpose", "remarks", "statement", "text", "title", "usage"}
	got := slices.Sorted(maps.Keys(MarkupMembers()))
	if !slices.Equal(got, want) {
		t.Errorf("MarkupMembers = %q, want %q", got, want)
	}
	members := MarkupMembers()
	delete(members, "prose")
	if !MarkupMembers()["prose"] {
		t.Error("a change of the returned map changed the next result")
	}
}

// TestMarkupMemberNamesDecideTheType checks that no property name has a markup type in one definition and another type
// in another definition, and so the name of a member decides whether its string is a markup value. A markup member
// holds a markup value, and the value of a prop does not.
//
//spec:proves PRR-053.01
func TestMarkupMemberNamesDecideTheType(t *testing.T) {
	c := classifyProperties(loaded().schema)
	for name := range c.markup {
		if c.other[name] {
			t.Errorf("the property %q has a markup type in one definition and another type in another", name)
		}
	}
	members := MarkupMembers()
	for _, name := range []string{"prose", "label", "usage"} {
		if !members[name] {
			t.Errorf("%s is not a markup member", name)
		}
	}
	if members["value"] {
		t.Error("value is a markup member")
	}
}
