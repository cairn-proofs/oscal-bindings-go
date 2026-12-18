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
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// path builds a Path from steps. An int is an index, and a string is a name.
func path(steps ...any) jsontree.Path {
	p := jsontree.Path{}
	for _, s := range steps {
		switch s := s.(type) {
		case int:
			p = append(p, jsontree.Step{Index: s, IsIndex: true})
		case string:
			p = append(p, jsontree.Step{Name: s})
		default:
			panic("path: a step is an int or a string")
		}
	}
	return p
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// TestComparePaths tests [QRY-007.01] and the scenarios of [CNS-026]: each case gives the order of a and b.
func TestComparePaths(t *testing.T) {
	// The code points U+FF5E and U+1F600. UTF-16 puts the second before the first. Code points put the first first.
	ff5e, grin := string(rune(0xFF5E)), string(rune(0x1F600))
	cases := []struct {
		name string
		a, b jsontree.Path
		want int
	}{
		{"two equal locations (QRY-007.01)", path("a", 1), path("a", 1), 0},
		{"two empty locations", path(), path(), 0},
		{"two indexes (CNS-026.01)", path(2), path(10), -1},
		{"two indexes, in a deeper step", path("a", 10, "b"), path("a", 2, "b"), 1},
		{"the names a and B (CNS-026.02)", path("a"), path("B"), 1},
		{"two names outside the Basic Multilingual Plane (CNS-026.03)", path(ff5e), path(grin), -1},
		{"a prefix (CNS-026.04)", path("a"), path("a", "b"), -1},
		{"a prefix, reversed", path("a", "b"), path("a"), 1},
		{"an empty location and a longer location", path(), path("a"), -1},
		{"an empty location and an index", path(0), path(), 1},
		{"the first difference decides", path("a", 5, "z"), path("b", 1, "a"), -1},
		{"a name that is a prefix of another name", path("ab"), path("abc"), -1},
		{"the empty name", path(""), path("a"), -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := sign(ComparePaths(c.a, c.b)); got != c.want {
				t.Errorf("ComparePaths(%s, %s) is %d, want %d", c.a, c.b, got, c.want)
			}
			if got := sign(ComparePaths(c.b, c.a)); got != -c.want {
				t.Errorf("ComparePaths(%s, %s) is %d, want %d", c.b, c.a, got, -c.want)
			}
		})
	}
}

// TestQueryDoesNotDecideTheOrder tests [QRY-007.02]: the nodes that $..['a'] and $[*] select, sorted together, are in
// the same order for each order of the input.
func TestQueryDoesNotDecideTheOrder(t *testing.T) {
	tree := parseTree(t, `{"a":{"a":[1,{"a":2}],"b":3},"b":[{"a":4},5],"c":{"a":6}}`)
	both := slices.Concat(compile(t, `$..['a']`).Select(tree), compile(t, `$[*]`).Select(tree))
	want := slices.Compact(sortedPaths(both))
	// A node that both queries select is twice in the input. If none is, the test checks little.
	if len(both) <= len(want) {
		t.Fatalf("the results hold %d nodes and %d locations, so no node is in both results", len(both), len(want))
	}
	rng := rand.New(rand.NewPCG(7, 7))
	for round := 0; round < 50; round++ {
		shuffled := slices.Clone(both)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		got := slices.Compact(sortedPaths(shuffled))
		if !slices.Equal(got, want) {
			t.Fatalf("round %d: got %q, want %q", round, got, want)
		}
	}
}

// TestComparePathsPanicsForOtherKinds checks the panic for an index and a name at one position.
func TestComparePathsPanicsForOtherKinds(t *testing.T) {
	for _, pair := range [][2]jsontree.Path{
		{path(0), path("a")},
		{path("a", 0), path("a", "b")},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("ComparePaths(%s, %s) does not panic", pair[0], pair[1])
				}
			}()
			ComparePaths(pair[0], pair[1])
		}()
	}
	// A difference before the step of the other kind decides the order, so there is no panic.
	if got := ComparePaths(path("a", 0), path("b", "x")); got >= 0 {
		t.Errorf("got %d, want a negative number", got)
	}
}

// codePointNames are the names that the random trees use. They hold characters of both sides of U+FFFF.
var codePointNames = []string{"a", "B", "ab", "", "z", "0", "10", "2", string(rune(0xFF5E)), string(rune(0x1F600)),
	string(rune(0xE9)), string(rune(0x10FFFF)), string(rune(0xD7FF)), string(rune(0xE000))}

// randomTree makes a tree of random arrays and objects. The names of one object are all different.
func randomTree(rng *rand.Rand, depth int) jsontree.Value {
	if depth == 0 || rng.IntN(4) == 0 {
		return jsontree.Number(strconv.Itoa(rng.IntN(100)))
	}
	if rng.IntN(2) == 0 {
		items := make(jsontree.Array, rng.IntN(13))
		for i := range items {
			items[i] = randomTree(rng, depth-1)
		}
		return items
	}
	names := slices.Clone(codePointNames)
	rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	members := make(jsontree.Object, rng.IntN(6))
	for i := range members {
		members[i] = jsontree.Member{Key: names[i], Value: randomTree(rng, depth-1)}
	}
	return members
}

// referenceCompare is an order that the test writes without ComparePaths. It compares the code points of a name as
// numbers, and an index as a number.
func referenceCompare(a, b jsontree.Path) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i].IsIndex {
			if a[i].Index != b[i].Index {
				return a[i].Index - b[i].Index
			}
			continue
		}
		ra, rb := []rune(a[i].Name), []rune(b[i].Name)
		for j := 0; j < len(ra) && j < len(rb); j++ {
			if ra[j] != rb[j] {
				return int(ra[j]) - int(rb[j])
			}
		}
		if len(ra) != len(rb) {
			return len(ra) - len(rb)
		}
	}
	return len(a) - len(b)
}

// TestComparePathsSortsRandomLocations sorts 1000 locations of a generated tree. The result is the same for each order
// of the input, and it equals the order of a reference that compares code points.
func TestComparePathsSortsRandomLocations(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	var locations []jsontree.Path
	for len(locations) < 1000 { // the locations of one tree, so that no two of them have an index and a name at one step
		locations = locations[:0]
		jsontree.Walk(randomTree(rng, 7), func(p jsontree.Path, _ jsontree.Value) {
			locations = append(locations, slices.Clone(p))
		})
	}
	locations = locations[:1000]

	want := slices.Clone(locations)
	slices.SortFunc(want, referenceCompare)
	for round := 0; round < 20; round++ {
		got := slices.Clone(locations)
		rng.Shuffle(len(got), func(i, j int) { got[i], got[j] = got[j], got[i] })
		slices.SortFunc(got, ComparePaths)
		for i := range got {
			if got[i].String() != want[i].String() {
				t.Fatalf("round %d: position %d is %s, the reference has %s", round, i, got[i], want[i])
			}
		}
	}
	// The order is consistent: each pair has opposite signs, and no two different locations are equal.
	for i := 0; i < len(locations); i += 7 {
		for j := 0; j < len(locations); j += 11 {
			x, y := ComparePaths(locations[i], locations[j]), ComparePaths(locations[j], locations[i])
			if sign(x) != -sign(y) {
				t.Fatalf("the order of %s and %s is not antisymmetric", locations[i], locations[j])
			}
			if (x == 0) != (locations[i].String() == locations[j].String()) {
				t.Fatalf("%s and %s: equal order and equal location differ", locations[i], locations[j])
			}
		}
	}
}
