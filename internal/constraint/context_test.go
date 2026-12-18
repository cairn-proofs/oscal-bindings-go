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
	"fmt"
	"io/fs"
	"math"
	"path"
	"slices"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/nistcatalog"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// testTrees returns the trees that the tests of the shared read run on: each JSON document of the corpus of the pinned
// archive, and the NIST SP 800-53 rev5 catalog. A file that is not JSON has no tree.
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
	err = fs.WalkDir(archive, "corpus/"+specpin.Release()+"/documents", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".json" {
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

// TestSharedContextsReadTheTreeOnce tests [CEV-009.01]: the entries read the tree once for their document context queries.
func TestSharedContextsReadTheTreeOnce(t *testing.T) {
	for name, root := range testTrees(t) {
		r := newRun(Entries(), root, math.MaxInt64)
		r.shareContexts()
		if r.err != nil {
			t.Fatalf("%s: %v", name, r.err)
		}
		if nodes := int64(countNodes(root)); r.table.Reads() > nodes {
			t.Errorf("%s: the context queries of %d entries read %d children of a tree of %d nodes, want at most one read for each node",
				name, len(r.entries), r.table.Reads(), nodes)
		}
	}
}

// TestSharedContextsGiveTheSameFailures tests [CEV-009.02]: an entry that takes its context nodes from the shared read
// gives the failures that it gives when it reads the tree for its own context.
func TestSharedContextsGiveTheSameFailures(t *testing.T) {
	alone := slices.Clone(Entries())
	for i := range alone {
		alone[i].ContextTexts = nil // the entry runs its own Context
	}
	documents, withFailures := 0, 0
	for name, root := range testTrees(t) {
		documents++
		got, _, errGot := check(Entries(), root, Limits{Work: math.MaxInt64, Failures: math.MaxInt32})
		want, _, errWant := check(alone, root, Limits{Work: math.MaxInt64, Failures: math.MaxInt32})
		if errGot != nil || errWant != nil {
			t.Errorf("%s: the errors are %v and %v", name, errGot, errWant)
			continue
		}
		if fmt.Sprint(got.Failures) != fmt.Sprint(want.Failures) {
			t.Errorf("%s: the shared read gives %v, and the entries on their own give %v", name, got.Failures, want.Failures)
		}
		if len(want.Failures) > 0 {
			withFailures++
		}
	}
	if documents < 50 || withFailures < 20 {
		t.Errorf("the test read %d documents, and %d have a failure, so it checks too little", documents, withFailures)
	}
}
