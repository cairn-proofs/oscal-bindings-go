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

package schemacheck

import (
	"encoding/json"
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/followup"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// corpusFile reads a file of the corpus of the pinned archive. The name is relative to the corpus directory.
func corpusFile(t *testing.T, archive fs.FS, name string) []byte {
	t.Helper()
	data, err := fs.ReadFile(archive, path.Join("corpus", specpin.Release(), name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// corpusCases reads the cases of cases.json.
func corpusCases(t *testing.T, archive fs.FS) []conformance.Case {
	t.Helper()
	var index struct {
		Cases []conformance.Case `json:"cases"`
	}
	if err := json.Unmarshal(corpusFile(t, archive, "cases.json"), &index); err != nil {
		t.Fatal(err)
	}
	return index.Cases
}

// mustTree reads a tree from JSON text.
func mustTree(t *testing.T, text string) jsontree.Value {
	t.Helper()
	tree, err := jsontree.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// TestConformingDocumentsPass checks that each document of documents/valid/ and the input of each parse case with
// expected-constraints passes. The README of the corpus says that each of these documents conforms to the schema.
func TestConformingDocumentsPass(t *testing.T) {
	archive := pinnedArchive(t)
	inputs := map[string]bool{}
	valid, err := fs.Glob(archive, path.Join("corpus", specpin.Release(), "documents/valid/*.json"))
	if err != nil {
		t.Fatal(err)
	}
	prefix := path.Join("corpus", specpin.Release()) + "/"
	for _, name := range valid {
		inputs[strings.TrimPrefix(name, prefix)] = true
	}
	for _, c := range corpusCases(t, archive) {
		if c.Operation == "parse" && c.ExpectedConstraints != nil && strings.HasSuffix(c.Input, ".json") {
			inputs[c.Input] = true
		}
	}
	if len(inputs) < 200 {
		t.Fatalf("found %d conforming inputs, expected more than 200", len(inputs))
	}
	for name := range inputs {
		t.Run(name, func(t *testing.T) {
			if issue, ok := followup.Documents[name]; ok {
				t.Skipf("issue #%d", issue)
			}
			tree, err := jsontree.Parse(corpusFile(t, archive, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := Check(tree); err != nil {
				t.Errorf("a conforming document fails the check: %v", err)
			}
		})
	}
}

// TestEntryCountsOfTheCorpus gives each schema-failure document of the corpus, and unknown-root, to Check, and compares
// the number of entries with the case. A case that has no wrapper and no entries is unknown-root.
func TestEntryCountsOfTheCorpus(t *testing.T) {
	archive := pinnedArchive(t)
	checked := 0
	for _, c := range corpusCases(t, archive) {
		if c.Operation != "parse" || c.ExpectedConstraints != nil {
			continue
		}
		tree, err := jsontree.Parse(corpusFile(t, archive, c.Input))
		if err != nil {
			continue // the reader reports not-json and invalid-utf8
		}
		t.Run(c.ID, func(t *testing.T) {
			if issue, ok := followup.Documents[c.Input]; ok {
				t.Skipf("issue #%d", issue)
			}
			oe := parseError(t, Check(tree))
			n := len(oe.Entries)
			if c.ExpectedMinFailures != nil && n < *c.ExpectedMinFailures {
				t.Errorf("the error has %d entries, want at least %d", n, *c.ExpectedMinFailures)
			}
			if c.ExpectedMaxFailures != nil && n > *c.ExpectedMaxFailures {
				t.Errorf("the error has %d entries, want at most %d", n, *c.ExpectedMaxFailures)
			}
			if c.ID != "parse/unknown-root" && n == 0 {
				t.Error("the error has no entry")
			}
			if c.ID == "parse/unknown-root" && n != 0 {
				t.Errorf("unknown-root has %d entries, want none", n)
			}
		})
		checked++
	}
	if checked != 51 {
		t.Errorf("checked %d cases, want the 50 schema-failure cases and unknown-root", checked)
	}
}
