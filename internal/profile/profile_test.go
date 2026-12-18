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

package profile

import (
	"fmt"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

func parseObject(t *testing.T, text string) *object {
	t.Helper()
	tree, err := jsontree.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	value, ok := fromTree(tree).(*object)
	if !ok {
		t.Fatalf("the JSON value is %T, not an object", value)
	}
	return value
}

// testParse checks the schema only. A target of profile resolution can fail the constraint manifest [PRR-002].
func testParse(data []byte) (jsontree.Value, error) {
	tree, err := jsontree.Parse(data)
	if err != nil {
		return nil, err
	}
	if err := schemacheck.Check(tree); err != nil {
		return nil, err
	}
	return tree, nil
}

func objectIDs(objects []*object) []string {
	ids := make([]string, 0, len(objects))
	for _, object := range objects {
		id, _ := object.str("id")
		ids = append(ids, id)
	}
	return ids
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func requireIDs(t *testing.T, objects []*object, want ...string) {
	t.Helper()
	if got := objectIDs(objects); !equalStrings(got, want) {
		t.Fatalf("ids = %q, want %q", got, want)
	}
}

type fakeFetch struct {
	documents map[string]string
	retrieval map[string]string
	errors    map[string]error
	requests  []string
}

func (f *fakeFetch) fetch(uri string) ([]byte, string, error) {
	f.requests = append(f.requests, uri)
	if err := f.errors[uri]; err != nil {
		return nil, "", err
	}
	data, ok := f.documents[uri]
	if !ok {
		return nil, "", fmt.Errorf("no document for %s", uri)
	}
	retrieval := f.retrieval[uri]
	if retrieval == "" {
		retrieval = uri
	}
	return []byte(data), retrieval, nil
}

func catalogJSON(title, controls string) string {
	text := `{"catalog":{"uuid":"00000000-0000-4000-8000-000000001000","metadata":{` +
		`"title":"` + title + `","last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"1.2.3"}`
	if controls != "" {
		text += "," + controls
	}
	return text + `}}`
}

func profileJSON(uuid, imports, extra string) string {
	text := `{"profile":{"uuid":"` + uuid + `","metadata":{` +
		`"title":"P","last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"1.2.3"},` +
		`"imports":[` + imports + `]`
	if extra != "" {
		text += "," + extra
	}
	return text + `}}`
}
