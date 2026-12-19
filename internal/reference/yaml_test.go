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

package reference

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// fakeYAML is a conversion for the tests: the text "catalog:" converts to an empty catalog, and each other text is a
// fault of the YAML reader.
func fakeYAML(data []byte) ([]byte, error) {
	if string(data) == "catalog:" {
		return []byte(`{"catalog":{}}`), nil
	}
	return nil, oscalerr.NewParseError("fake YAML fault")
}

// withYAML sets the conversion of YAML targets for the test, and restores the previous conversion when the test ends.
func withYAML(t *testing.T, convert func([]byte) ([]byte, error)) {
	t.Helper()
	previous := yamlToJSON
	SetYAML(convert)
	t.Cleanup(func() { SetYAML(previous) })
}

func TestCandidatesWithYAML(t *testing.T) {
	withYAML(t, fakeYAML)
	hrefs := func(cs []candidate) []string {
		var out []string
		for _, c := range cs {
			out = append(out, c.href+c.base64)
		}
		return out
	}
	t.Run("REF-006.01 the JSON rlink comes before the YAML rlink", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[
			{"href":"xml","media-type":"application/oscal.catalog+xml"},
			{"href":"json","media-type":"application/oscal.catalog+json"},
			{"href":"yaml","media-type":"application/oscal.catalog+yaml"}]}`)
		if got := hrefs(candidates(resource)); !slices.Equal(got, []string{"json", "yaml"}) {
			t.Errorf("candidates = %v, want json then yaml", got)
		}
	})
	t.Run("REF-006.05 a YAML rlink before a JSON rlink is read after it", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[
			{"href":"yaml","media-type":"application/yaml"},
			{"href":"json","media-type":"application/json"}]}`)
		first, ok := firstCandidate(resource)
		if !ok || first.href != "json" {
			t.Fatalf("first candidate = %+v, %v", first, ok)
		}
	})
	t.Run("a YAML rlink comes before the base64 object", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[{"href":"yaml","media-type":"application/yaml"}],
			"base64":{"value":"QQ=="}}`)
		if got := hrefs(candidates(resource)); !slices.Equal(got, []string{"yaml", "QQ=="}) {
			t.Errorf("candidates = %v, want the YAML rlink then base64", got)
		}
	})
	t.Run("YAML rlinks keep their document order", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[
			{"href":"y1","media-type":"application/yaml"},
			{"href":"j","media-type":"application/json"},
			{"href":"y2","media-type":"application/x+yaml"}]}`)
		if got := hrefs(candidates(resource)); !slices.Equal(got, []string{"j", "y1", "y2"}) {
			t.Errorf("candidates = %v, want j, y1, y2", got)
		}
	})
	t.Run("a YAML base64 object is a candidate", func(t *testing.T) {
		resource := objectOf(t, `{"base64":{"media-type":"application/yaml","value":"QQ=="}}`)
		first, ok := firstCandidate(resource)
		if !ok || first.kind != base64Candidate {
			t.Fatalf("first candidate = %+v, %v", first, ok)
		}
	})
	t.Run("an XML base64 object is no candidate", func(t *testing.T) {
		resource := objectOf(t, `{"base64":{"media-type":"application/xml","value":"QQ=="}}`)
		if _, ok := firstCandidate(resource); ok {
			t.Fatal("an XML base64 object is a candidate")
		}
	})
}

func TestParseTargetWithYAML(t *testing.T) {
	parse := func(data []byte) (jsontree.Value, error) { return jsontree.Parse(data) }
	t.Run("REF-009.02 a YAML target is converted and parsed", func(t *testing.T) {
		withYAML(t, fakeYAML)
		tree, err := parseTarget([]byte("catalog:"), parse, "https://example.org/target")
		if err != nil || rootKey(tree) != "catalog" {
			t.Fatalf("parseTarget(YAML) = %v, %v", tree, err)
		}
	})
	t.Run("a JSON target is not converted", func(t *testing.T) {
		withYAML(t, func([]byte) ([]byte, error) {
			t.Error("the conversion ran for a JSON target")
			return nil, nil
		})
		if _, err := parseTarget([]byte(" \n{}"), parse, "https://example.org/target"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("ROP-012.03 a fault of the YAML reader is returned unchanged", func(t *testing.T) {
		withYAML(t, fakeYAML)
		called := false
		_, err := parseTarget([]byte("a: 1\n---\nb: 2\n"), func([]byte) (jsontree.Value, error) {
			called = true
			return nil, nil
		}, "https://example.org/target")
		var oe *oscalerr.Error
		if !errors.As(err, &oe) || oe.Category != oscalerr.ErrParse || len(oe.Entries) != 0 || called {
			t.Fatalf("parseTarget = %v, parse called %v, want a parse error with no entry", err, called)
		}
		if !strings.Contains(err.Error(), "fake YAML fault") {
			t.Errorf("error %q is not the error of the conversion", err)
		}
	})
	t.Run("SetYAML(nil) turns the YAML targets off", func(t *testing.T) {
		withYAML(t, fakeYAML)
		SetYAML(nil)
		_, err := parseTarget([]byte("catalog:"), parse, "https://example.org/target")
		if !errors.Is(err, oscalerr.ErrParse) {
			t.Fatalf("parseTarget = %v, want a parse error", err)
		}
	})
}

func TestImportWithYAML(t *testing.T) {
	withYAML(t, fakeYAML)
	t.Run("a YAML target of an import", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"https://example.org/c.yaml"}]}}`
		var requests []string
		target, err := importTest(t, document, "$['profile']['imports'][0]['href']", "",
			map[string]fetchReply{"https://example.org/c.yaml": {data: "catalog:"}}, &requests)
		if err != nil || rootKey(target.Tree) != "catalog" {
			t.Fatalf("Import = %v, %v", target, err)
		}
	})
	t.Run("ROP-012.02 a YAML rlink before a base64 object", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"#r1"}],"back-matter":{"resources":[
			{"uuid":"r1","rlinks":[{"href":"https://example.org/c.yaml","media-type":"application/oscal.catalog+yaml"}],
			 "base64":{"value":"e30="}}]}}}`
		var requests []string
		target, err := importTest(t, document, "$['profile']['imports'][0]['href']", "",
			map[string]fetchReply{"https://example.org/c.yaml": {data: "catalog:"}}, &requests)
		if err != nil || rootKey(target.Tree) != "catalog" {
			t.Fatalf("Import = %v, %v", target, err)
		}
		if !slices.Equal(requests, []string{"https://example.org/c.yaml"}) {
			t.Errorf("requests = %v, want the href of the YAML rlink", requests)
		}
	})
}

func TestWithoutYAML(t *testing.T) {
	withYAML(t, nil)
	t.Run("ROP-012.04 a YAML target names the package to import", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"https://example.org/c.yaml"}]}}`
		var requests []string
		_, err := importTest(t, document, "$['profile']['imports'][0]['href']", "",
			map[string]fetchReply{"https://example.org/c.yaml": {data: "catalog:"}}, &requests)
		var oe *oscalerr.Error
		if !errors.As(err, &oe) || oe.Category != oscalerr.ErrParse {
			t.Fatalf("Import = %v, want a parse error", err)
		}
		if !strings.Contains(err.Error(), "oscal/v1/yaml") {
			t.Errorf("message %q does not name oscal/v1/yaml", err)
		}
	})
	t.Run("ROP-012.05 only a YAML rlink gives a reference error and no call", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"#r1"}],"back-matter":{"resources":[
			{"uuid":"r1","rlinks":[{"href":"https://example.org/c.yaml","media-type":"application/oscal.catalog+yaml"}]}]}}}`
		var requests []string
		_, err := importTest(t, document, "$['profile']['imports'][0]['href']", "", nil, &requests)
		if !errors.Is(err, oscalerr.ErrReference) {
			t.Fatalf("Import = %v, want the reference category", err)
		}
		if len(requests) != 0 {
			t.Errorf("requests = %v, want none", requests)
		}
	})
	t.Run("a YAML base64 object is no candidate", func(t *testing.T) {
		resource := objectOf(t, `{"base64":{"media-type":"application/yaml","value":"QQ=="}}`)
		if _, ok := firstCandidate(resource); ok {
			t.Fatal("a YAML base64 object is a candidate")
		}
	})
}
