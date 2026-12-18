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
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// This file holds a differential test of the automaton. A reference evaluator selects segment by segment, as RFC 9535
// describes, and it removes duplicates by the text of the location. A generator makes trees, queries and unions of the
// supported syntax. The query text and the reference form both come from the generator, so the test also checks the
// compiler. The generator uses few names, so that a descendant segment often reaches one node by several routes.

type refNode struct {
	v    jsontree.Value
	path jsontree.Path
}

// children returns the children of a node, with their locations.
func children(n refNode) []refNode {
	var out []refNode
	switch v := n.v.(type) {
	case jsontree.Array:
		for i, item := range v {
			out = append(out, refNode{item, append(slices.Clone(n.path), jsontree.Step{Index: i, IsIndex: true})})
		}
	case jsontree.Object:
		for _, m := range v {
			out = append(out, refNode{m.Value, append(slices.Clone(n.path), jsontree.Step{Name: m.Key})})
		}
	}
	return out
}

// descendantsOrSelf returns the node and all its descendants.
func descendantsOrSelf(n refNode) []refNode {
	out := []refNode{n}
	for _, c := range children(n) {
		out = append(out, descendantsOrSelf(c)...)
	}
	return out
}

// refSelector is a selector in the reference form.
type refSelector struct {
	kind   string // "name", "index", "*" or "filter"
	name   string
	index  int
	filter refExpr
}

type refSegment struct {
	descendant bool
	sel        refSelector
}

// apply returns the children of the input that the selector selects.
func (s refSelector) apply(in refNode) []refNode {
	var out []refNode
	for _, c := range children(in) {
		last := c.path[len(c.path)-1]
		switch s.kind {
		case "name":
			if !last.IsIndex && last.Name == s.name {
				out = append(out, c)
			}
		case "index":
			if last.IsIndex && last.Index == s.index {
				out = append(out, c)
			}
		case "*":
			out = append(out, c)
		case "filter":
			if s.filter.eval(c) {
				out = append(out, c)
			}
		}
	}
	return out
}

// refSelect selects from the input segment by segment. After each segment, it removes the nodes that have the same
// location as an earlier node, so the result has each node once.
func refSelect(input refNode, segs []refSegment) []refNode {
	current := []refNode{input}
	for _, seg := range segs {
		var next []refNode
		seen := map[string]bool{}
		for _, n := range current {
			inputs := []refNode{n}
			if seg.descendant {
				inputs = descendantsOrSelf(n)
			}
			for _, in := range inputs {
				for _, c := range seg.sel.apply(in) {
					if loc := c.path.String(); !seen[loc] {
						seen[loc] = true
						next = append(next, c)
					}
				}
			}
		}
		current = next
	}
	return current
}

// refPaths selects with each query, and returns the sorted locations of the union, with no duplicate.
func refPaths(root jsontree.Value, queries ...[]refSegment) []string {
	set := map[string]bool{}
	for _, segs := range queries {
		for _, n := range refSelect(refNode{root, jsontree.Path{}}, segs) {
			set[n.path.String()] = true
		}
	}
	paths := make([]string, 0, len(set))
	for p := range set {
		paths = append(paths, p)
	}
	slices.SortFunc(paths, func(a, b string) int { return pathOrder(nil2t{}, a, b) })
	return paths
}

// nil2t is a testing.TB that fails by panic. It lets refPaths use pathOrder outside a test function.
type nil2t struct{ testing.TB }

func (nil2t) Helper()                      {}
func (nil2t) Fatalf(f string, args ...any) { panic(fmt.Sprintf(f, args...)) }

// refExpr is a filter expression in the reference form, with its text.
type refExpr interface {
	eval(n refNode) bool
	text() string
}

type (
	refExists []refSegment
	refNot    struct{ x refExpr }
	refAnd    []refExpr
	refOr     []refExpr
	refEquals struct {
		steps       []refSelector
		lit         string
		literalLeft bool
	}
	refMatch struct {
		steps   []refSelector
		pattern string // an I-Regexp from matchPatterns
		re      *regexp.Regexp
	}
)

func (x refExists) eval(n refNode) bool { return len(refSelect(n, x)) > 0 }

func (x refNot) eval(n refNode) bool { return !x.x.eval(n) }

func (x refAnd) eval(n refNode) bool {
	for _, t := range x {
		if !t.eval(n) {
			return false
		}
	}
	return true
}

func (x refOr) eval(n refNode) bool {
	for _, t := range x {
		if t.eval(n) {
			return true
		}
	}
	return false
}

// stringAt follows the steps from n, and returns the string that it finds.
func stringAt(n refNode, steps []refSelector) (string, bool) {
	segs := make([]refSegment, len(steps))
	for i, s := range steps {
		segs[i] = refSegment{sel: s}
	}
	found := refSelect(n, segs)
	if len(found) != 1 {
		return "", false
	}
	s, ok := found[0].v.(jsontree.String)
	return string(s), ok
}

func (x refEquals) eval(n refNode) bool {
	s, ok := stringAt(n, x.steps)
	return ok && s == x.lit
}

func (x refMatch) eval(n refNode) bool {
	s, ok := stringAt(n, x.steps)
	return ok && x.re.MatchString(s)
}

// matchPatterns are I-Regexp patterns, each with the same meaning as a pattern of Go that has the anchors \A and \z.
var matchPatterns = []string{`x`, `x|y`, `[xy]+`, `.*`, `[a-c]{2}`, `(x|a)b?`, `[^x]`, ``}

var stringPool = []string{"x", "y", "xy", "yy", "a", "ab", "", "bb", "xx", "c"}

var namePool = []string{"a", "b", "c"}

func (x refExists) text() string { return "@" + segmentsText(x) }

func (x refNot) text() string {
	switch x.x.(type) {
	case refExists, refMatch:
		return "!" + x.x.text()
	}
	return "!(" + x.x.text() + ")"
}

func (x refAnd) text() string {
	parts := make([]string, len(x))
	for i, t := range x {
		parts[i] = t.text()
		if _, isOr := t.(refOr); isOr {
			parts[i] = "(" + parts[i] + ")"
		}
	}
	return strings.Join(parts, " && ")
}

func (x refOr) text() string {
	parts := make([]string, len(x))
	for i, t := range x {
		parts[i] = t.text()
	}
	return strings.Join(parts, " || ")
}

func (x refEquals) text() string {
	q := "@" + selectorsText(x.steps)
	if x.literalLeft {
		return quote(x.lit) + " == " + q
	}
	return q + " == " + quote(x.lit)
}

func (x refMatch) text() string {
	// A backslash in the pattern needs no escape: the patterns of the list have none.
	return "match(@" + selectorsText(x.steps) + ", " + quote(x.pattern) + ")"
}

func quote(s string) string {
	if len(s)%2 == 0 {
		return "'" + s + "'"
	}
	return `"` + s + `"`
}

func selectorsText(steps []refSelector) string {
	var b strings.Builder
	for _, s := range steps {
		fmt.Fprintf(&b, "[%s]", s.text())
	}
	return b.String()
}

func (s refSelector) text() string {
	switch s.kind {
	case "name":
		return quote(s.name)
	case "index":
		return strconv.Itoa(s.index)
	case "*":
		return "*"
	}
	return "?" + s.filter.text()
}

func segmentsText(segs []refSegment) string {
	var b strings.Builder
	for _, seg := range segs {
		if seg.descendant {
			b.WriteString("..")
		}
		fmt.Fprintf(&b, "[%s]", seg.sel.text())
	}
	return b.String()
}

// generator makes the trees and the queries from one seeded source.
type generator struct{ rng *rand.Rand }

func (g generator) pick(list []string) string { return list[g.rng.IntN(len(list))] }

func (g generator) tree(depth int) jsontree.Value {
	if depth == 0 || g.rng.IntN(5) == 0 {
		switch g.rng.IntN(6) {
		case 0:
			return jsontree.Number(strconv.Itoa(g.rng.IntN(3)))
		case 1:
			return jsontree.Null{}
		default:
			return jsontree.String(g.pick(stringPool))
		}
	}
	if g.rng.IntN(3) == 0 {
		items := make(jsontree.Array, g.rng.IntN(4))
		for i := range items {
			items[i] = g.tree(depth - 1)
		}
		return items
	}
	names := slices.Clone(namePool)
	g.rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	members := make(jsontree.Object, g.rng.IntN(len(names)+1))
	for i := range members {
		members[i] = jsontree.Member{Key: names[i], Value: g.tree(depth - 1)}
	}
	return members
}

// plainSelector makes a name selector or an index selector.
func (g generator) plainSelector() refSelector {
	if g.rng.IntN(4) == 0 {
		return refSelector{kind: "index", index: g.rng.IntN(3)}
	}
	return refSelector{kind: "name", name: g.pick(namePool)}
}

func (g generator) selector(filterDepth int) refSelector {
	switch n := g.rng.IntN(20); {
	case n < 8:
		return refSelector{kind: "name", name: g.pick(namePool)}
	case n < 12:
		return refSelector{kind: "index", index: g.rng.IntN(3)}
	case n < 16:
		return refSelector{kind: "*"}
	default:
		if filterDepth == 0 {
			return refSelector{kind: "*"}
		}
		return refSelector{kind: "filter", filter: g.expr(filterDepth - 1)}
	}
}

// segments makes a query. A relative query of a filter has child segments only. A query that is plain has only name and
// index selectors and child segments.
func (g generator) segments(maxLen, filterDepth int, descendants, plain bool) []refSegment {
	segs := make([]refSegment, g.rng.IntN(maxLen+1))
	for i := range segs {
		if plain {
			segs[i] = refSegment{sel: g.plainSelector()}
			continue
		}
		segs[i] = refSegment{descendant: descendants && g.rng.IntN(10) < 4, sel: g.selector(filterDepth)}
	}
	return segs
}

func (g generator) plainSteps() []refSelector {
	steps := make([]refSelector, g.rng.IntN(3))
	for i := range steps {
		steps[i] = g.plainSelector()
	}
	return steps
}

func (g generator) expr(depth int) refExpr {
	n := g.rng.IntN(12)
	if depth == 0 && n >= 6 {
		n = g.rng.IntN(6) // at depth 0, only the forms that have no expression inside
	}
	switch {
	case n < 3:
		return refExists(g.segments(2, depth, false, false))
	case n < 5:
		return refEquals{steps: g.plainSteps(), lit: g.pick(stringPool), literalLeft: g.rng.IntN(2) == 0}
	case n < 6:
		pattern := g.pick(matchPatterns)
		return refMatch{steps: g.plainSteps(), pattern: pattern, re: regexp.MustCompile(`\A(?:` + pattern + `)\z`)}
	case n < 8:
		inner := g.expr(depth - 1)
		switch inner.(type) {
		case refEquals:
			return refNot{refExists(g.segments(2, depth, false, false))}
		}
		return refNot{inner}
	case n < 10:
		terms := make(refAnd, 2+g.rng.IntN(2))
		for i := range terms {
			terms[i] = g.expr(depth - 1)
		}
		return terms
	default:
		terms := make(refOr, 2+g.rng.IntN(2))
		for i := range terms {
			terms[i] = g.expr(depth - 1)
		}
		return terms
	}
}

func (g generator) query() []refSegment { return g.segments(4, 2, true, false) }

// related makes a query that selects some of the same nodes as segs: it changes one segment to a wildcard or to a
// descendant segment, or it cuts the query short, or it names another member.
func (g generator) related(segs []refSegment) []refSegment {
	out := slices.Clone(segs)
	if len(out) == 0 {
		return out
	}
	i := g.rng.IntN(len(out))
	switch g.rng.IntN(4) {
	case 0:
		out[i].sel = refSelector{kind: "*"}
	case 1:
		out[i].descendant = true
	case 2:
		out = out[:i]
	default:
		out[i].sel = g.plainSelector()
	}
	return out
}

func (g generator) plainQuery() []refSegment { return g.segments(4, 0, false, true) }

// hasHigher reports whether the query has a wildcard, a filter or a descendant segment.
func hasHigher(segs []refSegment) bool {
	return slices.ContainsFunc(segs, func(s refSegment) bool { return s.descendant || s.sel.kind == "*" || s.sel.kind == "filter" })
}

func renderTree(v jsontree.Value) string {
	switch v := v.(type) {
	case jsontree.Array:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = renderTree(item)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case jsontree.Object:
		parts := make([]string, len(v))
		for i, m := range v {
			parts[i] = strconv.Quote(m.Key) + ":" + renderTree(m.Value)
		}
		return "{" + strings.Join(parts, ",") + "}"
	case jsontree.String:
		return strconv.Quote(string(v))
	case jsontree.Number:
		return string(v)
	}
	return "null"
}

// TestAutomatonAgainstTheReference compares the automaton with the reference evaluator on 2,000 trees. Each tree gets
// single queries, and unions of two and three queries. A union holds a query of names and indexes and a query that has a
// wildcard, a filter or a descendant segment, in about half of the cases.
func TestAutomatonAgainstTheReference(t *testing.T) {
	g := generator{rand.New(rand.NewPCG(20260101, 9535))}
	selected, nonEmpty, unions, overlaps := 0, 0, 0, 0
	for range 2000 {
		tree := g.tree(5)
		var groups [][][]refSegment
		for range 3 {
			groups = append(groups, [][]refSegment{g.query()})
		}
		for range 2 {
			groups = append(groups, [][]refSegment{g.plainQuery(), g.query()})
		}
		for range 2 {
			plain := g.plainQuery()
			groups = append(groups, [][]refSegment{plain, g.related(plain)})
			other := g.query()
			groups = append(groups, [][]refSegment{other, g.related(other)})
		}
		groups = append(groups, [][]refSegment{g.query(), g.query(), g.query()})
		groups = append(groups, [][]refSegment{g.plainQuery(), g.plainQuery(), g.query()})
		for _, queries := range groups {
			texts := make([]string, len(queries))
			for i, segs := range queries {
				texts[i] = "$" + segmentsText(segs)
			}
			q, err := Compile(texts...)
			if err != nil {
				t.Fatalf("Compile(%q): %v", texts, err)
			}
			nodes := q.Select(tree)
			got := sortedPaths(nodes)
			want := refPaths(tree, queries...)
			if !slices.Equal(got, want) {
				t.Fatalf("the union of %q on %s\nautomaton: %q\nreference: %q", texts, renderTree(tree), got, want)
			}
			checkNodes(t, tree, nodes)
			selected += len(got)
			if len(got) > 0 {
				nonEmpty++
			}
			if len(queries) > 1 {
				unions++
				// An overlap: the queries together select more nodes than the union holds, so the union removed some.
				sum := 0
				for _, segs := range queries {
					sum += len(refPaths(tree, segs))
				}
				if sum > len(got) {
					overlaps++
				}
			}
		}
	}
	t.Logf("%d nodes selected in all, %d queries and unions select a node, %d unions, %d unions with an overlap",
		selected, nonEmpty, unions, overlaps)
	// The generator must select nodes often, and it must make overlaps, or the test checks little.
	if nonEmpty < 7000 || selected < 10000 {
		t.Errorf("%d queries and unions select a node, %d nodes in all: the generator needs a change", nonEmpty, selected)
	}
	if overlaps < 1000 {
		t.Errorf("%d of %d unions have an overlap, want at least 1,000: the generator needs a change", overlaps, unions)
	}
}

// TestGeneratorMakesUnionsOfBothKinds checks that the generator gives the unions that the test needs: a query of names
// and indexes together with a query that has a wildcard, a filter or a descendant segment.
func TestGeneratorMakesUnionsOfBothKinds(t *testing.T) {
	g := generator{rand.New(rand.NewPCG(1, 1))}
	mixed := 0
	for range 200 {
		if hasHigher(g.query()) && !hasHigher(g.plainQuery()) {
			mixed++
		}
	}
	if mixed < 50 {
		t.Errorf("only %d of 200 pairs mix a plain query and a query with a wildcard, a filter or a descendant segment", mixed)
	}
}
