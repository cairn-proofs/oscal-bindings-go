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
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

const catalogWithNonAscii = `{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
	`"title": "Catalogue d'été ✓", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`

func TestParseFromBytes(t *testing.T) { // OPS-001.01
	doc, err := Parse([]byte(minimalCatalog))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := doc.(*CatalogDocument); !ok {
		t.Errorf("Parse gave %T, want *CatalogDocument", doc)
	}
}

func TestParseStringEqualsParse(t *testing.T) { // OPS-001.02
	fromBytes, err := Parse([]byte(catalogWithNonAscii))
	if err != nil {
		t.Fatal(err)
	}
	fromText, err := ParseString(catalogWithNonAscii)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fromBytes, fromText) {
		t.Error("ParseString and Parse gave different documents")
	}
}

func TestParseBytesThatAreNotUTF8(t *testing.T) { // OPS-001.03
	doc, err := Parse([]byte(`{"catalog": "` + "\xff" + `"}`))
	var oscalErr *Error
	if doc != nil || !errors.As(err, &oscalErr) || !errors.Is(err, ErrParse) {
		t.Errorf("Parse = %v and %v, want no document and a parse error of this package", doc, err)
	}
}

func TestParseFailureReturnsNoDocument(t *testing.T) { // OPS-001.04
	input := strings.Replace(minimalCatalog, `"catalog": {`, `"catalog": {"unknown": 1, `, 1)
	for name, parse := range map[string]func() (OscalDocument, error){
		"Parse":       func() (OscalDocument, error) { return Parse([]byte(input)) },
		"ParseString": func() (OscalDocument, error) { return ParseString(input) },
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := parse()
			var oscalErr *Error
			if doc != nil {
				t.Errorf("document = %T, want nil", doc)
			}
			if !errors.As(err, &oscalErr) || len(oscalErr.Entries) == 0 {
				t.Errorf("error = %v, want an *Error with the entries of the schema check", err)
			}
		})
	}
}

func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "document.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParseFileWithNonAsciiCharacters(t *testing.T) { // OPS-002.01
	fromFile, err := ParseFile(writeTempFile(t, catalogWithNonAscii))
	if err != nil {
		t.Fatal(err)
	}
	fromText, err := ParseString(catalogWithNonAscii)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fromFile, fromText) {
		t.Error("ParseFile and ParseString gave different documents")
	}
}

func TestParseFileMissingPath(t *testing.T) { // OPS-002.02
	path := filepath.Join(t.TempDir(), "missing.json")
	doc, err := ParseFile(path)
	if doc != nil || !errors.Is(err, ErrNotFound) {
		t.Fatalf("ParseFile = %v and %v, want no document and ErrNotFound", doc, err)
	}
	if errors.Is(err, ErrParse) {
		t.Errorf("errors.Is(err, ErrParse) = true for %v", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("the message %q does not name the path", err)
	}
}

func TestParseFileDirectory(t *testing.T) { // OPS-002.03
	path := t.TempDir()
	doc, err := ParseFile(path)
	if doc != nil || !errors.Is(err, ErrRead) {
		t.Fatalf("ParseFile = %v and %v, want no document and ErrRead", doc, err)
	}
	if errors.Is(err, ErrParse) || errors.Is(err, ErrNotFound) {
		t.Errorf("the category of %v is also ErrParse or ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("the message %q does not name the path", err)
	}
}

func TestParseFileNotAValidDocument(t *testing.T) { // OPS-002.04
	doc, err := ParseFile(writeTempFile(t, "this is not JSON"))
	if doc != nil || !errors.Is(err, ErrParse) {
		t.Errorf("ParseFile = %v and %v, want no document and ErrParse", doc, err)
	}
}

func TestValidReportsAValidDocument(t *testing.T) { // OPS-004.01
	if !Valid([]byte(minimalCatalog)) {
		t.Error("Valid = false for a valid catalog")
	}
}

func TestValidIsFalseForInputThatIsNotAValidDocument(t *testing.T) { // OPS-004.02
	tests := map[string]string{
		"not JSON":          "this is not JSON",
		"invalid UTF-8":     `{"catalog": "` + "\xff" + `"}`,
		"undefined member":  strings.Replace(minimalCatalog, `"catalog": {`, `"catalog": {"unknown": 1, `, 1),
		"empty":             "",
		"nesting over 1000": strings.Repeat("[", 1001) + strings.Repeat("]", 1001),
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if Valid([]byte(input)) {
				t.Error("Valid = true")
			}
		})
	}
}

// nestedCatalog returns a valid catalog with depth groups, each inside the one before. Each group adds two levels of
// JSON nesting: the object of the group and the array groups.
func nestedCatalog(depth int) string {
	var b strings.Builder
	b.WriteString(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}, "groups": [`)
	for i := 0; i < depth; i++ {
		b.WriteString(`{"title": "G", "groups": [`)
	}
	b.WriteString(`{"title": "G"}`)
	for i := 0; i < depth; i++ {
		b.WriteString(`]}`)
	}
	b.WriteString(`]}}`)
	return b.String()
}

func TestValidIsFalseForADocumentOverTheDepthLimit(t *testing.T) { // OPS-004.03
	if !Valid([]byte(nestedCatalog(10))) {
		t.Fatal("Valid = false for a catalog with 10 nested groups")
	}
	over := nestedCatalog(600)
	if Valid([]byte(over)) {
		t.Error("Valid = true for a catalog with 600 nested groups, which has more than 1000 levels")
	}
	_, err := Parse([]byte(over))
	var oscalErr *Error
	if !errors.As(err, &oscalErr) || oscalErr.Limit != "json-depth" {
		t.Errorf("Parse error = %v, want an *Error with the limit json-depth", err)
	}
}

// TestValidAgreesWithParseOnTheCorpus checks that Valid is true exactly when Parse reports no error, for each JSON
// document of the valid and invalid directories of the pinned corpus [OPS-004].
func TestValidAgreesWithParseOnTheCorpus(t *testing.T) {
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
	checked := 0
	for _, dir := range []string{"valid", "invalid"} {
		paths, err := filepath.Glob(filepath.Join(corpus.Dir, "documents", dir, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			_, parseErr := Parse(data)
			if got, want := Valid(data), parseErr == nil; got != want {
				t.Errorf("%s/%s: Valid = %t, Parse error = %v", dir, filepath.Base(path), got, parseErr)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("the corpus has no JSON document in documents/valid or documents/invalid")
	}
}
