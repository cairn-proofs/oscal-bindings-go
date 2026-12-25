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

package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// Status is the result of a case.
type Status int

// The four results of CFR-001.
const (
	// Passed means that the binding meets each check of the case.
	Passed Status = iota + 1
	// Failed means that the binding does not meet a check of the case.
	Failed
	// NotRun means that the corpus README says that the case is not run.
	NotRun
	// Skipped means that the case has "yaml": false, which is for a binding that offers no YAML.
	Skipped
)

func (s Status) String() string {
	switch s {
	case Passed:
		return "passed"
	case Failed:
		return "failed"
	case NotRun:
		return "not run"
	case Skipped:
		return "skipped"
	}
	return fmt.Sprintf("status %d", int(s))
}

// Result is the result of a case, with the reason for each result but Passed.
type Result struct {
	Status Status
	Reason string
}

// operationFields holds, for each operation of the adapter, the expected fields that the runner checks. A case with
// another expected field is not run.
var operationFields = map[string][]string{
	"round-trip": {"expected"},
	"parse": {"expected-category", "expected-constraints", "expected-departures", "expected-locations", "expected-max-failures",
		"expected-min-failures", "expected-version-property"},
	"parse-typed":              {"expected-category"},
	"parse-file":               {"expected-category"},
	"parse-report":             {"expected", "expected-category", "expected-constraints"},
	"parse-report-file":        {"expected", "expected-category", "expected-constraints"},
	"parse-report-typed":       {"expected", "expected-category", "expected-constraints"},
	"yaml-round-trip":          {"expected", "expected-absent-keys"},
	"yaml-parse":               {"expected-category", "expected-min-failures", "expected-version-property"},
	"yaml-parse-file":          {"expected-category"},
	"yaml-parse-typed":         {"expected-category"},
	"yaml-parse-report":        {"expected", "expected-category", "expected-constraints"},
	"yaml-parse-report-file":   {"expected", "expected-category", "expected-constraints"},
	"yaml-parse-report-typed":  {"expected", "expected-category", "expected-constraints"},
	"assessment-period":        {"expected-category", "expected-period"},
	"validate-element":         {"expected-category", "expected-constraints", "expected-locations", "expected-valid"},
	"element-types":            {"expected"},
	"build-resource":           {"expected-category", "expected-constraints", "expected-element", "expected-uuid"},
	"build-hash":               {"expected-category", "expected-constraints", "expected-element"},
	"build-rlink":              {"expected-category", "expected-constraints", "expected-element"},
	"facade":                   {"expected", "expected-category"},
	"resolve-import":           {"expected", "expected-base-uri", "expected-category", "expected-requests"},
	"resolve-document-link":    {"expected", "expected-base-uri", "expected-category", "expected-requests"},
	"resolve-profile":          {"expected", "expected-category", "expected-requests"},
	"resolve-link":             {"expected-category", "expected-element"},
	"check-remote-constraints": {"expected-category", "expected-constraints", "expected-requests"},
}

// operationForms holds the input forms that the README permits for an operation. An operation that is not in the map
// permits no input form.
var operationForms = map[string][]string{
	"round-trip":        {"bytes", "path"},
	"parse":             {"bytes"},
	"parse-report":      {"bytes"},
	"yaml-round-trip":   {"bytes", "path"},
	"yaml-parse":        {"bytes"},
	"yaml-parse-report": {"bytes"},
	"facade":            {"bytes", "path"},
}

// Evaluate runs the case with the adapter, and gives its result.
func (c *Corpus) Evaluate(cs Case, a Adapter) Result {
	if cs.Skipped() {
		return Result{Skipped, "this binding offers YAML, and the case is for a binding without YAML"}
	}
	fields, ok := operationFields[cs.Operation]
	if !ok {
		return Result{NotRun, fmt.Sprintf("the runner does not support the operation %q", cs.Operation)}
	}
	if cs.InputForm != "" && !slices.Contains(operationForms[cs.Operation], cs.InputForm) {
		return Result{NotRun, fmt.Sprintf("the operation %q does not permit the input form %q", cs.Operation, cs.InputForm)}
	}
	for _, name := range cs.ExpectedFields {
		if !slices.Contains(fields, name) {
			return Result{NotRun, fmt.Sprintf("the runner has no check of %s for the operation %q", name, cs.Operation)}
		}
	}

	err := c.run(cs, a)
	switch {
	case err == nil:
		return Result{Status: Passed}
	case errors.Is(err, ErrNotImplemented):
		return Result{NotRun, "the binding does not implement the operation"}
	default:
		return Result{Failed, err.Error()}
	}
}

// run calls the adapter for the operation of cs, and checks the result. It returns nil for a pass.
func (c *Corpus) run(cs Case, a Adapter) error {
	in := c.input(cs)
	switch cs.Operation {
	case "round-trip":
		return c.roundTrip(cs, a, in)
	case "parse":
		return c.parse(cs, a, in)
	case "parse-typed":
		err := a.ParseTyped(in.Text, cs.DocumentType)
		return c.expectError(cs, err)
	case "parse-file":
		err := a.ParseFile(in.Path)
		return c.expectErrorWithPath(cs, in.Path, err)
	case "parse-report":
		document, failures, err := a.ParseReport(in)
		return c.report(cs, "", document, failures, err)
	case "parse-report-file":
		document, failures, err := a.ParseReportFile(in.Path)
		return c.report(cs, in.Path, document, failures, err)
	case "parse-report-typed":
		document, failures, err := a.ParseReportTyped(in.Text, cs.DocumentType)
		return c.report(cs, "", document, failures, err)
	case "yaml-round-trip":
		return c.yamlRoundTrip(cs, a, in)
	case "yaml-parse":
		err := a.YAMLParse(in)
		if err := c.expectError(cs, err); err != nil {
			return err
		}
		if err := checkEntryCounts(cs, err); err != nil {
			return err
		}
		var oe *oscalerr.Error
		errors.As(err, &oe)
		return sameVersionProperty(cs.VersionProperty, oe)
	case "yaml-parse-file":
		err := a.YAMLParseFile(in.Path)
		return c.expectErrorWithPath(cs, in.Path, err)
	case "yaml-parse-typed":
		err := a.YAMLParseTyped(in.Text, cs.DocumentType)
		return c.expectError(cs, err)
	case "yaml-parse-report":
		document, failures, err := a.YAMLParseReport(in)
		return c.report(cs, "", document, failures, err)
	case "yaml-parse-report-file":
		document, failures, err := a.YAMLParseReportFile(in.Path)
		return c.report(cs, in.Path, document, failures, err)
	case "yaml-parse-report-typed":
		document, failures, err := a.YAMLParseReportTyped(in.Text, cs.DocumentType)
		return c.report(cs, "", document, failures, err)
	case "assessment-period":
		return c.assessmentPeriod(cs, a, in)
	case "validate-element":
		return c.validateElement(cs, a, in)
	case "element-types":
		return c.elementTypes(cs, a)
	case "build-resource":
		out, err := a.BuildResource(cs.Arguments)
		return c.builder(cs, out, err)
	case "build-hash":
		out, err := a.BuildHash(cs.Arguments)
		return c.builder(cs, out, err)
	case "build-rlink":
		out, err := a.BuildRlink(cs.Arguments)
		return c.builder(cs, out, err)
	case "facade":
		return c.facade(cs, a, in)
	case "resolve-import":
		return c.resolveImport(cs, a, in)
	case "resolve-document-link":
		return c.resolveDocumentLink(cs, a, in)
	case "resolve-profile":
		return c.resolveProfile(cs, a, in)
	case "resolve-link":
		return c.resolveLink(cs, a, in)
	case "check-remote-constraints":
		return c.checkRemoteConstraints(cs, a, in)
	}
	return fmt.Errorf("unsupported operation %q", cs.Operation)
}

// input fills each field of the input of a case. A file that cannot be read, for example a path that does not exist
// or a directory, gives no text and no bytes.
func (c *Corpus) input(cs Case) Input {
	in := Input{Form: cs.InputForm}
	if cs.Input == "" {
		return in
	}
	in.Path = filepath.Join(c.Dir, filepath.FromSlash(cs.Input))
	if data, err := os.ReadFile(in.Path); err == nil {
		in.Bytes = data
		in.Text = string(data)
	}
	return in
}

func (c *Corpus) readExpected(cs Case) ([]byte, error) {
	if cs.Expected == "" {
		return nil, errors.New("the case has no expected file")
	}
	return os.ReadFile(filepath.Join(c.Dir, filepath.FromSlash(cs.Expected)))
}

// expectError checks the error of an operation with no other result. The case has expected-category, so err must be an
// error of that category. It also tests the category tree.
func (c *Corpus) expectError(cs Case, err error) error {
	if errors.Is(err, ErrNotImplemented) {
		return err
	}
	if cs.ExpectedCategory == "" {
		return errors.New("the case has no expected-category")
	}
	return checkCategory(c.Categories, cs.ExpectedCategory, err)
}

// expectErrorWithPath is expectError, and the text of the error must contain path.
func (c *Corpus) expectErrorWithPath(cs Case, path string, err error) error {
	if err := c.expectError(cs, err); err != nil {
		return err
	}
	if !strings.Contains(err.Error(), path) {
		//nolint:errorlint // %v keeps the adapter error out of the chain, so the failure never matches ErrNotImplemented.
		return fmt.Errorf("the error does not name the path %s: %v", path, err)
	}
	return nil
}

// noError is for an operation that must succeed. It returns err, with a note, when err is not nil.
func noError(err error) error {
	if err == nil || errors.Is(err, ErrNotImplemented) {
		return err
	}
	return fmt.Errorf("unexpected error: %w", err)
}

func (c *Corpus) roundTrip(cs Case, a Adapter, in Input) error {
	out, valid, err := a.RoundTrip(in, cs.DocumentType)
	if err := noError(err); err != nil {
		return err
	}
	if !valid {
		return errors.New("the non-raising validity check gives false")
	}
	want, err := c.readExpected(cs)
	if err != nil {
		return err
	}
	return sameCanonical("serialized document", out, want)
}

func (c *Corpus) parse(cs Case, a Adapter, in Input) error {
	valid, err := a.Parse(in)
	if errors.Is(err, ErrNotImplemented) {
		return err
	}
	if err := c.expectError(cs, err); err != nil {
		return err
	}
	var oe *oscalerr.Error
	errors.As(err, &oe)
	if err := checkEntryCounts(cs, err); err != nil {
		return err
	}
	if err := sameVersionProperty(cs.VersionProperty, oe); err != nil {
		return err
	}
	if valid {
		return errors.New("the non-raising validity check gives true")
	}
	if oe != nil && oe.Limit != "" {
		return nil
	}
	var failures []oscalerr.Failure
	if oe != nil {
		failures = oe.Entries
	}
	if err := c.sameFailures(cs, failures); err != nil {
		return err
	}
	return sameDepartures(cs.ExpectedDepartures, failures)
}

// checkEntryCounts compares the number of entries of the parse error err with expected-min-failures and
// expected-max-failures of the case. A field that the case does not have is not checked.
func checkEntryCounts(cs Case, err error) error {
	if cs.ExpectedMinFailures == nil && cs.ExpectedMaxFailures == nil {
		return nil
	}
	var oe *oscalerr.Error
	if !errors.As(err, &oe) {
		//nolint:errorlint // %v keeps the adapter error out of the chain, so the failure never matches ErrNotImplemented.
		return fmt.Errorf("the error is not an *oscalerr.Error, so it has no entries: %v", err)
	}
	n := len(oe.Entries)
	if cs.ExpectedMinFailures != nil && n < *cs.ExpectedMinFailures {
		return fmt.Errorf("the error has %d entries, want at least %d", n, *cs.ExpectedMinFailures)
	}
	if cs.ExpectedMaxFailures != nil && n > *cs.ExpectedMaxFailures {
		return fmt.Errorf("the error has %d entries, want at most %d", n, *cs.ExpectedMaxFailures)
	}
	return nil
}

// sameVersionProperty compares the version property of a parse error with the expected-version-property of the case. A
// nil want is a case with no such field, which checks nothing. A nil oe is an error that is not an *oscalerr.Error, which
// carries no version property.
func sameVersionProperty(want *VersionExpectation, oe *oscalerr.Error) error {
	if want == nil {
		return nil
	}
	var got *oscalerr.VersionProperty
	if oe != nil {
		got = oe.Version
	}
	switch {
	case want.Null && got == nil:
		return nil
	case want.Null:
		return fmt.Errorf("the error carries the version property %+v, want none", *got)
	case got == nil:
		return fmt.Errorf("the error carries no version property, want declared %q and release %q",
			want.Declared, want.Release)
	case got.Declared != want.Declared || got.Release != want.Release:
		return fmt.Errorf("the error carries the version property declared %q and release %q, "+
			"want declared %q and release %q", got.Declared, got.Release, want.Declared, want.Release)
	}
	return nil
}

func (c *Corpus) assessmentPeriod(cs Case, a Adapter, in Input) error {
	start, end, err := a.AssessmentPeriod(in.Text)
	if errors.Is(err, ErrNotImplemented) {
		return err
	}
	if cs.ExpectedCategory != "" {
		return c.expectError(cs, err)
	}
	if err := noError(err); err != nil {
		return err
	}
	if cs.ExpectedPeriod == nil {
		return errors.New("the case has no expected-period and no expected-category")
	}
	if err := sameBound("start", start, cs.ExpectedPeriod.Start); err != nil {
		return err
	}
	return sameBound("end", end, cs.ExpectedPeriod.End)
}

// sameBound compares a bound that the facade returned with an expected bound. The runner normalizes a datetime, and not
// an empty bound.
func sameBound(name string, got, want *string) error {
	switch {
	case got == nil && want == nil:
		return nil
	case got == nil:
		return fmt.Errorf("%s is empty, want %q", name, *want)
	case want == nil:
		return fmt.Errorf("%s is %q, want an empty bound", name, *got)
	}
	if normalized := canonical.NormalizeDateTime(*got); normalized != *want {
		return fmt.Errorf("%s is %q (normalized %q), want %q", name, *got, normalized, *want)
	}
	return nil
}

func (c *Corpus) validateElement(cs Case, a Adapter, in Input) error {
	valid, failures, limit, err := a.ValidateElement(in.Text, cs.ElementType)
	if errors.Is(err, ErrNotImplemented) {
		return err
	}
	if cs.ExpectedCategory != "" {
		return c.expectError(cs, err)
	}
	if err := noError(err); err != nil {
		return err
	}
	if cs.ExpectedValid == nil {
		return errors.New("the case has no expected-valid and no expected-category")
	}
	if valid != *cs.ExpectedValid {
		return fmt.Errorf("the element is valid: %t, want %t", valid, *cs.ExpectedValid)
	}
	if limit != "" {
		return nil
	}
	return c.sameFailures(cs, failures)
}

// sameFailures compares the failures of a parse or of an element validation with expected-constraints and with
// expected-locations of the case. A field that the case does not have is not checked.
func (c *Corpus) sameFailures(cs Case, failures []oscalerr.Failure) error {
	if cs.ExpectedConstraints != nil {
		if err := sameConstraints(cs.ExpectedConstraints, failures); err != nil {
			return err
		}
	}
	if cs.ExpectedLocations != nil {
		return sameLocations(cs.ExpectedLocations, failures)
	}
	return nil
}

func (c *Corpus) elementTypes(cs Case, a Adapter) error {
	got, err := a.ElementTypes()
	if err := noError(err); err != nil {
		return err
	}
	data, err := c.readExpected(cs)
	if err != nil {
		return err
	}
	var want []string
	if err := json.Unmarshal(data, &want); err != nil {
		return fmt.Errorf("read %s: %w", cs.Expected, err)
	}
	if slices.Equal(got, want) {
		return nil
	}
	for i := 0; i < len(got) && i < len(want); i++ {
		if got[i] != want[i] {
			return fmt.Errorf("element type %d is %q, want %q", i, got[i], want[i])
		}
	}
	return fmt.Errorf("the binding has %d element types, want %d", len(got), len(want))
}

// builder checks the result of a back-matter builder.
func (c *Corpus) builder(cs Case, out []byte, err error) error {
	if errors.Is(err, ErrNotImplemented) {
		return err
	}
	if cs.ExpectedCategory != "" || cs.ExpectedConstraints != nil {
		// With expected-constraints, the runner checks only that the builder reports the builder error.
		category := cs.ExpectedCategory
		if category == "" {
			category = "builder-error"
		}
		return checkCategory(c.Categories, category, err)
	}
	if err := noError(err); err != nil {
		return err
	}
	if cs.ExpectedUUID != "" {
		var resource struct {
			UUID string `json:"uuid"`
		}
		if err := json.Unmarshal(out, &resource); err != nil {
			return fmt.Errorf("the resource is not a JSON object: %w", err)
		}
		if resource.UUID != cs.ExpectedUUID {
			return fmt.Errorf("the uuid is %q, want %q", resource.UUID, cs.ExpectedUUID)
		}
		return nil
	}
	if cs.ExpectedElement == nil {
		return errors.New("the case has no expected result")
	}
	if cs.Operation == "build-resource" && c.generatesIdentifier(cs) {
		var err error
		if out, err = c.removeGeneratedUUID(out); err != nil {
			return err
		}
	}
	return sameCanonical("element", out, cs.ExpectedElement)
}

// generatesIdentifier is true when the arguments of a build-resource case have no key and no identifier, so that the
// builder generates the identifier.
func (c *Corpus) generatesIdentifier(cs Case) bool {
	var args struct {
		Key        string `json:"key"`
		Identifier string `json:"identifier"`
	}
	if err := json.Unmarshal(cs.Arguments, &args); err != nil {
		return false
	}
	return args.Key == "" && args.Identifier == ""
}

// removeGeneratedUUID checks that the uuid of the resource matches the UUID datatype of the schema, and removes it.
func (c *Corpus) removeGeneratedUUID(resource []byte) ([]byte, error) {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(resource, &members); err != nil {
		return nil, fmt.Errorf("the resource is not a JSON object: %w", err)
	}
	var uuid string
	if err := json.Unmarshal(members["uuid"], &uuid); err != nil {
		return nil, fmt.Errorf("the resource has no uuid string: %w", err)
	}
	if !c.UUIDPattern.MatchString(uuid) {
		return nil, fmt.Errorf("the generated uuid %q does not match the pattern of UUIDDatatype", uuid)
	}
	delete(members, "uuid")
	return json.Marshal(members)
}

func (c *Corpus) facade(cs Case, a Adapter, in Input) error {
	got, err := a.Facade(in)
	if errors.Is(err, ErrNotImplemented) {
		return err
	}
	if cs.ExpectedCategory != "" {
		return c.expectErrorWithPath(cs, in.Path, err)
	}
	if err := noError(err); err != nil {
		return err
	}
	data, err := c.readExpected(cs)
	if err != nil {
		return err
	}
	if err := sameCanonical("wrapper", got.Wrapper, data); err != nil {
		return err
	}
	var wrapper map[string]json.RawMessage
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return fmt.Errorf("read %s: %w", cs.Expected, err)
	}
	body, ok := wrapper[cs.DocumentType]
	if !ok {
		return fmt.Errorf("%s has no %q key", cs.Expected, cs.DocumentType)
	}
	if err := sameCanonical("body", got.Body, body); err != nil {
		return err
	}
	var parts struct {
		UUID     string `json:"uuid"`
		Metadata json.RawMessage
	}
	if err := json.Unmarshal(body, &parts); err != nil {
		return fmt.Errorf("read the %s of %s: %w", cs.DocumentType, cs.Expected, err)
	}
	if err := sameCanonical("metadata", got.Metadata, parts.Metadata); err != nil {
		return err
	}
	var metadata struct {
		OSCALVersion string `json:"oscal-version"`
	}
	if err := json.Unmarshal(parts.Metadata, &metadata); err != nil {
		return fmt.Errorf("read the metadata of %s: %w", cs.Expected, err)
	}
	if got.OSCALVersion != metadata.OSCALVersion {
		return fmt.Errorf("the OSCAL version is %q, want %q", got.OSCALVersion, metadata.OSCALVersion)
	}
	if got.BodyID != parts.UUID {
		return fmt.Errorf("the body identifier is %q, want %q", got.BodyID, parts.UUID)
	}
	return nil
}

// sameCanonical checks that two JSON values have the same canonical form.
func sameCanonical(what string, got, want []byte) error {
	g, err := canonical.JSON(got)
	if err != nil {
		return fmt.Errorf("the %s: %w", what, err)
	}
	w, err := canonical.JSON(want)
	if err != nil {
		return fmt.Errorf("the expected %s: %w", what, err)
	}
	if !bytes.Equal(g, w) {
		return fmt.Errorf("the canonical form of the %s differs:\n got: %s\nwant: %s", what, g, w)
	}
	return nil
}

// report checks a parse-report case. path is empty for an operation that reads no file. The report is the JSON of the
// parsed document and the structured entries of the parse. A typed report must have the document type as its root key.
func (c *Corpus) report(cs Case, path string, document []byte, failures []oscalerr.Failure, err error) error {
	if errors.Is(err, ErrNotImplemented) {
		return err
	}
	if cs.ExpectedCategory != "" {
		if strings.HasSuffix(cs.Operation, "-file") {
			if err := c.expectErrorWithPath(cs, path, err); err != nil {
				return err
			}
		} else if err := c.expectError(cs, err); err != nil {
			return err
		}
		if document != nil {
			return errors.New("the report returned a document for an error case")
		}
		return nil
	}
	if err := noError(err); err != nil {
		return err
	}
	for _, f := range failures {
		if f.ConstraintID == "" {
			return errors.New("the report has an entry with no constraint id")
		}
	}
	if err := sameConstraints(cs.ExpectedConstraints, failures); err != nil {
		return err
	}
	if strings.HasSuffix(cs.Operation, "-typed") {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(document, &object); err != nil {
			return fmt.Errorf("the report document: %w", err)
		}
		if _, ok := object[cs.DocumentType]; !ok {
			return fmt.Errorf("the root key of the report document is not %q", cs.DocumentType)
		}
	}
	want, err := c.readExpected(cs)
	if err != nil {
		return err
	}
	return sameCanonical("report", document, want)
}

// sameConstraints compares the expected constraint failures with the failures that have a ConstraintID, as multisets of
// the triple of the id, the location and the departure.
func sameConstraints(want []ExpectedConstraint, failures []oscalerr.Failure) error {
	var got []ExpectedConstraint
	for _, f := range failures {
		if f.ConstraintID != "" {
			got = append(got, ExpectedConstraint{ID: f.ConstraintID, Location: f.Location, Departure: f.Departure})
		}
	}
	cmp := func(a, b ExpectedConstraint) int {
		if d := strings.Compare(a.ID, b.ID); d != 0 {
			return d
		}
		if d := strings.Compare(a.Location, b.Location); d != 0 {
			return d
		}
		return strings.Compare(a.Departure, b.Departure)
	}
	g, w := slices.Clone(got), slices.Clone(want)
	slices.SortFunc(g, cmp)
	slices.SortFunc(w, cmp)
	if !slices.Equal(g, w) {
		return fmt.Errorf("the constraint failures (id, location, departure) are %v, want %v", got, want)
	}
	return nil
}

// sameDepartures compares expected-departures with the location and the departure of each failure that has no
// ConstraintID and a Departure, as multisets. A schema failure with no departure does not take part.
func sameDepartures(want []ExpectedDeparture, failures []oscalerr.Failure) error {
	var got []ExpectedDeparture
	for _, f := range failures {
		if f.ConstraintID == "" && f.Departure != "" {
			got = append(got, ExpectedDeparture{Location: f.Location, Departure: f.Departure})
		}
	}
	cmp := func(a, b ExpectedDeparture) int {
		if d := strings.Compare(a.Location, b.Location); d != 0 {
			return d
		}
		return strings.Compare(a.Departure, b.Departure)
	}
	g, w := slices.Clone(got), slices.Clone(want)
	slices.SortFunc(g, cmp)
	slices.SortFunc(w, cmp)
	if !slices.Equal(g, w) {
		return fmt.Errorf("the departures (location, departure) of the schema failures are %v, want %v", got, want)
	}
	return nil
}

// sameLocations compares the expected locations of the schema failures with the locations of the failures that have no
// ConstraintID, as multisets.
func sameLocations(want []string, failures []oscalerr.Failure) error {
	var got []string
	for _, f := range failures {
		if f.ConstraintID == "" {
			got = append(got, f.Location)
		}
	}
	g, w := slices.Clone(got), slices.Clone(want)
	slices.Sort(g)
	slices.Sort(w)
	if !slices.Equal(g, w) {
		return fmt.Errorf("the locations of the schema failures are %v, want %v", got, want)
	}
	return nil
}
