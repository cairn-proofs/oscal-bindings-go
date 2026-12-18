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

package constraint

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// TestKeyTargetsOnResolveLinkCases checks that KeyTargets gives the link location of each resolve-link case whose
// expected result is an element, and does not give the location of each case with access-error [REF-011].
func TestKeyTargetsOnResolveLinkCases(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := conformance.LoadCorpus(archive, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(corpus.Dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index struct {
		Cases []struct {
			ID               string          `json:"id"`
			Operation        string          `json:"operation"`
			Input            string          `json:"input"`
			Reference        string          `json:"reference"`
			ExpectedCategory string          `json:"expected-category"`
			ExpectedElement  json.RawMessage `json:"expected-element"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &index); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, c := range index.Cases {
		if c.Operation != "resolve-link" {
			continue
		}
		count++
		t.Run(c.ID, func(t *testing.T) {
			input, err := os.ReadFile(filepath.Join(corpus.Dir, filepath.FromSlash(c.Input)))
			if err != nil {
				t.Fatal(err)
			}
			tree, err := jsontree.Parse(input)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, path := range KeyTargets(tree, "index-back-matter-resource") {
				if path.String() == c.Reference {
					found = true
					break
				}
			}
			switch {
			case len(c.ExpectedElement) > 0 && !found:
				t.Errorf("KeyTargets does not hold the expected link location %s", c.Reference)
			case c.ExpectedCategory == "access-error" && found:
				t.Errorf("KeyTargets holds the location %s of an access-error case", c.Reference)
			}
		})
	}
	if count != 5 {
		t.Fatalf("resolve-link cases = %d, want 5", count)
	}
}
