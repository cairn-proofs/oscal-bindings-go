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
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// typedParser is one of the eight typed parsers. parse returns the document as an any value, so that a nil pointer of a
// typed parser is not an OscalDocument that holds a nil pointer.
type typedParser struct {
	name    string
	rootKey string
	parse   func([]byte) (any, error)
}

func typed[D any](f func([]byte) (D, error)) func([]byte) (any, error) {
	return func(data []byte) (any, error) { return f(data) }
}

var typedParsers = []typedParser{
	{"ParseAssessmentPlan", "assessment-plan", typed(ParseAssessmentPlan)},
	{"ParseAssessmentResults", "assessment-results", typed(ParseAssessmentResults)},
	{"ParseCatalog", "catalog", typed(ParseCatalog)},
	{"ParseComponentDefinition", "component-definition", typed(ParseComponentDefinition)},
	{"ParseMappingCollection", "mapping-collection", typed(ParseMappingCollection)},
	{"ParsePlanOfActionAndMilestones", "plan-of-action-and-milestones", typed(ParsePlanOfActionAndMilestones)},
	{"ParseProfile", "profile", typed(ParseProfile)},
	{"ParseSystemSecurityPlan", "system-security-plan", typed(ParseSystemSecurityPlan)},
}

// rootKeyOf returns the root key of the document type of doc, from the typed parser that returns its wrapper type.
func rootKeyOf(t *testing.T, data []byte) string {
	t.Helper()
	for _, p := range typedParsers {
		if _, err := p.parse(data); err == nil {
			return p.rootKey
		}
	}
	t.Fatal("no typed parser accepts the document")
	return ""
}

// corpusDocumentsByType returns one valid document of the pinned corpus for each document type, by root key.
func corpusDocumentsByType(t *testing.T) map[string][]byte {
	t.Helper()
	byType := map[string][]byte{}
	for _, data := range validCorpusDocuments(t) {
		key := rootKeyOf(t, data)
		if _, ok := byType[key]; !ok {
			byType[key] = data
		}
	}
	for _, p := range typedParsers {
		if byType[p.rootKey] == nil {
			t.Fatalf("the valid documents of the corpus have no document of the type %s", p.rootKey)
		}
	}
	return byType
}

func TestTypedParsersAcceptTheirOwnTypeAndRejectEachOther(t *testing.T) { // OPS-003.01, OPS-003.02, OPS-003.04
	docs := corpusDocumentsByType(t)
	for _, p := range typedParsers {
		for _, other := range typedParsers {
			t.Run(p.name+" with "+other.rootKey, func(t *testing.T) {
				got, err := p.parse(docs[other.rootKey])
				if p.rootKey == other.rootKey {
					if err != nil {
						t.Fatalf("%s gave the error %v for a document of its own type", p.name, err)
					}
					if fmt.Sprintf("%T", got) != fmt.Sprintf("*oscal.%sDocument", wrapperName(p.name)) {
						t.Errorf("%s returned %T", p.name, got)
					}
					return
				}
				var oscalErr *Error
				if !errors.As(err, &oscalErr) || !errors.Is(err, ErrDocumentTypeMismatch) || !errors.Is(err, ErrParse) {
					t.Fatalf("%s gave %v, want ErrDocumentTypeMismatch", p.name, err)
				}
				if !strings.Contains(err.Error(), p.rootKey) {
					t.Errorf("the message %q does not name %q", err, p.rootKey)
				}
			})
		}
	}
}

// wrapperName returns the type name of a typed parser without the prefix Parse and without the suffix Document.
func wrapperName(parser string) string { return strings.TrimPrefix(parser, "Parse") }

func TestTypedParserWithADocumentThatFailsTheSchema(t *testing.T) { // OPS-003.03
	input := strings.Replace(minimalCatalog, `"catalog": {`, `"catalog": {"unknown": 1, `, 1)
	for name, parse := range map[string]func([]byte) (any, error){
		"own type":     typed(ParseCatalog),
		"another type": typed(ParseProfile),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parse([]byte(input))
			var oscalErr *Error
			if !errors.As(err, &oscalErr) || !errors.Is(err, ErrParse) || len(oscalErr.Entries) == 0 {
				t.Fatalf("error = %v, want a parse error with the entries of the schema check", err)
			}
			if errors.Is(err, ErrDocumentTypeMismatch) {
				t.Errorf("the category of %v is ErrDocumentTypeMismatch, want ErrParse only", err)
			}
		})
	}
}

// wrapperTypes returns the names of the types of the package that implement OscalDocument, from the methods
// isOscalDocument in models_gen.go.
func wrapperTypes(dir string) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filepath.Join(dir, "models_gen.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "isOscalDocument" {
			continue
		}
		star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		names = append(names, star.X.(*ast.Ident).Name)
	}
	sort.Strings(names)
	return names, nil
}

// missingTypedParsers returns the wrapper types for which exported has no function Parse<T>, where <T> is the name of
// the type without the suffix Document.
func missingTypedParsers(wrappers, exported []string) []string {
	var missing []string
	for _, w := range wrappers {
		if !slices.Contains(exported, "Parse"+strings.TrimSuffix(w, "Document")) {
			missing = append(missing, w)
		}
	}
	return missing
}

func TestEachDocumentWrapperHasATypedParser(t *testing.T) { // OPS-003.04
	wrappers, err := wrapperTypes(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(wrappers) != len(typedParsers) {
		t.Errorf("models_gen.go has %d document wrapper types, and this test lists %d typed parsers", len(wrappers), len(typedParsers))
	}
	exported, err := exportedOperations(".")
	if err != nil {
		t.Fatal(err)
	}
	if missing := missingTypedParsers(wrappers, exported); len(missing) > 0 {
		t.Errorf("no typed parser for the document types %v", missing)
	}

	// The check fails when the parse function of one type is hidden.
	hidden := slices.DeleteFunc(slices.Clone(exported), func(n string) bool { return n == "ParseProfile" })
	if missing := missingTypedParsers(wrappers, hidden); !slices.Equal(missing, []string{"ProfileDocument"}) {
		t.Errorf("with ParseProfile hidden, missingTypedParsers = %v, want [ProfileDocument]", missing)
	}
}
