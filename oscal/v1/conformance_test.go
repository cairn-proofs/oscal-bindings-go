package oscal_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
)

// expectedFailures is the record of the expected conformance failures of this binding [VER-007].
const expectedFailures = "testdata/conformance-expected-failures.txt"

// adapter connects the conformance corpus to this package. A method returns conformance.ErrNotImplemented until the
// operation has an implementation. A later change gives the method of its operation a body, and removes the passing
// cases from the record. The adapter should call only the public API, so that the run tests what a caller sees. The
// bodies of Parse and RoundTrip are temporary: no public parse or serialize operation exists yet, so Parse calls the
// internal reader and the schema check, and RoundTrip calls the parse path through the test export and encoding/json.
// The issue #8 replaces both with calls of the public operations.
type adapter struct{}

// newWrapper returns a new document wrapper for the document type, which is the key of the body.
func newWrapper(documentType string) (any, bool) {
	switch documentType {
	case "catalog":
		return &oscal.CatalogDocument{}, true
	case "profile":
		return &oscal.ProfileDocument{}, true
	case "component-definition":
		return &oscal.ComponentDefinitionDocument{}, true
	case "system-security-plan":
		return &oscal.SystemSecurityPlanDocument{}, true
	case "assessment-plan":
		return &oscal.AssessmentPlanDocument{}, true
	case "assessment-results":
		return &oscal.AssessmentResultsDocument{}, true
	case "plan-of-action-and-milestones":
		return &oscal.PlanOfActionAndMilestonesDocument{}, true
	case "mapping-collection":
		return &oscal.MappingCollectionDocument{}, true
	}
	return nil, false
}

// RoundTrip parses the input with the generic parse path and with the typed wrapper of documentType, and writes the
// generic result with encoding/json. The input form path tests the parse-from-file operation, which does not exist
// yet.
func (adapter) RoundTrip(in conformance.Input, documentType string) ([]byte, bool, error) {
	if in.Form == "path" {
		return nil, false, conformance.ErrNotImplemented
	}
	doc, err := oscal.ParseDocument(in.Bytes)
	if err != nil {
		return nil, false, err
	}
	wrapper, ok := newWrapper(documentType)
	if !ok {
		return nil, false, fmt.Errorf("the document type %q is not a document type", documentType)
	}
	if err := json.Unmarshal(in.Bytes, wrapper); err != nil {
		return nil, false, err
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}

// Parse reads the input with the internal JSON reader and checks the tree against the schema. It does not evaluate the
// constraint manifest, so a case with expected-constraints fails and stays in the record.
func (adapter) Parse(in conformance.Input) (bool, error) {
	tree, err := jsontree.Parse(in.Bytes)
	if err != nil {
		return false, err
	}
	if err := schemacheck.Check(tree); err != nil {
		return false, err
	}
	return true, nil
}

func (adapter) ParseTyped(string, string) error { return conformance.ErrNotImplemented }

func (adapter) ParseFile(string) error { return conformance.ErrNotImplemented }

func (adapter) AssessmentPeriod(string) (*string, *string, error) {
	return nil, nil, conformance.ErrNotImplemented
}

func (adapter) ValidateElement(string, string) (bool, []oscalerr.Failure, string, error) {
	return false, nil, "", conformance.ErrNotImplemented
}

func (adapter) ElementTypes() ([]string, error) { return nil, conformance.ErrNotImplemented }

func (adapter) BuildResource(json.RawMessage) ([]byte, error) {
	return nil, conformance.ErrNotImplemented
}

func (adapter) BuildHash(json.RawMessage) ([]byte, error) { return nil, conformance.ErrNotImplemented }

func (adapter) BuildRlink(json.RawMessage) ([]byte, error) { return nil, conformance.ErrNotImplemented }

func (adapter) Facade(conformance.Input) (conformance.FacadeResult, error) {
	return conformance.FacadeResult{}, conformance.ErrNotImplemented
}

// TestConformance runs each case of the corpus of the pinned archive as a subtest [CFR-001]. The record of expected
// failures decides the result of the run [CFR-002].
func TestConformance(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	// The path inputs need real files, so the corpus goes to a temporary directory once.
	corpus, err := conformance.LoadCorpus(archive, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(expectedFailures)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	record, err := conformance.ReadRecord(file)
	if err != nil {
		t.Fatal(err)
	}
	conformance.Run(conformance.WrapT(t), corpus, adapter{}, record)
}
