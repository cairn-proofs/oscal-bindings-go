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
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/followup"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
	"github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
)

// metadataYAML is the metadata of a valid document, as the lines of a YAML mapping at the indent of four spaces.
const metadataYAML = `    title: Example
    last-modified: 2024-01-02T03:04:05Z
    version: "1.0"
    oscal-version: 1.2.3
`

// catalogYAML is a valid catalog in YAML.
const catalogYAML = `catalog:
  uuid: 11111111-1111-4111-8111-111111111111
  metadata:
` + metadataYAML

// catalogJSON is the JSON form of catalogYAML.
const catalogJSON = `{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
	`"title": "Example", "last-modified": "2024-01-02T03:04:05Z", "version": "1.0", "oscal-version": "1.2.3"}}}`

// profileYAML is a valid profile in YAML.
const profileYAML = `profile:
  uuid: 22222222-2222-4222-8222-222222222222
  metadata:
` + metadataYAML + `  imports:
    - href: "#catalog"
      include-all: {}
`

// asOscalError returns the *oscal.Error in err, and fails the test when there is none.
func asOscalError(t *testing.T, err error) *oscal.Error {
	t.Helper()
	var oe *oscal.Error
	if !errors.As(err, &oe) {
		t.Fatalf("error %v is not an *oscal.Error", err)
	}
	return oe
}

// requireParseFault checks the error of a fault of the YAML reader or of a limit: no document, the category ErrParse,
// and no entry [YOP-002]. It returns the error.
func requireParseFault(t *testing.T, doc oscal.OscalDocument, err error) *oscal.Error {
	t.Helper()
	if doc != nil {
		t.Errorf("document %T, want nil", doc)
	}
	if err == nil {
		t.Fatal("no error")
	}
	oe := asOscalError(t, err)
	if !errors.Is(err, oscal.ErrParse) {
		t.Errorf("errors.Is(err, ErrParse) = false for %v", err)
	}
	if len(oe.Entries) != 0 {
		t.Errorf("error has %d entries, want none: %v", len(oe.Entries), oe.Entries)
	}
	return oe
}

// typed adapts a typed parser to a function that returns an any value, so that a nil pointer is not a non-nil
// interface value.
func typed[D any](f func([]byte) (D, error)) func([]byte) (any, error) {
	return func(data []byte) (any, error) { return f(data) }
}

// requireEqualDocuments fails the test when the two documents are not deeply equal.
func requireEqualDocuments(t *testing.T, got, want oscal.OscalDocument) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("documents differ:\n got %#v\nwant %#v", got, want)
	}
}

// rootKey returns the root key of the JSON document data, which is the key of its document type.
func rootKey(t *testing.T, data []byte) string {
	t.Helper()
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil {
		t.Fatal(err)
	}
	for key := range members {
		if key != "$schema" {
			return key
		}
	}
	t.Fatal("the document has no root key")
	return ""
}

// corpusDocuments returns the valid JSON documents of the pinned corpus, by file name.
func corpusDocuments(t testing.TB) map[string][]byte {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := conformance.LoadCorpus(archive, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join(corpus.Dir, "documents", "valid", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("the corpus has no valid JSON document: %v", err)
	}
	docs := map[string][]byte{}
	for _, p := range paths {
		if _, ok := followup.Documents[filepath.Join("documents", "valid", filepath.Base(p))]; ok {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		docs[filepath.Base(p)] = data
	}
	return docs
}

func TestParseFromBytes(t *testing.T) { // YOP-001.01
	got, err := yaml.Parse([]byte(catalogYAML))
	if err != nil {
		t.Fatal(err)
	}
	want, err := oscal.Parse([]byte(catalogJSON))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.(*oscal.CatalogDocument); !ok {
		t.Fatalf("Parse gave %T, want *oscal.CatalogDocument", got)
	}
	requireEqualDocuments(t, got, want)
}

func TestParseFromText(t *testing.T) { // YOP-001.02
	got, err := yaml.ParseString(catalogYAML)
	if err != nil {
		t.Fatal(err)
	}
	want, err := yaml.Parse([]byte(catalogYAML))
	if err != nil {
		t.Fatal(err)
	}
	requireEqualDocuments(t, got, want)
}

func TestParseFailureReturnsNoDocument(t *testing.T) { // YOP-001.03
	doc, err := yaml.Parse([]byte(catalogYAML + "    unknown: 1\n"))
	if doc != nil {
		t.Errorf("document %T, want nil", doc)
	}
	oe := asOscalError(t, err)
	if !errors.Is(err, oscal.ErrParse) || len(oe.Entries) == 0 {
		t.Errorf("error %v has category ErrParse = %t and %d entries, want ErrParse and entries", err,
			errors.Is(err, oscal.ErrParse), len(oe.Entries))
	}
}

func TestSameKeyTextIsAFault(t *testing.T) { // YOP-002.01
	in := "catalog:\n  uuid: 11111111-1111-4111-8111-111111111111\n  metadata:\n    title: A\n    \"title\": B\n"
	doc, err := yaml.Parse([]byte(in))
	oe := requireParseFault(t, doc, err)
	if !strings.Contains(oe.Error(), "line 5") {
		t.Errorf("message %q does not name line 5", oe.Error())
	}
}

func TestUTF16IsAFault(t *testing.T) { // YOP-002.02
	in := []byte{0xff, 0xfe}
	for _, r := range catalogYAML {
		in = append(in, byte(r), 0)
	}
	doc, err := yaml.Parse(in)
	_ = requireParseFault(t, doc, err)
}

func TestAliasInsideItsOwnAnchoredNodeIsAFault(t *testing.T) { // YOP-002.03
	in := catalogYAML + "  back-matter: &bm\n    resources:\n      - uuid: 33333333-3333-4333-8333-333333333333\n        x: *bm\n"
	doc, err := yaml.Parse([]byte(in))
	oe := requireParseFault(t, doc, err)
	if !strings.Contains(oe.Error(), "line 11, column 12") {
		t.Errorf("message %q does not name line 11, column 12", oe.Error())
	}
}

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	t.Run("an existing file", func(t *testing.T) { // YOP-003.01
		path := filepath.Join(dir, "profile.yaml")
		if err := os.WriteFile(path, []byte(profileYAML), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := yaml.ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want, err := yaml.Parse([]byte(profileYAML))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := got.(*oscal.ProfileDocument); !ok {
			t.Errorf("ParseFile gave %T, want *oscal.ProfileDocument", got)
		}
		requireEqualDocuments(t, got, want)
	})
	t.Run("a path that does not exist", func(t *testing.T) { // YOP-003.02
		path := filepath.Join(dir, "missing.yaml")
		doc, err := yaml.ParseFile(path)
		if doc != nil || !errors.Is(err, oscal.ErrNotFound) || errors.Is(err, oscal.ErrParse) {
			t.Fatalf("ParseFile = %v, %v, want no document and ErrNotFound", doc, err)
		}
		if !strings.Contains(err.Error(), path) {
			t.Errorf("message %q does not name the path", err)
		}
	})
	t.Run("a path that is a directory", func(t *testing.T) { // YOP-003.03
		doc, err := yaml.ParseFile(dir)
		if doc != nil || !errors.Is(err, oscal.ErrRead) || errors.Is(err, oscal.ErrNotFound) {
			t.Fatalf("ParseFile = %v, %v, want no document and ErrRead", doc, err)
		}
		if !strings.Contains(err.Error(), dir) {
			t.Errorf("message %q does not name the path", err)
		}
	})
	t.Run("a file with a fault", func(t *testing.T) {
		path := filepath.Join(dir, "two.yaml")
		if err := os.WriteFile(path, []byte(catalogYAML+"---\n"+catalogYAML), 0o600); err != nil {
			t.Fatal(err)
		}
		doc, err := yaml.ParseFile(path)
		_ = requireParseFault(t, doc, err)
	})
}

func TestTypedParserRejectsAnotherType(t *testing.T) { // YOP-004.01
	doc, err := yaml.ParseCatalog([]byte(profileYAML))
	if doc != nil {
		t.Errorf("document %v, want nil", doc)
	}
	if !errors.Is(err, oscal.ErrDocumentTypeMismatch) || !errors.Is(err, oscal.ErrParse) {
		t.Fatalf("error %v, want ErrDocumentTypeMismatch", err)
	}
	if !strings.Contains(err.Error(), "catalog") {
		t.Errorf("message %q does not name catalog", err)
	}
	if _, err := yaml.ParseCatalog([]byte(catalogYAML + "---\n")); err == nil {
		t.Error("a typed parser accepted two documents")
	}
}

func TestEachTypedParserReadsItsOwnType(t *testing.T) { // YOP-004.02
	parsers := map[string]func([]byte) (any, error){
		"assessment-plan":               typed(yaml.ParseAssessmentPlan),
		"assessment-results":            typed(yaml.ParseAssessmentResults),
		"catalog":                       typed(yaml.ParseCatalog),
		"component-definition":          typed(yaml.ParseComponentDefinition),
		"mapping-collection":            typed(yaml.ParseMappingCollection),
		"plan-of-action-and-milestones": typed(yaml.ParsePlanOfActionAndMilestones),
		"profile":                       typed(yaml.ParseProfile),
		"system-security-plan":          typed(yaml.ParseSystemSecurityPlan),
	}
	seen := map[string]bool{}
	for name, data := range corpusDocuments(t) {
		doc, err := oscal.Parse(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out, err := yaml.Serialize(doc)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for root, parse := range parsers {
			got, err := parse(out)
			if root != rootKey(t, data) {
				if !errors.Is(err, oscal.ErrDocumentTypeMismatch) {
					t.Errorf("%s: parser of %s gave %v, want ErrDocumentTypeMismatch", name, root, err)
				}
				continue
			}
			seen[root] = true
			if err != nil {
				t.Errorf("%s: parser of %s gave %v", name, root, err)
			}
			if got == nil {
				t.Errorf("%s: parser of %s gave no document", name, root)
			}
		}
	}
	for root := range parsers {
		if !seen[root] {
			t.Errorf("the corpus has no valid document of the type %s", root)
		}
	}
}

func TestTypedParserFaultReturnsNoDocument(t *testing.T) {
	parsers := map[string]func([]byte) (any, error){
		"assessment-plan":               typed(yaml.ParseAssessmentPlan),
		"assessment-results":            typed(yaml.ParseAssessmentResults),
		"catalog":                       typed(yaml.ParseCatalog),
		"component-definition":          typed(yaml.ParseComponentDefinition),
		"mapping-collection":            typed(yaml.ParseMappingCollection),
		"plan-of-action-and-milestones": typed(yaml.ParsePlanOfActionAndMilestones),
		"profile":                       typed(yaml.ParseProfile),
		"system-security-plan":          typed(yaml.ParseSystemSecurityPlan),
	}
	for name, parse := range parsers {
		t.Run(name, func(t *testing.T) {
			doc, err := parse([]byte(catalogYAML + "---\n" + catalogYAML))
			if doc != nil {
				value := reflect.ValueOf(doc)
				if value.Kind() != reflect.Pointer || !value.IsNil() {
					t.Errorf("document %T, want nil", doc)
				}
			}
			oe := asOscalError(t, err)
			if !errors.Is(err, oscal.ErrParse) || len(oe.Entries) != 0 {
				t.Errorf("error = %v, want ErrParse with no entry", err)
			}
		})
	}
}

// corpusFile returns a file of the pinned corpus, relative to the corpus root.
func corpusFile(t testing.TB, name string) []byte {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := conformance.LoadCorpus(archive, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(corpus.Dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}
