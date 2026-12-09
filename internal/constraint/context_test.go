package constraint

import (
	"fmt"
	"io/fs"
	"math"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/benchdoc"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// TestSharedContextsReadTheTreeOnce tests [CEV-009.01]: the entries read the tree once for their document context queries.
func TestSharedContextsReadTheTreeOnce(t *testing.T) {
	root := tree(t, string(benchdoc.Catalog(1_000_000)))
	r := newRun(Entries(), root, math.MaxInt64)
	r.shareContexts()
	if r.err != nil {
		t.Fatal(r.err)
	}
	if nodes := int64(countNodes(root)); r.table.Reads() > nodes {
		t.Errorf("the context queries of %d entries read %d children of a tree of %d nodes, want at most one read for each node",
			len(r.entries), r.table.Reads(), nodes)
	}
}

// TestSharedContextsGiveTheSameFailures tests [CEV-009.02]: an entry that takes its context nodes from the shared read
// gives the failures that it gives when it reads the tree for its own context. The documents are the JSON documents of
// the corpus of the pinned archive.
func TestSharedContextsGiveTheSameFailures(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	alone := slices.Clone(Entries())
	for i := range alone {
		alone[i].ContextTexts = nil // the entry runs its own Context
	}
	documents, withFailures := 0, 0
	err = fs.WalkDir(archive, "corpus/"+specpin.Release()+"/documents", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".json" {
			return err
		}
		data, err := fs.ReadFile(archive, p)
		if err != nil {
			return err
		}
		root, err := jsontree.Parse(data)
		if err != nil {
			return nil // a document that is not JSON has no tree
		}
		documents++
		got, _, errGot := check(Entries(), root, Limits{Work: math.MaxInt64, Failures: math.MaxInt32})
		want, _, errWant := check(alone, root, Limits{Work: math.MaxInt64, Failures: math.MaxInt32})
		if errGot != nil || errWant != nil {
			t.Errorf("%s: the errors are %v and %v", p, errGot, errWant)
			return nil
		}
		if fmt.Sprint(got.Failures) != fmt.Sprint(want.Failures) {
			t.Errorf("%s: the shared read gives %v, and the entries on their own give %v", strings.TrimPrefix(p, "corpus/"), got.Failures, want.Failures)
		}
		if len(want.Failures) > 0 {
			withFailures++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if documents < 50 || withFailures < 20 {
		t.Errorf("the test read %d documents, and %d have a failure, so it checks too little", documents, withFailures)
	}
}
