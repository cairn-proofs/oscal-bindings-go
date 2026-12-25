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
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// yamlSerialized is the YAML that the fake adapter gives as the YAML serialization.
const yamlSerialized = "catalog:\n  uuid: u1\n"

func TestEvaluateYAMLRoundTrip(t *testing.T) {
	const cs = `{"id":"y","operation":"yaml-round-trip","input":"documents/doc.json","expected":"expected/doc.json"}`
	// roundTrip gives the JSON of the first call, and then the JSON of each later call.
	roundTrip := func(first, second string, err error, seen *[]Input) fakeAdapter {
		calls := 0
		return fakeAdapter{yamlRoundTrip: func(in Input) ([]byte, []byte, error) {
			calls++
			if seen != nil {
				*seen = append(*seen, in)
			}
			if calls == 1 {
				return []byte(first), []byte(yamlSerialized), err
			}
			return []byte(second), []byte(yamlSerialized), err
		}}
	}
	runEvalTests(t, []evalTest{
		{"both parses give the expected form", cs, roundTrip(docExpected, ` { "catalog" : { "uuid" : "u1" } } `, nil, nil), Passed, ""},
		{"first parse gives another form", cs, roundTrip(`{"catalog":{"uuid":"u2"}}`, docExpected, nil, nil), Failed, "differs"},
		{"second parse gives another form", cs, roundTrip(docExpected, `{"catalog":{"uuid":"u2"}}`, nil, nil), Failed, "second parse"},
		{"error of the first parse", cs, roundTrip(docExpected, docExpected, oscalerr.NewParseError("x"), nil), Failed, "unexpected error"},
		{"not implemented", cs, fakeAdapter{}, NotRun, "does not implement"},
	})

	t.Run("each form gives its input to both parses", func(t *testing.T) {
		corpus := smallCorpus(t)
		tests := []struct {
			name  string
			form  string
			check func(t *testing.T, first, second Input)
		}{
			{"no form", "", func(t *testing.T, first, second Input) {
				t.Helper()
				if first.Form != "" || first.Text != docText {
					t.Errorf("first input = %+v", first)
				}
				if second.Form != "" || second.Text != yamlSerialized || string(second.Bytes) != yamlSerialized {
					t.Errorf("second input = %+v, want the serialized YAML as text", second)
				}
			}},
			{"bytes", "bytes", func(t *testing.T, first, second Input) {
				t.Helper()
				if first.Form != "bytes" || string(first.Bytes) != docText {
					t.Errorf("first input = %+v", first)
				}
				if second.Form != "bytes" || string(second.Bytes) != yamlSerialized {
					t.Errorf("second input = %+v, want the serialized YAML as bytes", second)
				}
			}},
			{"path", "path", func(t *testing.T, first, second Input) {
				t.Helper()
				if first.Form != "path" || !strings.HasSuffix(first.Path, "doc.json") {
					t.Errorf("first input = %+v", first)
				}
				if second.Form != "path" || second.Path == "" || second.Path == first.Path {
					t.Errorf("second input = %+v, want a path of its own", second)
				}
			}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var seen []Input
				var secondContent string
				calls := 0
				adapter := fakeAdapter{yamlRoundTrip: func(in Input) ([]byte, []byte, error) {
					calls++
					seen = append(seen, in)
					if calls == 2 && in.Form == "path" {
						data, err := os.ReadFile(in.Path)
						if err != nil {
							return nil, nil, err
						}
						secondContent = string(data)
					}
					return []byte(docExpected), []byte(yamlSerialized), nil
				}}
				form := ""
				if tt.form != "" {
					form = `,"input-form":"` + tt.form + `"`
				}
				got := corpus.Evaluate(mustCase(t, `{"id":"y","operation":"yaml-round-trip","input":"documents/doc.json","expected":"expected/doc.json"`+form+`}`), adapter)
				if got.Status != Passed {
					t.Fatalf("status = %v (%s)", got.Status, got.Reason)
				}
				if len(seen) != 2 {
					t.Fatalf("the adapter got %d calls, want 2", len(seen))
				}
				tt.check(t, seen[0], seen[1])
				if tt.form == "path" {
					if secondContent != yamlSerialized {
						t.Errorf("the file of the second parse holds %q, want the serialized YAML", secondContent)
					}
					if _, err := os.Stat(seen[1].Path); !errors.Is(err, os.ErrNotExist) {
						t.Errorf("the file of the second parse still exists: %v", err)
					}
				}
			})
		}
	})
}

func TestEvaluateYAMLRoundTripAbsentKeys(t *testing.T) {
	const cs = `{"id":"y","operation":"yaml-round-trip","input":"documents/doc.json","expected":"expected/doc.json","expected-absent-keys":["remarks","props"]}`
	withYAML := func(serialized string) fakeAdapter {
		return fakeAdapter{yamlRoundTrip: func(Input) ([]byte, []byte, error) {
			return []byte(docExpected), []byte(serialized), nil
		}}
	}
	runEvalTests(t, []evalTest{
		{"no listed key", cs, withYAML("catalog:\n  uuid: u1\n  title: remarks\n"), Passed, ""},
		{"a listed key at the root", cs, withYAML("remarks: x\n"), Failed, `"remarks"`},
		{"a listed key at depth", cs, withYAML("catalog:\n  metadata:\n    props:\n      - name: a\n"), Failed, `"props"`},
		{"a listed key in a sequence item", cs, withYAML("catalog:\n  groups:\n    - id: a\n      remarks: x\n"), Failed, `"remarks"`},
		{"a listed key as a quoted key", cs, withYAML("\"remarks\": x\n"), Failed, `"remarks"`},
		{"an empty list", `{"id":"y","operation":"yaml-round-trip","input":"documents/doc.json","expected":"expected/doc.json","expected-absent-keys":[]}`,
			withYAML("remarks: x\n"), Passed, ""},
		{"serialized YAML that does not read", cs, withYAML("a: [b\n"), Failed, "read the serialized YAML"},
	})
}

func TestEvaluateYAMLParse(t *testing.T) {
	const cs = `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error"}`
	parse := func(err error) fakeAdapter {
		return fakeAdapter{yamlParse: func(in Input) error {
			if in.Text != docText {
				return errors.New("the adapter got a wrong input")
			}
			return err
		}}
	}
	entries := func(n int) error {
		fs := make([]oscalerr.Failure, n)
		for i := range fs {
			fs[i] = oscalerr.Failure{Location: "$['x']", Message: "bad"}
		}
		return oscalerr.NewValidationError(fs)
	}
	versioned := func(declared, release string) error {
		e := oscalerr.NewParseError("x")
		e.Version = &oscalerr.VersionProperty{Declared: declared, Release: release}
		return e
	}
	runEvalTests(t, []evalTest{
		{"the expected category", cs, parse(oscalerr.NewParseError("x")), Passed, ""},
		{"no error", cs, parse(nil), Failed, "parse-error"},
		{"another category", cs, parse(oscalerr.NewNotFound("p", nil)), Failed, ""},
		{"no version property", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error","expected-version-property":null}`,
			parse(oscalerr.NewParseError("x")), Passed, ""},
		{"the version property", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error","expected-version-property":{"declared":"2.0.0","release":"1.2.3"}}`,
			parse(versioned("2.0.0", "1.2.3")), Passed, ""},
		{"another version property", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error","expected-version-property":{"declared":"2.0.0","release":"1.2.3"}}`,
			parse(versioned("1.2.2", "1.2.3")), Failed, "version property"},
		{"no error", cs, parse(nil), Failed, "parse-error"},
		{"another category", cs, parse(oscalerr.NewNotFound("p", nil)), Failed, ""},
		{"enough entries", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","input-form":"bytes","expected-category":"parse-error","expected-min-failures":2}`,
			fakeAdapter{yamlParse: func(in Input) error {
				if in.Form != "bytes" || string(in.Bytes) != docText {
					return errors.New("the adapter got a wrong input")
				}
				return entries(2)
			}}, Passed, ""},
		{"too few entries", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error","expected-min-failures":2}`,
			parse(entries(1)), Failed, "at least 2"},
		{"entries counted for an error with no entry", `{"id":"y","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error","expected-min-failures":1}`,
			parse(oscalerr.NewParseError("x")), Failed, "at least 1"},
		{"not implemented", cs, fakeAdapter{}, NotRun, "does not implement"},
	})
}

func TestEvaluateYAMLParseFile(t *testing.T) {
	const cs = `{"id":"y","operation":"yaml-parse-file","input":"documents/missing.yaml","expected-category":"not-found"}`
	runEvalTests(t, []evalTest{
		{"the expected category", cs, fakeAdapter{yamlParseFile: func(path string) error {
			return oscalerr.NewNotFound(path, nil)
		}}, Passed, ""},
		{"error does not name the path", cs, fakeAdapter{yamlParseFile: func(string) error {
			return oscalerr.NewNotFound("other.yaml", nil)
		}}, Failed, "does not name the path"},
		{"another category", cs, fakeAdapter{yamlParseFile: func(path string) error {
			return oscalerr.NewReadError(path, nil)
		}}, Failed, ""},
		{"not implemented", cs, fakeAdapter{}, NotRun, "does not implement"},
	})
}

func TestEvaluateYAMLParseTyped(t *testing.T) {
	const cs = `{"id":"y","operation":"yaml-parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"document-type-mismatch"}`
	runEvalTests(t, []evalTest{
		{"the expected category", cs, fakeAdapter{yamlParseTyped: func(text, dt string) error {
			if text != docText || dt != "catalog" {
				return errors.New("the adapter got a wrong input")
			}
			return oscalerr.NewDocumentTypeMismatch("catalog")
		}}, Passed, ""},
		{"no error", cs, fakeAdapter{yamlParseTyped: func(string, string) error { return nil }}, Failed, "document-type-mismatch"},
		{"not implemented", cs, fakeAdapter{}, NotRun, "does not implement"},
	})
}
