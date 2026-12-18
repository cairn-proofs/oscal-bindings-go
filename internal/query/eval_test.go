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
	"reflect"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// checkNodes checks that each node of the result is the node that the tree has at the location of the node.
func checkNodes(t testing.TB, tree jsontree.Value, nodes []Node) {
	t.Helper()
	for _, n := range nodes {
		if v, ok := nodeAt(tree, n.Path); !ok || !reflect.DeepEqual(v, n.Value) {
			t.Errorf("the node at %s is not the node that the tree has there", n.Path)
		}
	}
}

// TestSelectSegments tests [QRY-004.01] to [QRY-004.05], [QRY-004.11] and [QRY-004.12], and [QRY-006.01].
func TestSelectSegments(t *testing.T) {
	cases := []struct {
		name  string
		tree  string
		query string
		want  []string
	}{
		{"a name (QRY-004.01)", `{"a":1,"b":2}`, `$['a']`, []string{`$['a']`}},
		{"an index (QRY-004.02)", `[10,20,30]`, `$[1]`, []string{`$[1]`}},
		{"an index past the end (QRY-004.02)", `[10,20,30]`, `$[5]`, []string{}},
		{"a wildcard on an object (QRY-004.03)", `{"b":1,"a":2}`, `$[*]`, []string{`$['a']`, `$['b']`}},
		{"a wildcard on an array (QRY-004.03)", `[1,2]`, `$[*]`, []string{`$[0]`, `$[1]`}},
		{"a name on an array (QRY-004.04)", `[1]`, `$['a']`, []string{}},
		{"a descendant segment (QRY-004.05)", `{"a":1,"b":[{"a":2}],"c":{"a":{"a":3}}}`, `$..['a']`,
			[]string{`$['a']`, `$['b'][0]['a']`, `$['c']['a']`, `$['c']['a']['a']`}},
		{"the root (QRY-005.01)", `{"a":1}`, `$`, []string{`$`}},
		{"nested nodes (QRY-005.02)", `{"a":[{"a":1}]}`, `$..['a']`, []string{`$['a']`, `$['a'][0]['a']`}},
		{"two descendant segments reach one node twice (QRY-006.01)", `{"a":{"a":{"b":1}}}`, `$..['a']..['b']`,
			[]string{`$['a']['a']['b']`}},
		{"an index on an object (QRY-004.11)", `{"0":1}`, `$[0]`, []string{}},
		{"a wildcard on a scalar (QRY-004.12)", `1`, `$[*]`, []string{}},
		{"a filter on a scalar (QRY-004.12)", `1`, `$[?@['a']]`, []string{}},
		{"a filter on null", `null`, `$[?@]`, []string{}},
		{"a name, then an index", `{"a":[5,6,7]}`, `$['a'][2]`, []string{`$['a'][2]`}},
		{"a name that is not there", `{"a":1}`, `$['b']`, []string{}},
		{"the empty name", `{"":1,"a":2}`, `$['']`, []string{`$['']`}},
		{"a name with a quote in it", `{"a'b":1}`, `$["a'b"]`, []string{`$['a\'b']`}},
		{"a wildcard, then a name", `[{"a":1},{"a":2},{"b":3}]`, `$[*]['a']`, []string{`$[0]['a']`, `$[1]['a']`}},
		{"a wildcard on an empty array", `[]`, `$[*]`, []string{}},
		{"a wildcard on an empty object", `{}`, `$[*]`, []string{}},
		{"a descendant wildcard", `{"a":[1,{"b":2}]}`, `$..[*]`,
			[]string{`$['a']`, `$['a'][0]`, `$['a'][1]`, `$['a'][1]['b']`}},
		{"a descendant index", `[[1,2],[3,4]]`, `$..[1]`, []string{`$[1]`, `$[0][1]`, `$[1][1]`}},
		{"a descendant name on an object that has it at two levels", `{"a":{"a":1}}`, `$..['a']`, []string{`$['a']`, `$['a']['a']`}},
		{"a child segment after a descendant segment", `{"a":{"b":1},"c":{"a":{"b":2}}}`, `$..['a']['b']`,
			[]string{`$['a']['b']`, `$['c']['a']['b']`}},
		{"a descendant segment that ends at a leaf", `{"a":{"b":{"c":1}}}`, `$..['c']`, []string{`$['a']['b']['c']`}},
		{"a deep root with the same name below", `{"a":{"a":{"a":1}}}`, `$['a']['a']`, []string{`$['a']['a']`}},
		{"an index, then a descendant segment", `[{"x":1},{"x":2}]`, `$[1]..['x']`, []string{`$[1]['x']`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tree := parseTree(t, c.tree)
			nodes := compile(t, c.query).Select(tree)
			got := sortedPaths(nodes)
			if got == nil {
				got = []string{}
			}
			want := slices.Clone(c.want)
			slices.SortFunc(want, func(a, b string) int { return pathOrder(t, a, b) })
			if !slices.Equal(got, want) {
				t.Errorf("%s selects %q, want %q", c.query, got, want)
			}
			checkNodes(t, tree, nodes)
		})
	}
}

// pathOrder orders the two Normalized Paths with ComparePaths. The test lists its expected locations in any order.
func pathOrder(t testing.TB, a, b string) int {
	t.Helper()
	return ComparePaths(parseNormalizedPath(t, a), parseNormalizedPath(t, b))
}

// parseNormalizedPath reads a Normalized Path that the tests write: names in single quotes with the escapes \' and \\,
// and indexes.
func parseNormalizedPath(t testing.TB, s string) jsontree.Path {
	t.Helper()
	if len(s) == 0 || s[0] != '$' {
		t.Fatalf("bad path %q", s)
	}
	p := jsontree.Path{}
	for i := 1; i < len(s); {
		if s[i] != '[' {
			t.Fatalf("bad path %q", s)
		}
		i++
		if s[i] == '\'' {
			i++
			var name []byte
			for ; s[i] != '\''; i++ {
				if s[i] == '\\' {
					i++
				}
				name = append(name, s[i])
			}
			i++ // closing quote
			p = append(p, jsontree.Step{Name: string(name)})
		} else {
			j := i
			for s[j] != ']' {
				j++
			}
			n, err := strconv.Atoi(s[i:j])
			if err != nil {
				t.Fatalf("bad path %q", s)
			}
			p = append(p, jsontree.Step{Index: n, IsIndex: true})
			i = j
		}
		i++ // closing bracket
	}
	return p
}

// TestSelectFilters tests [QRY-004.06] to [QRY-004.10], [QRY-004.13].
func TestSelectFilters(t *testing.T) {
	cases := []struct {
		name  string
		tree  string
		query string
		want  []string
	}{
		{"an existence test (QRY-004.06)", `[{"isbn":"x"},{"t":1},{"isbn":null}]`, `$[?@['isbn']]`, []string{`$[0]`, `$[2]`}},
		{"a filter on the members of an object (QRY-004.07)", `{"x":{"a":1},"y":{}}`, `$[?@['a']]`, []string{`$['x']`}},
		{"a comparison (QRY-004.08)", `[{"k":"x"},{"k":"y"},{},{"k":1}]`, `$[?@['k'] == 'x']`, []string{`$[0]`}},
		{"a negation and a disjunction (QRY-004.09)", `[{},{"ns":"u"},{"ns":"v"}]`, `$[?!@['ns'] || @['ns'] == 'u']`,
			[]string{`$[0]`, `$[1]`}},
		{"a match of the full string (QRY-004.10)", `[{"h":"#a"},{"h":"x#a"},{"h":"#a\rb"},{"h":1}]`,
			`$[?match(@['h'], '#(.|\\n|\\r)*')]`, []string{`$[0]`, `$[2]`}},
		{"a filter after a descendant segment (QRY-004.13)", `{"x":{"a":1},"y":[{"a":2}]}`, `$..[?@['a']]`,
			[]string{`$['x']`, `$['y'][0]`}},
		{"a match is not a search", `[{"h":"abc"},{"h":"b"}]`, `$[?match(@['h'], 'b')]`, []string{`$[1]`}},
		{"a match of a non-string is false", `[{"h":["b"]},{"h":null},{"h":{"b":1}},{"h":"b"}]`, `$[?match(@['h'], '.*')]`,
			[]string{`$[3]`}},
		{"a comparison of a non-string is false", `[{"k":["x"]},{"k":{"x":1}},{"k":null},{"k":"x"}]`,
			`$[?@['k'] == 'x']`, []string{`$[3]`}},
		{"a comparison with a name that is missing is false", `[{"j":"x"}]`, `$[?@['k'] == 'x']`, []string{}},
		{"a comparison with an index step", `[["x","y"],["y","x"],[]]`, `$[?@[0] == 'x']`, []string{`$[0]`}},
		{"an index step on an object", `[{"0":"x"}]`, `$[?@[0] == 'x']`, []string{}},
		{"a comparison of the node itself", `["x","y",1]`, `$[?@ == 'y']`, []string{`$[1]`}},
		{"a comparison with two steps", `[{"a":{"b":"x"}},{"a":{"b":"y"}},{"a":1}]`, `$[?@['a']['b'] == 'x']`, []string{`$[0]`}},
		{"the literal is decoded", `[{"k":"a'b"},{"k":"a\"b"}]`, `$[?@['k'] == 'a\'b']`, []string{`$[0]`}},
		{"a match of the empty pattern", `[{"h":""},{"h":"a"}]`, `$[?match(@['h'], '')]`, []string{`$[0]`}},
		{"an existence test, then a name", `[{"a":{"b":1}},{"a":{}},{"c":1}]`, `$[?@['a']['b']]['a']`, []string{`$[0]['a']`}},
		{"a filter, then a filter", `[[{"a":1},{"b":1}],[{"b":2}],[]]`, `$[?@[0]][?@['a']]`, []string{`$[0][0]`}},
		{"a filter on the items of the selected node", `{"a":[{"k":1},{"k":2},{"j":3}]}`, `$['a'][?@['k']]`,
			[]string{`$['a'][0]`, `$['a'][1]`}},
		{"a filter on nodes that a descendant segment visits", `{"a":{"k":1,"b":{"k":2,"c":{"j":3}}}}`, `$..[?@['k']]`,
			[]string{`$['a']`, `$['a']['b']`}},
		{"an existence test with a wildcard on an object", `[{"p":{"q":1}},{"p":{}}]`, `$[?@['p'][*]]`, []string{`$[0]`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tree := parseTree(t, c.tree)
			nodes := compile(t, c.query).Select(tree)
			got := sortedPaths(nodes)
			want := slices.Clone(c.want)
			slices.SortFunc(want, func(a, b string) int { return pathOrder(t, a, b) })
			if !slices.Equal(got, want) {
				t.Errorf("%s selects %q, want %q", c.query, got, want)
			}
			checkNodes(t, tree, nodes)
		})
	}
}

// TestFilterNodeThatIsAlsoTheInputOfADescendantSegment checks a node that a filter selects, and that is also the input of
// a descendant segment of the same query.
func TestFilterNodeThatIsAlsoTheInputOfADescendantSegment(t *testing.T) {
	tree := `{"x":{"a":1,"y":{"b":2,"z":{"b":3}}},"w":{"y":{"b":4}}}`
	// The filter selects x. The descendant segment then starts at x.
	wantPaths(t, tree, []string{`$[?@['a']]..['b']`}, `$['x']['y']['b']`, `$['x']['y']['z']['b']`)
	// Each node that has k is selected by the filter, and it is the input of the next descendant segment.
	nested := `{"k":1,"c":{"k":2,"c":{"k":3,"v":"deep"}}}`
	wantPaths(t, nested, []string{`$..[?@['k']]..['v']`}, `$['c']['c']['v']`)
	wantPaths(t, nested, []string{`$..[?@['k']]`}, `$['c']`, `$['c']['c']`)
	wantPaths(t, nested, []string{`$..[?@['k']]..[?@['k']]`}, `$['c']['c']`)
}

// TestSelectedNodeHasItsOwnPath checks that the location of a node is a copy that the caller can keep and change.
func TestSelectedNodeHasItsOwnPath(t *testing.T) {
	tree := parseTree(t, `{"a":[1,2,3],"b":{"c":4}}`)
	nodes := compile(t, `$..[*]`).Select(tree)
	if len(nodes) != 6 {
		t.Fatalf("got %d nodes, want 6", len(nodes))
	}
	before := make([]string, len(nodes))
	for i, n := range nodes {
		before[i] = n.Path.String()
	}
	for _, n := range nodes {
		for i := range n.Path {
			n.Path[i] = jsontree.Step{Name: "changed"}
		}
	}
	again := compile(t, `$..[*]`).Select(tree)
	for i, n := range again {
		if n.Path.String() != before[i] {
			t.Errorf("the location %d is %s, want %s: the paths share memory", i, n.Path, before[i])
		}
	}
	root := compile(t, `$`).Select(tree)
	if len(root) != 1 || root[0].Path == nil || len(root[0].Path) != 0 {
		t.Errorf("the root has the location %#v, want an empty Path", root)
	}
}

// TestSelectWithNoRoot checks that a nil root has no nodes.
func TestSelectWithNoRoot(t *testing.T) {
	if nodes := compile(t, `$`).Select(nil); len(nodes) != 0 {
		t.Errorf("a nil root has %d nodes", len(nodes))
	}
}

// TestSelectInArrayThatHoldsOneNode checks the input of [CNS-007]: an array that holds only one context node.
func TestSelectInArrayThatHoldsOneNode(t *testing.T) {
	node := parseTree(t, `{"parts":[{"name":"x"}],"id":"c"}`)
	nodes := compile(t, `$[0]['parts'][?@['name'] == 'x']`, `$[0]['id']`).Select(jsontree.Array{node})
	if got, want := sortedPaths(nodes), []string{`$[0]['id']`, `$[0]['parts'][0]`}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestQueryIsSafeForManyGoroutines checks that one compiled query can select on several goroutines at one time. The
// test is useful with the race detector.
func TestQueryIsSafeForManyGoroutines(t *testing.T) {
	q := compile(t, `$..['a']..['b']`, `$[*]`, `$..[?@['a'] == 'x']`)
	tree := parseTree(t, `{"a":{"a":{"b":1},"b":"x"},"b":[{"a":"x"},{"a":"y"}]}`)
	want := sortedPaths(q.Select(tree))
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 200 {
				if got := sortedPaths(q.Select(tree)); !slices.Equal(got, want) {
					t.Errorf("got %q, want %q", got, want)
					return
				}
			}
		})
	}
	wg.Wait()
}

// bigArray makes an array of n null items.
func bigArray(n int) jsontree.Array {
	items := make(jsontree.Array, n)
	for i := range items {
		items[i] = jsontree.Null{}
	}
	return items
}

// TestIndexDoesNotEnumerateTheItems checks [QRY-008]: a query that has only name and index selectors does not read the
// children of an array that it does not select.
func TestIndexDoesNotEnumerateTheItems(t *testing.T) {
	array := bigArray(1_000_000)
	q := compile(t, `$[999999]`).(*compiled)
	nodes, reads := q.selectCounting(array)
	if got, want := sortedPaths(nodes), []string{`$[999999]`}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if reads > 2 {
		t.Errorf("the evaluator read %d children of an array of 1,000,000 items, want a small constant", reads)
	}
	// An index past the end reads no child. A union of indexes reads one child for each index.
	if nodes, reads := compile(t, `$[1000000]`).(*compiled).selectCounting(array); len(nodes) != 0 || reads != 0 {
		t.Errorf("an index past the end selects %d nodes and reads %d children, want none", len(nodes), reads)
	}
	union := compile(t, `$[0]`, `$[500000]`, `$[999999]`, `$[500000]`).(*compiled)
	if nodes, reads := union.selectCounting(array); len(nodes) != 3 || reads != 3 {
		t.Errorf("a union of three indexes selects %d nodes and reads %d children, want 3 and 3", len(nodes), reads)
	}
	// An index at two levels, and a name and an index in one tree.
	deep := jsontree.Object{{Key: "a", Value: jsontree.Array{jsontree.Null{}, array}}, {Key: "b", Value: array}}
	if nodes, reads := compile(t, `$['a'][1][999999]`).(*compiled).selectCounting(deep); len(nodes) != 1 || reads > 4 {
		t.Errorf("selects %d nodes and reads %d children, want 1 node and a small count", len(nodes), reads)
	}
}
