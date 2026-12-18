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
	"errors"
	"strconv"
	"strings"
	"testing"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
	"github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
)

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
			for i := 0; i < 10; i++ {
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
	for i := 0; i < 100; i++ {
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
	var oe *oscal.Error
	if errors.As(err, &oe) {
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
