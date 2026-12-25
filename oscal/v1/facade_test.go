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
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// allCategories lists the eleven categories, for the test that an error has none.
var allCategories = []Category{
	ErrParse, ErrDocumentTypeMismatch, ErrNotFound, ErrAccess, ErrUnknownElementType, ErrLimitExceeded, ErrRead,
	ErrBuilder, ErrReference, ErrIntegrity, ErrResolution,
}

func hasNoCategory(err error) bool {
	for _, c := range allCategories {
		if errors.Is(err, c) {
			return false
		}
	}
	return true
}

func parseDoc(t *testing.T, text string) OscalDocument {
	t.Helper()
	doc, err := ParseString(text)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func corpusDocument(t *testing.T, name string) []byte {
	t.Helper()
	data, ok := validCorpusDocuments(t)[name]
	if !ok {
		t.Fatalf("the corpus has no valid document %s", name)
	}
	return data
}

// planWithOnDates builds an Assessment Plan in Go with one task for each date, each with an on-date.
func planWithOnDates(dates ...string) *AssessmentPlanDocument {
	var tasks []Task
	for _, d := range dates {
		tasks = append(tasks, Task{Timing: &TaskTimingWithOnDate{OnDate: TaskTimingOnDate{Date: d}}})
	}
	return &AssessmentPlanDocument{AssessmentPlan: AssessmentPlan{Tasks: tasks}}
}

func periodOf(t *testing.T, doc OscalDocument) (start, end *string, err error) {
	t.Helper()
	f, ferr := NewFacade(doc)
	if ferr != nil {
		t.Fatal(ferr)
	}
	return f.AssessmentPeriod()
}

func text(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func TestFacadeWrapsAParsedCatalog(t *testing.T) { // FOP-001.01
	doc := parseDoc(t, string(corpusDocument(t, "catalog.json")))
	f, err := NewFacade(doc)
	if err != nil {
		t.Fatal(err)
	}
	if f.Wrapper() != doc {
		t.Error("Wrapper does not return the document that NewFacade received")
	}
	if _, ok := f.Wrapper().(*CatalogDocument); !ok {
		t.Errorf("Wrapper = %T, want *CatalogDocument", f.Wrapper())
	}
}

func TestFacadeNilDocument(t *testing.T) { // FOP-001.02
	for name, doc := range map[string]OscalDocument{"nil interface": nil, "nil pointer": (*ProfileDocument)(nil)} {
		f, err := NewFacade(doc)
		if f != nil || err == nil {
			t.Errorf("%s: facade = %v, error = %v, want a nil facade and an error", name, f, err)
		}
		if err != nil && !hasNoCategory(err) {
			t.Errorf("%s: the error %v has a category", name, err)
		}
	}
}

func TestFacadeBodyAndMetadata(t *testing.T) { // FOP-002.01
	doc := parseDoc(t, string(corpusDocument(t, "mapping-collection.json"))).(*MappingCollectionDocument)
	f, err := NewFacade(doc)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := f.Body().(*MappingCollection); !ok || got != &doc.MappingCollection {
		t.Errorf("Body = %v, want &doc.MappingCollection", f.Body())
	}
	if f.Metadata() != &doc.MappingCollection.Metadata {
		t.Error("Metadata is not &doc.MappingCollection.Metadata")
	}
}

func TestFacadeVersionAndIdentifier(t *testing.T) { // FOP-002.02
	doc := parseDoc(t, string(corpusDocument(t, "assessment-results.json"))).(*AssessmentResultsDocument)
	f, err := NewFacade(doc)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := f.OSCALVersion(), doc.AssessmentResults.Metadata.OscalVersion; got != want || got == "" {
		t.Errorf("OSCALVersion = %q, want %q", got, want)
	}
	if got, want := f.UUID(), doc.AssessmentResults.Uuid; got != want || got == "" {
		t.Errorf("UUID = %q, want %q", got, want)
	}
}

func TestFacadeReadsTheWrapperAtEachCall(t *testing.T) { // FOP-002.03
	doc := parseDoc(t, string(corpusDocument(t, "catalog.json"))).(*CatalogDocument)
	f, err := NewFacade(doc)
	if err != nil {
		t.Fatal(err)
	}
	doc.Catalog.Uuid = "00000000-0000-4000-8000-000000000001"
	if got := f.UUID(); got != doc.Catalog.Uuid {
		t.Errorf("UUID = %q, want %q", got, doc.Catalog.Uuid)
	}
}

func TestFacadeFromBytes(t *testing.T) { // FOP-003.01
	f, err := ParseFacade(corpusDocument(t, "profile.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Wrapper().(*ProfileDocument); !ok {
		t.Errorf("Wrapper = %T, want *ProfileDocument", f.Wrapper())
	}
}

func TestFacadeFromString(t *testing.T) { // FOP-003
	f, err := ParseFacadeString(string(corpusDocument(t, "catalog.json")))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Wrapper().(*CatalogDocument); !ok {
		t.Errorf("Wrapper = %T, want *CatalogDocument", f.Wrapper())
	}
}

func TestFacadeFromFile(t *testing.T) { // FOP-003
	path := filepath.Join(t.TempDir(), "catalog.json")
	if err := os.WriteFile(path, corpusDocument(t, "catalog.json"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := ParseFacadeFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Wrapper().(*CatalogDocument); !ok {
		t.Errorf("Wrapper = %T, want *CatalogDocument", f.Wrapper())
	}
}

func TestFacadeFromMissingFile(t *testing.T) { // FOP-003.02
	path := filepath.Join(t.TempDir(), "does-not-exist.json")
	f, err := ParseFacadeFile(path)
	if f != nil {
		t.Errorf("facade = %v, want nil", f)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want the category ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("the message %q does not name the path", err)
	}
}

func TestFacadeFromTextThatIsNotADocument(t *testing.T) { // FOP-003.03
	f, err := ParseFacadeString("{}")
	if f != nil {
		t.Errorf("facade = %v, want nil", f)
	}
	if !errors.Is(err, ErrParse) {
		t.Errorf("error = %v, want the category ErrParse", err)
	}
	if f, err := ParseFacade([]byte("{}")); f != nil || !errors.Is(err, ErrParse) {
		t.Errorf("ParseFacade: facade = %v, error = %v", f, err)
	}
}

// TestFacadeAccessors wraps a valid document of each of the eight types, and checks the accessors against the JSON.
func TestFacadeAccessors(t *testing.T) { // FOP-001, FOP-002
	for _, name := range []string{
		"catalog", "profile", "component-definition", "system-security-plan", "assessment-plan", "assessment-results",
		"plan-of-action-and-milestones", "mapping-collection",
	} {
		t.Run(name, func(t *testing.T) {
			data := corpusDocument(t, name+".json")
			var raw map[string]json.RawMessage
			if err := json.Unmarshal(data, &raw); err != nil {
				t.Fatal(err)
			}
			var body struct {
				UUID     string `json:"uuid"`
				Metadata struct {
					OSCALVersion string `json:"oscal-version"`
				} `json:"metadata"`
			}
			if err := json.Unmarshal(raw[name], &body); err != nil {
				t.Fatal(err)
			}
			f, err := ParseFacade(data)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.UUID(); got != body.UUID || got == "" {
				t.Errorf("UUID = %q, want %q", got, body.UUID)
			}
			if got := f.OSCALVersion(); got != body.Metadata.OSCALVersion || got == "" {
				t.Errorf("OSCALVersion = %q, want %q", got, body.Metadata.OSCALVersion)
			}
			if got, want := marshalJSON(t, f.Metadata()), compactOf(t, "metadata", raw[name]); got != want {
				t.Errorf("Metadata = %s, want %s", got, want)
			}
			if got, want := marshalJSON(t, f.Body()), compactOf(t, "", raw[name]); got != want {
				t.Errorf("Body differs from the JSON of the document")
			}
			if got, want := marshalJSON(t, f.Wrapper()), compactOf(t, "", data); got != want {
				t.Errorf("Wrapper differs from the JSON of the document")
			}
		})
	}
}

func marshalJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return compactOf(t, "", data)
}

// compactOf returns the canonical text of data, or of its member key. It sorts the keys, because only the content is
// under test.
func compactOf(t *testing.T, key string, data []byte) string {
	t.Helper()
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	if key != "" {
		v = v.(map[string]any)[key]
	}
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestFacadeZeroValuePanics(t *testing.T) { // FOP-006.01
	mustPanicNamingNewFacade(t, func() { new(Facade).UUID() })
}

func TestFacadeNilPanics(t *testing.T) { // FOP-006.02
	var f *Facade
	mustPanicNamingNewFacade(t, func() { _, _, _ = f.AssessmentPeriod() })
}

func TestFacadeEachMethodPanics(t *testing.T) { // FOP-006
	var f *Facade
	for name, call := range map[string]func(){
		"Wrapper":      func() { f.Wrapper() },
		"Body":         func() { f.Body() },
		"Metadata":     func() { f.Metadata() },
		"OSCALVersion": func() { f.OSCALVersion() },
		"UUID":         func() { f.UUID() },
	} {
		t.Run(name, func(t *testing.T) { mustPanicNamingNewFacade(t, call) })
	}
}

func mustPanicNamingNewFacade(t *testing.T, call func()) {
	t.Helper()
	defer func() {
		t.Helper()
		got := recover()
		if got == nil {
			t.Fatal("the call did not panic")
		}
		if msg, _ := got.(string); !strings.Contains(msg, "NewFacade") {
			t.Errorf("the panic value %v does not name NewFacade", got)
		}
	}()
	call()
}

// TestDocumentBodyUnion checks that the body type of each wrapper implements DocumentBody, and that exactly eight
// types have the method isDocumentBody.
func TestDocumentBodyUnion(t *testing.T) { // FOP-002
	body := reflect.TypeFor[DocumentBody]()
	for _, typ := range []reflect.Type{
		reflect.TypeFor[*AssessmentPlan](), reflect.TypeFor[*AssessmentResults](), reflect.TypeFor[*Catalog](),
		reflect.TypeFor[*ComponentDefinition](), reflect.TypeFor[*MappingCollection](),
		reflect.TypeFor[*PlanOfActionAndMilestones](), reflect.TypeFor[*Profile](), reflect.TypeFor[*SystemSecurityPlan](),
	} {
		if !typ.Implements(body) {
			t.Errorf("%s does not implement DocumentBody", typ)
		}
		if typ.Elem().Implements(body) {
			t.Errorf("%s implements DocumentBody", typ.Elem())
		}
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "facade.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil && fn.Name.Name == "isDocumentBody" {
			got = append(got, fn.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident).Name)
		}
	}
	slices.Sort(got)
	if len(got) != 8 {
		t.Errorf("types with isDocumentBody = %v, want 8 types", got)
	}
	// Each wrapper has a body type, so the eight types are the bodies of the eight wrappers.
	for _, doc := range []OscalDocument{
		&AssessmentPlanDocument{}, &AssessmentResultsDocument{}, &CatalogDocument{}, &ComponentDefinitionDocument{},
		&MappingCollectionDocument{}, &PlanOfActionAndMilestonesDocument{}, &ProfileDocument{},
		&SystemSecurityPlanDocument{},
	} {
		f, err := NewFacade(doc)
		if err != nil {
			t.Fatal(err)
		}
		name := reflect.TypeOf(f.Body()).Elem().Name()
		if !slices.Contains(got, name) {
			t.Errorf("the body %s of %T has no isDocumentBody", name, doc)
		}
	}
}

func TestDatetimeOrder(t *testing.T) { // FOP-005
	for _, tc := range []struct {
		name, a, b string
		before     bool // whether a is earlier than b
		equal      bool // whether neither is earlier
	}{
		{name: "tenth fraction digit", a: "2026-03-01T10:00:00.1234567891Z", b: "2026-03-01T10:00:00.1234567899Z", before: true},
		{name: "tenth fraction digit, reversed", a: "2026-03-01T10:00:00.1234567899Z", b: "2026-03-01T10:00:00.1234567891Z"},
		{name: "trailing zeros", a: "2026-03-01T10:00:00.50Z", b: "2026-03-01T10:00:00.5Z", equal: true},
		{name: "no fraction and zero fraction", a: "2026-03-01T10:00:00Z", b: "2026-03-01T10:00:00.000Z", equal: true},
		{name: "no fraction before a fraction", a: "2026-03-01T10:00:00Z", b: "2026-03-01T10:00:00.0000000001Z", before: true},
		{name: "one instant in two offsets", a: "2026-03-01T10:00:00-05:00", b: "2026-03-01T15:00:00Z", equal: true},
		{name: "the later day is the earlier instant", a: "2026-03-01T23:00:00-05:00", b: "2026-03-02T01:00:00Z"},
		{name: "fraction of the later offset", a: "2026-03-01T05:00:00.5-05:00", b: "2026-03-01T10:00:00.25Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, err := parseDatetime(tc.a)
			if err != nil {
				t.Fatal(err)
			}
			b, err := parseDatetime(tc.b)
			if err != nil {
				t.Fatal(err)
			}
			if got := a.before(&b); got != tc.before {
				t.Errorf("a.before(b) = %v, want %v", got, tc.before)
			}
			if tc.equal && b.before(&a) {
				t.Error("b.before(a) = true for equal values")
			}
			if !tc.equal && !tc.before && !b.before(&a) {
				t.Error("b.before(a) = false, want true")
			}
		})
	}
}

func TestDatetimeRejected(t *testing.T) { // FOP-005.03, FOP-005.04
	for name, value := range map[string]string{
		"not a datetime":        "tomorrow",
		"empty":                 "",
		"point with no digit":   "2026-03-01T10:00:00.Z",
		"comma fraction":        "2026-03-01T10:00:00,5Z",
		"no offset":             "2026-03-01T10:00:00",
		"no offset with a dot":  "2026-03-01T10:00:00.5",
		"rejected by time":      "2026-13-01T10:00:00Z",
		"text after the offset": "2026-03-01T10:00:00Zjunk",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parseDatetime(value)
			if err == nil {
				t.Fatal("no error")
			}
			if !hasNoCategory(err) {
				t.Errorf("the error %v has a category", err)
			}
		})
	}
}

func TestAssessmentPeriodNeedsAPlanOrResults(t *testing.T) { // FOP-004.01
	start, end, err := periodOf(t, parseDoc(t, string(corpusDocument(t, "catalog.json"))))
	if start != nil || end != nil {
		t.Errorf("bounds = %s, %s, want nil", text(start), text(end))
	}
	if !errors.Is(err, ErrAccess) {
		t.Errorf("error = %v, want the category ErrAccess", err)
	}
}

func TestAssessmentPeriodKeepsTheOffset(t *testing.T) { // FOP-004.02
	start, end, err := periodOf(t, parseDoc(t, string(corpusDocument(t, "assessment-plan-on-date.json"))))
	if err != nil {
		t.Fatal(err)
	}
	const want = "2026-05-04T10:30:00-04:00"
	if text(start) != want || text(end) != want {
		t.Errorf("bounds = %s, %s, want %s for both", text(start), text(end), want)
	}
}

func TestAssessmentPeriodAtFrequencyOnly(t *testing.T) { // FOP-004.03
	start, end, err := periodOf(t, parseDoc(t, string(corpusDocument(t, "assessment-plan-at-frequency.json"))))
	if err != nil {
		t.Fatal(err)
	}
	if start != nil || end != nil {
		t.Errorf("bounds = %s, %s, want nil", text(start), text(end))
	}
}

func TestAssessmentPeriodResultWithNoEnd(t *testing.T) { // FOP-004.04
	doc := &AssessmentResultsDocument{AssessmentResults: AssessmentResults{
		Results: []Result{{Start: "2026-03-01T10:00:00Z"}},
	}}
	start, end, err := periodOf(t, doc)
	if err != nil {
		t.Fatal(err)
	}
	if text(start) != "2026-03-01T10:00:00Z" || end != nil {
		t.Errorf("bounds = %s, %s, want 2026-03-01T10:00:00Z and nil", text(start), text(end))
	}
}

// TestAssessmentPeriodOpenResultFirst checks that an open result at any position empties the end of Assessment Results,
// and that the start stays the earliest start [FOP-004.05].
func TestAssessmentPeriodOpenResultFirst(t *testing.T) { // FOP-004.05
	doc := &AssessmentResultsDocument{AssessmentResults: AssessmentResults{
		Results: []Result{
			{Start: "2026-03-01T09:00:00Z"},
			{Start: "2026-03-01T10:00:00Z", End: new("2026-03-01T11:00:00Z")},
		},
	}}
	start, end, err := periodOf(t, doc)
	if err != nil {
		t.Fatal(err)
	}
	if text(start) != "2026-03-01T09:00:00Z" || end != nil {
		t.Errorf("bounds = %s, %s, want 2026-03-01T09:00:00Z and nil", text(start), text(end))
	}
}

// TestAssessmentPeriodOpenResultAtAnyPosition checks that an open result empties the end of Assessment Results
// wherever it is, and that the start stays the earliest start [FOP-004.05].
func TestAssessmentPeriodOpenResultAtAnyPosition(t *testing.T) { // FOP-004.05
	for _, tc := range []struct {
		name    string
		results []Result
		start   string
	}{
		{
			name: "open result in the middle",
			results: []Result{
				{Start: "2026-03-01T09:00:00Z", End: new("2026-03-01T10:00:00Z")},
				{Start: "2026-03-01T09:30:00Z"},
				{Start: "2026-03-01T11:00:00Z", End: new("2026-03-01T12:00:00Z")},
			},
			start: "2026-03-01T09:00:00Z",
		},
		{
			name: "open result last",
			results: []Result{
				{Start: "2026-03-01T09:00:00Z", End: new("2026-03-01T10:00:00Z")},
				{Start: "2026-03-01T11:00:00Z"},
			},
			start: "2026-03-01T09:00:00Z",
		},
		{
			name: "two open results",
			results: []Result{
				{Start: "2026-03-01T09:00:00Z"},
				{Start: "2026-03-01T08:00:00Z"},
				{Start: "2026-03-01T10:00:00Z", End: new("2026-03-01T11:00:00Z")},
			},
			start: "2026-03-01T08:00:00Z",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &AssessmentResultsDocument{AssessmentResults: AssessmentResults{Results: tc.results}}
			start, end, err := periodOf(t, doc)
			if err != nil {
				t.Fatal(err)
			}
			if text(start) != tc.start || end != nil {
				t.Errorf("bounds = %s, %s, want %s and nil", text(start), text(end), tc.start)
			}
		})
	}
}

// TestAssessmentPeriodNoResults checks that Assessment Results with no result gives nil bounds and no error [FOP-004].
func TestAssessmentPeriodNoResults(t *testing.T) { // FOP-004
	doc := &AssessmentResultsDocument{AssessmentResults: AssessmentResults{Results: nil}}
	start, end, err := periodOf(t, doc)
	if err != nil {
		t.Fatal(err)
	}
	if start != nil || end != nil {
		t.Errorf("bounds = %s, %s, want nil", text(start), text(end))
	}
}

// TestAssessmentPeriodBadEndAfterOpenResult checks that the walk still reads each end after an open result, so a bad
// value gives an error and nil bounds [FOP-005].
func TestAssessmentPeriodBadEndAfterOpenResult(t *testing.T) { // FOP-005
	doc := &AssessmentResultsDocument{AssessmentResults: AssessmentResults{
		Results: []Result{
			{Start: "2026-03-01T09:00:00Z"},
			{Start: "2026-03-01T10:00:00Z", End: new("tomorrow")},
		},
	}}
	start, end, err := periodOf(t, doc)
	if start != nil || end != nil {
		t.Errorf("bounds = %s, %s, want nil", text(start), text(end))
	}
	if err == nil || !strings.Contains(err.Error(), "tomorrow") {
		t.Errorf("error = %v, want an error that names the value", err)
	}
}

func TestAssessmentPeriodTenthFractionDigit(t *testing.T) { // FOP-005.01
	start, end, err := periodOf(t, planWithOnDates("2026-03-01T10:00:00.1234567899Z", "2026-03-01T10:00:00.1234567891Z"))
	if err != nil {
		t.Fatal(err)
	}
	if text(start) != "2026-03-01T10:00:00.1234567891Z" || text(end) != "2026-03-01T10:00:00.1234567899Z" {
		t.Errorf("bounds = %s, %s", text(start), text(end))
	}
}

func TestAssessmentPeriodTrailingZeros(t *testing.T) { // FOP-005.02
	start, end, err := periodOf(t, planWithOnDates("2026-03-01T10:00:00.50Z", "2026-03-01T10:00:00.5Z"))
	if err != nil {
		t.Fatal(err)
	}
	if text(start) != "2026-03-01T10:00:00.50Z" || text(end) != "2026-03-01T10:00:00.50Z" {
		t.Errorf("bounds = %s, %s, want the first value for both", text(start), text(end))
	}
}

func TestAssessmentPeriodNotADatetime(t *testing.T) { // FOP-005.03
	start, end, err := periodOf(t, planWithOnDates("tomorrow"))
	if start != nil || end != nil {
		t.Errorf("bounds = %s, %s, want nil", text(start), text(end))
	}
	if err == nil || !hasNoCategory(err) || !strings.Contains(err.Error(), "tomorrow") {
		t.Errorf("error = %v, want an error with no category that names the value", err)
	}
}

func TestAssessmentPeriodCommaFraction(t *testing.T) { // FOP-005.04
	start, end, err := periodOf(t, planWithOnDates("2026-03-01T10:00:00,5Z"))
	if start != nil || end != nil {
		t.Errorf("bounds = %s, %s, want nil", text(start), text(end))
	}
	if err == nil || !hasNoCategory(err) {
		t.Errorf("error = %v, want an error with no category", err)
	}
}

func TestAssessmentPeriodBadValueLaterInTheWalk(t *testing.T) { // FOP-005
	start, end, err := periodOf(t, planWithOnDates("2026-03-01T10:00:00Z", "tomorrow"))
	if start != nil || end != nil || err == nil {
		t.Errorf("bounds = %s, %s, error = %v, want nil bounds and an error", text(start), text(end), err)
	}
}

func TestAssessmentPeriodMixedOffsets(t *testing.T) { // FAC-007.01
	start, end, err := periodOf(t, parseDoc(t, string(corpusDocument(t, "assessment-plan-mixed-offsets.json"))))
	if err != nil {
		t.Fatal(err)
	}
	if text(start) != "2026-03-02T01:00:00Z" || text(end) != "2026-03-01T23:00:00-05:00" {
		t.Errorf("bounds = %s, %s", text(start), text(end))
	}
}

func TestAssessmentPeriodEqualInstant(t *testing.T) { // FAC-007.02
	start, end, err := periodOf(t, parseDoc(t, string(corpusDocument(t, "assessment-plan-equal-instant.json"))))
	if err != nil {
		t.Fatal(err)
	}
	if text(start) != "2026-03-01T12:00:00Z" || text(end) != "2026-03-01T12:00:00Z" {
		t.Errorf("bounds = %s, %s", text(start), text(end))
	}
}

func TestAssessmentPeriodSeventhFractionDigit(t *testing.T) { // FAC-007.03
	doc := parseDoc(t, string(corpusDocument(t, "assessment-results-seventh-fraction-digit.json")))
	start, end, err := periodOf(t, doc)
	if err != nil {
		t.Fatal(err)
	}
	if text(start) != "2026-03-01T05:00:00.1234567-05:00" || text(end) != "2026-03-01T06:00:00.0000001-05:00" {
		t.Errorf("bounds = %s, %s", text(start), text(end))
	}
}

func TestAssessmentPeriodTimingKinds(t *testing.T) { // FAC-005
	start, end, err := periodOf(t, parseDoc(t, string(corpusDocument(t, "assessment-plan-timing-kinds.json"))))
	if err != nil {
		t.Fatal(err)
	}
	if text(start) != "2026-01-15T08:00:00Z" || text(end) != "2026-03-31T23:59:59Z" {
		t.Errorf("bounds = %s, %s", text(start), text(end))
	}
}

func TestAssessmentPeriodBoundsAreCopies(t *testing.T) { // FOP-004
	doc := planWithOnDates("2026-03-01T10:00:00Z")
	start, end, err := periodOf(t, doc)
	if err != nil {
		t.Fatal(err)
	}
	*start, *end = "changed", "changed"
	if got := doc.AssessmentPlan.Tasks[0].Timing.(*TaskTimingWithOnDate).OnDate.Date; got != "2026-03-01T10:00:00Z" {
		t.Errorf("the date of the document is %q after a change through a bound", got)
	}
}

func TestAssessmentPeriodNilTimingPointer(t *testing.T) { // FOP-004
	var onDate *TaskTimingWithOnDate
	var dateRange *TaskTimingWithDateRange
	doc := &AssessmentPlanDocument{AssessmentPlan: AssessmentPlan{Tasks: []Task{{Timing: onDate}, {Timing: dateRange}}}}
	start, end, err := periodOf(t, doc)
	if err != nil || start != nil || end != nil {
		t.Fatalf("got %s, %s, %v; want nil bounds and no error", text(start), text(end), err)
	}
}
