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

package oscal

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
)

func parsedMinimalCatalog(t *testing.T) *CatalogDocument {
	t.Helper()
	doc, err := Parse([]byte(minimalCatalog))
	if err != nil {
		t.Fatal(err)
	}
	return doc.(*CatalogDocument)
}

func TestSerializeDefaultIsThePrettyForm(t *testing.T) { // OPS-005.01
	out, err := Serialize(parsedMinimalCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n" +
		"  \"catalog\": {\n" +
		"    \"uuid\": \"11111111-1111-4111-8111-111111111111\",\n" +
		"    \"metadata\": {\n" +
		"      \"title\": \"T\",\n" +
		"      \"last-modified\": \"2024-01-02T03:04:05Z\",\n" +
		"      \"version\": \"1\",\n" +
		"      \"oscal-version\": \"1.2.3\"\n" +
		"    }\n" +
		"  }\n" +
		"}"
	if string(out) != want {
		t.Errorf("Serialize =\n%s\nwant\n%s", out, want)
	}
}

func TestSerializeCompactOnRequest(t *testing.T) { // OPS-005.02
	doc := parsedMinimalCatalog(t)
	pretty, err := Serialize(doc)
	if err != nil {
		t.Fatal(err)
	}
	compact, err := Serialize(doc, Compact())
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(string(compact), "\n\t") || strings.Contains(string(compact), ": ") || strings.Contains(string(compact), ", ") {
		t.Errorf("the compact output has white space outside strings: %s", compact)
	}
	cp, err := canonical.JSON(pretty)
	if err != nil {
		t.Fatal(err)
	}
	cc, err := canonical.JSON(compact)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(cp, cc) {
		t.Error("the default output and the compact output have different canonical forms")
	}
}

func TestSerializeNilDocument(t *testing.T) { // OPS-005.03
	for name, doc := range map[string]OscalDocument{
		"nil interface": nil,
		"nil pointer":   (*CatalogDocument)(nil),
	} {
		t.Run(name, func(t *testing.T) {
			out, err := Serialize(doc)
			if err == nil || out != nil {
				t.Errorf("Serialize = %q and %v, want an error and no output", out, err)
			}
		})
	}
}

func TestSerializeValueThatNoJSONTextCanRepresent(t *testing.T) { // OPS-005.04
	doc := parsedMinimalCatalog(t)
	doc.Catalog.Metadata.Title = "\xff"
	for name, opts := range map[string][]SerializeOption{"pretty": nil, "compact": {Compact()}} {
		t.Run(name, func(t *testing.T) {
			out, err := Serialize(doc, opts...)
			if err == nil || out != nil {
				t.Errorf("Serialize = %q and %v, want an error and no output", out, err)
			}
		})
	}
}

// TestSerializeTheValidCorpus checks the round trip of each valid document of the pinned corpus [SER-003, SER-004].
func TestSerializeTheValidCorpus(t *testing.T) {
	for name, data := range validCorpusDocuments(t) {
		t.Run(name, func(t *testing.T) {
			first, err := Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			pretty, err := Serialize(first)
			if err != nil {
				t.Fatal(err)
			}
			compact, err := Serialize(first, Compact())
			if err != nil {
				t.Fatal(err)
			}
			if !json.Valid(pretty) || !json.Valid(compact) {
				t.Fatal("Serialize wrote output that is not JSON")
			}
			for form, out := range map[string][]byte{"pretty": pretty, "compact": compact} {
				second, err := Parse(out)
				if err != nil {
					t.Fatalf("Parse of the %s output: %v", form, err)
				}
				if !reflect.DeepEqual(first, second) {
					t.Errorf("Parse of the %s output gave a different document", form)
				}
			}
			want, err := canonical.JSON(data)
			if err != nil {
				t.Fatal(err)
			}
			for form, out := range map[string][]byte{"pretty": pretty, "compact": compact} {
				got, err := canonical.JSON(out)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, want) {
					t.Errorf("the canonical form of the %s output differs from the canonical form of the input", form)
				}
			}
		})
	}
}
