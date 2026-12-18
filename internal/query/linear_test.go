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
	"slices"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// chain makes an object with n nested members named a. The innermost member holds the number 1. The tree has n members
// below the root, and n+1 nodes.
func chain(n int) jsontree.Value {
	var v jsontree.Value = jsontree.Number("1")
	for range n {
		v = jsontree.Object{{Key: "a", Value: v}}
	}
	return v
}

// segmentCount is the number of segments of the query, with the segments in its filters [QRY-008]. A step of a
// comparison or of a match call counts as a segment.
func segmentCount(c *compiled) int {
	n := 0
	for _, st := range c.states {
		if st.accept {
			continue
		}
		n++
		if st.seg.sel.kind == selFilter {
			n += exprSegments(st.seg.sel.filter)
		}
	}
	return n
}

func exprSegments(e expr) int {
	n := 0
	switch e := e.(type) {
	case existsExpr:
		for _, s := range e {
			n++
			if s.sel.kind == selFilter {
				n += exprSegments(s.sel.filter)
			}
		}
	case notExpr:
		n = exprSegments(e.x)
	case andExpr:
		for _, t := range e {
			n += exprSegments(t)
		}
	case orExpr:
		for _, t := range e {
			n += exprSegments(t)
		}
	case equalsExpr:
		n = len(e.steps)
	case matchExpr:
		n = len(e.steps)
	}
	return n
}

// countNodes is the number of nodes of the tree.
func countNodes(tree jsontree.Value) int {
	n := 0
	jsontree.Walk(tree, func(jsontree.Path, jsontree.Value) { n++ })
	return n
}

// checkWork runs the query on the tree and checks the number of the nodes, the time, and that the number of children that
// the evaluator read is at most the number of nodes times the number of segments [QRY-008].
func checkWork(t *testing.T, text string, tree jsontree.Value, wantNodes int) {
	t.Helper()
	q := compile(t, text).(*compiled)
	start := time.Now()
	nodes, reads := q.selectCounting(tree)
	elapsed := time.Since(start)
	if len(nodes) != wantNodes {
		t.Errorf("%s selects %d nodes, want %d", text, len(nodes), wantNodes)
	}
	if elapsed > time.Second {
		t.Errorf("%s took %v, want less than one second", text, elapsed)
	}
	if limit := countNodes(tree) * segmentCount(q); reads > limit {
		t.Errorf("%s: the evaluator read %d children, want at most %d (%d nodes times %d segments)", text, reads, limit,
			countNodes(tree), segmentCount(q))
	}
	checkNodes(t, tree, nodes)
}

const sixDescendants = `$..['a']..['a']..['a']..['a']..['a']..['a']`

// TestSixDescendantSegmentsInADeepTree tests [QRY-008.01]. A selection that repeats work for each chain of nodes above a
// node takes a very long time on this tree.
func TestSixDescendantSegmentsInADeepTree(t *testing.T) {
	checkWork(t, sixDescendants, chain(300), 295)
}

// TestSixDescendantSegmentsAtTheLimitOfDepth runs the test of [QRY-008.01] on the tree of 1000 levels, which is the limit
// of [JTR-009].
func TestSixDescendantSegmentsAtTheLimitOfDepth(t *testing.T) {
	checkWork(t, sixDescendants, chain(1000), 995)
}

// TestFiltersInADeepTree checks the work of a filter with a nested filter and a wildcard, with the same count check.
func TestFiltersInADeepTree(t *testing.T) {
	for _, n := range []int{300, 1000} {
		tree := chain(n)
		// A node x with a child c, a child g of c, and a child of g: x is at a depth from 1 to n-3.
		checkWork(t, `$..[?@[*][?@[*]]]`, tree, n-3)
		// A filter in a filter in a filter: x is at a depth from 1 to n-5.
		checkWork(t, `$..[?@['a'][?@['a'][?@['a']]]]`, tree, n-5)
		// A comparison and a match call after a descendant segment.
		checkWork(t, `$..[?@['a'] == 'x' || match(@['a']['a'], 'x')]`, tree, 0)
		// The same filter twice in a union is not more work for each node than twice one filter.
		checkWork(t, `$..[?@['a']]..[?@['a']]`, tree, n-2)
	}
}

// TestUnionInADeepTree checks that the union of several queries reads each node once.
func TestUnionInADeepTree(t *testing.T) {
	tree := chain(1000)
	texts := []string{sixDescendants, `$..['a']..['a']`, `$..['a']`, `$..[*]`, `$..[?@['a']]`}
	q := compile(t, texts...).(*compiled)
	nodes, reads := q.selectCounting(tree)
	if len(nodes) != 1000 {
		t.Errorf("the union selects %d nodes, want 1000", len(nodes))
	}
	if limit := countNodes(tree) * segmentCount(q); reads > limit {
		t.Errorf("the evaluator read %d children, want at most %d", reads, limit)
	}
	// A union does not read more children than the queries one by one together.
	total := 0
	for _, text := range texts {
		_, r := compile(t, text).(*compiled).selectCounting(tree)
		total += r
	}
	if reads > total {
		t.Errorf("the union read %d children, and the queries read %d together", reads, total)
	}
	got := sortedPaths(nodes)
	if len(slices.Compact(slices.Clone(got))) != len(got) {
		t.Error("the union selects a node twice")
	}
}
