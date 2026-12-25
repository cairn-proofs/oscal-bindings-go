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

package yaml

import (
	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/yamljson"
)

// ParseReport reads an OSCAL document from YAML bytes and returns the document and its constraint failures [YML-012].
// It converts the YAML to JSON text as [Parse] does, and then gives the result of [oscal.ParseReport] on that text.
//
// A fault of the YAML read gives no document, no failures, and the error of [Parse]. An input over the limit
// json-depth, yaml-alias-nodes, or yaml-alias-bytes gives an error in the category [oscal.ErrParse] with that limit
// property. The limits constraint-work and constraint-failures apply as they apply to [oscal.ParseReport].
// docs/limits.md states the limits and their values.
//
// A document that fails only the constraint manifest gives the document, the entries of the parse error that
// [oscal.ParseReport] returns for the JSON text, and no error. The entries have the order of their locations and carry
// the departure of each failure. Each other error gives no document and no failures.
func ParseReport(data []byte) (oscal.OscalDocument, []oscal.Failure, error) {
	text, err := yamljson.Convert(data)
	if err != nil {
		return nil, nil, err
	}
	return oscal.ParseReport(text)
}

// ParseReportString reads an OSCAL document from YAML text and returns the document and its constraint failures. It
// extends [ParseString] as [ParseReport] extends [Parse], and gives the same result as [ParseReport] for the bytes of
// text.
func ParseReportString(text string) (oscal.OscalDocument, []oscal.Failure, error) {
	return ParseReport([]byte(text))
}

// ParseReportFile reads an OSCAL document from the YAML file at path and returns the document and its constraint
// failures. It extends [ParseFile] as [ParseReport] extends [Parse].
//
// A path that does not exist gives an *[oscal.Error] in the category [oscal.ErrNotFound]. Each other failure to read
// the file gives an *[oscal.Error] in the category [oscal.ErrRead]. The message of both errors names the path. A file
// that fails only the constraint manifest gives the document, the entries, and no error.
func ParseReportFile(path string) (oscal.OscalDocument, []oscal.Failure, error) {
	data, err := oscalerr.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return ParseReport(data)
}

// reportTyped converts YAML to JSON text as Parse does, and then calls the typed JSON report form. A fault of the YAML
// read gives the zero D, no failures, and the error of Parse. The typed JSON report form gives
// [oscal.ErrDocumentTypeMismatch] for a document of another type.
func reportTyped[D any](data []byte, report func([]byte) (D, []oscal.Failure, error)) (D, []oscal.Failure, error) {
	text, err := yamljson.Convert(data)
	if err != nil {
		var zero D
		return zero, nil, err
	}
	return report(text)
}

// ParseAssessmentPlanReport reads an OSCAL YAML assessment plan from bytes and returns its constraint failures. It
// extends [ParseAssessmentPlan] as [ParseReport] extends [Parse]. A document of another type gives an error in the
// category [oscal.ErrDocumentTypeMismatch].
func ParseAssessmentPlanReport(data []byte) (*oscal.AssessmentPlanDocument, []oscal.Failure, error) {
	return reportTyped(data, oscal.ParseAssessmentPlanReport)
}

// ParseAssessmentResultsReport reads OSCAL YAML assessment results from bytes and returns their constraint failures.
// It extends [ParseAssessmentResults] as [ParseReport] extends [Parse]. A document of another type gives an error in
// the category [oscal.ErrDocumentTypeMismatch].
func ParseAssessmentResultsReport(data []byte) (*oscal.AssessmentResultsDocument, []oscal.Failure, error) {
	return reportTyped(data, oscal.ParseAssessmentResultsReport)
}

// ParseCatalogReport reads an OSCAL YAML catalog from bytes and returns its constraint failures. It extends
// [ParseCatalog] as [ParseReport] extends [Parse]. A document of another type gives an error in the category
// [oscal.ErrDocumentTypeMismatch], and the message names catalog.
func ParseCatalogReport(data []byte) (*oscal.CatalogDocument, []oscal.Failure, error) {
	return reportTyped(data, oscal.ParseCatalogReport)
}

// ParseComponentDefinitionReport reads an OSCAL YAML component definition from bytes and returns its constraint
// failures. It extends [ParseComponentDefinition] as [ParseReport] extends [Parse]. A document of another type gives
// an error in the category [oscal.ErrDocumentTypeMismatch].
func ParseComponentDefinitionReport(data []byte) (*oscal.ComponentDefinitionDocument, []oscal.Failure, error) {
	return reportTyped(data, oscal.ParseComponentDefinitionReport)
}

// ParseMappingCollectionReport reads an OSCAL YAML mapping collection from bytes and returns its constraint failures.
// It extends [ParseMappingCollection] as [ParseReport] extends [Parse]. A document of another type gives an error in
// the category [oscal.ErrDocumentTypeMismatch].
func ParseMappingCollectionReport(data []byte) (*oscal.MappingCollectionDocument, []oscal.Failure, error) {
	return reportTyped(data, oscal.ParseMappingCollectionReport)
}

// ParsePlanOfActionAndMilestonesReport reads an OSCAL YAML plan of action and milestones from bytes and returns its
// constraint failures. It extends [ParsePlanOfActionAndMilestones] as [ParseReport] extends [Parse]. A document of
// another type gives an error in the category [oscal.ErrDocumentTypeMismatch].
func ParsePlanOfActionAndMilestonesReport(data []byte) (*oscal.PlanOfActionAndMilestonesDocument, []oscal.Failure, error) {
	return reportTyped(data, oscal.ParsePlanOfActionAndMilestonesReport)
}

// ParseProfileReport reads an OSCAL YAML profile from bytes and returns its constraint failures. It extends
// [ParseProfile] as [ParseReport] extends [Parse]. A document of another type gives an error in the category
// [oscal.ErrDocumentTypeMismatch].
func ParseProfileReport(data []byte) (*oscal.ProfileDocument, []oscal.Failure, error) {
	return reportTyped(data, oscal.ParseProfileReport)
}

// ParseSystemSecurityPlanReport reads an OSCAL YAML system security plan from bytes and returns its constraint
// failures. It extends [ParseSystemSecurityPlan] as [ParseReport] extends [Parse]. A document of another type gives
// an error in the category [oscal.ErrDocumentTypeMismatch].
func ParseSystemSecurityPlanReport(data []byte) (*oscal.SystemSecurityPlanDocument, []oscal.Failure, error) {
	return reportTyped(data, oscal.ParseSystemSecurityPlanReport)
}
