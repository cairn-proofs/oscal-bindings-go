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
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

func referenceTree(t *testing.T, text string) jsontree.Value {
	t.Helper()
	tree, err := jsontree.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func requireAccessError(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, oscalerr.ErrAccess) {
		t.Fatalf("error = %v, want the access-error category", err)
	}
}

func TestLocationNeedsANormalizedPathOfANode(t *testing.T) {
	tree := referenceTree(t, `{"profile":{"imports":[{"href":"catalog.json"}]}}`)
	for _, location := range []string{
		"$.profile",
		`$["profile"]`,
		"$['profile']['imports'][1]['href']",
	} {
		t.Run(location, func(t *testing.T) {
			_, err := locationNode(tree, location)
			requireAccessError(t, err)
		})
	}
}

func TestPathShapeScreensBeforeAnyQuery(t *testing.T) {
	for location, want := range map[string]bool{
		"$":                                  true,
		"$['profile']['imports'][0]['href']": true,
		`$['a\'b']`:                          true,
		"$..[?match(@, '.*')]":               false,
		"$.profile":                          false,
		`$["profile"]`:                       false,
		"$['profile'][*]":                    false,
		"$['profile'][":                      false,
		"$['profile":                         false,
		"$[]":                                false,
		"":                                   false,
		"profile":                            false,
	} {
		if got := hasPathShape(location); got != want {
			t.Errorf("hasPathShape(%q) = %v, want %v", location, got, want)
		}
	}
}

func TestImportLocationNeedsTheHref(t *testing.T) {
	tree := referenceTree(t, `{"profile":{"imports":[{"href":"catalog.json"}]}}`)
	if _, _, err := importLocation(tree, "$['profile']['imports'][0]"); err == nil {
		t.Fatal("an import object was accepted as its href")
	} else {
		requireAccessError(t, err)
	}
	if _, row, err := importLocation(tree, "$['profile']['imports'][0]['href']"); err != nil {
		t.Fatalf("an import href was rejected: %v", err)
	} else if len(row.RootKeys) != 2 || row.RootKeys[0] != "catalog" {
		t.Fatalf("the import row has root keys %v", row.RootKeys)
	}
}

// TestDocumentLinksMatchTheManifest checks design decision 5 against the pinned manifest. For each remote link query,
// the test replaces the leading $[0] with each document context query and compares the set with the table.
func TestDocumentLinksMatchTheManifest(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	name := path.Join("manifest", specpin.Release(), "constraints.json")
	data, err := fs.ReadFile(archive, name)
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Entries []struct {
			Context struct {
				Document []string `json:"document"`
			} `json:"context"`
			Remote *struct {
				Link []string `json:"link"`
			} `json:"remote"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, row := range documentLinks {
		want[row.QueryText] = true
	}
	got := map[string]bool{}
	for _, entry := range manifest.Entries {
		if entry.Remote == nil {
			continue
		}
		for _, link := range entry.Remote.Link {
			const start = "$[0]"
			if len(link) < len(start) || link[:len(start)] != start {
				t.Fatalf("remote link query %q has no leading $[0]", link)
			}
			for _, context := range entry.Context.Document {
				got[context+link[len(start):]] = true
			}
		}
	}
	if len(got) != len(want) {
		t.Fatalf("remote document link queries = %v, want %v", got, want)
	}
	for query := range want {
		if !got[query] {
			t.Errorf("the manifest has no remote link query %s", query)
		}
	}
}
