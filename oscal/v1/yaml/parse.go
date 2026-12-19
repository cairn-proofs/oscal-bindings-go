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

// Parse reads an OSCAL document from YAML bytes [YML-005]. It returns the wrapper of the document type in the
// [oscal.OscalDocument] value, for example a *[oscal.CatalogDocument]. Use a type switch to read the type.
//
// The input is one YAML 1.2 document in UTF-8. Parse converts it to the JSON text that the document reads as [YML-003],
// with the type of each scalar from the schema [YML-004], and then runs [oscal.Parse] on that text. So a document that
// reads as the JSON value of a JSON document gives an equal result, and each failure after the YAML read is the failure
// of [oscal.Parse], with its entries and its version property.
//
// A fault of the YAML read gives no document and an *[oscal.Error] in the category [oscal.ErrParse] with no entry
// [YOP-002]. The message names the line and the column of the fault when it has a position. An input over the limit
// json-depth, yaml-alias-nodes or yaml-alias-bytes gives an error in the same category with that limit property
// [YOP-006], [YOP-007], [YOP-008]. docs/limits.md lists the limits.
func Parse(data []byte) (oscal.OscalDocument, error) {
	text, err := yamljson.Convert(data)
	if err != nil {
		return nil, err
	}
	return oscal.Parse(text)
}

// ParseString reads an OSCAL document from YAML text [YML-005]. It gives the same result as [Parse] for the bytes of
// text.
func ParseString(text string) (oscal.OscalDocument, error) {
	return Parse([]byte(text))
}

// ParseFile reads an OSCAL document from the YAML file at path [YML-006]. It reads the file as bytes, and then it runs
// the steps of [Parse].
//
// A path that does not exist gives an *[oscal.Error] in the category [oscal.ErrNotFound]. Each other failure to read
// the file, such as a path that is a directory, gives an *[oscal.Error] in the category [oscal.ErrRead]. The message of
// both errors names the path. A file that is not a valid document gives an error in the category [oscal.ErrParse].
func ParseFile(path string) (oscal.OscalDocument, error) {
	data, err := oscalerr.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// parseTyped reads data as [Parse] does, and then applies the typed parser of oscal/v1, which tests the type of the
// document. The typed parser gives [oscal.ErrDocumentTypeMismatch] for a valid document of another type [YML-007].
func parseTyped[D any](data []byte, parse func([]byte) (D, error)) (D, error) {
	text, err := yamljson.Convert(data)
	if err != nil {
		var zero D
		return zero, err
	}
	return parse(text)
}

// ParseAssessmentPlan reads an OSCAL YAML assessment plan from bytes [YML-007]. A valid document of another type gives
// an error in the category [oscal.ErrDocumentTypeMismatch]. Other failures are the same as the failures of [Parse].
func ParseAssessmentPlan(data []byte) (*oscal.AssessmentPlanDocument, error) {
	return parseTyped(data, oscal.ParseAssessmentPlan)
}

// ParseAssessmentResults reads an OSCAL YAML assessment results document from bytes [YML-007]. A valid document of
// another type gives an error in the category [oscal.ErrDocumentTypeMismatch]. Other failures are the same as the
// failures of [Parse].
func ParseAssessmentResults(data []byte) (*oscal.AssessmentResultsDocument, error) {
	return parseTyped(data, oscal.ParseAssessmentResults)
}

// ParseCatalog reads an OSCAL YAML catalog from bytes [YML-007]. A valid document of another type gives an error in the
// category [oscal.ErrDocumentTypeMismatch], and the message names catalog. Other failures are the same as the failures
// of [Parse].
func ParseCatalog(data []byte) (*oscal.CatalogDocument, error) {
	return parseTyped(data, oscal.ParseCatalog)
}

// ParseComponentDefinition reads an OSCAL YAML component definition from bytes [YML-007]. A valid document of another
// type gives an error in the category [oscal.ErrDocumentTypeMismatch]. Other failures are the same as the failures of
// [Parse].
func ParseComponentDefinition(data []byte) (*oscal.ComponentDefinitionDocument, error) {
	return parseTyped(data, oscal.ParseComponentDefinition)
}

// ParseMappingCollection reads an OSCAL YAML mapping collection from bytes [YML-007]. A valid document of another type
// gives an error in the category [oscal.ErrDocumentTypeMismatch]. Other failures are the same as the failures of
// [Parse].
func ParseMappingCollection(data []byte) (*oscal.MappingCollectionDocument, error) {
	return parseTyped(data, oscal.ParseMappingCollection)
}

// ParsePlanOfActionAndMilestones reads an OSCAL YAML plan of action and milestones from bytes [YML-007]. A valid
// document of another type gives an error in the category [oscal.ErrDocumentTypeMismatch]. Other failures are the same
// as the failures of [Parse].
func ParsePlanOfActionAndMilestones(data []byte) (*oscal.PlanOfActionAndMilestonesDocument, error) {
	return parseTyped(data, oscal.ParsePlanOfActionAndMilestones)
}

// ParseProfile reads an OSCAL YAML profile from bytes [YML-007]. A valid document of another type gives an error in the
// category [oscal.ErrDocumentTypeMismatch]. Other failures are the same as the failures of [Parse].
func ParseProfile(data []byte) (*oscal.ProfileDocument, error) {
	return parseTyped(data, oscal.ParseProfile)
}

// ParseSystemSecurityPlan reads an OSCAL YAML system security plan from bytes [YML-007]. A valid document of another
// type gives an error in the category [oscal.ErrDocumentTypeMismatch]. Other failures are the same as the failures of
// [Parse].
func ParseSystemSecurityPlan(data []byte) (*oscal.SystemSecurityPlanDocument, error) {
	return parseTyped(data, oscal.ParseSystemSecurityPlan)
}
