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
	"strconv"
	"strings"
	"testing"
)

// TestClosedEnumInSelectedBranch tests [SCC-003.08] and [PRS-014.01]: the entry is at the rejected value.
func TestClosedEnumInSelectedBranch(t *testing.T) {
	doc := catalogWith("", `,"params":[{"id":"p1","select":{"how-many":"seven"}}]`)
	wantEntries(t, failures(t, doc), []string{"$['catalog']['params'][0]['select']['how-many']"})
}

// TestGroupThatHoldsThePropertyOfEachBranch tests [SCC-004.01].
func TestGroupThatHoldsThePropertyOfEachBranch(t *testing.T) {
	doc := catalogWith("", `,"groups":[{"id":"g","title":"G",`+
		`"groups":[{"id":"h","title":"H","controls":[{"id":"c1","title":"C1"}]}],`+
		`"controls":[{"id":"c2","title":"C2"}]}]`)
	wantEntries(t, failures(t, doc), []string{"$['catalog']['groups'][0]"})
}

// TestGroupWithNoDistinguishingProperty tests [SCC-004.02].
func TestGroupWithNoDistinguishingProperty(t *testing.T) {
	doc := catalogWith("", `,"groups":[{"id":"g","title":"G","x":1}]`)
	wantEntries(t, failures(t, doc), []string{"$['catalog']['groups'][0]"}, `"x"`)
}

// TestFaultInTheBranchThatThePropertySelects checks that only the failures of the selected branch of a union count.
func TestFaultInTheBranchThatThePropertySelects(t *testing.T) {
	doc := catalogWith("", `,"groups":[{"id":"g","title":"G","controls":[{"id":"c1"}]}]`)
	wantEntries(t, failures(t, doc), []string{"$['catalog']['groups'][0]['controls'][0]"}, "title")
}

const mappingRest = `"source-resource":{"type":"catalog","href":"https://example.com/s.json"},` +
	`"target-resource":{"type":"catalog","href":"https://example.com/t.json"},` +
	`"maps":[{"uuid":"7e0a4d3c-1f5b-4c9a-b8e2-4a6b0c3f5d60","relationship":"equivalent-to",` +
	`"sources":[{"type":"control","id-ref":"ac-1"}],"targets":[{"type":"control","id-ref":"pr.aa-01"}]}]`

// mappingCollection makes a mapping collection whose mappings member holds the JSON text mappings.
func mappingCollection(mappings string) string {
	return `{"mapping-collection":{"uuid":"5c8e2b1a-9d3f-4a7e-b6c0-2e4f8a1d3b40","metadata":{` + metadataBody + `},` +
		`"provenance":{"method":"human","matching-rationale":"semantic","status":"complete",` +
		`"mapping-description":"d"},"mappings":` + mappings + `}}`
}

const mappings = "$['mapping-collection']['mappings']"

// TestMappingsOneItemWithAFault tests [SCC-005.01].
func TestMappingsOneItemWithAFault(t *testing.T) {
	wantEntries(t, failures(t, mappingCollection(`{`+mappingRest+`}`)), []string{mappings}, "uuid")
}

// TestMappingsListWithAFaultyItem tests [SCC-005.02].
func TestMappingsListWithAFaultyItem(t *testing.T) {
	wantEntries(t, failures(t, mappingCollection(`[{`+mappingRest+`}]`)), []string{mappings + "[0]"}, "uuid")
}

// TestMappingsOfAnotherKind tests [SCC-005.03].
func TestMappingsOfAnotherKind(t *testing.T) {
	wantEntries(t, failures(t, mappingCollection(`"x"`)), []string{mappings})
}

// TestMappingsThatConformPass checks that one item and a list of items both conform.
func TestMappingsThatConformPass(t *testing.T) {
	item := `{"uuid":"6d9f3c2b-0e4a-4b8f-a7d1-3f5a9b2e4c50",` + mappingRest + `}`
	for _, text := range []string{item, `[` + item + `]`} {
		if err := Check(mustTree(t, mappingCollection(text))); err != nil {
			t.Errorf("a conforming mapping collection fails: %v", err)
		}
	}
}

// anyOfHolders returns the pointer of each schema that holds an anyOf keyword.
func anyOfHolders(schema any) []string {
	var out []string
	var walk func(node any, pointer string)
	walkAll := func(node any, pointer string) {
		switch n := node.(type) {
		case map[string]any:
			walk(n, pointer)
		case []any:
			for i, item := range n {
				walk(item, pointer+"/"+strconv.Itoa(i))
			}
		}
	}
	walk = func(node any, pointer string) {
		obj, ok := node.(map[string]any)
		if !ok {
			return
		}
		for key, value := range obj {
			switch key {
			case "properties", "definitions", "patternProperties":
				for name, sub := range value.(map[string]any) {
					walk(sub, pointer+"/"+key+"/"+escape(name))
				}
			case "enum", "const", "default", "examples":
			default:
				if key == "anyOf" {
					out = append(out, pointer)
				}
				walkAll(value, pointer+"/"+escape(key))
			}
		}
	}
	walk(schema, "#")
	slices.Sort(out)
	return out
}

func escape(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}

// unknownAnyOf returns the pointer of each anyOf keyword of the schema that has none of the three kinds.
func unknownAnyOf(schema any, m *model) []string {
	var out []string
	for _, pointer := range anyOfHolders(schema) {
		if _, ok := m.holders[pointer]; !ok {
			out = append(out, pointer)
		}
	}
	return out
}

// TestEachAnyOfHasAKind tests that each of the 41 anyOf keywords of the schema is an object union, an open enum or a
// single-or-many property. A new release of the schema with a fourth kind then fails the test.
func TestEachAnyOfHasAKind(t *testing.T) {
	ck := loaded()
	holders := anyOfHolders(ck.schema)
	if len(holders) != 41 {
		t.Fatalf("the schema has %d anyOf keywords, want 41", len(holders))
	}
	if unknown := unknownAnyOf(ck.schema, ck.model); len(unknown) != 0 {
		t.Errorf("anyOf keywords of no kind: %q", unknown)
	}
	counts := map[anyOfKind]int{}
	for _, h := range ck.model.holders {
		counts[h.kind]++
	}
	if counts[kindUnion] != 13 || counts[kindOpenEnum] != 27 || counts[kindSingleOrMany] != 1 {
		t.Errorf("kinds = %v, want 13 unions, 27 open enums and 1 single-or-many property", counts)
	}
}

// TestAnyOfOfNoKindIsFound checks that the test above fails for a keyword that has no kind.
func TestAnyOfOfNoKindIsFound(t *testing.T) {
	ck := loaded()
	reduced := &model{wrappers: ck.model.wrappers, holders: maps.Clone(ck.model.holders)}
	victim := anyOfHolders(ck.schema)[0]
	delete(reduced.holders, victim)
	unknown := unknownAnyOf(ck.schema, reduced)
	if !slices.Equal(unknown, []string{victim}) {
		t.Errorf("unknown = %q, want [%q]", unknown, victim)
	}
}
