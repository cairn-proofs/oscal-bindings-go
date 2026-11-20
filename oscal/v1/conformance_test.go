package oscal_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// expectedFailures is the record of the expected conformance failures of this binding [VER-007].
const expectedFailures = "testdata/conformance-expected-failures.txt"

// adapter connects the conformance corpus to the public API of this package. A method returns
// conformance.ErrNotImplemented until the operation has an implementation. A later change gives the method of its
// operation a body, and removes the passing cases from the record. The adapter calls only the public API, so the run
// tests what a caller sees.
type adapter struct{}

func (adapter) RoundTrip(conformance.Input, string) ([]byte, bool, error) {
	return nil, false, conformance.ErrNotImplemented
}

func (adapter) Parse(conformance.Input) (bool, error) {
	return false, conformance.ErrNotImplemented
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
