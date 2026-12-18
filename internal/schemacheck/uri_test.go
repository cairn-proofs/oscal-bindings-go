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
	"encoding/json"
	"testing"
)

// quote makes the JSON text of a string.
func quote(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// catalogWithHref makes a catalog whose only resource has one rlink with the given href.
func catalogWithHref(t *testing.T, href string) string {
	t.Helper()
	return catalogWith("", `,"back-matter":{"resources":[{"uuid":"7b1c3d52-8e4f-4a6b-9c0d-2e5f6a7b8c91",`+
		`"rlinks":[{"href":`+quote(t, href)+`}]}]}`)
}

// catalogWithNS makes a catalog whose metadata has one property with the given ns.
func catalogWithNS(t *testing.T, ns string) string {
	t.Helper()
	return catalogWith(`,"props":[{"name":"x","ns":`+quote(t, ns)+`,"value":"v"}]`, "")
}

// TestURIParseScenarios tests [PRS-017.01] to [PRS-017.07] and [PRS-017.10] to [PRS-017.13] through Check, with a
// catalog as input.
func TestURIParseScenarios(t *testing.T) {
	const href = "$['catalog']['back-matter']['resources'][0]['rlinks'][0]['href']"
	const ns = "$['catalog']['metadata']['props'][0]['ns']"
	rejected := []struct {
		id, doc, location string
	}{
		{"PRS-017.01", catalogWithHref(t, "a b"), href},
		{"PRS-017.02", catalogWithHref(t, "%zz"), href},
		{"PRS-017.03", catalogWithHref(t, "http://[x"), href},
		{"PRS-017.04", catalogWithHref(t, "#a "), href},
		{"PRS-017.05", catalogWithHref(t, "java\tscript:alert(1)"), href},
		{"PRS-017.06", catalogWithNS(t, "http://exa mple.org"), ns},
		{"PRS-017.10", catalogWithHref(t, "http://é.example/"), href},
		{"PRS-017.11", catalogWithHref(t, `/a\b`), href},
		{"PRS-017.12", catalogWithHref(t, "#a\n"), href},
		{"PRS-017.13", catalogWithNS(t, "http:"), ns},
	}
	for _, c := range rejected {
		t.Run(c.id, func(t *testing.T) {
			wantEntries(t, failures(t, c.doc), []string{c.location})
		})
	}
	t.Run("PRS-017.07", func(t *testing.T) {
		var rlinks string
		for i, h := range []string{"#a", "../x", "a%20b", "./a:b", "//h/p", "?q", "https://example.org/a",
			"ftp://u:pw@h:21/x", "http://[::1]/", ""} {
			if i > 0 {
				rlinks += ","
			}
			rlinks += `{"href":` + quote(t, h) + `}`
		}
		doc := catalogWith(`,"props":[{"name":"a","ns":"https://example.org/ns","value":"v"},`+
			`{"name":"b","ns":"urn:example:ns","value":"v"}]`, `,"back-matter":{"resources":[`+
			`{"uuid":"7b1c3d52-8e4f-4a6b-9c0d-2e5f6a7b8c91","rlinks":[`+rlinks+`]}]}`)
		if err := Check(mustTree(t, doc)); err != nil {
			t.Errorf("a catalog with valid references fails: %v", err)
		}
	})
}
