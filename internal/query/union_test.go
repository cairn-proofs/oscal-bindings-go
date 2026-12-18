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
)

// TestUnionSelectsEachNodeOnce tests [QRY-006.02] and [QRY-006.03].
func TestUnionSelectsEachNodeOnce(t *testing.T) {
	t.Run("two queries select the same node (QRY-006.02)", func(t *testing.T) {
		wantPaths(t, `{"a":1}`, []string{`$['a']`, `$[*]`}, `$['a']`)
	})
	t.Run("two queries that name the same member (QRY-006.03)", func(t *testing.T) {
		wantPaths(t, `{"a":1}`, []string{`$['a']`, `$["a"]`}, `$['a']`)
	})
	t.Run("the same query twice", func(t *testing.T) {
		wantPaths(t, `{"a":[1,2]}`, []string{`$..[*]`, `$..[*]`}, `$['a']`, `$['a'][0]`, `$['a'][1]`)
	})
	t.Run("a node that three queries select", func(t *testing.T) {
		wantPaths(t, `{"a":{"b":1}}`, []string{`$['a']['b']`, `$..['b']`, `$[*][*]`, `$[?@['b']]['b']`}, `$['a']['b']`)
	})
	t.Run("queries that select different nodes", func(t *testing.T) {
		wantPaths(t, `{"a":1,"b":2}`, []string{`$['a']`, `$['b']`}, `$['a']`, `$['b']`)
	})
	t.Run("the root, and a node below it", func(t *testing.T) {
		wantPaths(t, `{"a":1}`, []string{`$`, `$['a']`, `$`}, `$`, `$['a']`)
	})
	t.Run("an index and a wildcard on an array", func(t *testing.T) {
		wantPaths(t, `[1,2,3]`, []string{`$[1]`, `$[*]`, `$[2]`}, `$[0]`, `$[1]`, `$[2]`)
	})
	t.Run("two indexes that find one item", func(t *testing.T) {
		wantPaths(t, `[1,2,3]`, []string{`$[1]`, `$[1]`}, `$[1]`)
	})
}

// unionPool is a set of queries that the union test combines.
var unionPool = []string{
	`$`, `$['a']`, `$["a"]`, `$['b']`, `$[0]`, `$[1]`, `$[*]`, `$[*][*]`, `$['a'][0]`, `$['a'][*]`, `$..['a']`, `$..['b']`,
	`$..[0]`, `$..[*]`, `$..['a']..['b']`, `$[?@['a']]`, `$..[?@['b']]`, `$[?@['k'] == 'x']['v']`, `$..[?@['k'] == 'x']`,
	`$['a'][?@['b']]`, `$[?!@['a'] || @['b'] == 'x']`, `$..[?match(@['k'], 'x|y')]..['v']`, `$[*]['a']`, `$['a']['a']['b']`,
}

const unionTree = `{"a":[{"b":"x","k":"x","v":1},{"b":{"b":2},"a":{"a":{"b":3}}},[4,5]],"b":{"a":{"b":"y","k":"y"},"k":"x","v":6},` +
	`"k":"x","v":7,"c":[[{"a":0}],{"a":[{"b":"x"}]}]}`

// TestUnionEqualsTheUnionOfTheResults tests [QRY-006]: the union of N queries selects the nodes that the union of the N
// results has, once each. The test combines the queries of a pool, two and three at a time, and the whole pool.
func TestUnionEqualsTheUnionOfTheResults(t *testing.T) {
	tree := parseTree(t, unionTree)
	single := make([]map[string]bool, len(unionPool))
	for i, text := range unionPool {
		single[i] = map[string]bool{}
		for _, p := range sortedPaths(compile(t, text).Select(tree)) {
			single[i][p] = true
		}
	}
	check := func(members []int) {
		t.Helper()
		texts := make([]string, len(members))
		want := map[string]bool{}
		for i, m := range members {
			texts[i] = unionPool[m]
			for p := range single[m] {
				want[p] = true
			}
		}
		nodes := compile(t, texts...).Select(tree)
		got := sortedPaths(nodes)
		if len(got) != len(want) {
			t.Fatalf("the union of %q selects %d nodes, the union of the results has %d", texts, len(got), len(want))
		}
		for _, p := range got {
			if !want[p] {
				t.Fatalf("the union of %q selects %s, and no query selects it alone", texts, p)
			}
		}
		if len(slices.Compact(slices.Clone(got))) != len(got) {
			t.Fatalf("the union of %q selects a node twice", texts)
		}
		checkNodes(t, tree, nodes)
	}
	n := len(unionPool)
	for i := range n {
		check([]int{i})
		for j := i + 1; j < n; j++ {
			check([]int{i, j})
			for k := j + 1; k < n; k++ {
				check([]int{i, j, k})
			}
		}
	}
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	check(all)
	slices.Reverse(all)
	check(all)
}
