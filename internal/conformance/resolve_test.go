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
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

func TestResolveCaseFields(t *testing.T) {
	withNull := mustCase(t, `{"id":"r","operation":"resolve-import","input":"documents/doc.json",
		"reference":"$['x']","base-uri":null,"expected-base-uri":null,"expected-requests":[],
		"resolver":{"https://example.org/a":{"input":"documents/doc.json","retrieval-uri":"https://example.org/b"}}}`)
	if !withNull.HasExpectedBaseURI || withNull.ExpectedBaseURI != nil {
		t.Errorf("expected-base-uri null = %v, %v, want present and nil", withNull.HasExpectedBaseURI, withNull.ExpectedBaseURI)
	}
	if withNull.BaseURI != nil {
		t.Errorf("base-uri null = %v, want nil", *withNull.BaseURI)
	}
	if withNull.ExpectedRequests == nil || len(withNull.ExpectedRequests) != 0 {
		t.Errorf("expected-requests [] = %#v, want a non-nil empty slice", withNull.ExpectedRequests)
	}
	if entry := withNull.Resolver["https://example.org/a"]; entry.Input != "documents/doc.json" ||
		entry.RetrievalURI != "https://example.org/b" {
		t.Errorf("resolver entry = %+v", entry)
	}

	absent := mustCase(t, `{"id":"r","operation":"resolve-import","input":"documents/doc.json"}`)
	if absent.HasExpectedBaseURI || absent.ExpectedBaseURI != nil {
		t.Errorf("an absent expected-base-uri gives %v, %v", absent.HasExpectedBaseURI, absent.ExpectedBaseURI)
	}
	if absent.ExpectedRequests != nil {
		t.Errorf("an absent expected-requests gives %#v, want nil", absent.ExpectedRequests)
	}
}

func TestEvaluateResolveImportRequests(t *testing.T) {
	corpus := smallCorpus(t)
	cs := mustCase(t, `{"id":"r","operation":"resolve-import","input":"documents/doc.json",
		"reference":"$['x']","expected-category":"reference-error",
		"expected-requests":["https://example.org/a"],
		"resolver":{"https://example.org/b":{"category":"not-found"}}}`)
	adapter := fakeAdapter{resolveImport: func(text, reference string, baseURI *string, resolve Resolve) ([]byte, *string, error) {
		if text != docText || reference != "$['x']" || baseURI != nil {
			return nil, nil, errors.New("the adapter got wrong arguments")
		}
		_, _, _ = resolve("https://example.org/b")
		return nil, nil, oscalerr.NewReferenceError("x")
	}}
	got := corpus.Evaluate(cs, adapter)
	if got.Status != Failed || !strings.Contains(got.Reason, "requests") {
		t.Fatalf("result = %v (%s), want a failure that names the requests", got.Status, got.Reason)
	}
}

func TestEvaluateResolveBaseURI(t *testing.T) {
	adapter := func(base *string) fakeAdapter {
		return fakeAdapter{resolveImport: func(string, string, *string, Resolve) ([]byte, *string, error) {
			return []byte(docExpected), base, nil
		}}
	}
	baseCase := `{"id":"r","operation":"resolve-import","input":"documents/doc.json","reference":"$['x']",
		"expected":"expected/doc.json"`
	t.Run("the base URI differs", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, baseCase+`,"expected-base-uri":"https://example.org/a"}`)
		got := corpus.Evaluate(cs, adapter(new("https://example.org/b")))
		if got.Status != Failed || !strings.Contains(got.Reason, "base URI") {
			t.Fatalf("result = %v (%s), want a failure that names the base URI", got.Status, got.Reason)
		}
	})
	t.Run("null is no base URI", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, baseCase+`,"expected-base-uri":null}`)
		if got := corpus.Evaluate(cs, adapter(nil)); got.Status != Passed {
			t.Fatalf("result = %v (%s)", got.Status, got.Reason)
		}
	})
	t.Run("an absent expected-base-uri", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, baseCase+`}`)
		got := corpus.Evaluate(cs, adapter(nil))
		if got.Status != Failed || !strings.Contains(got.Reason, "no expected-base-uri") {
			t.Fatalf("result = %v (%s)", got.Status, got.Reason)
		}
	})
}

func TestEvaluateResolverTable(t *testing.T) {
	cases := []struct {
		name     string
		category string
		uri      string
	}{
		{"not-found", "not-found", "https://example.org/missing"},
		{"read-error", "read-error", "https://example.org/unreadable"},
		{"a URI that is not in the table", "not-found", "https://example.org/unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			corpus := smallCorpus(t)
			cs := mustCase(t, `{"id":"r","operation":"resolve-import","input":"documents/doc.json",
				"reference":"$['x']","expected-category":"`+c.category+`",
				"expected-requests":["`+c.uri+`"],
				"resolver":{
					"https://example.org/missing":{"category":"not-found"},
					"https://example.org/unreadable":{"category":"read-error"},
					"https://example.org/input":{"input":"documents/doc.json"}
				}}`)
			adapter := fakeAdapter{resolveImport: func(_ string, _ string, _ *string, resolve Resolve) ([]byte, *string, error) {
				data, retrievalURI, err := resolve(c.uri)
				if c.uri == "https://example.org/input" && (string(data) != docText || retrievalURI != c.uri) {
					t.Errorf("input entry gave %q and %q", data, retrievalURI)
				}
				return nil, nil, err
			}}
			if got := corpus.Evaluate(cs, adapter); got.Status != Passed {
				t.Fatalf("result = %v (%s)", got.Status, got.Reason)
			}
		})
	}
	t.Run("an input entry", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, `{"id":"r","operation":"resolve-import","input":"documents/doc.json",
			"reference":"$['x']","expected":"expected/doc.json","expected-base-uri":null,
			"expected-requests":["https://example.org/input"],
			"resolver":{"https://example.org/input":{"input":"documents/doc.json"}}}`)
		adapter := fakeAdapter{resolveImport: func(_ string, _ string, _ *string, resolve Resolve) ([]byte, *string, error) {
			data, _, err := resolve("https://example.org/input")
			return data, nil, err
		}}
		if got := corpus.Evaluate(cs, adapter); got.Status != Passed {
			t.Fatalf("result = %v (%s)", got.Status, got.Reason)
		}
	})
	t.Run("another category", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, `{"id":"r","operation":"resolve-import","input":"documents/doc.json",
			"reference":"$['x']","expected-category":"read-error",
			"resolver":{"https://example.org/a":{"category":"future-error"}}}`)
		adapter := fakeAdapter{resolveImport: func(_ string, _ string, _ *string, resolve Resolve) ([]byte, *string, error) {
			return nil, nil, nil
		}}
		got := corpus.Evaluate(cs, adapter)
		if got.Status != Failed || !strings.Contains(got.Reason, "future-error") {
			t.Fatalf("result = %v (%s)", got.Status, got.Reason)
		}
	})
}

func TestEvaluateResolveProfileChecks(t *testing.T) {
	const expectedRequest = "https://example.org/a"
	adapter := func(result []byte, err error, resolved string) fakeAdapter {
		return fakeAdapter{resolveProfile: func(text string, baseURI *string, resolve Resolve, timestamp string) ([]byte, error) {
			if text != docText || timestamp != "2026-01-02T00:00:00Z" {
				return nil, errors.New("the adapter got wrong arguments")
			}
			if resolved != "" {
				_, _, _ = resolve(resolved)
			}
			return result, err
		}}
	}
	baseCase := `{"id":"r","operation":"resolve-profile","input":"documents/doc.json","timestamp":"2026-01-02T00:00:00Z"`

	t.Run("the category differs", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, baseCase+`,"expected-category":"resolution-error"}`)
		got := corpus.Evaluate(cs, adapter(nil, oscalerr.NewParseError("x"), ""))
		if got.Status != Failed || !strings.Contains(got.Reason, "parse-error") {
			t.Fatalf("result = %v (%s), want a category failure", got.Status, got.Reason)
		}
	})
	t.Run("the catalog differs", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, baseCase+`,"expected":"expected/catalog.json"}`)
		got := corpus.Evaluate(cs, adapter([]byte(`{"catalog":{"uuid":"u2"}}`), nil, ""))
		if got.Status != Failed || !strings.Contains(got.Reason, "canonical form") {
			t.Fatalf("result = %v (%s), want a catalog failure", got.Status, got.Reason)
		}
	})
	t.Run("the requests differ", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, baseCase+`,"expected":"expected/catalog.json","expected-requests":["`+expectedRequest+`"],`+
			`"resolver":{"https://example.org/b":{"category":"read-error"}}}`)
		got := corpus.Evaluate(cs, adapter([]byte(docExpected), nil, "https://example.org/b"))
		if got.Status != Failed || !strings.Contains(got.Reason, "requests") {
			t.Fatalf("result = %v (%s), want a request failure", got.Status, got.Reason)
		}
	})
}

func TestEvaluateResolveLink(t *testing.T) {
	corpus := smallCorpus(t)
	cs := mustCase(t, `{"id":"r","operation":"resolve-link","input":"documents/doc.json",
		"reference":"$['catalog']['controls'][0]['links'][0]",
		"expected-element":{"uuid":"u","title":"T"}}`)
	adapter := fakeAdapter{resolveLink: func(text, reference string) ([]byte, error) {
		if text != docText || reference != "$['catalog']['controls'][0]['links'][0]" {
			return nil, errors.New("wrong arguments")
		}
		return []byte(`{"title":"T","uuid":"u"}`), nil
	}}
	if got := corpus.Evaluate(cs, adapter); got.Status != Passed {
		t.Fatalf("result = %v (%s)", got.Status, got.Reason)
	}
}

func TestEvaluateCheckRemoteConstraints(t *testing.T) {
	const uri = "https://example.org/a"
	t.Run("a pass", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, `{"id":"r","operation":"check-remote-constraints","input":"documents/doc.json",
			"strict":true,"expected-constraints":[{"id":"c","location":"$['x']"}],
			"expected-requests":["`+uri+`"],
			"resolver":{"https://example.org/a":{"input":"documents/doc.json"}}}`)
		adapter := fakeAdapter{checkRemoteConstraints: func(text string, baseURI *string, resolve Resolve, strict bool) ([]oscalerr.Failure, error) {
			if text != docText || baseURI != nil || !strict {
				return nil, errors.New("the adapter got wrong arguments")
			}
			data, _, err := resolve(uri)
			if err != nil || string(data) != docText {
				return nil, errors.New("the resolver got the wrong input")
			}
			return []oscalerr.Failure{{Location: "$['x']", ConstraintID: "c"}}, nil
		}}
		if got := corpus.Evaluate(cs, adapter); got.Status != Passed {
			t.Fatalf("result = %v (%s)", got.Status, got.Reason)
		}
	})
	t.Run("the constraints differ", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, `{"id":"r","operation":"check-remote-constraints","input":"documents/doc.json",
			"expected-constraints":[{"id":"c","location":"$['x']"}]}`)
		adapter := fakeAdapter{checkRemoteConstraints: func(string, *string, Resolve, bool) ([]oscalerr.Failure, error) {
			return []oscalerr.Failure{{Location: "$['y']", ConstraintID: "c"}}, nil
		}}
		got := corpus.Evaluate(cs, adapter)
		if got.Status != Failed || !strings.Contains(got.Reason, "constraint failures") {
			t.Fatalf("result = %v (%s), want a constraint failure", got.Status, got.Reason)
		}
	})
	t.Run("the category differs", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, `{"id":"r","operation":"check-remote-constraints","input":"documents/doc.json",
			"expected-category":"read-error"}`)
		adapter := fakeAdapter{checkRemoteConstraints: func(string, *string, Resolve, bool) ([]oscalerr.Failure, error) {
			return nil, oscalerr.NewParseError("x")
		}}
		got := corpus.Evaluate(cs, adapter)
		if got.Status != Failed || !strings.Contains(got.Reason, "parse-error") {
			t.Fatalf("result = %v (%s), want a category failure", got.Status, got.Reason)
		}
	})
	t.Run("the requests differ", func(t *testing.T) {
		corpus := smallCorpus(t)
		cs := mustCase(t, `{"id":"r","operation":"check-remote-constraints","input":"documents/doc.json",
			"expected-constraints":[],"expected-requests":["`+uri+`"],
			"resolver":{"https://example.org/b":{"category":"read-error"}}}`)
		adapter := fakeAdapter{checkRemoteConstraints: func(_ string, _ *string, resolve Resolve, _ bool) ([]oscalerr.Failure, error) {
			_, _, _ = resolve("https://example.org/b")
			return nil, nil
		}}
		got := corpus.Evaluate(cs, adapter)
		if got.Status != Failed || !strings.Contains(got.Reason, "requests") {
			t.Fatalf("result = %v (%s), want a request failure", got.Status, got.Reason)
		}
	})
}
