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

package query

import (
	"io/fs"
	pathpkg "path"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/nistcatalog"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// validDocuments reads the JSON files of documents/valid in the corpus of the pinned archive.
func validDocuments(t testing.TB) map[string]jsontree.Value {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	dir := pathpkg.Join("corpus", specpin.Release(), "documents", "valid")
	files, err := fs.ReadDir(archive, dir)
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string]jsontree.Value{}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		data, err := fs.ReadFile(archive, pathpkg.Join(dir, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsontree.Parse(data)
		if err != nil {
			t.Fatalf("parse %s: %v", f.Name(), err)
		}
		docs[f.Name()] = doc
	}
	if len(docs) < 8 {
		t.Fatalf("the corpus has %d valid JSON documents, want at least one for each of the eight document types", len(docs))
	}
	return docs
}

// entryTexts returns the distinct query texts of the entry, in the members that [QRY-003.04] names.
func entryTexts(e manifestEntry) []string {
	var texts []string
	for _, list := range e.queries() {
		for _, text := range list {
			if !slices.Contains(texts, text) {
				texts = append(texts, text)
			}
		}
	}
	slices.Sort(texts)
	return texts
}

// TestManifestQueriesOnTheCorpus runs each query of the manifest on the valid documents of the corpus and on the NIST
// catalog. Each document runs as the document itself, and as the one item of an array, which is the input of a target
// query [CNS-007]. No query panics. For each entry, the union of its queries selects the locations that the union of
// its separate selections has.
func TestManifestQueriesOnTheCorpus(t *testing.T) {
	entries := loadManifest(t)
	inputs := map[string]jsontree.Value{}
	for name, doc := range validDocuments(t) {
		inputs[name] = doc
		inputs[name+" in an array"] = jsontree.Array{doc}
	}
	catalog := testTrees(t)["NIST catalog"]
	inputs["NIST catalog"] = catalog
	inputs["NIST catalog in an array"] = jsontree.Array{catalog}

	// A query for each distinct text, compiled once.
	single := map[string]Query{}
	for _, e := range entries {
		for _, text := range entryTexts(e) {
			if single[text] == nil {
				single[text] = compile(t, text)
			}
		}
	}

	selectedSomething := 0
	for name, input := range inputs {
		for _, e := range entries {
			texts := entryTexts(e)
			union := map[string]bool{}
			for _, text := range texts {
				for _, p := range sortedPaths(single[text].Select(input)) {
					union[p] = true
				}
			}
			together := compile(t, texts...).Select(input)
			got := sortedPaths(together)
			if len(got) != len(union) {
				t.Errorf("%s, entry %s: the union selects %d nodes, the separate selections have %d", name, e.ID, len(got), len(union))
				continue
			}
			for _, p := range got {
				if !union[p] {
					t.Errorf("%s, entry %s: the union selects %s, and no query selects it alone", name, e.ID, p)
					break
				}
			}
			checkNodes(t, input, together)
			selectedSomething += len(got)
		}
	}
	if selectedSomething == 0 {
		t.Error("no query selected a node from any input, so the test checks nothing")
	}
}

// testTrees returns the trees that the tests of selection run on: each JSON document of the corpus of the pinned archive,
// in each directory, and the NIST SP 800-53 rev5 catalog. A file that is not JSON has no tree.
func testTrees(t testing.TB) map[string]jsontree.Value {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	trees := map[string]jsontree.Value{}
	err = fs.WalkDir(archive, pathpkg.Join("corpus", specpin.Release(), "documents"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".json") {
			return err
		}
		data, err := fs.ReadFile(archive, p)
		if err != nil {
			return err
		}
		if tree, err := jsontree.Parse(data); err == nil {
			trees[p] = tree
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := nistcatalog.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if trees["NIST catalog"], err = jsontree.Parse(data); err != nil {
		t.Fatal(err)
	}
	return trees
}
