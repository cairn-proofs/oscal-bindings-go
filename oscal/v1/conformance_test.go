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

package oscal_test

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
	"github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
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

// yamlTypedParsers maps a document type to the typed YAML parser of that type, as typedParsers does for JSON.
var yamlTypedParsers = map[string]func([]byte) (any, error){
	"catalog":                       typedParser(yaml.ParseCatalog),
	"profile":                       typedParser(yaml.ParseProfile),
	"component-definition":          typedParser(yaml.ParseComponentDefinition),
	"system-security-plan":          typedParser(yaml.ParseSystemSecurityPlan),
	"assessment-plan":               typedParser(yaml.ParseAssessmentPlan),
	"assessment-results":            typedParser(yaml.ParseAssessmentResults),
	"plan-of-action-and-milestones": typedParser(yaml.ParsePlanOfActionAndMilestones),
	"mapping-collection":            typedParser(yaml.ParseMappingCollection),
}

// typedReport adapts a typed report form to one function type for typedReports and yamlTypedReports.
func typedReport[D any](report func([]byte) (D, []oscal.Failure, error)) func([]byte) (any, []oscal.Failure, error) {
	return func(data []byte) (any, []oscal.Failure, error) { return report(data) }
}

// typedReports maps a document type to the typed JSON report form of that type.
var typedReports = map[string]func([]byte) (any, []oscal.Failure, error){
	"catalog":                       typedReport(oscal.ParseCatalogReport),
	"profile":                       typedReport(oscal.ParseProfileReport),
	"component-definition":          typedReport(oscal.ParseComponentDefinitionReport),
	"system-security-plan":          typedReport(oscal.ParseSystemSecurityPlanReport),
	"assessment-plan":               typedReport(oscal.ParseAssessmentPlanReport),
	"assessment-results":            typedReport(oscal.ParseAssessmentResultsReport),
	"plan-of-action-and-milestones": typedReport(oscal.ParsePlanOfActionAndMilestonesReport),
	"mapping-collection":            typedReport(oscal.ParseMappingCollectionReport),
}

// yamlTypedReports maps a document type to the typed YAML report form of that type.
var yamlTypedReports = map[string]func([]byte) (any, []oscal.Failure, error){
	"catalog":                       typedReport(yaml.ParseCatalogReport),
	"profile":                       typedReport(yaml.ParseProfileReport),
	"component-definition":          typedReport(yaml.ParseComponentDefinitionReport),
	"system-security-plan":          typedReport(yaml.ParseSystemSecurityPlanReport),
	"assessment-plan":               typedReport(yaml.ParseAssessmentPlanReport),
	"assessment-results":            typedReport(yaml.ParseAssessmentResultsReport),
	"plan-of-action-and-milestones": typedReport(yaml.ParsePlanOfActionAndMilestonesReport),
	"mapping-collection":            typedReport(yaml.ParseMappingCollectionReport),
}

// reportJSON writes the document of a report as JSON. An error of the report gives no document and no failures. A
// serialization fault gives no document, no failures, and the error of Serialize.
func reportJSON(doc oscal.OscalDocument, failures []oscal.Failure, err error) ([]byte, []oscalerr.Failure, error) {
	if err != nil {
		return nil, nil, err
	}
	out, err := oscal.Serialize(doc)
	if err != nil {
		return nil, nil, err
	}
	return out, failures, nil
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

// ParseReport calls oscal.ParseReport for the form bytes, and oscal.ParseReportString for the text. It returns the
// JSON of the document and the constraint failures of the report.
func (adapter) ParseReport(in conformance.Input) ([]byte, []oscalerr.Failure, error) {
	var doc oscal.OscalDocument
	var failures []oscal.Failure
	var err error
	if in.Form == "bytes" {
		doc, failures, err = oscal.ParseReport(in.Bytes)
	} else {
		doc, failures, err = oscal.ParseReportString(in.Text)
	}
	return reportJSON(doc, failures, err)
}

// ParseReportFile calls oscal.ParseReportFile for the path.
func (adapter) ParseReportFile(path string) ([]byte, []oscalerr.Failure, error) {
	doc, failures, err := oscal.ParseReportFile(path)
	return reportJSON(doc, failures, err)
}

// ParseReportTyped calls the typed report form of documentType on the text.
func (adapter) ParseReportTyped(text, documentType string) ([]byte, []oscalerr.Failure, error) {
	report, ok := typedReports[documentType]
	if !ok {
		return nil, nil, fmt.Errorf("the document type %q is not a document type", documentType)
	}
	doc, failures, err := report([]byte(text))
	if err != nil {
		return nil, nil, err
	}
	return reportJSON(doc.(oscal.OscalDocument), failures, nil)
}

// parseYAMLInput runs the YAML parse operation that the input form selects: ParseFile for the form path, Parse for the
// form bytes, and ParseString for no form.
func parseYAMLInput(in conformance.Input) (oscal.OscalDocument, error) {
	switch in.Form {
	case "path":
		return yaml.ParseFile(in.Path)
	case "bytes":
		return yaml.Parse(in.Bytes)
	}
	return yaml.ParseString(in.Text)
}

// YAMLRoundTrip parses the input with the YAML parse operation of its form, and writes the result with Serialize and
// no option, and with the YAML Serialize.
func (adapter) YAMLRoundTrip(in conformance.Input) ([]byte, []byte, error) {
	doc, err := parseYAMLInput(in)
	if err != nil {
		return nil, nil, err
	}
	serializedJSON, err := oscal.Serialize(doc)
	if err != nil {
		return nil, nil, err
	}
	serializedYAML, err := yaml.Serialize(doc)
	if err != nil {
		return nil, nil, err
	}
	return serializedJSON, serializedYAML, nil
}

// YAMLParse runs the YAML parse operation of the input form.
func (adapter) YAMLParse(in conformance.Input) error {
	_, err := parseYAMLInput(in)
	return err
}

func (adapter) YAMLParseFile(path string) error {
	_, err := yaml.ParseFile(path)
	return err
}

// YAMLParseTyped runs the typed YAML parser of documentType on the text.
func (adapter) YAMLParseTyped(text, documentType string) error {
	parseTyped, ok := yamlTypedParsers[documentType]
	if !ok {
		return fmt.Errorf("the document type %q is not a document type", documentType)
	}
	_, err := parseTyped([]byte(text))
	return err
}

// YAMLParseReport calls yaml.ParseReport for the form bytes, and yaml.ParseReportString for the text. It returns the
// JSON of the document and the constraint failures of the report.
func (adapter) YAMLParseReport(in conformance.Input) ([]byte, []oscalerr.Failure, error) {
	var doc oscal.OscalDocument
	var failures []oscal.Failure
	var err error
	if in.Form == "bytes" {
		doc, failures, err = yaml.ParseReport(in.Bytes)
	} else {
		doc, failures, err = yaml.ParseReportString(in.Text)
	}
	return reportJSON(doc, failures, err)
}

// YAMLParseReportFile calls yaml.ParseReportFile for the path.
func (adapter) YAMLParseReportFile(path string) ([]byte, []oscalerr.Failure, error) {
	doc, failures, err := yaml.ParseReportFile(path)
	return reportJSON(doc, failures, err)
}

// YAMLParseReportTyped calls the typed YAML report form of documentType on the text.
func (adapter) YAMLParseReportTyped(text, documentType string) ([]byte, []oscalerr.Failure, error) {
	report, ok := yamlTypedReports[documentType]
	if !ok {
		return nil, nil, fmt.Errorf("the document type %q is not a document type", documentType)
	}
	doc, failures, err := report([]byte(text))
	if err != nil {
		return nil, nil, err
	}
	return reportJSON(doc.(oscal.OscalDocument), failures, nil)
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

// buildHashArgument is the JSON form of a hash in the arguments of a builder case.
type buildHashArgument struct {
	Algorithm string `json:"algorithm"`
	Value     string `json:"value"`
}

func (a buildHashArgument) hash() oscal.Hash {
	return oscal.Hash{Algorithm: oscal.HashAlgorithm(a.Algorithm), Value: a.Value}
}

// buildRlinkArgument is the JSON form of an rlink in the arguments of a builder case.
type buildRlinkArgument struct {
	Href      string               `json:"href"`
	MediaType *string              `json:"media-type"`
	Hashes    *[]buildHashArgument `json:"hashes"`
}

func (a buildRlinkArgument) rlink() oscal.BackMatterResourceRlink {
	rlink := oscal.BackMatterResourceRlink{Href: a.Href, MediaType: a.MediaType}
	if a.Hashes != nil {
		rlink.Hashes = make([]oscal.Hash, len(*a.Hashes))
		for i, item := range *a.Hashes {
			rlink.Hashes[i] = item.hash()
		}
	}
	return rlink
}

// buildDocumentIDArgument is the JSON form of a document identifier in the arguments of a builder case.
type buildDocumentIDArgument struct {
	Scheme     *string `json:"scheme"`
	Identifier string  `json:"identifier"`
}

func (a buildDocumentIDArgument) documentID() oscal.DocumentId {
	id := oscal.DocumentId{Identifier: a.Identifier}
	if a.Scheme != nil {
		scheme := oscal.DocumentIdScheme(*a.Scheme)
		id.Scheme = &scheme
	}
	return id
}

// BuildResource decodes the arguments into local structs and calls NewResource. Each optional member is a pointer,
// so an option is given only when the case has that member.
func (adapter) BuildResource(arguments json.RawMessage) ([]byte, error) {
	var args struct {
		Key         *string                    `json:"key"`
		Identifier  *string                    `json:"identifier"`
		Title       *string                    `json:"title"`
		Description *string                    `json:"description"`
		Rlinks      *[]buildRlinkArgument      `json:"rlinks"`
		DocumentIDs *[]buildDocumentIDArgument `json:"document-ids"`
	}
	if err := json.Unmarshal(arguments, &args); err != nil {
		return nil, err
	}
	var opts []oscal.ResourceOption
	if args.Title != nil {
		opts = append(opts, oscal.WithTitle(*args.Title))
	}
	if args.Description != nil {
		opts = append(opts, oscal.WithDescription(*args.Description))
	}
	if args.Rlinks != nil {
		rlinks := make([]oscal.BackMatterResourceRlink, len(*args.Rlinks))
		for i, item := range *args.Rlinks {
			rlinks[i] = item.rlink()
		}
		opts = append(opts, oscal.WithRlinks(rlinks...))
	}
	if args.Identifier != nil {
		opts = append(opts, oscal.WithIdentifier(*args.Identifier))
	}
	if args.Key != nil {
		opts = append(opts, oscal.WithKey(*args.Key))
	}
	if args.DocumentIDs != nil {
		ids := make([]oscal.DocumentId, len(*args.DocumentIDs))
		for i, item := range *args.DocumentIDs {
			ids[i] = item.documentID()
		}
		opts = append(opts, oscal.WithDocumentIDs(ids...))
	}
	resource, err := oscal.NewResource(opts...)
	if err != nil {
		return nil, err
	}
	return json.Marshal(resource)
}

// BuildHash decodes the arguments into a local struct and calls NewHash.
func (adapter) BuildHash(arguments json.RawMessage) ([]byte, error) {
	var args struct {
		Value     string  `json:"value"`
		Algorithm *string `json:"algorithm"`
	}
	if err := json.Unmarshal(arguments, &args); err != nil {
		return nil, err
	}
	var opts []oscal.HashOption
	if args.Algorithm != nil {
		opts = append(opts, oscal.WithAlgorithm(oscal.HashAlgorithm(*args.Algorithm)))
	}
	hash, err := oscal.NewHash(args.Value, opts...)
	if err != nil {
		return nil, err
	}
	return json.Marshal(hash)
}

// BuildRlink decodes the arguments into a local struct and calls NewRlink.
func (adapter) BuildRlink(arguments json.RawMessage) ([]byte, error) {
	var args struct {
		Href      string               `json:"href"`
		MediaType *string              `json:"media-type"`
		Hashes    *[]buildHashArgument `json:"hashes"`
	}
	if err := json.Unmarshal(arguments, &args); err != nil {
		return nil, err
	}
	var opts []oscal.RlinkOption
	if args.MediaType != nil {
		opts = append(opts, oscal.WithMediaType(*args.MediaType))
	}
	if args.Hashes != nil {
		hashes := make([]oscal.Hash, len(*args.Hashes))
		for i, item := range *args.Hashes {
			hashes[i] = item.hash()
		}
		opts = append(opts, oscal.WithHashes(hashes...))
	}
	rlink, err := oscal.NewRlink(args.Href, opts...)
	if err != nil {
		return nil, err
	}
	return json.Marshal(rlink)
}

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

// ResolveImport parses the text and calls the public operation with a resolver that ignores the context. It maps a nil
// base URI to the empty string and back, and returns the serialization of the target.
func (adapter) ResolveImport(text, reference string, baseURI *string, resolve conformance.Resolve) ([]byte, *string, error) {
	doc, err := oscal.ParseString(text)
	if err != nil {
		return nil, nil, err
	}
	base := ""
	if baseURI != nil {
		base = *baseURI
	}
	return resolveDocument(doc, reference, base, resolve, true)
}

// ResolveDocumentLink parses the text and calls the public operation, as ResolveImport does.
func (adapter) ResolveDocumentLink(text, reference string, baseURI *string, resolve conformance.Resolve) ([]byte, *string, error) {
	doc, err := oscal.ParseString(text)
	if err != nil {
		return nil, nil, err
	}
	base := ""
	if baseURI != nil {
		base = *baseURI
	}
	return resolveDocument(doc, reference, base, resolve, false)
}

// ResolveProfile parses the text, calls the public operation with a resolver that ignores the context, and returns
// the serialization of the catalog. It uses only the public API.
func (adapter) ResolveProfile(text string, baseURI *string, resolve conformance.Resolve, timestamp string) ([]byte, error) {
	doc, err := oscal.ParseString(text)
	if err != nil {
		return nil, err
	}
	base := ""
	if baseURI != nil {
		base = *baseURI
	}
	resolver := oscal.Resolver(func(_ context.Context, uri string) ([]byte, string, error) {
		return resolve(uri)
	})
	catalog, err := oscal.ResolveProfile(context.Background(), doc, base, resolver, timestamp)
	if err != nil {
		return nil, err
	}
	return oscal.Serialize(catalog)
}

// CheckRemoteConstraints parses the text and calls the public operation with a resolver that ignores the context.
// It maps a nil base URI to the empty string and returns the failures of the remote index entries.
func (adapter) CheckRemoteConstraints(text string, baseURI *string, resolve conformance.Resolve, strict bool) ([]oscalerr.Failure, error) {
	doc, err := oscal.ParseString(text)
	if err != nil {
		return nil, err
	}
	base := ""
	if baseURI != nil {
		base = *baseURI
	}
	resolver := oscal.Resolver(func(_ context.Context, uri string) ([]byte, string, error) {
		return resolve(uri)
	})
	return oscal.CheckRemoteConstraints(context.Background(), doc, base, resolver, strict)
}

// resolveDocument is the common body of ResolveImport and ResolveDocumentLink. It uses only the public API.
func resolveDocument(doc oscal.OscalDocument, reference, base string, resolve conformance.Resolve, importReference bool) ([]byte, *string, error) {
	resolver := oscal.Resolver(func(_ context.Context, uri string) ([]byte, string, error) {
		return resolve(uri)
	})
	var target oscal.OscalDocument
	var targetBase string
	var err error
	if importReference {
		target, targetBase, err = oscal.ResolveImport(context.Background(), doc, reference, base, resolver)
	} else {
		target, targetBase, err = oscal.ResolveDocumentLink(context.Background(), doc, reference, base, resolver)
	}
	if err != nil {
		return nil, nil, err
	}
	out, err := oscal.Serialize(target)
	if err != nil {
		return nil, nil, err
	}
	if targetBase == "" {
		return out, nil, nil
	}
	return out, &targetBase, nil
}

// ResolveLink parses the text, calls the public operation, and returns the JSON of the resource.
func (adapter) ResolveLink(text, reference string) ([]byte, error) {
	doc, err := oscal.ParseString(text)
	if err != nil {
		return nil, err
	}
	resource, err := oscal.ResolveLink(doc, reference)
	if err != nil {
		return nil, err
	}
	return json.Marshal(resource)
}

// recordPath is the traceability record, relative to the directory of this package, where go test runs.
const recordPath = "../../openspec/traceability.json"

// corpusResults is the path of a file that TestConformance writes the arrays failed and expected of the run to, as the
// input of the binding checker with --results. It is empty by default, and then the test writes no file. A relative
// path resolves against the directory of this package, so a caller gives an absolute path. The flag needs a run of
// each case of the corpus.
var corpusResults = flag.String("corpus-results", "", "write the arrays failed and expected of the corpus run to this file")

// corpusResultsFile is the JSON form of the results file for the binding checker. It has no member cases, because the
// checker computes it from the pinned corpus.
type corpusResultsFile struct {
	Failed   []string `json:"failed"`
	Expected []string `json:"expected"`
}

// refreshCorpusHint ends the failure of the comparison of the member corpus.
const refreshCorpusHint = `Refresh corpus with the steps in DEVELOPING.md, section "The corpus result".`

// failedCasesHint comes before refreshCorpusHint when the run has a failed case that is not expected. A refresh alone
// records the case in corpus.failed, and the run still fails [CFR-002].
const failedCasesHint = `First repair each failed case, or list it in ` + expectedFailures + `.`

// TestConformance runs each case of the corpus of the pinned archive as a subtest [CFR-001]. The record of expected
// failures decides the result of the run [CFR-002]. When the run has the result of each case, the test compares the
// member corpus of the traceability record with the run [CFR-003]. A -run pattern that selects only some cases skips
// the comparison, and the flag -corpus-results then fails the test, so that no partial file comes out.
//
// The record of expected failures is a file of this binding. A case that the binding fixes fails the run until the
// binding removes the id from the file, and no file of the contract store changes.
//
//spec:proves VER-007.01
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
	result, complete := conformance.Run(conformance.WrapT(t), corpus, adapter{}, record)
	if !complete {
		if *corpusResults != "" {
			t.Fatal("-corpus-results needs a run of each case of the corpus")
		}
		t.Log("the run has no result for each case, so the corpus result of the record is not compared")
		return
	}
	// The file comes before the comparison, so that a refresh works when the record is out of date.
	if *corpusResults != "" {
		out, err := json.MarshalIndent(corpusResultsFile{Failed: result.Failed, Expected: result.Expected}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		// A clone has no .cache directory until mise run archive makes it.
		if err := os.MkdirAll(filepath.Dir(*corpusResults), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(*corpusResults, append(out, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	var recorded struct {
		Corpus *conformance.CorpusResult `json:"corpus"`
	}
	if err := json.Unmarshal(data, &recorded); err != nil {
		t.Fatal(err)
	}
	if err := conformance.CompareCorpus(recorded.Corpus, result); err != nil {
		hint := refreshCorpusHint
		if len(result.Failed) > 0 {
			hint = failedCasesHint + " " + hint
		}
		t.Error(err.Error() + "\n" + hint)
	}
}

// TestConformancePartialRunSkipsCorpusComparison covers CFR-003.07.
func TestConformancePartialRunSkipsCorpusComparison(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The temporary record deliberately disagrees with every result. If the partial run compares it, the run fails.
	packageDir := filepath.Join(t.TempDir(), "oscal", "v1")
	if err := os.MkdirAll(filepath.Join(packageDir, "testdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile(expectedFailures)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packageDir, "testdata", "conformance-expected-failures.txt"), expected, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(packageDir, "..", "..", "openspec"), 0o755); err != nil {
		t.Fatal(err)
	}
	record := []byte(`{"corpus":{"cases":1,"failed":[],"expected":[]}}`)
	if err := os.WriteFile(filepath.Join(packageDir, recordPath), record, 0o600); err != nil {
		t.Fatal(err)
	}
	// Run the test binary as go test does, with a pattern that selects only some of the corpus subtests.
	cmd := exec.Command(executable, "-test.run=^TestConformance$/^parse-", "-test.v")
	cmd.Dir = packageDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the partial corpus run failed: %v\n%s", err, output)
	}
	const skippedComparison = "the run has no result for each case, so the corpus result of the record is not compared"
	if !strings.Contains(string(output), skippedComparison) {
		t.Errorf("the partial corpus run did not report that it skipped the comparison:\n%s", output)
	}
	// Without this line, a pattern that selects no case also passes.
	if !strings.Contains(string(output), "=== RUN   TestConformance/parse-") {
		t.Errorf("the partial corpus run ran no corpus case:\n%s", output)
	}
}
