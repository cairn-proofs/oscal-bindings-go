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

package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// fakeAdapter calls the function of a method. A method with no function returns ErrNotImplemented.
type fakeAdapter struct {
	roundTrip              func(in Input, documentType string) ([]byte, bool, error)
	parse                  func(in Input) (bool, error)
	parseTyped             func(text, documentType string) error
	parseFile              func(path string) error
	parseReport            func(in Input) ([]byte, []oscalerr.Failure, error)
	parseReportFile        func(path string) ([]byte, []oscalerr.Failure, error)
	parseReportTyped       func(text, documentType string) ([]byte, []oscalerr.Failure, error)
	yamlRoundTrip          func(in Input) ([]byte, []byte, error)
	yamlParse              func(in Input) error
	yamlParseFile          func(path string) error
	yamlParseTyped         func(text, documentType string) error
	yamlParseReport        func(in Input) ([]byte, []oscalerr.Failure, error)
	yamlParseReportFile    func(path string) ([]byte, []oscalerr.Failure, error)
	yamlParseReportTyped   func(text, documentType string) ([]byte, []oscalerr.Failure, error)
	assessmentPeriod       func(text string) (*string, *string, error)
	validateElement        func(text, elementType string) (bool, []oscalerr.Failure, string, error)
	elementTypes           func() ([]string, error)
	buildResource          func(args json.RawMessage) ([]byte, error)
	buildHash              func(args json.RawMessage) ([]byte, error)
	buildRlink             func(args json.RawMessage) ([]byte, error)
	facade                 func(in Input) (FacadeResult, error)
	resolveImport          func(text, reference string, baseURI *string, resolve Resolve) ([]byte, *string, error)
	resolveDocumentLink    func(text, reference string, baseURI *string, resolve Resolve) ([]byte, *string, error)
	resolveProfile         func(text string, baseURI *string, resolve Resolve, timestamp string) ([]byte, error)
	resolveLink            func(text, reference string) ([]byte, error)
	checkRemoteConstraints func(text string, baseURI *string, resolve Resolve, strict bool) ([]oscalerr.Failure, error)
}

func (f fakeAdapter) RoundTrip(in Input, documentType string) ([]byte, bool, error) {
	if f.roundTrip == nil {
		return nil, false, ErrNotImplemented
	}
	return f.roundTrip(in, documentType)
}

func (f fakeAdapter) Parse(in Input) (bool, error) {
	if f.parse == nil {
		return false, ErrNotImplemented
	}
	return f.parse(in)
}

func (f fakeAdapter) ParseTyped(text, documentType string) error {
	if f.parseTyped == nil {
		return ErrNotImplemented
	}
	return f.parseTyped(text, documentType)
}

func (f fakeAdapter) ParseFile(path string) error {
	if f.parseFile == nil {
		return ErrNotImplemented
	}
	return f.parseFile(path)
}

func (f fakeAdapter) ParseReport(in Input) ([]byte, []oscalerr.Failure, error) {
	if f.parseReport == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.parseReport(in)
}

func (f fakeAdapter) ParseReportFile(path string) ([]byte, []oscalerr.Failure, error) {
	if f.parseReportFile == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.parseReportFile(path)
}

func (f fakeAdapter) ParseReportTyped(text, documentType string) ([]byte, []oscalerr.Failure, error) {
	if f.parseReportTyped == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.parseReportTyped(text, documentType)
}

func (f fakeAdapter) YAMLRoundTrip(in Input) ([]byte, []byte, error) {
	if f.yamlRoundTrip == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.yamlRoundTrip(in)
}

func (f fakeAdapter) YAMLParse(in Input) error {
	if f.yamlParse == nil {
		return ErrNotImplemented
	}
	return f.yamlParse(in)
}

func (f fakeAdapter) YAMLParseFile(path string) error {
	if f.yamlParseFile == nil {
		return ErrNotImplemented
	}
	return f.yamlParseFile(path)
}

func (f fakeAdapter) YAMLParseTyped(text, documentType string) error {
	if f.yamlParseTyped == nil {
		return ErrNotImplemented
	}
	return f.yamlParseTyped(text, documentType)
}

func (f fakeAdapter) YAMLParseReport(in Input) ([]byte, []oscalerr.Failure, error) {
	if f.yamlParseReport == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.yamlParseReport(in)
}

func (f fakeAdapter) YAMLParseReportFile(path string) ([]byte, []oscalerr.Failure, error) {
	if f.yamlParseReportFile == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.yamlParseReportFile(path)
}

func (f fakeAdapter) YAMLParseReportTyped(text, documentType string) ([]byte, []oscalerr.Failure, error) {
	if f.yamlParseReportTyped == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.yamlParseReportTyped(text, documentType)
}

func (f fakeAdapter) AssessmentPeriod(text string) (*string, *string, error) {
	if f.assessmentPeriod == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.assessmentPeriod(text)
}

func (f fakeAdapter) ValidateElement(text, elementType string) (bool, []oscalerr.Failure, string, error) {
	if f.validateElement == nil {
		return false, nil, "", ErrNotImplemented
	}
	return f.validateElement(text, elementType)
}

func (f fakeAdapter) ElementTypes() ([]string, error) {
	if f.elementTypes == nil {
		return nil, ErrNotImplemented
	}
	return f.elementTypes()
}

func (f fakeAdapter) BuildResource(args json.RawMessage) ([]byte, error) {
	if f.buildResource == nil {
		return nil, ErrNotImplemented
	}
	return f.buildResource(args)
}

func (f fakeAdapter) BuildHash(args json.RawMessage) ([]byte, error) {
	if f.buildHash == nil {
		return nil, ErrNotImplemented
	}
	return f.buildHash(args)
}

func (f fakeAdapter) BuildRlink(args json.RawMessage) ([]byte, error) {
	if f.buildRlink == nil {
		return nil, ErrNotImplemented
	}
	return f.buildRlink(args)
}

func (f fakeAdapter) Facade(in Input) (FacadeResult, error) {
	if f.facade == nil {
		return FacadeResult{}, ErrNotImplemented
	}
	return f.facade(in)
}

func (f fakeAdapter) ResolveImport(text, reference string, baseURI *string, resolve Resolve) ([]byte, *string, error) {
	if f.resolveImport == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.resolveImport(text, reference, baseURI, resolve)
}

func (f fakeAdapter) ResolveDocumentLink(text, reference string, baseURI *string, resolve Resolve) ([]byte, *string, error) {
	if f.resolveDocumentLink == nil {
		return nil, nil, ErrNotImplemented
	}
	return f.resolveDocumentLink(text, reference, baseURI, resolve)
}

func (f fakeAdapter) ResolveProfile(text string, baseURI *string, resolve Resolve, timestamp string) ([]byte, error) {
	if f.resolveProfile == nil {
		return nil, ErrNotImplemented
	}
	return f.resolveProfile(text, baseURI, resolve, timestamp)
}

func (f fakeAdapter) ResolveLink(text, reference string) ([]byte, error) {
	if f.resolveLink == nil {
		return nil, ErrNotImplemented
	}
	return f.resolveLink(text, reference)
}

func (f fakeAdapter) CheckRemoteConstraints(text string, baseURI *string, resolve Resolve, strict bool) ([]oscalerr.Failure, error) {
	if f.checkRemoteConstraints == nil {
		return nil, ErrNotImplemented
	}
	return f.checkRemoteConstraints(text, baseURI, resolve, strict)
}

// The files of the small corpus of the tests.
const (
	docText      = `{"catalog": {"uuid": "u1"}}`
	docExpected  = `{"catalog":{"uuid":"u1"}}`
	facadeBody   = `{"uuid":"u1","metadata":{"title":"T","oscal-version":"1.2.3"}}`
	facadeWrap   = `{"catalog":` + facadeBody + `}`
	testCategory = `["parse-error","document-type-mismatch","not-found","access-error","unknown-element-type","read-error","builder-error","reference-error","integrity-error","resolution-error"]`
)

// smallCorpus writes the files of a small corpus to a temporary directory.
func smallCorpus(t testing.TB) *Corpus {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"documents/doc.json":     docText,
		"expected/doc.json":      docExpected,
		"expected/typed.json":    `{"catalog":{"uuid":"u1"}}`,
		"expected/catalog.json":  `{"uuid":"u1"}`,
		"expected/facade.json":   facadeWrap,
		"expected/types.json":    `["a","b"]`,
		"documents/dir/keep.txt": "",
	}
	for name, content := range files {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var categories []string
	if err := json.Unmarshal([]byte(testCategory), &categories); err != nil {
		t.Fatal(err)
	}
	return &Corpus{
		Dir:         dir,
		Categories:  categories,
		UUIDPattern: regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`),
	}
}
