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
	"fmt"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// keyPaths returns the locations of the refs, built by the table, as texts in the order that they have.
func keyPaths(t *Table, refs []Ref) []string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = t.Path(r.Key).String()
	}
	return out
}

// TestKeysTwoQueriesOneNode tests [QRY-009.01]: two queries select one node, and the two keys are equal.
func TestKeysTwoQueriesOneNode(t *testing.T) {
	tree := parseTree(t, `{"a":{"b":{"c":1}}}`)
	table := NewTable()
	first := compile(t, `$..['c']`).SelectKeys(table, tree)
	second := compile(t, `$['a']..['c']`).SelectKeys(table, tree)
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("the runs select %d and %d nodes, want 1 and 1", len(first), len(second))
	}
	if first[0].Key != second[0].Key {
		t.Errorf("the keys are %d and %d, want equal keys", first[0].Key, second[0].Key)
	}
	if got := table.Path(first[0].Key).String(); got != "$['a']['b']['c']" {
		t.Errorf("the location is %s, want $['a']['b']['c']", got)
	}
}

// TestKeysLocationEqualsSelect tests [QRY-009.02]: the location of a key is the location that Select gives.
func TestKeysLocationEqualsSelect(t *testing.T) {
	tree := parseTree(t, `{"a":[{"b":1},{"b":2,"c":{"b":3}}],"d":{"b":4}}`)
	for _, text := range []string{`$..['b']`, `$['a'][1]`, `$..[*]`, `$`, `$['a'][?@['b'] == 'x']`} {
		q := compile(t, text)
		table := NewTable()
		want := sortedPaths(q.Select(tree))
		refs := q.SelectKeys(table, tree)
		got := keyPaths(table, refs)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: the keys give %q, Select gives %q", text, got, want)
		}
	}
}

// TestKeysReadsEqualSelect tests [QRY-009.03]: a keyed run and Select count the same reads.
func TestKeysReadsEqualSelect(t *testing.T) {
	tree := parseTree(t, `{"a":[{"b":1,"n":"x"},{"b":2,"c":{"b":3}}],"d":{"b":4}}`)
	for _, text := range []string{
		`$..['b']`, `$['a'][1]['c']`, `$..[?@['n'] == 'x']`, `$..[?match(@['n'], 'x')]`, `$['a'][*]['b']`,
	} {
		q := compile(t, text)
		_, want := q.(*compiled).selectCounting(tree)
		table := NewTable()
		q.SelectKeys(table, tree)
		if got := table.Reads(); got != int64(want) {
			t.Errorf("%s: the keyed run reads %d, Select reads %d", text, got, want)
		}
	}
}

// TestKeysFromTwoRunsOneNode tests [QRY-010.01]: two runs from two start nodes select one node.
func TestKeysFromTwoRunsOneNode(t *testing.T) {
	tree := parseTree(t, `{"a":{"b":{"c":1}}}`).(jsontree.Object)
	table := NewTable()
	q := compile(t, `$[0]..['c']`)
	a := tree[0].Value
	startA := Ref{Value: a, Key: table.Intern(Root, jsontree.Step{Name: "a"}, 0)}
	b := a.(jsontree.Object)[0].Value
	startB := Ref{Value: b, Key: table.Intern(startA.Key, jsontree.Step{Name: "b"}, 0)}
	fromA := q.SelectKeysFrom(table, startA)
	fromB := q.SelectKeysFrom(table, startB)
	if len(fromA) != 1 || len(fromB) != 1 {
		t.Fatalf("the runs select %d and %d nodes, want 1 and 1", len(fromA), len(fromB))
	}
	if fromA[0].Key != fromB[0].Key {
		t.Errorf("the keys are %d and %d, want equal keys", fromA[0].Key, fromB[0].Key)
	}
	if got := table.Path(fromA[0].Key).String(); got != "$['a']['b']['c']" {
		t.Errorf("the location is %s, want $['a']['b']['c']", got)
	}
}

// TestKeysFromLocation tests [QRY-010.02]: the location is the start location followed by the steps after $[0].
func TestKeysFromLocation(t *testing.T) {
	tree := parseTree(t, `{"x":{"items":[{"k":1},{"k":2}],"k":3}}`).(jsontree.Object)
	start := tree[0].Value
	for _, text := range []string{`$[0]`, `$[0]['items'][*]['k']`, `$[0]..['k']`, `$[0]['items'][1]`, `$[0]['none']`, `$`} {
		q := compile(t, text)
		table := NewTable()
		startRef := Ref{Value: start, Key: table.Intern(Root, jsontree.Step{Name: "x"}, 0)}
		var want []string
		for _, n := range q.Select(jsontree.Array{start}) {
			if len(n.Path) == 0 {
				continue // the array that holds the start node has no key
			}
			want = append(want, jsontree.Path(append(jsontree.Path{{Name: "x"}}, n.Path[1:]...)).String())
		}
		got := keyPaths(table, q.SelectKeysFrom(table, startRef))
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: the keys give %q, want %q", text, got, want)
		}
	}
}

// TestKeysFromManyNested tests [QRY-010.03]: a run from each of 300 nested nodes is fast and allocates little.
func TestKeysFromManyNested(t *testing.T) {
	const depth = 300
	root := chain(depth)
	q := compile(t, `$[0]..['a']`)
	table := NewTable()
	var starts []Ref
	key, v := Root, root
	for range depth {
		m := v.(jsontree.Object)[0]
		key = table.Intern(key, jsontree.Step{Name: m.Key}, 0)
		v = m.Value
		starts = append(starts, Ref{Value: v, Key: key})
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	begin := time.Now()
	total := 0
	for _, s := range starts[:depth-1] {
		total += len(q.SelectKeysFrom(table, s))
	}
	elapsed := time.Since(begin)
	runtime.ReadMemStats(&after)
	if total != 44850 {
		t.Errorf("the runs select %d nodes, want 44850", total)
	}
	if elapsed > time.Second {
		t.Errorf("the runs took %v, want less than 1 s", elapsed)
	}
	if alloc := after.TotalAlloc - before.TotalAlloc; alloc > 32<<20 {
		t.Errorf("the runs allocated %d bytes, want less than 32 MB", alloc)
	}
}

// TestKeysCompareLikeComparePaths tests [QRY-011.01]: Compare gives the result of ComparePaths for each pair.
func TestKeysCompareLikeComparePaths(t *testing.T) {
	tree := parseTree(t, `{"a":[0,1,2,3,4,5,6,7,8,9,10,{"in":1}],"b":{"c":1,"ab":2,"abc":3},"B":1,"ff":{}}`)
	table := NewTable()
	refs := compile(t, `$`, `$..[*]`).SelectKeys(table, tree)
	if len(refs) < 20 {
		t.Fatalf("the query selects %d nodes, want at least 20", len(refs))
	}
	for _, x := range refs {
		for _, y := range refs {
			want := sign(ComparePaths(table.Path(x.Key), table.Path(y.Key)))
			if got := sign(table.Compare(x.Key, y.Key)); got != want {
				t.Errorf("Compare(%s, %s) = %d, ComparePaths = %d", table.Path(x.Key), table.Path(y.Key), got, want)
			}
		}
	}
}

// TestKeysCompareMixedStepsPanics checks that Compare panics for an index and a name at one position, as ComparePaths does.
func TestKeysCompareMixedStepsPanics(t *testing.T) {
	table := NewTable()
	a := table.Intern(Root, jsontree.Step{Name: "a"}, 0)
	b := table.Intern(Root, jsontree.Step{Index: 0, IsIndex: true}, 1)
	defer func() {
		if recover() == nil {
			t.Error("Compare did not panic")
		}
	}()
	table.Compare(a, b)
}

// TestKeysCompareNoAllocation tests [QRY-011.02]: a comparison at depth 900 allocates no memory.
func TestKeysCompareNoAllocation(t *testing.T) {
	table := NewTable()
	a, b := Root, Root
	for range 899 {
		a = table.Intern(a, jsontree.Step{Name: "a"}, 0)
		b = table.Intern(b, jsontree.Step{Name: "a"}, 0)
	}
	a = table.Intern(a, jsontree.Step{Name: "x"}, 0)
	b = table.Intern(b, jsontree.Step{Name: "y"}, 1)
	if n := testing.AllocsPerRun(100, func() { table.Compare(a, b) }); n != 0 {
		t.Errorf("Compare allocates %v times, want 0", n)
	}
	if table.Compare(a, b) >= 0 {
		t.Error("Compare(x, y) is not negative")
	}
}

// TestKeysCompareSteps checks that the steps that Compare reads are at most the steps of the two locations.
func TestKeysCompareSteps(t *testing.T) {
	table := NewTable()
	a := table.Intern(table.Intern(Root, jsontree.Step{Name: "p"}, 0), jsontree.Step{Name: "x"}, 0)
	b := table.Intern(table.Intern(Root, jsontree.Step{Name: "p"}, 0), jsontree.Step{Name: "y"}, 1)
	table.Compare(a, b)
	if got := table.CompareSteps(); got < 1 || got > 4 {
		t.Errorf("Compare read %d steps for two locations of two steps", got)
	}
}

// TestKeysDifferential tests that the keyed run gives the locations that Select gives, for each query of the manifest
// and for the generated catalog, and for a run from each node that a context query selects.
func TestKeysDifferential(t *testing.T) {
	trees := testTrees(t)
	for _, text := range distinctManifestQueries(t) {
		q := compile(t, text)
		for name, root := range trees {
			table := NewTable()
			want := sortedPaths(q.Select(root))
			got := keyPaths(table, q.SelectKeys(table, root))
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("%s on %s: the keyed run gives %d locations that differ from the %d of Select", text, name, len(got), len(want))
			}
		}
	}
	// A run from a start node: the location is the start location followed by the steps after $[0].
	for _, e := range loadManifest(t) {
		if len(e.Context.Document) == 0 || len(e.Target) == 0 {
			continue
		}
		contexts := compile(t, slices.Clone(e.Context.Document)...)
		target := compile(t, slices.Clone(e.Target)...)
		for name, root := range trees {
			table := NewTable()
			for i, c := range contexts.SelectKeys(table, root) {
				if i > 20 {
					break
				}
				var want []string
				prefix := table.Path(c.Key)
				for _, n := range target.Select(jsontree.Array{c.Value}) {
					if len(n.Path) == 0 {
						continue
					}
					want = append(want, jsontree.Path(append(slices.Clone(prefix), n.Path[1:]...)).String())
				}
				got := keyPaths(table, target.SelectKeysFrom(table, c))
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Fatalf("%s on %s: from %s the keyed run gives %q, want %q", e.ID, name, prefix, got, want)
				}
			}
		}
	}
}

// TestKeysNilRoot checks that a nil root has no node.
func TestKeysNilRoot(t *testing.T) {
	if refs := compile(t, `$`).SelectKeys(NewTable(), nil); refs != nil {
		t.Errorf("a nil root gives %v, want no node", refs)
	}
}

// TestEachAgainstSeparateRuns tests [QRY-012.01]: a union gives the nodes of each of its queries, as a run of the query
// on its own does.
func TestEachAgainstSeparateRuns(t *testing.T) {
	texts := distinctManifestQueries(t)
	union := compile(t, texts...)
	singles := make([]Query, len(texts))
	for i, text := range texts {
		singles[i] = compile(t, text)
	}
	selecting := map[int]bool{}
	for name, root := range testTrees(t) {
		table := NewTable()
		each := union.SelectKeysEach(table, root)
		if len(each) != len(texts) {
			t.Fatalf("SelectKeysEach gives %d lists for %d queries", len(each), len(texts))
		}
		for i, text := range texts {
			want := sortedPaths(singles[i].Select(root))
			got := keyPaths(table, each[i])
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("%s on %s: the union gives %d locations that differ from the %d of the query on its own", text, name, len(got), len(want))
			}
			if len(want) > 0 {
				selecting[i] = true
			}
		}
	}
	if len(selecting) < 100 {
		t.Errorf("only %d queries select a node, so the test checks too little", len(selecting))
	}
}

// TestEachReadsTheTreeOnce tests [QRY-012.02]: the union of the queries of the manifest reads each child of the tree at
// most once, however many queries it has.
func TestEachReadsTheTreeOnce(t *testing.T) {
	texts := distinctManifestQueries(t)
	union := compile(t, texts...)
	for name, root := range testTrees(t) {
		nodes := 0
		jsontree.Walk(root, func(jsontree.Path, jsontree.Value) { nodes++ })
		table := NewTable()
		union.SelectKeysEach(table, root)
		if table.Reads() > int64(nodes) {
			t.Errorf("%s: %d queries read %d children of a tree of %d nodes, want at most one read for each node", name, len(texts), table.Reads(), nodes)
		}
	}
}

// TestEachNilRoot tests [QRY-012.03]: a nil root has no node for each query.
func TestEachNilRoot(t *testing.T) {
	each := compile(t, "$['a']", "$..['b']").SelectKeysEach(NewTable(), nil)
	if len(each) != 2 || len(each[0]) != 0 || len(each[1]) != 0 {
		t.Errorf("SelectKeysEach of a nil root gives %v, want two empty lists", each)
	}
}

// TestValuesFromGiveNoLocation tests [QRY-013.01]: SelectValuesFrom gives the values of SelectKeysFrom, adds no
// location to the table, and counts the same reads.
func TestValuesFromGiveNoLocation(t *testing.T) {
	queries := make([]Query, 0, 160)
	texts := distinctManifestQueries(t)
	for _, text := range texts {
		queries = append(queries, compile(t, text))
	}
	var selecting atomic.Int64
	for name, root := range testTrees(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for i, q := range queries {
				withKeys, bare := NewTable(), NewTable()
				refs := q.SelectKeysFrom(withKeys, Ref{Value: root, Key: Root})
				vals := q.SelectValuesFrom(bare, root)
				if len(bare.nodes) != 1 {
					t.Errorf("%s: the key-less selection holds %d locations, want only the root", texts[i], len(bare.nodes))
				}
				if bare.Reads() != withKeys.Reads() {
					t.Errorf("%s: %d reads against %d", texts[i], bare.Reads(), withKeys.Reads())
				}
				if len(vals) != len(refs) {
					t.Errorf("%s: %d values against %d nodes", texts[i], len(vals), len(refs))
					continue
				}
				for j := range refs {
					if !sameValue(vals[j], refs[j].Value) {
						t.Errorf("%s: value %d differs", texts[i], j)
						break
					}
				}
				if len(refs) > 0 {
					selecting.Add(1)
				}
			}
		})
	}
	t.Cleanup(func() {
		if n := selecting.Load(); n < 100 {
			t.Errorf("only %d selections select a node, so the test checks too little", n)
		}
	})
}

// sameValue reports whether two values are the same node of one tree: the same string, number or literal, or the same
// first element of the same array or object.
func sameValue(a, b jsontree.Value) bool {
	switch x := a.(type) {
	case jsontree.Array:
		y, ok := b.(jsontree.Array)
		return ok && len(x) == len(y) && (len(x) == 0 || &x[0] == &y[0])
	case jsontree.Object:
		y, ok := b.(jsontree.Object)
		return ok && len(x) == len(y) && (len(x) == 0 || &x[0] == &y[0])
	default:
		return fmt.Sprint(a) == fmt.Sprint(b)
	}
}
