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
	"fmt"
	"io/fs"
	"maps"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/followup"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/nistcatalog"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// manifestTypes reads the types of names.json.
func manifestTypes(t *testing.T) []namesEntry {
	t.Helper()
	var manifest struct {
		Types []namesEntry `json:"types"`
	}
	if err := json.Unmarshal(namesJSON, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest.Types
}

// TestElementTypesAreTheExpectedList compares ElementTypes with expected/element-types.json of the pinned archive
// [EOP-001].
func TestElementTypesAreTheExpectedList(t *testing.T) {
	var want []string
	if err := json.Unmarshal(corpusFile(t, pinnedArchive(t), "expected/element-types.json"), &want); err != nil {
		t.Fatal(err)
	}
	if got := ElementTypes(); !slices.Equal(got, want) {
		t.Errorf("ElementTypes differs from expected/element-types.json: got %d names, want %d", len(got), len(want))
	}
}

// TestElementTypesAreSorted checks that the list has 244 sorted names, one for each type of the manifest.
func TestElementTypesAreSorted(t *testing.T) {
	got := ElementTypes()
	if len(got) != 244 || len(got) != len(manifestTypes(t)) {
		t.Errorf("ElementTypes has %d names, want 244, one for each type", len(got))
	}
	if !slices.IsSorted(got) {
		t.Error("ElementTypes is not in code-point order")
	}
	if len(slices.Compact(slices.Clone(got))) != len(got) {
		t.Error("ElementTypes has a name twice")
	}
}

// TestElementInfo checks the kind and the item of three types and the answer for an unknown name.
func TestElementInfo(t *testing.T) {
	cases := []struct {
		name, kind, item string
		ok               bool
	}{
		{"hash", "object", "", true},
		{"mapping-collection-mappings", "single-or-many", "mapping", true},
		{"hash-algorithm", "enum", "", true},
		{"oscal-document", "document-union", "", true},
		{"Hash", "", "", false},
		{"no-such-element", "", "", false},
	}
	for _, c := range cases {
		kind, item, ok := ElementInfo(c.name)
		if kind != c.kind || item != c.item || ok != c.ok {
			t.Errorf("ElementInfo(%q) = %q, %q, %v; want %q, %q, %v", c.name, kind, item, ok, c.kind, c.item, c.ok)
		}
	}
}

// withoutDescriptions gives a copy of a raw schema with no title and no description at its top level.
func withoutDescriptions(raw any) any {
	m, ok := raw.(map[string]any)
	if !ok {
		return raw
	}
	c := maps.Clone(m)
	delete(c, "title")
	delete(c, "description")
	return c
}

// TestSitesOfATypeHoldOneSchema resolves each site of each type, and compares the raw schemas of the sites of a type
// that has more than one. For an open enum, the schema that the check uses is the holder of the site, so the test
// compares the holders and ignores their title and description.
func TestSitesOfATypeHoldOneSchema(t *testing.T) {
	ck := loaded()
	branch := regexp.MustCompile(`^(.*)/anyOf/[0-9]+$`)
	several := 0
	for _, typ := range manifestTypes(t) {
		var schemas []any
		for _, site := range typ.Sites {
			target := site
			if typ.Kind == "enum" && !typ.Closed {
				match := branch.FindStringSubmatch(site)
				if match == nil {
					t.Fatalf("the site %q of the open enum %s is not a branch of an anyOf", site, typ.Name)
				}
				target = match[1]
			}
			raw := lookup(ck.schema, target)
			if raw == nil {
				t.Errorf("the site %s of %s does not resolve", target, typ.Name)
				continue
			}
			if typ.Kind == "enum" && !typ.Closed {
				raw = withoutDescriptions(raw)
			}
			schemas = append(schemas, raw)
		}
		if len(typ.Sites) > 1 {
			several++
		}
		for i := 1; i < len(schemas); i++ {
			if !reflect.DeepEqual(schemas[0], schemas[i]) {
				t.Errorf("%s: the schema of the site %s differs from the schema of the site %s", typ.Name, typ.Sites[i], typ.Sites[0])
			}
		}
	}
	if several != 10 {
		t.Errorf("%d types have more than one site, want 10", several)
	}
}

// checkElement runs CheckElement on JSON text and returns the locations of the failures.
func checkElement(t *testing.T, typeName, text string) []string {
	t.Helper()
	failures, err := CheckElement(typeName, mustTree(t, text))
	if err != nil {
		t.Fatal(err)
	}
	return failureLocations(failures)
}

func failureLocations(failures []oscalerr.Failure) []string {
	var out []string
	for _, f := range failures {
		out = append(out, f.Location)
	}
	return out
}

func wantLocations(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("locations = %v, want %v", got, want)
	}
}

// TestEverySchemaOfAnElementTypeCompiles checks that load compiles the schema of each of the 244 types.
func TestEverySchemaOfAnElementTypeCompiles(t *testing.T) {
	ck := loaded()
	if len(ck.elements) != 244 {
		t.Fatalf("the checker has the schema of %d types, want 244", len(ck.elements))
	}
	for name, es := range ck.elements {
		if es.schema == nil && name != "oscal-document" {
			t.Errorf("the type %s has no schema", name)
		}
	}
}

// TestUnknownElementTypeIsAnError checks that a name that the table does not have is an error of the caller.
func TestUnknownElementTypeIsAnError(t *testing.T) {
	if _, err := CheckElement("no-such-element", mustTree(t, `{}`)); err == nil {
		t.Error("CheckElement accepted a type that is not in the table")
	}
}

// valuesOfEachKind has one value of each JSON kind.
var valuesOfEachKind = []string{`null`, `true`, `5`, `"seven"`, `[]`, `{}`}

// TestRejectedValueFailsAtTheElement checks, for each of the 244 types and a value of each JSON kind, that a value that
// the schema does not accept gives at least one failure at $[0], and no failure outside the element [SCC-007.01 to
// SCC-007.03]. For a type of the kind object, document or union, a value that is not an object gives exactly one
// failure.
func TestRejectedValueFailsAtTheElement(t *testing.T) {
	for _, name := range ElementTypes() {
		kind, _, _ := ElementInfo(name)
		rejected := 0
		for _, text := range valuesOfEachKind {
			failures, err := CheckElement(name, mustTree(t, text))
			if err != nil {
				t.Fatal(err)
			}
			if len(failures) == 0 {
				continue
			}
			rejected++
			if !slices.Contains(failureLocations(failures), "$[0]") {
				t.Errorf("%s, %s: no failure at $[0]: %v", name, text, failures)
			}
			for _, f := range failures {
				if f.Location != "$[0]" && !strings.HasPrefix(f.Location, "$[0][") {
					t.Errorf("%s, %s: the location %s is not in the element", name, text, f.Location)
				}
			}
			objectKind := kind == "object" || kind == "document" || kind == "union" || kind == "document-union"
			if objectKind && text != `{}` && len(failures) != 1 {
				t.Errorf("%s, %s: %d failures, want exactly one: %v", name, text, len(failures), failures)
			}
		}
		if rejected == 0 {
			t.Errorf("%s: the schema accepts a value of each JSON kind", name)
		}
	}
}

// TestSchemaConformanceScenarios has one test for each scenario of SCC-006 and SCC-007.
func TestSchemaConformanceScenarios(t *testing.T) {
	archive := pinnedArchive(t)
	catalog := string(corpusFile(t, archive, "documents/valid/catalog.json"))
	cases := []struct {
		name     string
		typeName string
		text     string
		want     []string
	}{
		{"SCC-006.01 off-list value of an open enum", "hash-algorithm", `"not-a-listed-algorithm"`, nil},
		{"SCC-006.02 value outside a closed enum", "parameter-selection-how-many", `"seven"`, []string{"$[0]"}},
		{"SCC-006.03 nested-union branch", "parameter", `{"id":"p","select":{"how-many":"seven"}}`,
			[]string{"$[0]['select']['how-many']"}},
		{"SCC-006.04 list with a faulty item", "mapping-collection-mappings", `[` +
			`{"uuid":"55555555-5555-4555-8555-555555555555","source-resource":{"type":"catalog","href":"a"},` +
			`"target-resource":{"type":"catalog","href":"b"},"maps":[{"uuid":"77777777-7777-4777-8777-777777777777",` +
			`"relationship":"equivalent-to","sources":[{"type":"control","id-ref":"a"}],"targets":[{"type":"control","id-ref":"b"}]}]},` +
			`{"source-resource":{"type":"catalog","href":"a"},"target-resource":{"type":"catalog","href":"b"},` +
			`"maps":[{"uuid":"88888888-8888-4888-8888-888888888888","relationship":"equivalent-to",` +
			`"sources":[{"type":"control","id-ref":"a"}],"targets":[{"type":"control","id-ref":"b"}]}]}]`,
			[]string{"$[0][1]"}},
		{"SCC-006.05 root with no document type", "oscal-document", `{"title":"t"}`, []string{"$[0]"}},
		{"SCC-006.06 root with two document types", "oscal-document", `{"catalog":{},"profile":{}}`, []string{"$[0]"}},
		{"SCC-006.07 document type", "catalog-document", catalog, nil},
		{"SCC-007.01 string for a union variant", "parameter-with-select", `"x"`, []string{"$[0]"}},
		{"SCC-007.02 number for a document type", "catalog-document", `5`, []string{"$[0]"}},
		{"SCC-007.03 array for an object type", "hash", `[]`, []string{"$[0]"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := checkElement(t, c.typeName, c.text)
			if len(c.want) == 0 {
				if len(got) != 0 {
					t.Errorf("locations = %v, want none", got)
				}
				return
			}
			wantLocations(t, got, c.want...)
		})
	}
}

// TestFailureOfAnElementKeepsTheMessage checks that the failure of an element carries the message of the schema check.
func TestFailureOfAnElementKeepsTheMessage(t *testing.T) {
	failures, err := CheckElement("hash", mustTree(t, `{"algorithm":"SHA-256"}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 1 || failures[0].Location != "$[0]" || !strings.Contains(failures[0].Message, `"value"`) {
		t.Errorf("failures = %+v, want one failure at $[0] that names the property value", failures)
	}
}

// nistElementKeys maps a key of the NIST catalog to the element type of its items.
var nistElementKeys = map[string]string{
	"groups": "catalog-group", "controls": "control", "parts": "part", "props": "property", "links": "link",
	"params": "parameter", "roles": "metadata-role", "parties": "metadata-party", "revisions": "metadata-revision",
	"responsible-parties": "responsible-party", "resources": "back-matter-resource",
}

// TestPositiveElements checks that elements that conform to the schema pass the check: the elements of the corpus, each
// valid document of the corpus as its -document type and as oscal-document, its body as the body type, and the elements
// of the NIST catalog that a list of key names selects. The test lists the types that it does not cover. It claims no
// positive check for them.
func TestPositiveElements(t *testing.T) {
	archive := pinnedArchive(t)
	covered := map[string]bool{}
	pass := func(t *testing.T, typeName string, element jsontree.Value) {
		t.Helper()
		covered[typeName] = true
		failures, err := CheckElement(typeName, element)
		if err != nil {
			t.Fatal(err)
		}
		if len(failures) != 0 {
			t.Errorf("%s: a conforming element fails: %+v", typeName, failures[0])
		}
	}
	t.Run("elements of the corpus", func(t *testing.T) {
		n := 0
		for _, c := range corpusCases(t, archive) {
			if c.Operation != "validate-element" || c.ExpectedCategory != "" || len(c.ExpectedLocations) > 0 {
				continue
			}
			n++
			pass(t, c.ElementType, mustTree(t, string(corpusFile(t, archive, c.Input))))
		}
		if n < 7 {
			t.Errorf("checked %d elements of the corpus, want at least 7", n)
		}
	})
	t.Run("documents of the corpus", func(t *testing.T) {
		names, err := fs.Glob(archive, path.Join("corpus", specpin.Release(), "documents/valid/*.json"))
		if err != nil || len(names) == 0 {
			t.Fatalf("no valid documents: %v", err)
		}
		for _, name := range names {
			t.Run(path.Base(name), func(t *testing.T) {
				if issue, ok := followup.Documents[path.Join("documents/valid", path.Base(name))]; ok {
					t.Skipf("issue #%d", issue)
				}
				root, _ := mustTree(t, string(mustRead(t, archive, name))).(jsontree.Object)
				if len(root) != 1 && (len(root) != 2 || root[0].Key != "$schema") {
					return
				}
				for _, m := range root {
					if _, _, ok := ElementInfo(m.Key + "-document"); !ok {
						continue
					}
					pass(t, "oscal-document", jsontree.Object{m})
					pass(t, m.Key+"-document", jsontree.Object{m})
					pass(t, m.Key, m.Value)
				}
			})
		}
	})
	t.Run("elements of the NIST catalog", func(t *testing.T) {
		data, err := nistcatalog.Bytes()
		if err != nil {
			t.Skip(err)
		}
		tree, err := jsontree.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		var visit func(key string, v jsontree.Value)
		visit = func(key string, v jsontree.Value) {
			switch v := v.(type) {
			case jsontree.Object:
				for _, m := range v {
					visit(m.Key, m.Value)
				}
			case jsontree.Array:
				if typeName, ok := nistElementKeys[key]; ok {
					for _, item := range v {
						pass(t, typeName, item)
					}
				}
				for _, item := range v {
					visit(key, item)
				}
			}
		}
		catalog := tree.(jsontree.Object)[0].Value.(jsontree.Object)
		for _, m := range catalog {
			if m.Key == "metadata" || m.Key == "back-matter" {
				pass(t, m.Key, m.Value)
			}
		}
		visit("catalog", catalog)
	})
	var uncovered []string
	for _, name := range ElementTypes() {
		if !covered[name] {
			uncovered = append(uncovered, name)
		}
	}
	t.Logf("%d of %d types have a positive check; the types with none: %s", len(covered), len(ElementTypes()),
		fmt.Sprint(uncovered))
}

func mustRead(t *testing.T, archive fs.FS, name string) []byte {
	t.Helper()
	data, err := fs.ReadFile(archive, name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
