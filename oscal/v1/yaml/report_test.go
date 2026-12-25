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
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
	"github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
)

// reportCatalogYAML is a schema-valid YAML catalog whose three control properties fail the constraint manifest.
const reportCatalogYAML = `catalog:
  uuid: 11111111-1111-4111-8111-111111111111
  metadata:
` + metadataYAML + `  controls:
    - id: c1
      title: C
      props:
        - name: bogus
          value: v
        - name: bogus
          value: v
        - name: bogus
          value: v
`

// reportCatalogJSON is the JSON value of reportCatalogYAML.
func reportCatalogJSON() string {
	return strings.TrimSuffix(catalogJSON, "}}") + `,"controls": [{"id": "c1", "title": "C", "props": [` +
		`{"name": "bogus", "value": "v"}, {"name": "bogus", "value": "v"},` +
		` {"name": "bogus", "value": "v"}]}]}}`
}

// aliasLimitYAML returns seven levels of anchored sequences with ten aliases at each level. Its expansion passes the
// yaml-alias-nodes limit.
func aliasLimitYAML() string {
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
	return b.String()
}

// aliasByteLimitYAML returns a YAML mapping whose aliases write 65 MiB of scalar text. Its expansion passes the
// yaml-alias-bytes limit but stays below the yaml-alias-nodes limit.
func aliasByteLimitYAML() []byte {
	const mib = 1 << 20
	var b strings.Builder
	b.WriteString(`a: &v "`)
	b.WriteString(strings.Repeat("x", mib))
	b.WriteString("\"\n")
	for i := range 65 {
		b.WriteString("k")
		b.WriteString(strconv.Itoa(i))
		b.WriteString(": *v\n")
	}
	return []byte(b.String())
}

// typedReport adapts a typed report form to one function type for the table.
func typedReport[D any](report func([]byte) (D, []oscal.Failure, error)) func([]byte) (any, []oscal.Failure, error) {
	return func(data []byte) (any, []oscal.Failure, error) { return report(data) }
}

// TestReportYAMLConstraintFailures checks that a YAML report gives the same document and entries as the JSON report
// form on the JSON value of the input.
func TestReportYAMLConstraintFailures(t *testing.T) { // YOP-009.01
	wantDoc, wantFailures, err := oscal.ParseReport([]byte(reportCatalogJSON()))
	if err != nil {
		t.Fatal(err)
	}
	doc, failures, err := yaml.ParseReport([]byte(reportCatalogYAML))
	if err != nil {
		t.Fatalf("ParseReport gives the error %v", err)
	}
	if !reflect.DeepEqual(doc, wantDoc) {
		t.Errorf("ParseReport gives %T, want the document of oscal.ParseReport", doc)
	}
	if !reflect.DeepEqual(failures, wantFailures) {
		t.Errorf("the failures are %+v, want %+v", failures, wantFailures)
	}
	if len(failures) == 0 {
		t.Error("ParseReport returns no failure for the constraint violations")
	}
}

// TestReportYAMLFromString checks that ParseReportString gives the result of ParseReport for the same YAML text.
func TestReportYAMLFromString(t *testing.T) { // YOP-009.02
	wantDoc, wantFailures, err := yaml.ParseReport([]byte(reportCatalogYAML))
	if err != nil {
		t.Fatal(err)
	}
	doc, failures, err := yaml.ParseReportString(reportCatalogYAML)
	if err != nil {
		t.Fatalf("ParseReportString gives the error %v", err)
	}
	if !reflect.DeepEqual(doc, wantDoc) || !reflect.DeepEqual(failures, wantFailures) {
		t.Errorf("ParseReportString gives %T and %+v, want %T and %+v", doc, failures, wantDoc, wantFailures)
	}
}

// TestReportYAMLReadFault checks that a fault of the YAML read gives no document, no failures, and a parse error with
// no entry.
func TestReportYAMLReadFault(t *testing.T) { // YOP-009.03
	input := "catalog:\n  uuid: 11111111-1111-4111-8111-111111111111\n  metadata:\n" +
		"    title: A\n    \"title\": B\n"
	doc, failures, err := yaml.ParseReport([]byte(input))
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	oe := asOscalError(t, err)
	if !errors.Is(err, oscal.ErrParse) || len(oe.Entries) != 0 {
		t.Errorf("the error is %v, want ErrParse with no entry", err)
	}
}

// TestReportYAMLFileMissingPath checks that a missing path gives no document and no failures, and an error that names
// the path.
func TestReportYAMLFileMissingPath(t *testing.T) { // YOP-009.04
	path := filepath.Join(t.TempDir(), "missing.yaml")
	doc, failures, err := yaml.ParseReportFile(path)
	if doc != nil || failures != nil {
		t.Errorf("ParseReportFile gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	if !errors.Is(err, oscal.ErrNotFound) {
		t.Fatalf("the error is %v, want ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("the message %q does not name the path", err)
	}
}

// TestReportYAMLAliasLimit checks that the yaml-alias-nodes limit applies to a report form.
func TestReportYAMLAliasLimit(t *testing.T) { // YOP-009.05
	doc, failures, err := yaml.ParseReport([]byte(catalogYAML + aliasLimitYAML()))
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	oe := asOscalError(t, err)
	if !errors.Is(err, oscal.ErrParse) || oe.Limit != "yaml-alias-nodes" {
		t.Errorf("the error is %v, want ErrParse with the limit yaml-alias-nodes", err)
	}
}

// TestReportYAMLTypedOtherDocumentType checks that a typed YAML report gives ErrDocumentTypeMismatch for a valid
// document of another type.
func TestReportYAMLTypedOtherDocumentType(t *testing.T) { // YOP-010.01
	doc, failures, err := yaml.ParseCatalogReport([]byte(profileYAML))
	if doc != nil || failures != nil {
		t.Errorf("ParseCatalogReport gives document %v and failures %+v, want nil and nil", doc, failures)
	}
	if !errors.Is(err, oscal.ErrDocumentTypeMismatch) {
		t.Fatalf("the error is %v, want ErrDocumentTypeMismatch", err)
	}
	if !strings.Contains(err.Error(), "catalog") {
		t.Errorf("the message %q does not name catalog", err)
	}
}

// TestReportYAMLTypedReadFault checks that a typed YAML report gives the YAML read error and no document or failures.
func TestReportYAMLTypedReadFault(t *testing.T) { // YOP-010
	input := "catalog:\n  uuid: 11111111-1111-4111-8111-111111111111\n  metadata:\n" +
		"    title: A\n    \"title\": B\n"
	doc, failures, err := yaml.ParseCatalogReport([]byte(input))
	if doc != nil || failures != nil {
		t.Errorf("ParseCatalogReport gives document %v and failures %+v, want nil and nil", doc, failures)
	}
	oe := asOscalError(t, err)
	if !errors.Is(err, oscal.ErrParse) || len(oe.Entries) != 0 {
		t.Errorf("the error is %v, want ErrParse with no entry", err)
	}
}

// TestReportYAMLFileReadError checks that a path that cannot be read gives ErrRead, names the path, and gives no
// document or failures.
func TestReportYAMLFileReadError(t *testing.T) { // YOP-009.04
	path := t.TempDir()
	doc, failures, err := yaml.ParseReportFile(path)
	if doc != nil || failures != nil {
		t.Errorf("ParseReportFile gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	if !errors.Is(err, oscal.ErrRead) {
		t.Fatalf("the error is %v, want ErrRead", err)
	}
	if errors.Is(err, oscal.ErrParse) || errors.Is(err, oscal.ErrNotFound) {
		t.Errorf("the category of %v is also ErrParse or ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("the message %q does not name the path", err)
	}
}

// TestReportYAMLJSONDepthLimit checks that the json-depth limit applies to a YAML report.
func TestReportYAMLJSONDepthLimit(t *testing.T) { // YOP-009.05
	input := strings.Repeat("[", 1001) + strings.Repeat("]", 1001)
	doc, failures, err := yaml.ParseReport([]byte(input))
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	oe := asOscalError(t, err)
	if !errors.Is(err, oscal.ErrParse) || oe.Limit != "json-depth" {
		t.Errorf("the error is %v, want ErrParse with the limit json-depth", err)
	}
}

// TestReportYAMLAliasByteLimit checks that the yaml-alias-bytes limit applies to a YAML report.
func TestReportYAMLAliasByteLimit(t *testing.T) { // YOP-009.05
	doc, failures, err := yaml.ParseReport(aliasByteLimitYAML())
	if doc != nil || failures != nil {
		t.Errorf("ParseReport gives document %T and failures %+v, want nil and nil", doc, failures)
	}
	oe := asOscalError(t, err)
	if !errors.Is(err, oscal.ErrParse) || oe.Limit != "yaml-alias-bytes" {
		t.Errorf("the error is %v, want ErrParse with the limit yaml-alias-bytes", err)
	}
}

// TestReportYAMLTypedEachDocumentType checks that each typed YAML report form returns the wrapper of its own document
// type, no entry, and no error for a valid YAML document of that type.
//
//spec:proves YML-012.08
func TestReportYAMLTypedEachDocumentType(t *testing.T) { // YOP-010.02
	forms := map[string]func([]byte) (any, []oscal.Failure, error){
		"assessment-plan":               typedReport(yaml.ParseAssessmentPlanReport),
		"assessment-results":            typedReport(yaml.ParseAssessmentResultsReport),
		"catalog":                       typedReport(yaml.ParseCatalogReport),
		"component-definition":          typedReport(yaml.ParseComponentDefinitionReport),
		"mapping-collection":            typedReport(yaml.ParseMappingCollectionReport),
		"plan-of-action-and-milestones": typedReport(yaml.ParsePlanOfActionAndMilestonesReport),
		"profile":                       typedReport(yaml.ParseProfileReport),
		"system-security-plan":          typedReport(yaml.ParseSystemSecurityPlanReport),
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
		root := rootKey(t, data)
		form, ok := forms[root]
		if !ok {
			t.Fatalf("%s has the unknown root key %q", name, root)
		}
		seen[root] = true
		got, failures, err := form(out)
		if err != nil {
			t.Errorf("%s: the report form of %s gives the error %v", name, root, err)
			continue
		}
		if failures != nil {
			t.Errorf("%s: the failures are %+v, want nil", name, failures)
		}
		if reflect.TypeOf(got) != reflect.TypeOf(doc) {
			t.Errorf("%s: the report form of %s gives %T, want %T", name, root, got, doc)
		}
	}
	for root := range forms {
		if !seen[root] {
			t.Errorf("the corpus has no valid document of the type %s", root)
		}
	}
}
