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
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

type fetchReply struct {
	data      string
	retrieval string
	err       error
}

func recordingFetch(replies map[string]fetchReply, requests *[]string) Fetch {
	return func(uri string) ([]byte, string, error) {
		*requests = append(*requests, uri)
		reply, ok := replies[uri]
		if !ok {
			return nil, "", oscalerr.NewNotFound(uri, nil)
		}
		if reply.retrieval == "" {
			reply.retrieval = uri
		}
		return []byte(reply.data), reply.retrieval, reply.err
	}
}

func parseTestTarget(data []byte) (jsontree.Value, error) {
	return jsontree.Parse(data)
}

func importTest(t *testing.T, document, location, baseURI string, replies map[string]fetchReply, requests *[]string) (Target, error) {
	t.Helper()
	return Import(referenceTree(t, document), location, baseURI, recordingFetch(replies, requests), parseTestTarget)
}

func TestImportFragmentResources(t *testing.T) {
	t.Run("REF-005.01 a resource of the profile", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"#r1"}],"back-matter":{"resources":[
			{"uuid":"r1","rlinks":[{"href":"https://example.org/c/catalog.json"}]}]}}}`
		var requests []string
		target, err := importTest(t, document, "$['profile']['imports'][0]['href']",
			"https://example.org/p/profile.json",
			map[string]fetchReply{"https://example.org/c/catalog.json": {data: `{"catalog":{}}`}}, &requests)
		if err != nil {
			t.Fatal(err)
		}
		if rootKey(target.Tree) != "catalog" || target.BaseURI != "https://example.org/c/catalog.json" {
			t.Fatalf("target = %s with base %q", rootKey(target.Tree), target.BaseURI)
		}
		if !slices.Equal(requests, []string{"https://example.org/c/catalog.json"}) {
			t.Fatalf("requests = %v", requests)
		}
	})
	t.Run("REF-005.02 no resource", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"#missing"}],"back-matter":{"resources":[{"uuid":"r1"}]}}}`
		var requests []string
		_, err := importTest(t, document, "$['profile']['imports'][0]['href']", "", nil, &requests)
		if !errors.Is(err, oscalerr.ErrNotFound) {
			t.Fatalf("error = %v, want the not-found category", err)
		}
		if len(requests) != 0 {
			t.Fatalf("requests = %v, want none", requests)
		}
	})
	t.Run("REF-005.03 a profile does not search another import", func(t *testing.T) {
		document := `{"profile":{"imports":[
			{"href":"https://example.org/first.json"},{"href":"#x"}]}}`
		var requests []string
		_, err := importTest(t, document, "$['profile']['imports'][1]['href']", "",
			map[string]fetchReply{"https://example.org/first.json": {data: `{"catalog":{"back-matter":{"resources":[
				{"uuid":"x","base64":{"value":""}}]}}}}`}}, &requests)
		if !errors.Is(err, oscalerr.ErrNotFound) {
			t.Fatalf("error = %v, want the not-found category", err)
		}
		if len(requests) != 0 {
			t.Fatalf("requests = %v, want none", requests)
		}
	})
	t.Run("REF-005.05 a UUID in another case", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"#ABC"}],"back-matter":{"resources":[
			{"uuid":"abc","base64":{"value":""}}]}}}`
		var requests []string
		_, err := importTest(t, document, "$['profile']['imports'][0]['href']", "", nil, &requests)
		if !errors.Is(err, oscalerr.ErrNotFound) {
			t.Fatalf("error = %v, want the not-found category", err)
		}
	})
}

func TestEarlierComponentDefinitionImports(t *testing.T) {
	t.Run("REF-005.04 and REF-013.03 a relative rlink of an earlier target", func(t *testing.T) {
		document := `{"component-definition":{"import-component-definitions":[
			{"href":"https://example.org/first.json"},{"href":"#r2"}]}}`
		replies := map[string]fetchReply{
			"https://example.org/first.json": {
				data:      `{"component-definition":{"back-matter":{"resources":[{"uuid":"r2","rlinks":[{"href":"second.json"}]}]}}}`,
				retrieval: "https://example.org/d/first.json",
			},
			"https://example.org/d/second.json": {data: `{"component-definition":{}}`},
		}
		var requests []string
		target, err := importTest(t, document, "$['component-definition']['import-component-definitions'][1]['href']",
			"", replies, &requests)
		if err != nil {
			t.Fatal(err)
		}
		if rootKey(target.Tree) != "component-definition" {
			t.Fatalf("target root = %q", rootKey(target.Tree))
		}
		want := []string{"https://example.org/first.json", "https://example.org/d/second.json"}
		if !slices.Equal(requests, want) {
			t.Fatalf("requests = %v, want %v", requests, want)
		}
	})
	t.Run("REF-013.01 the search stops at the first match", func(t *testing.T) {
		document := `{"component-definition":{"import-component-definitions":[
			{"href":"https://example.org/first.json"},
			{"href":"https://example.org/second.json"},
			{"href":"#r"}]}}`
		replies := map[string]fetchReply{
			"https://example.org/first.json": {data: `{"component-definition":{"back-matter":{"resources":[
				{"uuid":"r","rlinks":[{"href":"first-content.json"}]}]}}}`},
			"https://example.org/first-content.json": {data: `{"component-definition":{}}`},
			"https://example.org/second.json":        {data: `{"component-definition":{}}`},
		}
		var requests []string
		_, err := importTest(t, document, "$['component-definition']['import-component-definitions'][2]['href']",
			"https://example.org/profile.json", replies, &requests)
		if err != nil {
			t.Fatal(err)
		}
		for _, request := range requests {
			if strings.Contains(request, "second.json") {
				t.Fatalf("the search resolved the second import: %v", requests)
			}
		}
	})
	t.Run("REF-013.02 an earlier import that fails", func(t *testing.T) {
		document := `{"component-definition":{"import-component-definitions":[
			{"href":"https://example.org/profile.json"},{"href":"#missing"}]}}`
		var requests []string
		_, err := importTest(t, document, "$['component-definition']['import-component-definitions'][1]['href']",
			"", map[string]fetchReply{
				"https://example.org/profile.json": {data: `{"profile":{}}`},
			}, &requests)
		if !errors.Is(err, oscalerr.ErrDocumentTypeMismatch) {
			t.Fatalf("error = %v, want the document-type mismatch category", err)
		}
	})
	t.Run("REF-013.04 an earlier import resolves once", func(t *testing.T) {
		document := `{"component-definition":{"import-component-definitions":[
			{"href":"https://example.org/target0.json"},{"href":"#r0"},{"href":"#r1"}]}}`
		replies := map[string]fetchReply{
			"https://example.org/target0.json": {data: `{"component-definition":{"back-matter":{"resources":[
				{"uuid":"r0","rlinks":[{"href":"content0.json"}]}]}}}`},
			"https://example.org/content0.json": {data: `{"component-definition":{"back-matter":{"resources":[
				{"uuid":"r1","rlinks":[{"href":"content1.json"}]}]}}}`},
			"https://example.org/content1.json": {data: `{"component-definition":{}}`},
		}
		var requests []string
		_, err := importTest(t, document, "$['component-definition']['import-component-definitions'][2]['href']",
			"", replies, &requests)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, request := range requests {
			if request == "https://example.org/target0.json" {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("requests = %v, want target0 once", requests)
		}
	})
}

func TestTargetBaseURI(t *testing.T) {
	t.Run("REF-010.01 the retrieval URI", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"https://example.org/v1/profile.json"}]}}`
		var requests []string
		target, err := importTest(t, document, "$['profile']['imports'][0]['href']", "",
			map[string]fetchReply{"https://example.org/v1/profile.json": {
				data: `{"profile":{}}`, retrieval: "https://example.org/v2/profile.json",
			}}, &requests)
		if err != nil {
			t.Fatal(err)
		}
		if target.BaseURI != "https://example.org/v2/profile.json" {
			t.Fatalf("base URI = %q", target.BaseURI)
		}
	})
	t.Run("REF-010.02 the base URI of a base64 target", func(t *testing.T) {
		encoded := base64.StdEncoding.EncodeToString([]byte(`{"catalog":{}}`))
		document := `{"profile":{"imports":[{"href":"#r"}],"back-matter":{"resources":[
			{"uuid":"r","base64":{"value":"` + encoded + `"}}]}}}`
		var requests []string
		target, err := importTest(t, document, "$['profile']['imports'][0]['href']",
			"https://example.org/p/profile.json", nil, &requests)
		if err != nil {
			t.Fatal(err)
		}
		if target.BaseURI != "https://example.org/p/profile.json" {
			t.Fatalf("base URI = %q", target.BaseURI)
		}
	})
	t.Run("REF-010.03 a relative retrieval URI", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"https://example.org/c/catalog.json"}]}}`
		var requests []string
		_, err := importTest(t, document, "$['profile']['imports'][0]['href']", "",
			map[string]fetchReply{"https://example.org/c/catalog.json": {
				data: `{"catalog":{}}`, retrieval: "catalog.json",
			}}, &requests)
		if !errors.Is(err, oscalerr.ErrRead) {
			t.Fatalf("error = %v, want the read category", err)
		}
	})
}

func TestCheckOrderAndHref(t *testing.T) {
	t.Run("REF-016.05 the base URI check comes first", func(t *testing.T) {
		document := `{"system-security-plan":{"system-implementation":{"leveraged-authorizations":[
			{"links":[{"rel":"reference","href":"https://example.org/l/ssp.json"}]}]}}}`
		var requests []string
		_, err := DocumentLink(referenceTree(t, document),
			"$['system-security-plan']['system-implementation']['leveraged-authorizations'][0]['links'][0]",
			"p/ssp.json", recordingFetch(nil, &requests), parseTestTarget)
		if !errors.Is(err, oscalerr.ErrReference) {
			t.Fatalf("error = %v, want the reference category", err)
		}
		if len(requests) != 0 {
			t.Fatalf("requests = %v, want none", requests)
		}
	})
	t.Run("ROP-007.01 an href with a space", func(t *testing.T) {
		document := `{"profile":{"imports":[{"href":"catalog file.json"}]}}`
		var requests []string
		_, err := importTest(t, document, "$['profile']['imports'][0]['href']",
			"https://example.org/p/profile.json", nil, &requests)
		if !errors.Is(err, oscalerr.ErrReference) {
			t.Fatalf("error = %v, want the reference category", err)
		}
		if len(requests) != 0 {
			t.Fatalf("requests = %v, want none", requests)
		}
	})
}
