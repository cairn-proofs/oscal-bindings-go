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

import "github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"

// ParseReport reads an OSCAL JSON document from bytes and returns the document and its constraint failures [PRS-031].
// It gives the result of [Parse], with one exception. When Parse gives a parse error for a complete result of the
// constraint manifest, ParseReport returns the document, the entries of that error, and no error.
//
// The three return values obey these rules:
//
//  1. An error gives a nil document, nil failures, and the error of [Parse].
//  2. No error and no constraint failure gives the document of [Parse], nil failures, and a nil error.
//  3. No error and constraint failures gives the document of [Parse], the entries of the parse error that [Parse]
//     gives for the same bytes, and a nil error. The entries have the order of their locations and carry the departure
//     of each failure.
//
// A failure of the schema, a read failure, and a passed limit are not constraint failures of a complete result, so
// they give an error. The limits of [Parse] apply to ParseReport: json-depth, constraint-work and constraint-failures.
// Over a limit, ParseReport gives the parse error of Parse, a nil document, and no entry. docs/limits.md states the
// limits and their values.
func ParseReport(data []byte) (OscalDocument, []Failure, error) {
	return reportDocument(data)
}

// ParseReportString reads an OSCAL JSON document from text and returns the document and its constraint failures. It
// extends [ParseString] as [ParseReport] extends [Parse], and gives the same result as [ParseReport] for the bytes of
// text.
func ParseReportString(text string) (OscalDocument, []Failure, error) {
	return reportDocument([]byte(text))
}

// ParseReportFile reads an OSCAL JSON document from the file at path and returns the document and its constraint
// failures. It extends [ParseFile] as [ParseReport] extends [Parse].
//
// A path that does not exist gives an *[Error] in the category [ErrNotFound]. Each other failure to read the file gives
// an *[Error] in the category [ErrRead]. The message of both errors names the path. A file that fails only the
// constraint manifest gives the document, the entries, and no error.
func ParseReportFile(path string) (OscalDocument, []Failure, error) {
	data, err := oscalerr.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return reportDocument(data)
}

// reportTyped runs reportDocument and tests the type of the document. For a document of another type, it returns no
// document, no failures, and an error in the category [ErrDocumentTypeMismatch] that names rootKey [PRS-003]. The
// constraint check runs before the type test, so a document of another type that fails a constraint gives the type
// error and not the failures [OPS-007.03].
func reportTyped[D OscalDocument](data []byte, rootKey string) (D, []Failure, error) {
	var zero D
	doc, failures, err := reportDocument(data)
	if err != nil {
		return zero, nil, err
	}
	d, ok := doc.(D)
	if !ok {
		return zero, nil, documentTypeMismatch(doc, rootKey)
	}
	return d, failures, nil
}

// ParseAssessmentPlanReport reads an OSCAL JSON assessment plan from bytes and returns its constraint failures. It
// extends [ParseAssessmentPlan] as [ParseReport] extends [Parse]. A document of another type gives an error in the
// category [ErrDocumentTypeMismatch].
func ParseAssessmentPlanReport(data []byte) (*AssessmentPlanDocument, []Failure, error) {
	return reportTyped[*AssessmentPlanDocument](data, "assessment-plan")
}

// ParseAssessmentResultsReport reads OSCAL JSON assessment results from bytes and returns their constraint failures.
// It extends [ParseAssessmentResults] as [ParseReport] extends [Parse]. A document of another type gives an error in
// the category [ErrDocumentTypeMismatch].
func ParseAssessmentResultsReport(data []byte) (*AssessmentResultsDocument, []Failure, error) {
	return reportTyped[*AssessmentResultsDocument](data, "assessment-results")
}

// ParseCatalogReport reads an OSCAL JSON catalog from bytes and returns its constraint failures. It extends
// [ParseCatalog] as [ParseReport] extends [Parse]. A document of another type gives an error in the category
// [ErrDocumentTypeMismatch].
func ParseCatalogReport(data []byte) (*CatalogDocument, []Failure, error) {
	return reportTyped[*CatalogDocument](data, "catalog")
}

// ParseComponentDefinitionReport reads an OSCAL JSON component definition from bytes and returns its constraint
// failures. It extends [ParseComponentDefinition] as [ParseReport] extends [Parse]. A document of another type gives
// an error in the category [ErrDocumentTypeMismatch].
func ParseComponentDefinitionReport(data []byte) (*ComponentDefinitionDocument, []Failure, error) {
	return reportTyped[*ComponentDefinitionDocument](data, "component-definition")
}

// ParseMappingCollectionReport reads an OSCAL JSON mapping collection from bytes and returns its constraint failures.
// It extends [ParseMappingCollection] as [ParseReport] extends [Parse]. A document of another type gives an error in
// the category [ErrDocumentTypeMismatch].
func ParseMappingCollectionReport(data []byte) (*MappingCollectionDocument, []Failure, error) {
	return reportTyped[*MappingCollectionDocument](data, "mapping-collection")
}

// ParsePlanOfActionAndMilestonesReport reads an OSCAL JSON plan of action and milestones from bytes and returns its
// constraint failures. It extends [ParsePlanOfActionAndMilestones] as [ParseReport] extends [Parse]. A document of
// another type gives an error in the category [ErrDocumentTypeMismatch].
func ParsePlanOfActionAndMilestonesReport(data []byte) (*PlanOfActionAndMilestonesDocument, []Failure, error) {
	return reportTyped[*PlanOfActionAndMilestonesDocument](data, "plan-of-action-and-milestones")
}

// ParseProfileReport reads an OSCAL JSON profile from bytes and returns its constraint failures. It extends
// [ParseProfile] as [ParseReport] extends [Parse]. A document of another type gives an error in the category
// [ErrDocumentTypeMismatch].
func ParseProfileReport(data []byte) (*ProfileDocument, []Failure, error) {
	return reportTyped[*ProfileDocument](data, "profile")
}

// ParseSystemSecurityPlanReport reads an OSCAL JSON system security plan from bytes and returns its constraint
// failures. It extends [ParseSystemSecurityPlan] as [ParseReport] extends [Parse]. A document of another type gives an
// error in the category [ErrDocumentTypeMismatch].
func ParseSystemSecurityPlanReport(data []byte) (*SystemSecurityPlanDocument, []Failure, error) {
	return reportTyped[*SystemSecurityPlanDocument](data, "system-security-plan")
}
