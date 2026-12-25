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
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const reportResource = `"back-matter": {"resources": [{"uuid": "22222222-2222-4222-8222-222222222222",` +
	` "props": [{"name": "published", "value": "zz-invalid"}]}]}`

// reportCatalog returns a schema-valid catalog with three rejected control properties and a back-matter resource whose
// published property is not a date-time. Each fault is a constraint failure.
func reportCatalog() string {
	return strings.TrimSuffix(catalogWithControls(propsControl(3)), "}}") + "," + reportResource + "}}"
}

// reportProfile returns a schema-valid profile whose back-matter resource has a published property that is not a
// date-time. The constraint manifest rejects that value.
func reportProfile() string {
	return `{"profile": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"},` +
		` "imports": [{"href": "https://example.com/catalog.json", "include-all": {}}], ` + reportResource + `}}`
}

// TestReportConstraintFailures checks that a report returns the document and the exact entries of the parse error for
// an input that fails only the constraint manifest.
func TestReportConstraintFailures(t *testing.T) { // OPS-006.01
	input := reportCatalog()
	parseErr := parseError(t, input)
	doc, failures, err := ParseReport([]byte(input))
	if err != nil {
		t.Fatalf("ParseReport gives the error %v", err)
	}
	if _, ok := doc.(*CatalogDocument); !ok {
		t.Errorf("ParseReport gives %T, want *CatalogDocument", doc)
	}
	if !reflect.DeepEqual(failures, parseErr.Entries) {
		t.Errorf("the failures are %+v, want the parse entries %+v", failures, parseErr.Entries)
	}
	var departure bool
	for _, failure := range failures {
		if failure.Departure != "" {
			departure = true
		}
	}
	if !departure {
		t.Error("no failure carries a departure")
	}
}

// TestReportValidDocument checks that a conformant document gives the parse result, no failure, and no error.
func TestReportValidDocument(t *testing.T) { // OPS-006.02
	want, err := Parse([]byte(minimalCatalog))
	if err != nil {
		t.Fatal(err)
	}
	doc, failures, err := ParseReport([]byte(minimalCatalog))
	if err != nil {
		t.Fatalf("ParseReport gives the error %v", err)
	}
	if !reflect.DeepEqual(doc, want) {
		t.Errorf("ParseReport gives %T, want the result of Parse", doc)
	}
	if failures != nil {
		t.Errorf("the failures are %+v, want nil", failures)
	}
}

// TestReportFromString checks that ParseReportString gives the result of ParseReport for the same text.
func TestReportFromString(t *testing.T) {
	input := reportCatalog()
	wantDoc, wantFailures, err := ParseReport([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	doc, failures, err := ParseReportString(input)
	if err != nil {
		t.Fatalf("ParseReportString gives the error %v", err)
	}
	if !reflect.DeepEqual(doc, wantDoc) || !reflect.DeepEqual(failures, wantFailures) {
		t.Errorf("ParseReportString gives %T and %+v, want %T and %+v", doc, failures, wantDoc, wantFailures)
	}
}

// TestReportSchemaFailure checks that a schema fault gives no document and no failures, and the parse error of Parse.
func TestReportSchemaFailure(t *testing.T) { // OPS-006.04
	input := strings.Replace(minimalCatalog, `"catalog": {`, `"catalog": {"unknown": 1, `, 1)
	parseErr := parseError(t, input)
	doc, failures, err := ParseReport([]byte(input))
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	var reportErr *Error
	if !errors.As(err, &reportErr) || !errors.Is(err, ErrParse) {
		t.Fatalf("the error is %v, want a parse error", err)
	}
	if !reflect.DeepEqual(reportErr.Entries, parseErr.Entries) {
		t.Errorf("the entries are %+v, want %+v", reportErr.Entries, parseErr.Entries)
	}
}

// TestReportFileMissingPath checks that a missing path gives no document and no failures, and an error that names the
// path.
func TestReportFileMissingPath(t *testing.T) { // OPS-006.05
	path := filepath.Join(t.TempDir(), "missing.json")
	doc, failures, err := ParseReportFile(path)
	if doc != nil || failures != nil {
		t.Errorf("ParseReportFile gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("the error is %v, want ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("the message %q does not name the path", err)
	}
}

// TestReportMoreFailuresThanLimit checks that the limit of the constraint-failure entries applies to a report.
func TestReportMoreFailuresThanLimit(t *testing.T) { // OPS-006.06
	doc, failures, err := ParseReport([]byte(catalogWithControls(propsControl(2000))))
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	var reportErr *Error
	if !errors.As(err, &reportErr) || !errors.Is(err, ErrParse) {
		t.Fatalf("the error is %v, want a parse error", err)
	}
	if reportErr.Limit != "constraint-failures" || len(reportErr.Entries) != 1000 || !reportErr.Incomplete {
		t.Errorf("the error has limit %q, %d entries, and Incomplete %v", reportErr.Limit, len(reportErr.Entries),
			reportErr.Incomplete)
	}
}

// TestReportWorkOverLimit checks that a report gives the constraint-work limit error and no document when the
// evaluator passes the work limit.
func TestReportWorkOverLimit(t *testing.T) { // OPS-006.07
	replaceEvaluator(t, workLimitEvaluator{})
	doc, failures, err := ParseReport([]byte(minimalCatalog))
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	var reportErr *Error
	if !errors.As(err, &reportErr) || !errors.Is(err, ErrParse) {
		t.Fatalf("the error is %v, want a parse error", err)
	}
	if reportErr.Limit != "constraint-work" || len(reportErr.Entries) != 0 {
		t.Errorf("the error has limit %q and %d entries, want constraint-work and none", reportErr.Limit,
			len(reportErr.Entries))
	}
}

// TestReportNestingOverLimit checks that a report gives the json-depth limit error for 1001 nested arrays.
func TestReportNestingOverLimit(t *testing.T) { // OPS-006.08
	input := strings.Repeat("[", 1001) + strings.Repeat("]", 1001)
	doc, failures, err := ParseReport([]byte(input))
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	var reportErr *Error
	if !errors.As(err, &reportErr) || !errors.Is(err, ErrParse) || reportErr.Limit != "json-depth" {
		t.Errorf("the error is %v, want a parse error with the limit json-depth", err)
	}
}

// TestReportTypedConstraintFailures checks that a typed report gives the same document and failures as ParseReport.
func TestReportTypedConstraintFailures(t *testing.T) { // OPS-007.01
	input := reportCatalog()
	wantDoc, wantFailures, err := ParseReport([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	doc, failures, err := ParseCatalogReport([]byte(input))
	if err != nil {
		t.Fatalf("ParseCatalogReport gives the error %v", err)
	}
	if !reflect.DeepEqual(doc, wantDoc) || !reflect.DeepEqual(failures, wantFailures) {
		t.Errorf("ParseCatalogReport gives %T and %+v, want %T and %+v", doc, failures, wantDoc, wantFailures)
	}
}

// TestReportTypedOtherDocumentType checks that a typed report gives ErrDocumentTypeMismatch for a valid document of
// another type.
func TestReportTypedOtherDocumentType(t *testing.T) { // OPS-007.02
	profile := corpusDocumentsByType(t)["profile"]
	doc, failures, err := ParseCatalogReport(profile)
	if doc != nil || failures != nil {
		t.Errorf("ParseCatalogReport gives document %v and failures %+v, want nil and nil", doc, failures)
	}
	if !errors.Is(err, ErrDocumentTypeMismatch) {
		t.Fatalf("the error is %v, want ErrDocumentTypeMismatch", err)
	}
	if !strings.Contains(err.Error(), "catalog") {
		t.Errorf("the message %q does not name catalog", err)
	}
}

// TestReportTypedOtherTypeWithConstraintFailure checks that the constraint check runs before the type test. A profile
// that fails the manifest still gives ErrDocumentTypeMismatch to a typed catalog report.
func TestReportTypedOtherTypeWithConstraintFailure(t *testing.T) { // OPS-007.03
	input := reportProfile()
	parseErr := parseError(t, input)
	var found bool
	for _, entry := range parseErr.Entries {
		if entry.ConstraintID == "oscal-back-matter-resource-prop-published-datatype" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the parse entries %+v do not name the published-datatype constraint", parseErr.Entries)
	}

	doc, failures, err := ParseCatalogReport([]byte(input))
	if doc != nil || failures != nil {
		t.Errorf("ParseCatalogReport gives document %v and failures %+v, want nil and nil", doc, failures)
	}
	if !errors.Is(err, ErrDocumentTypeMismatch) {
		t.Errorf("the error is %v, want ErrDocumentTypeMismatch", err)
	}
}

// TestReportTypedParseFailure checks that a typed report returns the parse error and no document or failures when
// the read or the schema check fails.
func TestReportTypedParseFailure(t *testing.T) { // OPS-007
	input := strings.Replace(minimalCatalog, `"catalog": {`, `"catalog": {"unknown": 1, `, 1)
	want := parseError(t, input)
	doc, failures, err := ParseCatalogReport([]byte(input))
	if doc != nil || failures != nil {
		t.Errorf("ParseCatalogReport gives document %v and failures %+v, want nil and nil", doc, failures)
	}
	var reportErr *Error
	if !errors.As(err, &reportErr) || !errors.Is(err, ErrParse) {
		t.Fatalf("the error is %v, want a parse error", err)
	}
	if !reflect.DeepEqual(reportErr, want) {
		t.Errorf("the error is %+v, want the parse error %+v", reportErr, want)
	}
}

// TestReportFileReadError checks that a path that cannot be read gives ErrRead, names the path, and gives no document
// or failures.
func TestReportFileReadError(t *testing.T) { // OPS-006.05
	path := t.TempDir()
	doc, failures, err := ParseReportFile(path)
	if doc != nil || failures != nil {
		t.Errorf("ParseReportFile gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	if !errors.Is(err, ErrRead) {
		t.Fatalf("the error is %v, want ErrRead", err)
	}
	if errors.Is(err, ErrParse) || errors.Is(err, ErrNotFound) {
		t.Errorf("the category of %v is also ErrParse or ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("the message %q does not name the path", err)
	}
}

// TestReportVersionProperty checks that a report gives the version property of the parse error of Parse.
func TestReportVersionProperty(t *testing.T) { // OPS-006.04
	input := catalogOfVersion("2.0.0")
	parseErr := parseError(t, input)
	doc, failures, err := ParseReport([]byte(input))
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	var reportErr *Error
	if !errors.As(err, &reportErr) || !errors.Is(err, ErrParse) {
		t.Fatalf("the error is %v, want a parse error", err)
	}
	want := VersionProperty{Declared: "2.0.0", Release: OSCALRelease}
	if reportErr.Version == nil || *reportErr.Version != want {
		t.Errorf("Version = %+v, want %+v", reportErr.Version, want)
	}
	if !reflect.DeepEqual(reportErr.Version, parseErr.Version) {
		t.Errorf("Version = %+v, want the version property of Parse %+v", reportErr.Version, parseErr.Version)
	}
}

// TestReportTypedEachDocumentType checks that each typed report form returns the wrapper of its own document type.
func TestReportTypedEachDocumentType(t *testing.T) { // OPS-007.04
	type reportForm struct {
		name   string
		report func([]byte) (any, []Failure, error)
	}
	forms := map[string]reportForm{
		"assessment-plan":      {"ParseAssessmentPlanReport", func(b []byte) (any, []Failure, error) { d, f, e := ParseAssessmentPlanReport(b); return d, f, e }},
		"assessment-results":   {"ParseAssessmentResultsReport", func(b []byte) (any, []Failure, error) { d, f, e := ParseAssessmentResultsReport(b); return d, f, e }},
		"catalog":              {"ParseCatalogReport", func(b []byte) (any, []Failure, error) { d, f, e := ParseCatalogReport(b); return d, f, e }},
		"component-definition": {"ParseComponentDefinitionReport", func(b []byte) (any, []Failure, error) { d, f, e := ParseComponentDefinitionReport(b); return d, f, e }},
		"mapping-collection":   {"ParseMappingCollectionReport", func(b []byte) (any, []Failure, error) { d, f, e := ParseMappingCollectionReport(b); return d, f, e }},
		"plan-of-action-and-milestones": {"ParsePlanOfActionAndMilestonesReport", func(b []byte) (any, []Failure, error) {
			d, f, e := ParsePlanOfActionAndMilestonesReport(b)
			return d, f, e
		}},
		"profile":              {"ParseProfileReport", func(b []byte) (any, []Failure, error) { d, f, e := ParseProfileReport(b); return d, f, e }},
		"system-security-plan": {"ParseSystemSecurityPlanReport", func(b []byte) (any, []Failure, error) { d, f, e := ParseSystemSecurityPlanReport(b); return d, f, e }},
	}
	for rootKey, data := range corpusDocumentsByType(t) {
		form := forms[rootKey]
		t.Run(form.name, func(t *testing.T) {
			doc, failures, err := form.report(data)
			if err != nil {
				t.Fatalf("%s gives the error %v", form.name, err)
			}
			if failures != nil {
				t.Errorf("the failures are %+v, want nil", failures)
			}
			want := "*oscal." + strings.TrimSuffix(strings.TrimPrefix(form.name, "Parse"), "Report") + "Document"
			if got := fmt.Sprintf("%T", doc); got != want {
				t.Errorf("%s gives %s, want %s", form.name, got, want)
			}
		})
	}
}
