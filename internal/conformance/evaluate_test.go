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
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// goodUUID matches the pattern of smallCorpus.
const goodUUID = "0c6b8f1e-4a2d-4b7e-9c3f-5d6e7f8a9b0c"

func failures(ids ...string) []oscalerr.Failure {
	out := make([]oscalerr.Failure, len(ids))
	for i, id := range ids {
		out[i] = oscalerr.Failure{Location: "$['x']", Message: "bad", ConstraintID: id}
	}
	return out
}

type evalTest struct {
	name string
	// cs is the JSON of the case.
	cs      string
	adapter fakeAdapter
	want    Status
	// reason is a text that the reason of the result must contain.
	reason string
}

func runEvalTests(t *testing.T, tests []evalTest) {
	t.Helper()
	corpus := smallCorpus(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := corpus.Evaluate(mustCase(t, tt.cs), tt.adapter)
			if got.Status != tt.want {
				t.Fatalf("status = %v (%s), want %v", got.Status, got.Reason, tt.want)
			}
			if !strings.Contains(got.Reason, tt.reason) {
				t.Errorf("reason = %q, want it to contain %q", got.Reason, tt.reason)
			}
		})
	}
}

func TestEvaluateRoundTrip(t *testing.T) {
	const cs = `{"id":"r","operation":"round-trip","input":"documents/doc.json","document-type":"catalog","expected":"expected/doc.json"}`
	rt := func(out string, valid bool, err error) fakeAdapter {
		return fakeAdapter{roundTrip: func(in Input, dt string) ([]byte, bool, error) {
			if dt != "catalog" || in.Text != docText || string(in.Bytes) != docText || in.Path == "" {
				return nil, false, errors.New("the adapter got a wrong input")
			}
			return []byte(out), valid, err
		}}
	}
	runEvalTests(t, []evalTest{
		{"same canonical form", cs, rt(` { "catalog" : { "uuid" : "u1" } } `, true, nil), Passed, ""},
		{"other canonical form", cs, rt(`{"catalog":{"uuid":"u2"}}`, true, nil), Failed, "differs"},
		{"validity check gives false", cs, rt(docExpected, false, nil), Failed, "validity check"},
		{"error", cs, rt(docExpected, true, oscalerr.NewParseError("x")), Failed, "unexpected error"},
		{"output is not JSON", cs, rt(`{`, true, nil), Failed, "canonical"},
	})
}

func TestEvaluateParse(t *testing.T) {
	const base = `"id":"p","operation":"parse","input":"documents/doc.json","expected-category":"parse-error"`
	parseErr := func(valid bool, err error) fakeAdapter {
		return fakeAdapter{parse: func(Input) (bool, error) { return valid, err }}
	}
	limitErr := oscalerr.NewParseLimitError("depth", nil)
	runEvalTests(t, []evalTest{
		{"parse error", `{` + base + `}`, parseErr(false, oscalerr.NewParseError("x")), Passed, ""},
		{"no error", `{` + base + `}`, parseErr(false, nil), Failed, "got no error"},
		{"plain error", `{` + base + `}`, parseErr(false, errors.New("x")), Failed, "errors.Is"},
		{"validity check gives true", `{` + base + `}`, parseErr(true, oscalerr.NewParseError("x")), Failed, "validity check"},
		{"case without expected category", `{"id":"p","operation":"parse","input":"documents/doc.json"}`,
			parseErr(false, oscalerr.NewParseError("x")), Failed, "no expected-category"},
		{"entries within the bounds", `{` + base + `,"expected-min-failures":1,"expected-max-failures":2}`,
			parseErr(false, oscalerr.NewValidationError(failures("", ""))), Passed, ""},
		{"too many entries", `{` + base + `,"expected-max-failures":1}`,
			parseErr(false, oscalerr.NewValidationError(failures("", ""))), Failed, "at most 1"},
		{"too few entries", `{` + base + `,"expected-min-failures":2}`,
			parseErr(false, oscalerr.NewValidationError(failures(""))), Failed, "at least 2"},
		{"bounds and an error with no entries", `{` + base + `,"expected-min-failures":1}`,
			parseErr(false, oscalerr.NewParseError("x")), Failed, "at least 1"},
		{"same constraints in another order", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['x']"},{"id":"b","location":"$['x']"},{"id":"a","location":"$['x']"}]}`,
			parseErr(false, oscalerr.NewValidationError(failures("a", "", "b", "a"))), Passed, ""},
		{"missing repeat", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['x']"},{"id":"a","location":"$['x']"}]}`,
			parseErr(false, oscalerr.NewValidationError(failures("a"))), Failed, "constraint failures"},
		{"extra constraint", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['x']"}]}`,
			parseErr(false, oscalerr.NewValidationError(failures("a", "b"))), Failed, "constraint failures"},
		{"constraints and an error with no entries", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['x']"}]}`,
			parseErr(false, oscalerr.NewParseError("x")), Failed, "constraint failures"},
		{"another list with a limit name", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['x']"}]}`,
			parseErr(false, limitErr), Passed, ""},
		{"same id at another location", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['y']"}]}`,
			parseErr(false, oscalerr.NewValidationError(failures("a"))), Failed, "constraint failures"},
		{"same id at two locations", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['x']"},{"id":"a","location":"$['y']"}]}`,
			parseErr(false, oscalerr.NewValidationError([]oscalerr.Failure{
				{Location: "$['y']", Message: "m", ConstraintID: "a"}, {Location: "$['x']", Message: "m", ConstraintID: "a"}})),
			Passed, ""},
		{"constraints without departure", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['x']"}]}`,
			parseErr(false, oscalerr.NewValidationError(failures("a"))), Passed, ""},
		{"a departure that the entries do not carry", `{` + base + `,"expected-constraints":[{"id":"a","location":"$['x']","departure":"a departure"}]}`,
			parseErr(false, oscalerr.NewValidationError(failures("a"))), Failed, "departure"},
		{"empty expected departures", `{` + base + `,"expected-departures":[]}`,
			parseErr(false, oscalerr.NewParseError("x")), Passed, ""},
		{"a departure that the entries do not carry in expected departures", `{` + base + `,"expected-departures":[{"location":"$['x']","departure":"a departure"}]}`,
			parseErr(false, oscalerr.NewParseError("x")), Failed, "departures"},
		{"matching expected departures", `{` + base + `,"expected-departures":[{"location":"$['x']","departure":"D-001"}]}`,
			parseErr(false, oscalerr.NewValidationError([]oscalerr.Failure{
				{Location: "$['x']", Message: "m", Departure: "D-001"}})), Passed, ""},
		{"a departure that the case does not expect", `{` + base + `}`,
			parseErr(false, oscalerr.NewValidationError([]oscalerr.Failure{
				{Location: "$['x']", Message: "m", Departure: "D-001"}})), Failed, "departures"},
		{"locations in another order", `{` + base + `,"expected-locations":["$['y']","$['x']","$['x']"]}`,
			parseErr(false, oscalerr.NewValidationError([]oscalerr.Failure{
				{Location: "$['x']", Message: "m"}, {Location: "$['y']", Message: "m"}, {Location: "$['x']", Message: "m"}})),
			Passed, ""},
		{"missing repeat of a location", `{` + base + `,"expected-locations":["$['x']","$['x']"]}`,
			parseErr(false, oscalerr.NewValidationError(failures(""))), Failed, "locations of the schema failures"},
		{"another location", `{` + base + `,"expected-locations":["$['y']"]}`,
			parseErr(false, oscalerr.NewValidationError(failures(""))), Failed, "locations of the schema failures"},
		{"locations and an error with no entries", `{` + base + `,"expected-locations":["$['x']"]}`,
			parseErr(false, oscalerr.NewParseError("x")), Failed, "locations of the schema failures"},
		{"locations leave out the constraint failures", `{` + base + `,"expected-locations":["$['x']"]}`,
			parseErr(false, oscalerr.NewValidationError(failures("", "a"))), Passed, ""},
		{"parse gets the bytes", `{` + base + `,"input-form":"bytes"}`,
			fakeAdapter{parse: func(in Input) (bool, error) {
				if in.Form != "bytes" || string(in.Bytes) != docText {
					return false, errors.New("wrong input")
				}
				return false, oscalerr.NewParseError("x")
			}}, Passed, ""},
	})
}

func TestEvaluateReport(t *testing.T) {
	report := func(document string, failures []oscalerr.Failure, err error) fakeAdapter {
		return fakeAdapter{parseReport: func(Input) ([]byte, []oscalerr.Failure, error) {
			return []byte(document), failures, err
		}}
	}
	runEvalTests(t, []evalTest{
		{"passing report", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			report(docExpected, nil, nil), Passed, ""},
		{"category with a document", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected-category":"parse-error"}`,
			report(docExpected, nil, oscalerr.NewParseError("x")), Failed, "returned a document"},
		{"entry with no constraint id", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			report(docExpected, []oscalerr.Failure{{Location: "$['x']", Message: "bad"}}, nil), Failed, "no constraint id"},
		{"typed report of another root key", `{"id":"r","operation":"parse-report-typed","input":"documents/doc.json","document-type":"catalog","expected":"expected/typed.json"}`,
			fakeAdapter{parseReportTyped: func(text, documentType string) ([]byte, []oscalerr.Failure, error) {
				return []byte(`{"profile":{}}`), nil, nil
			}}, Failed, "root key"},
		{"typed report", `{"id":"r","operation":"parse-report-typed","input":"documents/doc.json","document-type":"catalog","expected":"expected/typed.json"}`,
			fakeAdapter{parseReportTyped: func(text, documentType string) ([]byte, []oscalerr.Failure, error) {
				return []byte(docExpected), nil, nil
			}}, Passed, ""},
		{"file error does not name the path", `{"id":"r","operation":"parse-report-file","input":"documents/does-not-exist.json","expected-category":"not-found"}`,
			fakeAdapter{parseReportFile: func(string) ([]byte, []oscalerr.Failure, error) {
				return nil, nil, oscalerr.NewNotFound("other.json", nil)
			}}, Failed, "does not name the path"},
		{"file report", `{"id":"r","operation":"parse-report-file","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			fakeAdapter{parseReportFile: func(string) ([]byte, []oscalerr.Failure, error) {
				return []byte(docExpected), nil, nil
			}}, Passed, ""},
		{"YAML report", `{"id":"r","operation":"yaml-parse-report","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			fakeAdapter{yamlParseReport: func(Input) ([]byte, []oscalerr.Failure, error) {
				return []byte(docExpected), nil, nil
			}}, Passed, ""},
		{"YAML file report", `{"id":"r","operation":"yaml-parse-report-file","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			fakeAdapter{yamlParseReportFile: func(string) ([]byte, []oscalerr.Failure, error) {
				return []byte(docExpected), nil, nil
			}}, Passed, ""},
		{"YAML typed report", `{"id":"r","operation":"yaml-parse-report-typed","input":"documents/doc.json","document-type":"catalog","expected":"expected/typed.json"}`,
			fakeAdapter{yamlParseReportTyped: func(text, documentType string) ([]byte, []oscalerr.Failure, error) {
				return []byte(docExpected), nil, nil
			}}, Passed, ""},
		{"not implemented", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected":"expected/doc.json"}`,
			fakeAdapter{}, NotRun, "does not implement"},
	})
}

func TestEvaluateParseTyped(t *testing.T) {
	const cs = `{"id":"t","operation":"parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"document-type-mismatch"}`
	typed := func(err error) fakeAdapter {
		return fakeAdapter{parseTyped: func(text, dt string) error {
			if text != docText || dt != "catalog" {
				return errors.New("wrong input")
			}
			return err
		}}
	}
	runEvalTests(t, []evalTest{
		{"mismatch", cs, typed(oscalerr.NewDocumentTypeMismatch("catalog")), Passed, ""},
		{"no error", cs, typed(nil), Failed, "got no error"},
		{"parse error", cs, typed(oscalerr.NewParseError("x")), Failed, "document-type-mismatch"},
	})
}

func TestEvaluateParseFile(t *testing.T) {
	const missing = `{"id":"f","operation":"parse-file","input":"documents/does-not-exist.json","expected-category":"not-found"}`
	const dir = `{"id":"f","operation":"parse-file","input":"documents/dir","expected-category":"read-error"}`
	fileErr := func(f func(path string) error) fakeAdapter { return fakeAdapter{parseFile: f} }
	runEvalTests(t, []evalTest{
		{"error names the path", missing, fileErr(func(p string) error { return oscalerr.NewNotFound(p, nil) }), Passed, ""},
		{"error does not name the path", missing, fileErr(func(string) error { return oscalerr.NewNotFound("other.json", nil) }), Failed, "does not name the path"},
		{"directory", dir, fileErr(func(p string) error { return oscalerr.NewReadError(p, errors.New("is a directory")) }), Passed, ""},
		{"read error for a missing path", missing, fileErr(func(p string) error { return oscalerr.NewReadError(p, nil) }), Failed, "not-found"},
		{"parse error for a missing path", missing, fileErr(func(p string) error { return oscalerr.NewParseError(p) }), Failed, "not-found"},
		{"no error", missing, fileErr(func(string) error { return nil }), Failed, "got no error"},
	})
}

func TestEvaluateAssessmentPeriod(t *testing.T) {
	period := func(start, end *string, err error) fakeAdapter {
		return fakeAdapter{assessmentPeriod: func(text string) (*string, *string, error) {
			if text != docText {
				return nil, nil, errors.New("wrong input")
			}
			return start, end, err
		}}
	}
	const withPeriod = `{"id":"a","operation":"assessment-period","input":"documents/doc.json","expected-period":{"start":"2026-03-02T01:00:00Z","end":null}}`
	const access = `{"id":"a","operation":"assessment-period","input":"documents/doc.json","expected-category":"access-error"}`
	runEvalTests(t, []evalTest{
		{"datetime is normalized", withPeriod, period(new("2026-03-02T01:00:00.000+00:00"), nil, nil), Passed, ""},
		{"wrong datetime", withPeriod, period(new("2026-03-02T02:00:00Z"), nil, nil), Failed, "start"},
		{"offset is not converted", withPeriod, period(new("2026-03-01T20:00:00-05:00"), nil, nil), Failed, "start"},
		{"empty start", withPeriod, period(nil, nil, nil), Failed, "start is empty"},
		{"datetime for an empty end", withPeriod, period(new("2026-03-02T01:00:00Z"), new("2026-03-03T00:00:00Z"), nil), Failed, "end"},
		{"string with no characters is not an empty bound", withPeriod, period(new("2026-03-02T01:00:00Z"), new(""), nil), Failed, "end"},
		{"error", withPeriod, period(nil, nil, oscalerr.NewAccessError("x")), Failed, "unexpected error"},
		{"access error", access, period(nil, nil, oscalerr.NewAccessError("x")), Passed, ""},
		{"no error for an access error", access, period(nil, nil, nil), Failed, "got no error"},
	})
}

func TestEvaluateValidateElement(t *testing.T) {
	validate := func(valid bool, fs []oscalerr.Failure, limit string, err error) fakeAdapter {
		return fakeAdapter{validateElement: func(text, et string) (bool, []oscalerr.Failure, string, error) {
			if text != docText || et != "hash" {
				return false, nil, "", errors.New("wrong input")
			}
			return valid, fs, limit, err
		}}
	}
	const base = `"id":"e","operation":"validate-element","input":"documents/doc.json","element-type":"hash"`
	runEvalTests(t, []evalTest{
		{"valid", `{` + base + `,"expected-valid":true}`, validate(true, nil, "", nil), Passed, ""},
		{"valid when invalid is expected", `{` + base + `,"expected-valid":false}`, validate(true, nil, "", nil), Failed, "valid: true"},
		{"invalid when valid is expected", `{` + base + `,"expected-valid":true}`, validate(false, failures("a"), "", nil), Failed, "valid: false"},
		{"error where expected-valid is false", `{` + base + `,"expected-valid":false}`,
			validate(false, nil, "", oscalerr.NewParseError("x")), Failed, "unexpected error"},
		{"constraints", `{` + base + `,"expected-valid":false,"expected-constraints":[{"id":"a","location":"$['x']"},{"id":"a","location":"$['x']"}]}`,
			validate(false, failures("a", "a"), "", nil), Passed, ""},
		{"missing repeat", `{` + base + `,"expected-valid":false,"expected-constraints":[{"id":"a","location":"$['x']"},{"id":"a","location":"$['x']"}]}`,
			validate(false, failures("a"), "", nil), Failed, "constraint failures"},
		{"another list with a limit name", `{` + base + `,"expected-valid":false,"expected-constraints":[{"id":"a","location":"$['x']"}]}`,
			validate(false, failures("b"), "depth", nil), Passed, ""},
		{"locations", `{` + base + `,"expected-valid":false,"expected-locations":["$[0]['x']"]}`,
			validate(false, []oscalerr.Failure{{Location: "$[0]['x']", Message: "m"}}, "", nil), Passed, ""},
		{"another location", `{` + base + `,"expected-valid":false,"expected-locations":["$[0]['y']"]}`,
			validate(false, []oscalerr.Failure{{Location: "$[0]['x']", Message: "m"}}, "", nil), Failed, "locations of the schema failures"},
		{"unknown element type", `{` + base + `,"expected-category":"unknown-element-type"}`,
			validate(false, nil, "", oscalerr.NewUnknownElementType("hash")), Passed, ""},
		{"wrong category", `{` + base + `,"expected-category":"unknown-element-type"}`,
			validate(false, nil, "", oscalerr.NewParseError("x")), Failed, "unknown-element-type"},
		{"case without an expected result", `{` + base + `}`, validate(true, nil, "", nil), Failed, "no expected-valid"},
	})
}

func TestEvaluateElementTypes(t *testing.T) {
	const cs = `{"id":"e","operation":"element-types","expected":"expected/types.json"}`
	types := func(names ...string) fakeAdapter {
		return fakeAdapter{elementTypes: func() ([]string, error) { return names, nil }}
	}
	runEvalTests(t, []evalTest{
		{"same list", cs, types("a", "b"), Passed, ""},
		{"other order", cs, types("b", "a"), Failed, "element type 0"},
		{"shorter list", cs, types("a"), Failed, "1 element types, want 2"},
		{"longer list", cs, types("a", "b", "c"), Failed, "3 element types, want 2"},
		{"error", cs, fakeAdapter{elementTypes: func() ([]string, error) { return nil, errors.New("x") }}, Failed, "unexpected error"},
	})
}

func TestEvaluateBuilders(t *testing.T) {
	out := func(s string, err error) func(json.RawMessage) ([]byte, error) {
		return func(args json.RawMessage) ([]byte, error) {
			if !strings.Contains(string(args), `"x"`) {
				return nil, errors.New("wrong arguments")
			}
			return []byte(s), err
		}
	}
	builderErr := oscalerr.NewBuilderError("x")
	hash := func(s string, err error) fakeAdapter { return fakeAdapter{buildHash: out(s, err)} }
	res := func(s string, err error) fakeAdapter { return fakeAdapter{buildResource: out(s, err)} }
	rlink := func(s string, err error) fakeAdapter { return fakeAdapter{buildRlink: out(s, err)} }
	const element = `"expected-element":{"algorithm":"SHA-256","value":"v"}`
	runEvalTests(t, []evalTest{
		{"hash element", `{"id":"h","operation":"build-hash","arguments":{"value":"x"},` + element + `}`,
			hash(`{"value":"v","algorithm":"SHA-256"}`, nil), Passed, ""},
		{"hash with another element", `{"id":"h","operation":"build-hash","arguments":{"value":"x"},` + element + `}`,
			hash(`{"value":"v"}`, nil), Failed, "differs"},
		{"hash error", `{"id":"h","operation":"build-hash","arguments":{"value":"x"},` + element + `}`,
			hash("", builderErr), Failed, "unexpected error"},
		{"hash builder error", `{"id":"h","operation":"build-hash","arguments":{"value":"x"},"expected-category":"builder-error"}`,
			hash("", builderErr), Passed, ""},
		{"hash no error", `{"id":"h","operation":"build-hash","arguments":{"value":"x"},"expected-category":"builder-error"}`,
			hash(`{}`, nil), Failed, "got no error"},
		{"hash parse error", `{"id":"h","operation":"build-hash","arguments":{"value":"x"},"expected-category":"builder-error"}`,
			hash("", oscalerr.NewParseError("x")), Failed, "builder-error"},
		{"constraints give the builder error only", `{"id":"h","operation":"build-hash","arguments":{"value":"x"},"expected-constraints":[{"id":"a","location":"$['x']"}]}`,
			hash("", builderErr), Passed, ""},
		{"constraints and no error", `{"id":"h","operation":"build-hash","arguments":{"value":"x"},"expected-constraints":[{"id":"a","location":"$['x']"}]}`,
			hash(`{}`, nil), Failed, "got no error"},
		{"rlink element", `{"id":"l","operation":"build-rlink","arguments":{"href":"x"},"expected-element":{"href":"x"}}`,
			rlink(`{"href":"x"}`, nil), Passed, ""},
		{"rlink with an extra member", `{"id":"l","operation":"build-rlink","arguments":{"href":"x"},"expected-element":{"href":"x"}}`,
			rlink(`{"href":"x","hashes":[]}`, nil), Failed, "differs"},
		{"resource uuid", `{"id":"u","operation":"build-resource","arguments":{"key":"x"},"expected-uuid":"` + goodUUID + `"}`,
			res(`{"uuid":"`+goodUUID+`","title":"t"}`, nil), Passed, ""},
		{"resource with another uuid", `{"id":"u","operation":"build-resource","arguments":{"key":"x"},"expected-uuid":"` + goodUUID + `"}`,
			res(`{"uuid":"1c6b8f1e-4a2d-4b7e-9c3f-5d6e7f8a9b0c"}`, nil), Failed, "uuid"},
		{"resource element with a key", `{"id":"u","operation":"build-resource","arguments":{"key":"x"},"expected-element":{"uuid":"` + goodUUID + `","title":"t"}}`,
			res(`{"title":"t","uuid":"`+goodUUID+`"}`, nil), Passed, ""},
		{"generated uuid", `{"id":"u","operation":"build-resource","arguments":{"title":"x"},"expected-element":{"title":"x"}}`,
			res(`{"uuid":"`+goodUUID+`","title":"x"}`, nil), Passed, ""},
		{"generated uuid does not match the pattern", `{"id":"u","operation":"build-resource","arguments":{"title":"x"},"expected-element":{"title":"x"}}`,
			res(`{"uuid":"NOT-A-UUID","title":"x"}`, nil), Failed, "pattern"},
		{"generated uuid is missing", `{"id":"u","operation":"build-resource","arguments":{"title":"x"},"expected-element":{"title":"x"}}`,
			res(`{"title":"x"}`, nil), Failed, "uuid"},
		{"generated uuid and another title", `{"id":"u","operation":"build-resource","arguments":{"title":"x"},"expected-element":{"title":"x"}}`,
			res(`{"uuid":"`+goodUUID+`","title":"y"}`, nil), Failed, "differs"},
		{"identifier is not generated", `{"id":"u","operation":"build-resource","arguments":{"identifier":"x"},"expected-element":{"uuid":"` + goodUUID + `"}}`,
			res(`{"uuid":"`+goodUUID+`"}`, nil), Passed, ""},
	})
}

func TestEvaluateFacade(t *testing.T) {
	const cs = `{"id":"f","operation":"facade","input":"documents/doc.json","document-type":"catalog","expected":"expected/facade.json"}`
	good := FacadeResult{
		Wrapper:      json.RawMessage(facadeWrap),
		Body:         json.RawMessage(facadeBody),
		Metadata:     json.RawMessage(`{"oscal-version":"1.2.3","title":"T"}`),
		OSCALVersion: "1.2.3",
		BodyID:       "u1",
	}
	facade := func(change func(*FacadeResult)) fakeAdapter {
		return fakeAdapter{facade: func(in Input) (FacadeResult, error) {
			r := good
			if change != nil {
				change(&r)
			}
			return r, nil
		}}
	}
	const missing = `{"id":"f","operation":"facade","input":"documents/does-not-exist.json","input-form":"path","expected-category":"not-found"}`
	runEvalTests(t, []evalTest{
		{"each check passes", cs, facade(nil), Passed, ""},
		{"other wrapper", cs, facade(func(r *FacadeResult) { r.Wrapper = json.RawMessage(`{"catalog":{}}`) }), Failed, "wrapper"},
		{"other body", cs, facade(func(r *FacadeResult) { r.Body = json.RawMessage(`{}`) }), Failed, "body"},
		{"other metadata", cs, facade(func(r *FacadeResult) { r.Metadata = json.RawMessage(`{"title":"T"}`) }), Failed, "metadata"},
		{"other version", cs, facade(func(r *FacadeResult) { r.OSCALVersion = "1.2.2" }), Failed, "OSCAL version"},
		{"other identifier", cs, facade(func(r *FacadeResult) { r.BodyID = "u2" }), Failed, "body identifier"},
		{"error", cs, fakeAdapter{facade: func(Input) (FacadeResult, error) { return FacadeResult{}, oscalerr.NewParseError("x") }}, Failed, "unexpected error"},
		{"error names the path", missing, fakeAdapter{facade: func(in Input) (FacadeResult, error) {
			return FacadeResult{}, oscalerr.NewNotFound(in.Path, nil)
		}}, Passed, ""},
		{"error does not name the path", missing, fakeAdapter{facade: func(in Input) (FacadeResult, error) {
			return FacadeResult{}, oscalerr.NewNotFound("other.json", nil)
		}}, Failed, "does not name the path"},
	})
}

func TestEvaluateNotRunAndSkipped(t *testing.T) {
	// An adapter that would pass each case it gets, if it got one.
	all := fakeAdapter{
		parse:      func(Input) (bool, error) { return false, oscalerr.NewParseError("x") },
		parseTyped: func(string, string) error { return oscalerr.NewParseError("x") },
		parseFile:  func(string) error { return oscalerr.NewParseError("x") },
		roundTrip:  func(Input, string) ([]byte, bool, error) { return []byte(docExpected), true, nil },
		facade:     func(Input) (FacadeResult, error) { return FacadeResult{}, nil },
		buildHash:  func(json.RawMessage) ([]byte, error) { return nil, oscalerr.NewBuilderError("x") },
		yamlParse:  func(Input) error { return oscalerr.NewParseError("x") },
	}
	runEvalTests(t, []evalTest{
		{"method returns ErrNotImplemented", `{"id":"n","operation":"parse","input":"documents/doc.json","expected-category":"parse-error"}`,
			fakeAdapter{}, NotRun, "does not implement"},
		{"wrapped ErrNotImplemented", `{"id":"n","operation":"parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"parse-error"}`,
			fakeAdapter{parseTyped: func(string, string) error { return errors.Join(errors.New("x"), ErrNotImplemented) }}, NotRun, ""},
		{"unknown operation", `{"id":"n","operation":"future-op","input":"documents/doc.json","expected-category":"parse-error"}`, all, NotRun, `operation "future-op"`},
		{"unknown expected field", `{"id":"n","operation":"parse","input":"documents/doc.json","expected-category":"parse-error","expected-future":1}`, all, NotRun, "expected-future"},
		{"expected field of another operation", `{"id":"n","operation":"parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"parse-error","expected-min-failures":1}`,
			all, NotRun, "expected-min-failures"},
		{"input form path for parse", `{"id":"n","operation":"parse","input":"documents/doc.json","input-form":"path","expected-category":"parse-error"}`, all, NotRun, `"path"`},
		{"input form for parse-typed", `{"id":"n","operation":"parse-typed","input":"documents/doc.json","input-form":"bytes","document-type":"catalog","expected-category":"parse-error"}`,
			all, NotRun, `"bytes"`},
		{"unknown input form", `{"id":"n","operation":"round-trip","input":"documents/doc.json","input-form":"stream","document-type":"catalog","expected":"expected/doc.json"}`,
			all, NotRun, `"stream"`},
		{"input form for a builder", `{"id":"n","operation":"build-hash","input-form":"bytes","arguments":{"value":"x"},"expected-category":"builder-error"}`, all, NotRun, `"bytes"`},
		{"permitted input form", `{"id":"n","operation":"round-trip","input":"documents/doc.json","input-form":"path","document-type":"catalog","expected":"expected/doc.json"}`,
			all, Passed, ""},
		{"yaml-parse is run, not skipped", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error"}`, all, Passed, ""},
		{"yaml-parse with no adapter method", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error"}`,
			fakeAdapter{}, NotRun, "does not implement"},
		{"yaml-round-trip with an unknown expected field", `{"id":"y","operation":"yaml-round-trip","expected-future":1}`, all, NotRun, "expected-future"},
		{"case with yaml true is run", `{"id":"y","operation":"parse","input":"documents/doc.json","yaml":true,"expected-category":"parse-error"}`, all, Passed, ""},
		{"case with yaml true and an unknown operation", `{"id":"y","operation":"resolve-import","yaml":true,"expected-future":1}`, all, NotRun, "resolve-import"},
		{"case with yaml false", `{"id":"y","operation":"parse-typed","input":"documents/doc.json","yaml":false,"document-type":"catalog","expected-category":"parse-error"}`, all, Skipped, "without YAML"},
		{"case with yaml false and an unknown operation", `{"id":"y","operation":"resolve-import","yaml":false,"expected-future":1}`, all, Skipped, "without YAML"},
		{"yaml operation that does not exist yet", `{"id":"y","operation":"yaml-future","expected-future":1}`, all, NotRun, "yaml-future"},
	})
}

func TestEvaluateCategoryTree(t *testing.T) {
	corpus := smallCorpus(t)
	cat := func(name string, err error) error { return checkCategory(corpus.Categories, name, err) }

	if err := cat("document-type-mismatch", oscalerr.NewDocumentTypeMismatch("catalog")); err != nil {
		t.Errorf("mismatch for document-type-mismatch: %v", err)
	}
	if err := cat("parse-error", oscalerr.NewDocumentTypeMismatch("catalog")); err == nil {
		t.Error("a document-type mismatch passes for parse-error")
	}
	if err := cat("document-type-mismatch", oscalerr.NewParseError("x")); err == nil {
		t.Error("a parse error passes for document-type-mismatch")
	}
	if err := cat("parse-error", oscalerr.NewNotFound("p", nil)); err == nil {
		t.Error("a not-found error passes for parse-error")
	}
	if err := cat("not-found", oscalerr.NewReadError("p", nil)); err == nil {
		t.Error("a read error passes for not-found")
	}
	if err := cat("parse-error", oscalerr.NewParseError("x")); err != nil {
		t.Errorf("parse error for parse-error: %v", err)
	}
	if err := cat("builder-error", oscalerr.NewBuilderError("x")); err != nil {
		t.Errorf("builder error for builder-error: %v", err)
	}
	if err := cat("no-such-category", oscalerr.NewParseError("x")); err == nil {
		t.Error("an expected category with no map entry passes")
	}
	if err := cat("parse-error", nil); err == nil {
		t.Error("no error passes for parse-error")
	}

	withUnknown := append([]string{"future-category"}, corpus.Categories...)
	if err := checkCategory(withUnknown, "parse-error", oscalerr.NewParseError("x")); err == nil ||
		!strings.Contains(err.Error(), "future-category") {
		t.Errorf("a category name with no map entry: err = %v, want a failure that names it", err)
	}

	// The check runs for each case with expected-category.
	cs := mustCase(t, `{"id":"c","operation":"parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"parse-error"}`)
	notFound := fakeAdapter{parseTyped: func(string, string) error { return oscalerr.NewNotFound("p", nil) }}
	if got := corpus.Evaluate(cs, notFound); got.Status != Failed {
		t.Errorf("status = %v, want failed", got.Status)
	}
	corpus.Categories = withUnknown
	mismatch := fakeAdapter{parseTyped: func(string, string) error { return oscalerr.NewParseError("x") }}
	if got := corpus.Evaluate(cs, mismatch); got.Status != Failed || !strings.Contains(got.Reason, "future-category") {
		t.Errorf("status = %v (%s), want failed with the unknown name", got.Status, got.Reason)
	}
}

func TestNewCategoriesOfTheCorpus(t *testing.T) { // ERR-014, ERR-015, ERR-016
	corpus := loadPinnedCorpus(t)
	newCategories := map[string]error{
		"reference-error":  &oscalerr.Error{Category: oscalerr.ErrReference},
		"integrity-error":  &oscalerr.Error{Category: oscalerr.ErrIntegrity},
		"resolution-error": &oscalerr.Error{Category: oscalerr.ErrResolution},
	}
	for name, err := range newCategories {
		if !slices.Contains(corpus.Categories, name) {
			t.Errorf("the corpus categories list has no %s", name)
		}
		// The check accepts the error for its own category, and for no other category of the full list.
		if got := checkCategory(corpus.Categories, name, err); got != nil {
			t.Errorf("%s: %v", name, got)
		}
		for _, other := range corpus.Categories {
			if other != name && checkCategory(corpus.Categories, other, err) == nil {
				t.Errorf("an error of %s passes for %s", name, other)
			}
		}
	}
	// The full list is accepted for each category that the map knows.
	for _, name := range corpus.Categories {
		if _, ok := categoryByName[name]; !ok {
			t.Errorf("the category %q of the corpus has no entry in the category map", name)
		}
	}
}

func TestEvaluateReportErrorPaths(t *testing.T) {
	report := func(document string, failures []oscalerr.Failure, err error) fakeAdapter {
		return fakeAdapter{parseReport: func(Input) ([]byte, []oscalerr.Failure, error) {
			var doc []byte
			if document != "" {
				doc = []byte(document)
			}
			return doc, failures, err
		}}
	}
	const success = `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`
	runEvalTests(t, []evalTest{
		{"error category with no document", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected-category":"parse-error"}`,
			report("", nil, oscalerr.NewParseError("x")), Passed, ""},
		{"another error category", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected-category":"parse-error"}`,
			report("", nil, oscalerr.NewNotFound("p", nil)), Failed, "parse-error"},
		{"unexpected error", success, report("", nil, errors.New("boom")), Failed, "unexpected error"},
		{"other constraints", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[{"id":"a","location":"$['x']"}]}`,
			report(docExpected, nil, nil), Failed, "constraint failures"},
		{"missing expected file", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected":"expected/missing.json","expected-constraints":[]}`,
			report(docExpected, nil, nil), Failed, "expected/missing.json"},
		{"other canonical form", success, report(`{"catalog":{"uuid":"u2"}}`, nil, nil), Failed, "canonical form of the report differs"},
		{"file error names the path", `{"id":"r","operation":"parse-report-file","input":"documents/doc.json","expected-category":"not-found"}`,
			fakeAdapter{parseReportFile: func(path string) ([]byte, []oscalerr.Failure, error) {
				if !strings.HasSuffix(path, "documents/doc.json") {
					return nil, nil, errors.New("wrong path")
				}
				return nil, nil, oscalerr.NewNotFound(path, nil)
			}}, Passed, ""},
		{"typed report is not JSON", `{"id":"r","operation":"parse-report-typed","input":"documents/doc.json","document-type":"catalog","expected":"expected/typed.json","expected-constraints":[]}`,
			fakeAdapter{parseReportTyped: func(string, string) ([]byte, []oscalerr.Failure, error) {
				return []byte(`{`), nil, nil
			}}, Failed, "report document"},
	})
}

func TestEvaluateReportInputDispatch(t *testing.T) {
	corpus := smallCorpus(t)
	tests := []struct {
		name      string
		operation string
		form      string
		typed     bool
		adapter   fakeAdapter
	}{
		{
			name:      "JSON bytes",
			operation: "parse-report",
			form:      "bytes",
			adapter: fakeAdapter{parseReport: func(in Input) ([]byte, []oscalerr.Failure, error) {
				if in.Form != "bytes" || string(in.Bytes) != docText || in.Text != docText ||
					!strings.HasSuffix(in.Path, "documents/doc.json") {
					return nil, nil, errors.New("wrong input")
				}
				return []byte(docExpected), nil, nil
			}},
		},
		{
			name:      "JSON file",
			operation: "parse-report-file",
			adapter: fakeAdapter{parseReportFile: func(path string) ([]byte, []oscalerr.Failure, error) {
				if !strings.HasSuffix(path, "documents/doc.json") {
					return nil, nil, errors.New("wrong path")
				}
				return []byte(docExpected), nil, nil
			}},
		},
		{
			name:      "typed JSON",
			operation: "parse-report-typed",
			typed:     true,
			adapter: fakeAdapter{parseReportTyped: func(text, documentType string) ([]byte, []oscalerr.Failure, error) {
				if text != docText || documentType != "catalog" {
					return nil, nil, errors.New("wrong input")
				}
				return []byte(docExpected), nil, nil
			}},
		},
		{
			name:      "YAML bytes",
			operation: "yaml-parse-report",
			form:      "bytes",
			adapter: fakeAdapter{yamlParseReport: func(in Input) ([]byte, []oscalerr.Failure, error) {
				if in.Form != "bytes" || string(in.Bytes) != docText || in.Text != docText ||
					!strings.HasSuffix(in.Path, "documents/doc.json") {
					return nil, nil, errors.New("wrong input")
				}
				return []byte(docExpected), nil, nil
			}},
		},
		{
			name:      "YAML file",
			operation: "yaml-parse-report-file",
			adapter: fakeAdapter{yamlParseReportFile: func(path string) ([]byte, []oscalerr.Failure, error) {
				if !strings.HasSuffix(path, "documents/doc.json") {
					return nil, nil, errors.New("wrong path")
				}
				return []byte(docExpected), nil, nil
			}},
		},
		{
			name:      "typed YAML",
			operation: "yaml-parse-report-typed",
			typed:     true,
			adapter: fakeAdapter{yamlParseReportTyped: func(text, documentType string) ([]byte, []oscalerr.Failure, error) {
				if text != docText || documentType != "catalog" {
					return nil, nil, errors.New("wrong input")
				}
				return []byte(docExpected), nil, nil
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extra := ""
			if tt.form != "" {
				extra += `,"input-form":"` + tt.form + `"`
			}
			if tt.typed {
				extra += `,"document-type":"catalog"`
			}
			cs := mustCase(t, `{"id":"r","operation":"`+tt.operation+`","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]`+extra+`}`)
			if got := corpus.Evaluate(cs, tt.adapter); got.Status != Passed {
				t.Fatalf("status = %v (%s), want passed", got.Status, got.Reason)
			}
		})
	}
}

func TestEvaluateReportNotImplemented(t *testing.T) {
	runEvalTests(t, []evalTest{
		{"JSON", `{"id":"r","operation":"parse-report","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			fakeAdapter{}, NotRun, "does not implement"},
		{"JSON file", `{"id":"r","operation":"parse-report-file","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			fakeAdapter{}, NotRun, "does not implement"},
		{"typed JSON", `{"id":"r","operation":"parse-report-typed","input":"documents/doc.json","document-type":"catalog","expected":"expected/typed.json","expected-constraints":[]}`,
			fakeAdapter{}, NotRun, "does not implement"},
		{"YAML", `{"id":"r","operation":"yaml-parse-report","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			fakeAdapter{}, NotRun, "does not implement"},
		{"YAML file", `{"id":"r","operation":"yaml-parse-report-file","input":"documents/doc.json","expected":"expected/doc.json","expected-constraints":[]}`,
			fakeAdapter{}, NotRun, "does not implement"},
		{"typed YAML", `{"id":"r","operation":"yaml-parse-report-typed","input":"documents/doc.json","document-type":"catalog","expected":"expected/typed.json","expected-constraints":[]}`,
			fakeAdapter{}, NotRun, "does not implement"},
	})
}

func TestEvaluateYAMLParseVersionPropertyFailures(t *testing.T) {
	parse := func(err error) fakeAdapter {
		return fakeAdapter{yamlParse: func(Input) error { return err }}
	}
	versioned := func(declared, release string) error {
		e := oscalerr.NewParseError("x")
		e.Version = &oscalerr.VersionProperty{Declared: declared, Release: release}
		return e
	}
	runEvalTests(t, []evalTest{
		{"no version property", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error","expected-version-property":{"declared":"2.0.0","release":"1.2.3"}}`,
			parse(oscalerr.NewParseError("x")), Failed, "carries no version property"},
		{"a version property for null", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error","expected-version-property":null}`,
			parse(versioned("2.0.0", "1.2.3")), Failed, "want none"},
	})
}

func TestEvaluateNewExpectedFieldsAndForms(t *testing.T) {
	runEvalTests(t, []evalTest{
		{"expected-departures of parse-typed", `{"id":"n","operation":"parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"parse-error","expected-departures":[]}`,
			fakeAdapter{}, NotRun, "expected-departures"},
		{"expected-version-property of yaml-parse-typed", `{"id":"n","operation":"yaml-parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"parse-error","expected-version-property":null}`,
			fakeAdapter{}, NotRun, "expected-version-property"},
		{"expected-departures of parse-report", `{"id":"n","operation":"parse-report","input":"documents/doc.json","expected":"expected/doc.json","expected-departures":[]}`,
			fakeAdapter{}, NotRun, "expected-departures"},
		{"path form of parse-report", `{"id":"n","operation":"parse-report","input":"documents/doc.json","input-form":"path","expected":"expected/doc.json"}`,
			fakeAdapter{}, NotRun, `"path"`},
		{"path form of yaml-parse-report", `{"id":"n","operation":"yaml-parse-report","input":"documents/doc.json","input-form":"path","expected":"expected/doc.json"}`,
			fakeAdapter{}, NotRun, `"path"`},
	})
}

// TestEvaluateConstraintDepartures checks both directions of the comparison of the departure of a constraint failure:
// a case that expects the actual departure passes, and an actual departure that the case does not expect fails
// [PRS-029].
func TestEvaluateConstraintDepartures(t *testing.T) {
	actual := []oscalerr.Failure{{Location: "$['x']", Message: "m", ConstraintID: "a", Departure: "D-001"}}
	cases := []struct {
		name    string
		want    []ExpectedConstraint
		wantErr bool
	}{
		{
			name: "the expected departure matches",
			want: []ExpectedConstraint{{ID: "a", Location: "$['x']", Departure: "D-001"}},
		},
		{
			name:    "the case does not expect the departure",
			want:    []ExpectedConstraint{{ID: "a", Location: "$['x']"}},
			wantErr: true,
		},
		{
			name:    "the expected departure differs",
			want:    []ExpectedConstraint{{ID: "a", Location: "$['x']", Departure: "D-002"}},
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := sameConstraints(c.want, actual)
			if (err != nil) != c.wantErr {
				t.Fatalf("sameConstraints error = %v, wantErr %v", err, c.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "departure") {
				t.Errorf("the error %q does not name the departure", err)
			}
		})
	}
}
