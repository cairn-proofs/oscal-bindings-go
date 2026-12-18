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
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// parseTyped runs the parse path on data and tests the type of the document. For a document of another type, it gives
// an error in the category [ErrDocumentTypeMismatch] that names rootKey, the root key of the expected type [ERR-005].
// A document that fails the parse path gives the parse error, because the parse path runs first. The document wrappers
// do the same in their UnmarshalJSON methods.
func parseTyped[D OscalDocument](data []byte, rootKey string) (D, error) {
	var zero D
	doc, err := parseDocument(data)
	if err != nil {
		return zero, err
	}
	d, ok := doc.(D)
	if !ok {
		return zero, documentTypeMismatch(doc, rootKey)
	}
	return d, nil
}

// documentTypeMismatch makes the error for a valid document of another type than the expected type, whose root key is
// rootKey [ERR-005]. The error is in the category [ErrDocumentTypeMismatch], which is a parse error, so it carries the
// version property of [PRS-027] when the oscal-version of doc is not the active release. It carries none when doc is nil
// or is a nil pointer to a wrapper, because such a document has no declared version.
func documentTypeMismatch(doc OscalDocument, rootKey string) error {
	e := oscalerr.NewDocumentTypeMismatch(rootKey)
	if f, err := NewFacade(doc); err == nil {
		if declared := f.OSCALVersion(); declared != specpin.Release() {
			e.Version = &oscalerr.VersionProperty{Declared: declared, Release: specpin.Release()}
		}
	}
	return e
}

// ParseAssessmentPlan reads an OSCAL JSON assessment plan from bytes [PRS-003]. A valid document of another type gives
// an error in the category [ErrDocumentTypeMismatch]. Other failures are the same as the failures of [Parse].
func ParseAssessmentPlan(data []byte) (*AssessmentPlanDocument, error) {
	return parseTyped[*AssessmentPlanDocument](data, "assessment-plan")
}

// ParseAssessmentResults reads an OSCAL JSON assessment results document from bytes [PRS-003]. A valid document of
// another type gives an error in the category [ErrDocumentTypeMismatch]. Other failures are the same as the failures of
// [Parse].
func ParseAssessmentResults(data []byte) (*AssessmentResultsDocument, error) {
	return parseTyped[*AssessmentResultsDocument](data, "assessment-results")
}

// ParseCatalog reads an OSCAL JSON catalog from bytes [PRS-003]. A valid document of another type gives an error in the
// category [ErrDocumentTypeMismatch]. Other failures are the same as the failures of [Parse].
func ParseCatalog(data []byte) (*CatalogDocument, error) {
	return parseTyped[*CatalogDocument](data, "catalog")
}

// ParseComponentDefinition reads an OSCAL JSON component definition from bytes [PRS-003]. A valid document of another
// type gives an error in the category [ErrDocumentTypeMismatch]. Other failures are the same as the failures of
// [Parse].
func ParseComponentDefinition(data []byte) (*ComponentDefinitionDocument, error) {
	return parseTyped[*ComponentDefinitionDocument](data, "component-definition")
}

// ParseMappingCollection reads an OSCAL JSON mapping collection from bytes [PRS-003]. A valid document of another type
// gives an error in the category [ErrDocumentTypeMismatch]. Other failures are the same as the failures of [Parse].
func ParseMappingCollection(data []byte) (*MappingCollectionDocument, error) {
	return parseTyped[*MappingCollectionDocument](data, "mapping-collection")
}

// ParsePlanOfActionAndMilestones reads an OSCAL JSON plan of action and milestones from bytes [PRS-003]. A valid
// document of another type gives an error in the category [ErrDocumentTypeMismatch]. Other failures are the same as the
// failures of [Parse].
func ParsePlanOfActionAndMilestones(data []byte) (*PlanOfActionAndMilestonesDocument, error) {
	return parseTyped[*PlanOfActionAndMilestonesDocument](data, "plan-of-action-and-milestones")
}

// ParseProfile reads an OSCAL JSON profile from bytes [PRS-003]. A valid document of another type gives an error in the
// category [ErrDocumentTypeMismatch]. Other failures are the same as the failures of [Parse].
func ParseProfile(data []byte) (*ProfileDocument, error) {
	return parseTyped[*ProfileDocument](data, "profile")
}

// ParseSystemSecurityPlan reads an OSCAL JSON system security plan from bytes [PRS-003]. A valid document of another
// type gives an error in the category [ErrDocumentTypeMismatch]. Other failures are the same as the failures of
// [Parse].
func ParseSystemSecurityPlan(data []byte) (*SystemSecurityPlanDocument, error) {
	return parseTyped[*SystemSecurityPlanDocument](data, "system-security-plan")
}
