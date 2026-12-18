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

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// The tests of this file use the examples of RFC 9535 that the supported syntax can state. The RFC writes most queries in
// the shorthand form, such as $.store.book[*].author. The engine does not compile that form, so each query is in the
// bracket form. The expected nodes are the nodes that the RFC lists for the example.

// bookstore is the document of section 1.5 of RFC 9535.
const bookstore = `{ "store": {
    "book": [
      { "category": "reference", "author": "Nigel Rees", "title": "Sayings of the Century", "price": 8.95 },
      { "category": "fiction", "author": "Evelyn Waugh", "title": "Sword of Honour", "price": 12.99 },
      { "category": "fiction", "author": "Herman Melville", "title": "Moby Dick", "isbn": "0-553-21311-3", "price": 8.99 },
      { "category": "fiction", "author": "J. R. R. Tolkien", "title": "The Lord of the Rings", "isbn": "0-395-19395-8",
        "price": 22.99 }
    ],
    "bicycle": { "color": "red", "price": 399 }
  }
}`

// rfcCase is an example of RFC 9535: a query on a document, and the locations of the nodes that the RFC lists.
type rfcCase struct {
	rfc   string // the query as the RFC writes it
	query string // the query in the bracket form
	want  []string
}

func runRFCCases(t *testing.T, document string, cases []rfcCase) {
	t.Helper()
	tree := parseTree(t, document)
	for _, c := range cases {
		t.Run(c.rfc, func(t *testing.T) {
			nodes := compile(t, c.query).Select(tree)
			want := slices.Clone(c.want)
			slices.SortFunc(want, func(a, b string) int { return pathOrder(t, a, b) })
			got := sortedPaths(nodes)
			if got == nil {
				got = []string{}
			}
			if want == nil {
				want = []string{}
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s selects %q, want %q", c.query, got, want)
			}
			checkNodes(t, tree, nodes)
		})
	}
}

// allBelowTheRoot returns the locations of all nodes of the tree except the root.
func allBelowTheRoot(t *testing.T, document string) []string {
	t.Helper()
	var locations []string
	jsontree.Walk(parseTree(t, document), func(p jsontree.Path, _ jsontree.Value) {
		if len(p) > 0 {
			locations = append(locations, p.String())
		}
	})
	return locations
}

// TestRFC9535Bookstore uses the queries of section 1.5 that the supported syntax states.
func TestRFC9535Bookstore(t *testing.T) {
	runRFCCases(t, bookstore, []rfcCase{
		{`$.store.book[*].author`, `$['store']['book'][*]['author']`, []string{
			`$['store']['book'][0]['author']`, `$['store']['book'][1]['author']`,
			`$['store']['book'][2]['author']`, `$['store']['book'][3]['author']`}},
		{`$..author`, `$..['author']`, []string{
			`$['store']['book'][0]['author']`, `$['store']['book'][1]['author']`,
			`$['store']['book'][2]['author']`, `$['store']['book'][3]['author']`}},
		{`$.store.*`, `$['store'][*]`, []string{`$['store']['book']`, `$['store']['bicycle']`}},
		{`$.store..price`, `$['store']..['price']`, []string{
			`$['store']['book'][0]['price']`, `$['store']['book'][1]['price']`, `$['store']['book'][2]['price']`,
			`$['store']['book'][3]['price']`, `$['store']['bicycle']['price']`}},
		{`$..book[2]`, `$..['book'][2]`, []string{`$['store']['book'][2]`}},
		{`$..book[2].author`, `$..['book'][2]['author']`, []string{`$['store']['book'][2]['author']`}},
		{`$..book[2].publisher`, `$..['book'][2]['publisher']`, nil},
		{`$..book[?@.isbn]`, `$..['book'][?@['isbn']]`, []string{`$['store']['book'][2]`, `$['store']['book'][3]`}},
		{`$..*`, `$..[*]`, allBelowTheRoot(t, bookstore)},
		// Queries that the RFC does not list, and that use a comparison with a string.
		{`$..book[?@.category == 'reference'].title`, `$..['book'][?@['category'] == 'reference']['title']`,
			[]string{`$['store']['book'][0]['title']`}},
		{`$..book[?@.category == 'fiction' && @.isbn].title`, `$..['book'][?@['category'] == 'fiction' && @['isbn']]['title']`,
			[]string{`$['store']['book'][2]['title']`, `$['store']['book'][3]['title']`}},
	})
	t.Run("the value of the author of the third book", func(t *testing.T) {
		nodes := compile(t, `$..['book'][2]['author']`).Select(parseTree(t, bookstore))
		if len(nodes) != 1 || nodes[0].Value != jsontree.String("Herman Melville") {
			t.Errorf("got %#v, want the string Herman Melville", nodes)
		}
	})
}

// TestRFC9535NameSelector uses the examples of section 2.3.1.3.
func TestRFC9535NameSelector(t *testing.T) {
	runRFCCases(t, `{"o": {"j j": {"k k": 3}}, "'": {"@": 2}}`, []rfcCase{
		{`$.o['j j']`, `$['o']['j j']`, []string{`$['o']['j j']`}},
		{`$.o['j j']['k k']`, `$['o']['j j']['k k']`, []string{`$['o']['j j']['k k']`}},
		{`$["'"]["@"]`, `$["'"]["@"]`, []string{`$['\'']['@']`}},
	})
}

// TestRFC9535WildcardSelector uses the examples of section 2.3.2.3.
func TestRFC9535WildcardSelector(t *testing.T) {
	runRFCCases(t, `{"o": {"j": 1, "k": 2}, "a": [5, 3]}`, []rfcCase{
		{`$[*]`, `$[*]`, []string{`$['o']`, `$['a']`}},
		{`$.o[*]`, `$['o'][*]`, []string{`$['o']['j']`, `$['o']['k']`}},
		{`$.a[*]`, `$['a'][*]`, []string{`$['a'][0]`, `$['a'][1]`}},
	})
}

// TestRFC9535IndexSelector uses the example of section 2.3.3.3 that has no negative index.
func TestRFC9535IndexSelector(t *testing.T) {
	runRFCCases(t, `["a", "b"]`, []rfcCase{
		{`$[1]`, `$[1]`, []string{`$[1]`}},
		{`$[0]`, `$[0]`, []string{`$[0]`}},
		{`$[2]`, `$[2]`, nil},
	})
}

// filterDocument is the document of section 2.3.5.3 of RFC 9535.
const filterDocument = `{"a": [3, 5, 1, 2, 4, 6, {"b": "j"}, {"b": "k"}, {"b": {}}, {"b": "kilo"}],
  "o": {"p": 1, "q": 2, "r": 3, "s": 5, "t": {"u": 6}}, "e": "f"}`

// TestRFC9535FilterSelector uses the examples of section 2.3.5.3 that use no number, no comparison but ==, and no function
// but match.
func TestRFC9535FilterSelector(t *testing.T) {
	runRFCCases(t, filterDocument, []rfcCase{
		{`$.a[?@.b == 'kilo']`, `$['a'][?@['b'] == 'kilo']`, []string{`$['a'][9]`}},
		{`$.a[?(@.b == 'kilo')]`, `$['a'][?(@['b'] == 'kilo')]`, []string{`$['a'][9]`}},
		{`$.a[?@.b]`, `$['a'][?@['b']]`, []string{`$['a'][6]`, `$['a'][7]`, `$['a'][8]`, `$['a'][9]`}},
		{`$[?@.*]`, `$[?@[*]]`, []string{`$['a']`, `$['o']`}},
		{`$[?@[?@.b]]`, `$[?@[?@['b']]]`, []string{`$['a']`}},
		{`$.a[?match(@.b, "[jk]")]`, `$['a'][?match(@['b'], "[jk]")]`, []string{`$['a'][6]`, `$['a'][7]`}},
		{`$.o[?@.u || @.x]`, `$['o'][?@['u'] || @['x']]`, []string{`$['o']['t']`}},
		{`$.a[?!@.b]`, `$['a'][?!@['b']]`, []string{`$['a'][0]`, `$['a'][1]`, `$['a'][2]`, `$['a'][3]`, `$['a'][4]`, `$['a'][5]`}},
	})
}

// TestRFC9535DescendantSegment uses the examples of section 2.5.2.3.
func TestRFC9535DescendantSegment(t *testing.T) {
	const document = `{"o": {"j": 1, "k": 2}, "a": [5, 3, [{"j": 4}, {"k": 6}]]}`
	runRFCCases(t, document, []rfcCase{
		{`$..j`, `$..['j']`, []string{`$['o']['j']`, `$['a'][2][0]['j']`}},
		{`$..[0]`, `$..[0]`, []string{`$['a'][0]`, `$['a'][2][0]`}},
		{`$..[*]`, `$..[*]`, allBelowTheRoot(t, document)},
		{`$..*`, `$..[*]`, allBelowTheRoot(t, document)},
		{`$..o`, `$..['o']`, []string{`$['o']`}},
	})
}

// TestRFC9535ChildSegment uses the example of section 2.5.1.3 that has one selector in each segment.
func TestRFC9535ChildSegment(t *testing.T) {
	runRFCCases(t, `["a", "b", "c", "d", "e", "f", "g"]`, []rfcCase{
		{`$[0]`, `$[0]`, []string{`$[0]`}},
		{`$[3]`, `$[3]`, []string{`$[3]`}},
		{`$[*]`, `$[*]`, []string{`$[0]`, `$[1]`, `$[2]`, `$[3]`, `$[4]`, `$[5]`, `$[6]`}},
	})
}
