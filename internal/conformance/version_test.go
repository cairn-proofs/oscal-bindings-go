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
	"strings"
	"testing"
	"testing/fstest"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// TestCaseVersionProperty checks that a case reads expected-version-property: an absent field gives nil, null gives
// Null, and an object gives the two strings.
func TestCaseVersionProperty(t *testing.T) {
	const head = `{"id":"v","operation":"parse","input":"a","expected-category":"parse-error"`
	cases := []struct {
		name string
		json string
		want *VersionExpectation
	}{
		{"absent", head + `}`, nil},
		{"null", head + `,"expected-version-property":null}`, &VersionExpectation{Null: true}},
		{"an object", head + `,"expected-version-property":{"declared":"2.0.0","release":"1.2.3"}}`,
			&VersionExpectation{Declared: "2.0.0", Release: "1.2.3"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := mustCase(t, c.json).VersionProperty
			if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
				t.Errorf("VersionProperty = %+v, want %+v", got, c.want)
			}
		})
	}
	withField := mustCase(t, head+`,"expected-version-property":null}`)
	if len(withField.ExpectedFields) != 2 || withField.ExpectedFields[1] != "expected-version-property" {
		t.Errorf("ExpectedFields = %v, want the field in the list", withField.ExpectedFields)
	}
}

// TestCaseBadVersionProperty checks that a bad expected-version-property is an error that names the case, and that
// ReadCases passes the error on.
func TestCaseBadVersionProperty(t *testing.T) {
	const head = `{"id":"bad-case","operation":"parse","input":"a","expected-category":"parse-error"`
	for name, value := range map[string]string{
		"a string":                 `"2.0.0"`,
		"a number":                 `2`,
		"an array":                 `[]`,
		"an empty object":          `{}`,
		"a missing release":        `{"declared":"2.0.0"}`,
		"a missing declared":       `{"release":"1.2.3"}`,
		"a null release":           `{"declared":"2.0.0","release":null}`,
		"a declared that is a num": `{"declared":2,"release":"1.2.3"}`,
	} {
		t.Run(name, func(t *testing.T) {
			var c Case
			err := json.Unmarshal([]byte(head+`,"expected-version-property":`+value+`}`), &c)
			if err == nil || !strings.Contains(err.Error(), "case bad-case: invalid expected-version-property") {
				t.Fatalf("err = %v, want the invalid expected-version-property of case bad-case", err)
			}
			archive := fstest.MapFS{
				"corpus/" + specpin.Release() + "/cases.json": {
					Data: []byte(`{"categories":[],"cases":[` + head + `,"expected-version-property":` + value + `}]}`),
				},
			}
			if _, err := ReadCases(archive); err == nil || !strings.Contains(err.Error(), "case bad-case: invalid expected-version-property") {
				t.Errorf("ReadCases err = %v, want the invalid expected-version-property of case bad-case", err)
			}
		})
	}
}

// TestEvaluateParseVersionProperty checks the run of a parse case with expected-version-property.
func TestEvaluateParseVersionProperty(t *testing.T) {
	const base = `"id":"p","operation":"parse","input":"documents/doc.json","expected-category":"parse-error"`
	const expectObject = `{` + base + `,"expected-version-property":{"declared":"2.0.0","release":"1.2.3"}}`
	const expectNull = `{` + base + `,"expected-version-property":null}`
	parseErr := func(err error) fakeAdapter {
		return fakeAdapter{parse: func(Input) (bool, error) { return false, err }}
	}
	withVersion := func(declared, release string) error {
		e := oscalerr.NewParseError("x")
		e.Version = &oscalerr.VersionProperty{Declared: declared, Release: release}
		return e
	}
	runEvalTests(t, []evalTest{
		{"the expected property", expectObject, parseErr(withVersion("2.0.0", "1.2.3")), Passed, ""},
		{"no property, and one is expected", expectObject, parseErr(oscalerr.NewParseError("x")), Failed,
			"carries no version property, want declared"},
		{"another declared version", expectObject, parseErr(withVersion("3.0.0", "1.2.3")), Failed,
			`declared "3.0.0" and release "1.2.3", want declared "2.0.0"`},
		{"another release", expectObject, parseErr(withVersion("2.0.0", "1.2.4")), Failed, `release "1.2.4"`},
		{"an error that is not an *Error", expectObject, parseErr(plainError("x")), Failed, "errors.Is"},
		{"null and no property", expectNull, parseErr(oscalerr.NewParseError("x")), Passed, ""},
		{"null and a property", expectNull, parseErr(withVersion("2.0.0", "1.2.3")), Failed, "want none"},
		{"no field checks nothing", `{` + base + `}`, parseErr(withVersion("2.0.0", "1.2.3")), Passed, ""},
	})
}

// plainError is an error that is not an *oscalerr.Error.
type plainError string

func (e plainError) Error() string { return string(e) }
