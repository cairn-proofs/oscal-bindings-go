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
	"os"
	"strings"
	"testing"
)

// TestRegexDocumentNamesEachPatternAndEachAffectedCharacter checks docs/regex.md: it names each of the 10 patterns of the
// schema by its place, names metaschema-datatypes.xsd as the reference, and names FF and CR, which the rewrites affect
// [PRS-007.02].
func TestRegexDocumentNamesEachPatternAndEachAffectedCharacter(t *testing.T) {
	data, err := os.ReadFile("../../docs/regex.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	patterns := schemaPatterns(loaded().schema)
	if len(patterns) != 10 {
		t.Fatalf("the schema has %d patterns, want 10", len(patterns))
	}
	for place := range patterns {
		if !strings.Contains(doc, "`"+place+"`") {
			t.Errorf("docs/regex.md does not name the pattern at %s", place)
		}
	}
	if !strings.Contains(doc, "metaschema-datatypes.xsd") {
		t.Error("docs/regex.md does not name metaschema-datatypes.xsd as the reference")
	}
	for _, character := range []string{"FF", "CR"} {
		if !strings.Contains(doc, character) {
			t.Errorf("docs/regex.md does not name the affected character %s", character)
		}
	}
}

// catalogWithGroupID makes a catalog with one group that has the given id. The id is a TokenDatatype value, which the
// pattern with the Unicode property classes \p{L} and \p{N} constrains.
func catalogWithGroupID(t *testing.T, id string) string {
	t.Helper()
	return catalogWith("", `,"groups":[{"id":`+quote(t, id)+`,"title":"G"}]`)
}

// TestUnicodePropertyPattern tests [PRS-007.01] and [PRS-007.03]: the mapped pattern accepts a letter outside ASCII, and
// rejects what the pattern rejects.
func TestUnicodePropertyPattern(t *testing.T) {
	for _, id := range []string{"été", "É1", "名前", "_x", "a.b-c_d", "x٣"} {
		if err := Check(mustTree(t, catalogWithGroupID(t, id))); err != nil {
			t.Errorf("the id %q fails: %v", id, err)
		}
	}
	const location = "$['catalog']['groups'][0]['id']"
	for _, id := range []string{"1é", "é!", "é é", "-é", "", "é\n"} {
		t.Run("rejects "+id, func(t *testing.T) {
			wantEntries(t, failures(t, catalogWithGroupID(t, id)), []string{location})
		})
	}
}
