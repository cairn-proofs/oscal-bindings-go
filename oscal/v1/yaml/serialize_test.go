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

package yaml_test

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	goyaml "go.yaml.in/yaml/v4"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
	"github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
)

// absentFieldsCatalog is a valid catalog with absent optional fields in both forms: a nil pointer and an empty list
// that is not nil. The empty lists have no item, so the encoder must omit them [SER-001.04]. The statement part has
// only its name, because the constraint manifest requires a control to have a statement part or a status property.
var absentFieldsCatalog = &oscal.CatalogDocument{
	Catalog: oscal.Catalog{
		Uuid: "11111111-1111-4111-8111-111111111111",
		Metadata: oscal.Metadata{
			Title:        "Example",
			LastModified: "2024-01-02T03:04:05Z",
			Version:      "1.0",
			OscalVersion: "1.2.3",
		},
		Params: []oscal.Parameter{},
		Controls: []oscal.Control{{
			Id:    "c1",
			Title: "T",
			Props: []oscal.Property{},
			Parts: []oscal.Part{{Name: "statement"}},
		}},
	},
}

// jsonNulls returns the JSON Pointer location of each null value in the JSON text data, in document order. It fails
// the test when data is not JSON.
func jsonNulls(t *testing.T, data []byte) []string {
	t.Helper()
	tree, err := jsontree.Parse(data)
	if err != nil {
		t.Fatalf("parse JSON output: %v", err)
	}
	var nulls []string
	var walk func(v jsontree.Value, path string)
	walk = func(v jsontree.Value, path string) {
		switch v := v.(type) {
		case jsontree.Null:
			nulls = append(nulls, path)
		case jsontree.Array:
			for i, item := range v {
				walk(item, path+"/"+strconv.Itoa(i))
			}
		case jsontree.Object:
			for _, m := range v {
				walk(m.Value, path+"/"+m.Key)
			}
		}
	}
	walk(tree, "")
	return nulls
}

// yamlNulls returns the JSON Pointer location of each null scalar in the YAML document data, in document order. A
// quoted scalar is a string, not a null, also when its text is "null". It fails the test when data is not a YAML
// document.
func yamlNulls(t *testing.T, data []byte) []string {
	t.Helper()
	var root goyaml.Node
	if err := goyaml.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse YAML output: %v", err)
	}
	var nulls []string
	var walk func(n *goyaml.Node, path string)
	walk = func(n *goyaml.Node, path string) {
		switch n.Kind {
		case goyaml.DocumentNode, goyaml.StreamNode:
			for _, child := range n.Content {
				walk(child, path)
			}
		case goyaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				walk(n.Content[i+1], path+"/"+n.Content[i].Value)
			}
		case goyaml.SequenceNode:
			for i, child := range n.Content {
				walk(child, path+"/"+strconv.Itoa(i))
			}
		case goyaml.ScalarNode:
			if n.ShortTag() == "!!null" {
				nulls = append(nulls, path)
			}
		case goyaml.AliasNode:
			walk(n.Alias, path)
		}
	}
	walk(&root, "")
	return nulls
}

// TestNoSerializationPathWritesNull serializes a built catalog and each valid JSON document of the pinned corpus
// through the four serialization paths, and checks that each output holds no null value. The built catalog has both
// forms of an absent optional field, a nil pointer and an empty list, at three levels of nesting. The test parses the
// compact output of the built catalog to check that it is a valid document.
//
//spec:proves SER-001.04
func TestNoSerializationPathWritesNull(t *testing.T) {
	docs := map[string]oscal.OscalDocument{"built-catalog": absentFieldsCatalog}
	for name, data := range corpusDocuments(t) {
		doc, err := oscal.Parse(data)
		if err != nil {
			t.Fatalf("%s: parse: %v", name, err)
		}
		docs[name] = doc
	}
	for name, doc := range docs {
		t.Run(name, func(t *testing.T) {
			pretty, err := oscal.Serialize(doc)
			if err != nil {
				t.Fatalf("pretty: %v", err)
			}
			compact, err := oscal.Serialize(doc, oscal.Compact())
			if err != nil {
				t.Fatalf("compact: %v", err)
			}
			marshaled, err := json.Marshal(doc)
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			yamlOut, err := yaml.Serialize(doc)
			if err != nil {
				t.Fatalf("yaml: %v", err)
			}
			if name == "built-catalog" {
				if _, err := oscal.Parse(compact); err != nil {
					t.Fatalf("parse of the compact output: %v", err)
				}
			}
			for _, out := range []struct {
				name  string
				data  []byte
				nulls func(*testing.T, []byte) []string
			}{
				{"pretty", pretty, jsonNulls},
				{"compact", compact, jsonNulls},
				{"json.Marshal", marshaled, jsonNulls},
				{"yaml", yamlOut, yamlNulls},
			} {
				for _, loc := range out.nulls(t, out.data) {
					t.Errorf("%s: null at %s", out.name, loc)
				}
			}
		})
	}
}

// TestNullHelpersFindEachNull checks that jsonNulls finds each null of a JSON text and that yamlNulls finds each null
// of a YAML text and does not take a quoted "null" string for a null.
func TestNullHelpersFindEachNull(t *testing.T) {
	if got, want := strings.Join(jsonNulls(t, []byte(`{"a":[1,null],"b":null}`)), ","), "/a/1,/b"; got != want {
		t.Errorf("jsonNulls = %q, want %q", got, want)
	}
	if got, want := strings.Join(yamlNulls(t, []byte("a: [1, null]\nb: ~\n")), ","), "/a/1,/b"; got != want {
		t.Errorf("yamlNulls = %q, want %q", got, want)
	}
	if got := yamlNulls(t, []byte(`a: "null"`)); len(got) != 0 {
		t.Errorf("yamlNulls of a string = %q, want no location", got)
	}
}

// TestNullHelpersWalkNestedValues checks the recursive traversal through mappings and objects. It also checks that a
// string whose text is "null" is not a null in either format.
func TestNullHelpersWalkNestedValues(t *testing.T) {
	t.Run("JSON", func(t *testing.T) {
		in := []byte(`{"root":{"list":[1,null,"null"],"text":"null"},"other":{"leaf":null}}`)
		if got, want := strings.Join(jsonNulls(t, in), ","), "/root/list/1,/other/leaf"; got != want {
			t.Errorf("jsonNulls = %q, want %q", got, want)
		}
	})
	t.Run("YAML", func(t *testing.T) {
		in := []byte("root:\n  list:\n    - 1\n    - null\n    - \"null\"\n  text: \"null\"\n" +
			"other:\n  leaf: ~\n")
		if got, want := strings.Join(yamlNulls(t, in), ","), "/root/list/1,/other/leaf"; got != want {
			t.Errorf("yamlNulls = %q, want %q", got, want)
		}
	})
}

func TestSerializeKeepsTheStringForm(t *testing.T) { // YOP-005.01
	doc, err := oscal.Parse([]byte(catalogJSON))
	if err != nil {
		t.Fatal(err)
	}
	out, err := yaml.Serialize(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "\n    \"version\": \"1.0\"\n") {
		t.Errorf("output does not hold the line %q:\n%s", `    "version": "1.0"`, out)
	}
	back, err := yaml.Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	cat, ok := back.(*oscal.CatalogDocument)
	if !ok || cat.Catalog.Metadata.Version != "1.0" {
		t.Errorf("Parse of the output gave %#v, want the version 1.0", back)
	}
}

func TestSerializeThenParseRoundTrips(t *testing.T) { // YOP-005.02
	for name, data := range corpusDocuments(t) {
		t.Run(name, func(t *testing.T) {
			doc, err := oscal.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			out, err := yaml.Serialize(doc)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(out), "null") && !strings.Contains(string(data), "null") {
				t.Errorf("output holds null that the document does not hold")
			}
			back, err := yaml.Parse(out)
			if err != nil {
				t.Fatalf("Parse of the output: %v\n%s", err, out)
			}
			requireEqualDocuments(t, back, doc)
			// The output is a stable form: writing the result again gives the same text.
			again, err := yaml.Serialize(back)
			if err != nil {
				t.Fatal(err)
			}
			if string(again) != string(out) {
				t.Error("a second Serialize gave other text")
			}
		})
	}
}

func TestSerializeNilDocument(t *testing.T) { // YOP-005.03
	out, err := yaml.Serialize(nil)
	if err == nil || out != nil {
		t.Errorf("Serialize(nil) = %q, %v, want an error and no output", out, err)
	}
	_, want := oscal.Serialize(nil)
	if err != nil && want != nil && err.Error() != want.Error() {
		t.Errorf("error %q, want the error of oscal.Serialize %q", err, want)
	}
}

func TestSerializeForm(t *testing.T) {
	doc, err := oscal.Parse([]byte(catalogJSON))
	if err != nil {
		t.Fatal(err)
	}
	out, err := yaml.Serialize(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := `"catalog":
  "uuid": "11111111-1111-4111-8111-111111111111"
  "metadata":
    "title": "Example"
    "last-modified": "2024-01-02T03:04:05Z"
    "version": "1.0"
    "oscal-version": "1.2.3"
`
	if string(out) != want {
		t.Errorf("Serialize =\n%s\nwant\n%s", out, want)
	}
}

// propsYAML returns a catalog whose metadata holds a property for each item of values. The item is the YAML text of the
// value of the property. The properties have a namespace of their own, so the constraints on the names of the NIST
// namespace do not apply.
func propsYAML(values []string) string {
	var b strings.Builder
	b.WriteString(catalogYAML + "    props:\n")
	for i, v := range values {
		b.WriteString("      - name: p" + strconv.Itoa(i) + "\n        ns: https://example.com/ns\n        value: " + v + "\n")
	}
	return b.String()
}

func TestAliasNodeLimit(t *testing.T) {
	t.Run("aliases that expand past the limit", func(t *testing.T) { // YOP-006.01
		var b strings.Builder
		b.WriteString("l0: &l0 [a]\n")
		for level := 1; level <= 7; level++ {
			b.WriteString("l" + strconv.Itoa(level) + ": &l" + strconv.Itoa(level) + " [")
			for i := range 10 {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString("*l" + strconv.Itoa(level-1))
			}
			b.WriteString("]\n")
		}
		doc, err := yaml.Parse([]byte(catalogYAML + b.String()))
		oe := requireParseFault(t, doc, err)
		if oe.Limit != "yaml-alias-nodes" {
			t.Errorf("limit %q, want yaml-alias-nodes", oe.Limit)
		}
	})
	t.Run("many aliases under the limit", func(t *testing.T) { // YOP-006.02
		values := []string{"&v text"}
		for i := 1; i < 500; i++ {
			values = append(values, "*v")
		}
		doc, err := yaml.Parse([]byte(propsYAML(values)))
		if err != nil {
			t.Fatal(err)
		}
		cat := doc.(*oscal.CatalogDocument)
		if n := len(cat.Catalog.Metadata.Props); n != 500 {
			t.Errorf("the catalog has %d properties, want 500", n)
		}
	})
}

func TestDepthLimit(t *testing.T) {
	t.Run("nesting over the limit", func(t *testing.T) { // YOP-007.01
		in := strings.Repeat("[", 1001) + strings.Repeat("]", 1001)
		doc, err := yaml.Parse([]byte(in))
		oe := requireParseFault(t, doc, err)
		if oe.Limit != "json-depth" {
			t.Errorf("limit %q, want json-depth", oe.Limit)
		}
	})
	t.Run("nesting over the limit through an alias", func(t *testing.T) { // YOP-007.02
		in := "a: &x " + strings.Repeat("[", 600) + strings.Repeat("]", 600) + "\n" +
			"b: " + strings.Repeat("[", 500) + "*x" + strings.Repeat("]", 500) + "\n"
		doc, err := yaml.Parse([]byte(in))
		oe := requireParseFault(t, doc, err)
		if oe.Limit != "json-depth" {
			t.Errorf("limit %q, want json-depth", oe.Limit)
		}
	})
}

func TestAliasByteLimit(t *testing.T) { // YOP-008.01
	values := []string{`&v "` + strings.Repeat("x", 1<<20) + `"`}
	for range 100 {
		values = append(values, "*v")
	}
	doc, err := yaml.Parse([]byte(propsYAML(values)))
	oe := requireParseFault(t, doc, err)
	if oe.Limit != "yaml-alias-bytes" {
		t.Errorf("limit %q, want yaml-alias-bytes", oe.Limit)
	}
}

func TestScalarTypeFromTheSchema(t *testing.T) { // YML-004.01, YML-004.02, YML-004.03, YML-010.01
	doc, err := yaml.Parse([]byte(propsYAML([]string{"1.10", "yes", "null", `!!int 7`})))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range doc.(*oscal.CatalogDocument).Catalog.Metadata.Props {
		got = append(got, p.Value)
	}
	if want := []string{"1.10", "yes", "null", "7"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("property values %q, want %q", got, want)
	}
}

func TestGrammarErrorHasALocation(t *testing.T) { // YML-010.01
	in := "system-security-plan:\n  system-implementation:\n    components:\n      - protocols:\n" +
		"          - port-ranges:\n              - start: 0x1BB\n"
	doc, err := yaml.Parse([]byte(in))
	if doc != nil || err == nil {
		t.Fatalf("Parse = %v, %v, want an error", doc, err)
	}
	var found bool
	if oe, ok := errors.AsType[*oscal.Error](err); ok {
		for _, e := range oe.Entries {
			if strings.HasSuffix(e.Location, "['port-ranges'][0]['start']") {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("no entry at the start of the first port range: %v", err)
	}
}

func TestSerializeScalarAndArrayForms(t *testing.T) {
	t.Run("number text", func(t *testing.T) {
		doc, err := yaml.Parse(corpusFile(t, "documents/valid/number-scalars.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		out, err := yaml.Serialize(doc)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range []string{`"start": 443.0`, `"end": 443`} {
			if !strings.Contains(string(out), line) {
				t.Errorf("output does not hold %q:\n%s", line, out)
			}
		}
	})

	t.Run("booleans", func(t *testing.T) {
		in := string(corpusFile(t, "documents/valid/boolean-scalar.yaml"))
		for _, value := range []string{"true", "false"} {
			t.Run(value, func(t *testing.T) {
				text := strings.Replace(in, "as-is: true", "as-is: "+value, 1)
				doc, err := yaml.Parse([]byte(text))
				if err != nil {
					t.Fatal(err)
				}
				out, err := yaml.Serialize(doc)
				if err != nil {
					t.Fatal(err)
				}
				if want := `"as-is": ` + value; !strings.Contains(string(out), want) {
					t.Errorf("output does not hold %q:\n%s", want, out)
				}
				if quoted := `"as-is": "` + value + `"`; strings.Contains(string(out), quoted) {
					t.Errorf("output holds the boolean %s as a string:\n%s", value, out)
				}
			})
		}
	})

	t.Run("an empty array", func(t *testing.T) {
		doc := &oscal.ProfileDocument{Profile: oscal.Profile{
			Uuid: "22222222-2222-4222-8222-222222222222",
			Metadata: oscal.Metadata{
				Title:        "Empty imports",
				LastModified: "2024-01-02T03:04:05Z",
				Version:      "1.0",
				OscalVersion: "1.2.3",
			},
			Imports: []oscal.Import{},
		}}
		out, err := yaml.Serialize(doc)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), `"imports": []`) {
			t.Errorf("output does not hold an empty array as []:\n%s", out)
		}
	})

	t.Run("a long string stays on one line", func(t *testing.T) {
		doc, err := yaml.Parse([]byte(catalogYAML))
		if err != nil {
			t.Fatal(err)
		}
		long := strings.Repeat("0123456789", 30)
		doc.(*oscal.CatalogDocument).Catalog.Metadata.Title = long
		out, err := yaml.Serialize(doc)
		if err != nil {
			t.Fatal(err)
		}
		if want := `"title": "` + long + `"`; !strings.Contains(string(out), want) {
			t.Errorf("output does not hold the long title on one line:\n%s", out)
		}
	})
}
