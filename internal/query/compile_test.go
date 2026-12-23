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
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// TestRootAlone tests [QRY-001.01].
func TestRootAlone(t *testing.T) {
	wantPaths(t, `{"a":1}`, []string{`$`}, `$`)
	wantPaths(t, `7`, []string{`$`}, `$`)
}

// TestNameInDoubleQuotes tests [QRY-001.02].
func TestNameInDoubleQuotes(t *testing.T) {
	wantPaths(t, `{"a":1,"b":2}`, []string{`$["a"]`}, `$['a']`)
	wantPaths(t, `{"a":1,"b":2}`, []string{`$['a']`}, `$['a']`)
}

// segmentTexts are queries of the segments of [QRY-001]. FuzzCompile uses them as seeds.
var segmentTexts = []string{
	`$`, `$['a']`, `$["a"]['b']`, `$[0]`, `$[9007199254740991]`, `$[*]`, `$[?@['a']]`, `$..['a']`, `$..[0]`, `$..[*]`,
	`$..[?@['a']]`, `$['a'][1]..['b'][*]`, `$['']`, `$["a'b"]`, `$['a"b']`,
	`$ [ 'a' ] [ ? @['b'] ]`, `$[?!@['ns'] || @['ns'] == 'u' && @['n'] == 'x']`, `$[?!(@['depends-on'])]`,
	`$[?'u' == @['ns']]`, `$[?!match(@['h'], 'a')]`, `$[?@['parts'][?@['name'] == 'b']]`, `$[?@[*][*]]`,
	`$[?match(@['h'], '#(.|\\n|\\r)*')]`, `$['@ud83d@ude00']`,
}

// TestSegments checks that the segments of [QRY-001] compile.
func TestSegments(t *testing.T) {
	for _, text := range segmentTexts {
		compile(t, text)
	}
}

// TestIndexes checks the index rule of [QRY-001]: 0, or 1 to 9007199254740991 with no leading zero.
func TestIndexes(t *testing.T) {
	wantPaths(t, `[10,20,30]`, []string{`$[0]`}, `$[0]`)
	wantPaths(t, `[10,20,30]`, []string{`$[2]`}, `$[2]`)
	wantPaths(t, `[10,20,30]`, []string{`$[3]`})
	wantPaths(t, `[10,20,30]`, []string{`$[9007199254740991]`})
}

// TestBlankSpace tests [QRY-001.03]: the blank space of RFC 9535 between tokens.
func TestBlankSpace(t *testing.T) {
	for _, text := range []string{
		`$ [ 'a' ] [ ? @['b'] ]`,
		"$\t[\n'a'\r]",
		"$\t[\n'a'\r]\t..[ 0 ]",
		`$[ ? @['a'] ==  'x' ]`,
		`$[?  ! @['a'] ]`,
		`$[?( @['a'] )||( @['b'] )&&@['c']]`,
		`$[?match( @['a'] , 'x' )]`,
		`$[?@ ['a'] ['b']]`,
	} {
		compile(t, text)
	}
	// Blank space is not allowed before the root, after the last segment, or between the two dots and the bracket.
	for _, text := range []string{` $`, `$ `, `$['a'] `, `$.. ['a']`, `$[?@['a'] ]  `, `$[?match (@['a'], 'x')]`} {
		_ = compileError(t, text)
	}
}

// TestEscapes checks each escape of RFC 9535 in a name, in single and in double quotes.
func TestEscapes(t *testing.T) {
	cases := []struct {
		name, query string
		key         string
	}{
		{"backspace", `$['a\bb']`, "a\bb"},
		{"form feed", `$['a\fb']`, "a\fb"},
		{"line feed", `$['a\nb']`, "a\nb"},
		{"carriage return", `$['a\rb']`, "a\rb"},
		{"tab", `$['a\tb']`, "a\tb"},
		{"solidus", `$['a\/b']`, "a/b"},
		{"backslash", `$['a\\b']`, `a\b`},
		{"single quote in single quotes", `$['a\'b']`, "a'b"},
		{"double quote in double quotes", `$["a\"b"]`, `a"b`},
		{"double quote in single quotes", `$['a"b']`, `a"b`},
		{"single quote in double quotes", `$["a'b"]`, "a'b"},
		{"u escape, lower case", `$['@u00e9']`, string(rune(0xE9))},
		{"u escape, upper case", `$["@u00E9"]`, string(rune(0xE9))},
		{"u escape of a control character", `$['@u0001']`, "\x01"},
		{"u escape of a nul", `$['@u0000']`, "\x00"},
		{"u escape of the last scalar value before the surrogates", `$['@ud7ff']`, string(rune(0xD7FF))},
		{"u escape of the first scalar value after the surrogates", `$['@ue000']`, string(rune(0xE000))},
		{"a pair of u escapes", `$['@ud83d@ude00']`, string(rune(0x1F600))},
		{"a pair of u escapes, upper case", `$['@uD83D@uDE00']`, string(rune(0x1F600))},
		{"the largest pair", `$['@udbff@udfff']`, string(rune(0x10FFFF))},
		{"the smallest pair", `$['@ud800@udc00']`, string(rune(0x10000))},
		{"a character in the text", "$['" + string(rune(0x1F600)) + "']", string(rune(0x1F600))},
		{"an escape next to other text", `$['x@u0041y']`, "xAy"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tree := jsontree.Object{{Key: c.key, Value: jsontree.Number("1")}, {Key: "other", Value: jsontree.Number("2")}}
			got := sortedPaths(compile(t, c.query).Select(tree))
			if want := (jsontree.Path{{Name: c.key}}).String(); len(got) != 1 || got[0] != want {
				t.Errorf("%s selects %q, want %q", c.query, got, want)
			}
		})
	}
}

// TestBadEscapes checks the faults of the escapes.
func TestBadEscapes(t *testing.T) {
	for _, text := range []string{
		// A lone surrogate, in each position.
		`$['@ud83d']`, `$['@ude00']`, `$['@ud83dx']`, `$['@ud83d@u0041']`, `$['@ud83d@ud83d']`, `$['@ude00@ud83d']`,
		`$['@ud83d\n']`,
		// A u escape with fewer than four hex digits, or with other characters.
		`$['@u12']`, `$['@u12g4']`, `$['@u']`, `$['@u+123']`, `$['@u 123']`,
		// An escape that RFC 9535 does not define, and the escape of the other quote.
		`$['\a']`, `$['\x41']`, `$['\0']`, `$['\"']`, `$["\'"]`, `$['\`,
		// A raw control character, a text that ends inside a string, and a string that is not closed.
		"$['a\nb']", "$['a\x00b']", "$['a\x1fb']", `$['a`, `$["a']`, `$['a"]`,
		// Text that is not valid UTF-8.
		"$['a\xffb']", "$['\xed\xa0\x80']",
	} {
		t.Run(text, func(t *testing.T) { _ = compileError(t, text) })
	}
	// The raw 0x7f character and a character outside ASCII are allowed in a name.
	compile(t, "$['\x7f']")
}

// TestFilterExpressions tests [QRY-001.03] and [QRY-002.01] to [QRY-002.04].
func TestFilterExpressions(t *testing.T) {
	t.Run("precedence (QRY-002.01)", func(t *testing.T) {
		text := `$[?!@['ns'] || @['ns'] == 'u' && @['n'] == 'x']`
		q := compile(t, text).(*compiled)
		or, ok := q.states[0].seg.sel.filter.(orExpr)
		if !ok || len(or) != 2 {
			t.Fatalf("the filter is %#v, want an || of two terms", q.states[0].seg.sel.filter)
		}
		if _, ok := or[0].(notExpr); !ok {
			t.Errorf("the first term is %#v, want a negation", or[0])
		}
		if and, ok := or[1].(andExpr); !ok || len(and) != 2 {
			t.Errorf("the second term is %#v, want an && of two terms", or[1])
		}
		// {} has no ns, so the first term holds. {ns:u} fails the && for n. If the filter had the other grouping,
		// ((!ns) || (ns=='u')) && (n=='x'), then {} and {ns:u} would both fail, and {ns:u,n:x} would pass.
		wantPaths(t, `[{},{"ns":"u"},{"ns":"u","n":"x"},{"ns":"v","n":"x"},{"ns":"u","n":"y"}]`, []string{text}, `$[0]`, `$[2]`)
	})
	t.Run("parentheses around a test (QRY-002.02)", func(t *testing.T) {
		wantPaths(t, `[{"depends-on":1},{}]`, []string{`$[?!(@['depends-on'])]`}, `$[1]`)
	})
	t.Run("a comparison with the literal on the left (QRY-002.03)", func(t *testing.T) {
		tree := `[{"ns":"u"},{"ns":"v"},{}]`
		wantPaths(t, tree, []string{`$[?'u' == @['ns']]`}, `$[0]`)
		wantPaths(t, tree, []string{`$[?@['ns'] == 'u']`}, `$[0]`)
		wantPaths(t, tree, []string{`$[?"u" == @['ns']]`}, `$[0]`)
	})
	t.Run("a negation before a call (QRY-002.04)", func(t *testing.T) {
		wantPaths(t, `[{"h":"a"},{"h":"b"},{}]`, []string{`$[?!match(@['h'], 'a')]`}, `$[1]`, `$[2]`)
	})
	t.Run("a group that changes the precedence", func(t *testing.T) {
		wantPaths(t, `[{"a":1,"c":1},{"b":1,"c":1},{"a":1},{"c":1}]`, []string{`$[?(@['a'] || @['b']) && @['c']]`}, `$[0]`, `$[1]`)
		wantPaths(t, `[{"a":1,"c":1},{"b":1,"c":1},{"a":1},{"c":1}]`, []string{`$[?@['a'] || @['b'] && @['c']]`}, `$[0]`, `$[1]`, `$[2]`)
	})
	t.Run("a negated group", func(t *testing.T) {
		wantPaths(t, `[{"a":1},{"b":1},{}]`, []string{`$[?!(@['a'] || @['b'])]`}, `$[2]`)
	})
	t.Run("a chain of && and of ||", func(t *testing.T) {
		wantPaths(t, `[{"a":1,"b":1,"c":1},{"a":1,"b":1},{"c":1},{}]`, []string{`$[?@['a'] && @['b'] && @['c']]`}, `$[0]`)
		wantPaths(t, `[{"a":1,"b":1,"c":1},{"a":1,"b":1},{"c":1},{}]`, []string{`$[?@['a'] || @['b'] || @['c']]`}, `$[0]`, `$[1]`, `$[2]`)
	})
	t.Run("the node itself", func(t *testing.T) {
		wantPaths(t, `["x","y"]`, []string{`$[?@ == 'x']`}, `$[0]`)
		wantPaths(t, `["x","y"]`, []string{`$[?@]`}, `$[0]`, `$[1]`)
	})
}

// TestNestedFilters checks a filter in a filter, and an existence test with a wildcard.
func TestNestedFilters(t *testing.T) {
	tree := `[{"parts":[{"name":"a"},{"name":"b"}]},{"parts":[{"name":"c"}]},{"parts":[]},{}]`
	t.Run("a filter in a filter", func(t *testing.T) {
		wantPaths(t, tree, []string{`$[?@['parts'][?@['name'] == 'b']]`}, `$[0]`)
		wantPaths(t, tree, []string{`$[?@['parts'][?@['name'] == 'b' || @['name'] == 'c']]`}, `$[0]`, `$[1]`)
	})
	t.Run("a filter in a filter in a filter", func(t *testing.T) {
		deep := `[{"a":[{"b":[{"c":"x"}]}]},{"a":[{"b":[{"c":"y"}]}]}]`
		wantPaths(t, deep, []string{`$[?@['a'][?@['b'][?@['c'] == 'x']]]`}, `$[0]`)
	})
	t.Run("an existence test with a wildcard", func(t *testing.T) {
		wantPaths(t, tree, []string{`$[?@['parts'][*]]`}, `$[0]`, `$[1]`)
		wantPaths(t, tree, []string{`$[?@[*][*]]`}, `$[0]`, `$[1]`)
		wantPaths(t, tree, []string{`$[?!@['parts'][*]]`}, `$[2]`, `$[3]`)
	})
	t.Run("an existence test on an object", func(t *testing.T) {
		wantPaths(t, `{"x":{"k":{"v":1}},"y":{"k":{}},"z":{}}`, []string{`$[?@[*]['v']]`}, `$['x']`)
	})
	t.Run("a nested filter has its own current node", func(t *testing.T) {
		// The inner @ is the item of 'parts'. It is not the item of the outer array.
		wantPaths(t, `[{"id":"p","parts":[{"id":"p"}]},{"id":"p","parts":[{"id":"q"}]}]`,
			[]string{`$[?@['parts'][?@['id'] == 'p']]`}, `$[0]`)
	})
}

// TestCompileErrorOffsets checks the offset of the first fault, and the text of an error.
func TestCompileErrorOffsets(t *testing.T) {
	cases := []struct {
		text   string
		offset int
	}{
		{``, 0},
		{`a`, 0},
		{` $`, 0},
		{`$['a'`, 5},
		{`$[`, 2},
		{`$[?`, 3},
		{`$[1:3]`, 3},
		{`$[:3]`, 2},
		{`$[-1]`, 2},
		{`$['a','b']`, 5},
		{`$.a`, 1},
		{`$..a`, 3},
		{`$[?@['a'] != 'x']`, 10},
		{`$[?@['n'] < 1]`, 10},
		{`$[?@['n'] == 1]`, 13},
		{`$[01]`, 2},
		{`$[9007199254740992]`, 2},
		{`$['a']x`, 6},
		{`$['a'] `, 6},
		{`$[?!@['a'] == 'x']`, 10},
		{`$[?!!@['a']]`, 4},
		{`$[?@..['a']]`, 4},
		{`$[?count(@[*]) == 1]`, 3},
		{`$[?true]`, 3},
		{`$[?@['a'] = 'x']`, 10},
		{`$[?@['a'] && ]`, 13},
		{`$[?(@['a']]`, 10},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			if e := compileError(t, c.text); e.Offset != c.offset {
				t.Errorf("Compile(%q) has the offset %d (%s), want %d", c.text, e.Offset, e.Msg, c.offset)
			}
		})
	}
	e := compileError(t, `$['a'`)
	if got, want := e.Error(), "query: offset 5: a selector needs a closing ]"; got != want {
		t.Errorf("error text is %q, want %q", got, want)
	}
	if _, err := Compile(`$`, `$['a'`); err == nil || !strings.HasPrefix(err.Error(), "query: text 1: offset 5: ") {
		t.Errorf("the error of the second text is %v, want it to name the text 1", err)
	}
	if _, err := Compile(); err == nil {
		t.Error("Compile() with no text gives no error")
	}
}
