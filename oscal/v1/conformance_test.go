package oscal_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
)

// expectedFailures is the record of the expected conformance failures of this binding [VER-007].
const expectedFailures = "testdata/conformance-expected-failures.txt"

// adapter connects the conformance corpus to this package. A method returns conformance.ErrNotImplemented until the
// operation has an implementation. A later change gives the method of its operation a body, and removes the passing
// cases from the record. The adapter calls only the public API, so that the run tests what a caller sees.
type adapter struct{}

// typedParsers maps a document type, which is the key of the body, to the typed parser of that type. Each parser
// returns its result as an any value, so that the table has one function type.
var typedParsers = map[string]func([]byte) (any, error){
	"catalog":                       typedParser(oscal.ParseCatalog),
	"profile":                       typedParser(oscal.ParseProfile),
	"component-definition":          typedParser(oscal.ParseComponentDefinition),
	"system-security-plan":          typedParser(oscal.ParseSystemSecurityPlan),
	"assessment-plan":               typedParser(oscal.ParseAssessmentPlan),
	"assessment-results":            typedParser(oscal.ParseAssessmentResults),
	"plan-of-action-and-milestones": typedParser(oscal.ParsePlanOfActionAndMilestones),
	"mapping-collection":            typedParser(oscal.ParseMappingCollection),
}

func typedParser[D any](parse func([]byte) (D, error)) func([]byte) (any, error) {
	return func(data []byte) (any, error) { return parse(data) }
}

// parseInput runs the generic parse operation that the input form selects: ParseFile for the form path, Parse for the
// form bytes, and ParseString for no form.
func parseInput(in conformance.Input) (oscal.OscalDocument, error) {
	switch in.Form {
	case "path":
		return oscal.ParseFile(in.Path)
	case "bytes":
		return oscal.Parse(in.Bytes)
	}
	return oscal.ParseString(in.Text)
}

// RoundTrip parses the input with the generic parse operation of its form and with the typed parser of documentType,
// and writes the generic result with Serialize and no option. The typed parse and the validity check run on the bytes
// of the input.
func (adapter) RoundTrip(in conformance.Input, documentType string) ([]byte, bool, error) {
	doc, err := parseInput(in)
	if err != nil {
		return nil, false, err
	}
	parseTyped, ok := typedParsers[documentType]
	if !ok {
		return nil, false, fmt.Errorf("the document type %q is not a document type", documentType)
	}
	if _, err := parseTyped(in.Bytes); err != nil {
		return nil, false, err
	}
	out, err := oscal.Serialize(doc)
	if err != nil {
		return nil, false, err
	}
	return out, oscal.Valid(in.Bytes), nil
}

// Parse runs the generic parse operation of the input form, and the validity check on the bytes of the input. The parse
// path checks the constraint manifest, so a case with expected-constraints gives its entries.
func (adapter) Parse(in conformance.Input) (bool, error) {
	_, err := parseInput(in)
	return oscal.Valid(in.Bytes), err
}

// ParseTyped runs the typed parser of documentType on the text.
func (adapter) ParseTyped(text, documentType string) error {
	parseTyped, ok := typedParsers[documentType]
	if !ok {
		return fmt.Errorf("the document type %q is not a document type", documentType)
	}
	_, err := parseTyped([]byte(text))
	return err
}

func (adapter) ParseFile(path string) error {
	_, err := oscal.ParseFile(path)
	return err
}

// AssessmentPeriod wraps the text in a facade with ParseFacadeString, and requests the assessment period.
func (adapter) AssessmentPeriod(text string) (*string, *string, error) {
	f, err := oscal.ParseFacadeString(text)
	if err != nil {
		return nil, nil, err
	}
	return f.AssessmentPeriod()
}

// ValidateElement runs the public operation on the text. An invalid element is a result, so the error is the error of
// the operation: an unknown type, bytes that are not JSON, or a limit.
func (adapter) ValidateElement(text, elementType string) (bool, []oscalerr.Failure, string, error) {
	res, err := oscal.ValidateElement(elementType, []byte(text))
	if err != nil {
		return false, nil, "", err
	}
	return res.Valid, res.Failures, res.Limit, nil
}

func (adapter) ElementTypes() ([]string, error) { return oscal.ElementTypes(), nil }

func (adapter) BuildResource(json.RawMessage) ([]byte, error) {
	return nil, conformance.ErrNotImplemented
}

func (adapter) BuildHash(json.RawMessage) ([]byte, error) { return nil, conformance.ErrNotImplemented }

func (adapter) BuildRlink(json.RawMessage) ([]byte, error) { return nil, conformance.ErrNotImplemented }

// Facade builds the facade as the input form states: ParseFacadeFile for the form path, ParseFacade for the form bytes,
// and ParseString with NewFacade for no form. It returns the JSON of the wrapper, of the body and of the metadata, which
// the generated types write as OSCAL JSON, and the OSCAL version and the uuid.
func (adapter) Facade(in conformance.Input) (conformance.FacadeResult, error) {
	var f *oscal.Facade
	var err error
	switch in.Form {
	case "path":
		f, err = oscal.ParseFacadeFile(in.Path)
	case "bytes":
		f, err = oscal.ParseFacade(in.Bytes)
	default:
		var doc oscal.OscalDocument
		if doc, err = oscal.ParseString(in.Text); err == nil {
			f, err = oscal.NewFacade(doc)
		}
	}
	if err != nil {
		return conformance.FacadeResult{}, err
	}
	var res conformance.FacadeResult
	for _, part := range []struct {
		value any
		into  *json.RawMessage
	}{{f.Wrapper(), &res.Wrapper}, {f.Body(), &res.Body}, {f.Metadata(), &res.Metadata}} {
		if *part.into, err = json.Marshal(part.value); err != nil {
			return conformance.FacadeResult{}, err
		}
	}
	res.OSCALVersion = f.OSCALVersion()
	res.BodyID = f.UUID()
	return res, nil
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
