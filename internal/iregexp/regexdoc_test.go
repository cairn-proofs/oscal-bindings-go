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

package iregexp

import (
	"os"
	"strings"
	"testing"
)

// TestRegexDocumentStatesTheMapping checks the section "I-Regexp" of docs/regex.md. It names RFC 9485, says that the
// mapping is a checking implementation, names each of the five rules by its output, states the limit of 1000 for a
// count, and names the source of the Unicode tables.
func TestRegexDocumentStatesTheMapping(t *testing.T) {
	data, err := os.ReadFile("../../docs/regex.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	_, section, found := strings.Cut(doc, "\n## I-Regexp\n")
	if !found {
		t.Fatal(`docs/regex.md has no section "I-Regexp"`)
	}
	if i := strings.Index(section, "\n## "); i >= 0 {
		section = section[:i]
	}
	section = strings.Join(strings.Fields(section), " ") // a change of the line breaks does not matter
	for _, c := range []struct{ what, text string }{
		{"the reference", "RFC 9485"},
		{"the checking implementation", "checking implementation"},
		{"rule 1, the full match", `\A(?:`},
		{"rule 1, the end of the match", `)\z`},
		{"rule 2, the hex form of a character", `\x{H}`},
		{"rule 2, the anchors", "`^`, `$`"},
		{"rule 3, the dot", `[^\n\r]`},
		{"rule 4, the category escape", `\p{X}`},
		{"rule 5, the reversed range", "a reversed range"},
		{"rule 5, the reversed count", "a reversed count"},
		{"the limit for a count", "1000"},
		{"the source of the Unicode tables", "`unicode` package of the Go release"},
	} {
		if !strings.Contains(section, c.text) {
			t.Errorf("the section %q of docs/regex.md does not state %s: it lacks %q", "I-Regexp", c.what, c.text)
		}
	}
}
