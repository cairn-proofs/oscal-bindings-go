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
	"errors"
	"testing"
)

// unsupportedGroups holds each construct of RFC 9535 that the engine does not compile and the manifest does not use.
// FuzzCompile uses the texts as seeds.
var unsupportedGroups = []struct {
	what  string
	texts []string
}{
	{"a union", []string{`$['a','b']`, `$[0,1]`, `$[*,'a']`, `$['a', 0]`, `$[?@['a'],'b']`, `$..['a','b']`, `$['a',]`}},
	{"a slice", []string{`$[1:3]`, `$[:3]`, `$[1:]`, `$[:]`, `$[::2]`, `$[1:3:2]`, `$[::-1]`, `$..[1:3]`}},
	{"a negative index", []string{`$[-1]`, `$[-0]`, `$[-9007199254740991]`, `$..[-1]`}},
	{"a shorthand", []string{`$.a`, `$.*`, `$..a`, `$..*`, `$['a'].b`, `$['a']..b`, `$[?@.a]`, `$[?@['a'].b == 'x']`}},
	{"!=", []string{`$[?@['a'] != 'x']`, `$[?'x' != @['a']]`, `$[?@['a']!='x']`}},
	{"an order operator", []string{`$[?@['n'] < 1]`, `$[?@['n'] <= 1]`, `$[?@['n'] > 1]`, `$[?@['n'] >= 1]`,
		`$[?@['a'] < 'b']`}},
	{"a number", []string{`$[?@['n'] == 1]`, `$[?@['n'] == -1]`, `$[?@['n'] == 1.5]`, `$[?@['n'] == 1e3]`, `$[?1 == @['n']]`,
		`$[?1]`, `$[?-1]`}},
	{"a boolean", []string{`$[?@['b'] == true]`, `$[?@['b'] == false]`, `$[?true == @['b']]`, `$[?true]`, `$[?false]`}},
	{"a null", []string{`$[?@['b'] == null]`, `$[?null == @['b']]`, `$[?null]`}},
	{"a function of RFC 9535 but match", []string{`$[?length(@['a']) == 1]`, `$[?count(@[*]) == 1]`, `$[?search(@['a'], 'x')]`,
		`$[?value(@['a']) == 'x']`, `$[?length(@['a'])]`, `$[?!search(@['a'], 'x')]`, `$[?foo(@['a'])]`}},
	{"match used as a value", []string{`$[?match(@['a'], 'x') == true]`, `$[?match(@['a'], 'x') == 'x']`}},
	{"match with other arguments", []string{`$[?match(@['a'])]`, `$[?match(@['a'], 'x', 'y')]`, `$[?match('x', 'y')]`,
		`$[?match(@['a'], @['b'])]`, `$[?match(@['a'], 1)]`, `$[?match(@[*], 'x')]`, `$[?match(@..['a'], 'x')]`,
		`$[?match(@['a'] 'x')]`, `$[?match(@['a'], 'x'`, `$[?match(@['a'], 'x'']`}},
	{"a comparison that is not between one query and one literal", []string{`$[?@['a'] == @['b']]`, `$[?'a' == 'b']`,
		`$[?@[*] == 'x']`, `$[?@[?@['a']] == 'x']`, `$[?'x' == @[*]]`, `$[?@['a'] == 'x' == 'y']`, `$[?@['a'] == ]`,
		`$[?'x' ==]`, `$[?'x']`}},
	{"an absolute query in a filter", []string{`$[?$['a']]`, `$[?$['a'] == 'x']`}},
	{"a bare identifier or symbol", []string{`$[?a]`, `$[?&& @['a']]`, `$[?@['a'] &]`, `$[?@['a'] |]`, `$[?@['a'] & @['b']]`}},
}

// TestSyntaxThatTheEngineDoesNotCompile tests [QRY-003.01]: the syntax that RFC 9535 defines and the engine does not
// compile gives a compile error.
func TestSyntaxThatTheEngineDoesNotCompile(t *testing.T) {
	for _, g := range unsupportedGroups {
		for _, text := range g.texts {
			t.Run(g.what+" "+text, func(t *testing.T) {
				q, err := Compile(text)
				if err == nil {
					t.Fatalf("Compile(%q) gives a query, want an error", text)
				}
				if q != nil {
					t.Errorf("Compile(%q) gives a query and an error", text)
				}
				if e, ok := errors.AsType[*CompileError](err); !ok || e.Offset < 0 || e.Offset > len(text) {
					t.Errorf("Compile(%q) error is %#v, want a *CompileError with an offset in the text", text, err)
				}
			})
		}
	}
}

// disallowedTexts is text that RFC 9535 does not allow. FuzzCompile uses the texts as seeds.
var disallowedTexts = []string{`$[?!@['a'] == 'x']`, `$[?!!@['a']]`, `$[01]`, `$[9007199254740992]`,
	`$[00]`, `$[-01]`, `$[1.0]`, `$[1e2]`, `$[0x1]`, `$[ ]`, `$[]`, `$[?]`, `$[?()]`, `$[?(@['a'])(@['b'])]`,
	`$[?!'x' == @['a']]`, `$[!@['a']]`, `$['a'`, `$['a']]`, `$[['a']]`, `['a']`, `@['a']`, `$$`, `$$['a']`, `$ ['a'] x`,
	`$[?@['a'] ||]`, `$[?|| @['a']]`, `$[?@['a'] && && @['b']]`, `$[?@['a'] | @['b']]`, `$[?(@['a']]`, `$[?@['a'])]`,
	`$['a' 'b']`, `$[* ?@['a']]`, `$[?@['a']  @['b']]`, `$[?!]`, `$[?! ]`, `$[?@['a'] ! == 'x']`}

// TestTextThatRFC9535DoesNotAllow tests [QRY-003.05].
func TestTextThatRFC9535DoesNotAllow(t *testing.T) {
	for _, text := range disallowedTexts {
		t.Run(text, func(t *testing.T) { _ = compileError(t, text) })
	}
}

// descendantInFilterTexts are queries with a descendant segment in a filter. FuzzCompile uses them as seeds.
var descendantInFilterTexts = []string{`$[?@..['a']]`, `$[?!@..['a']]`, `$[?@['a']..['b']]`, `$[?@..['a'] == 'x']`,
	`$[?match(@..['a'], 'x')]`, `$[?@['a'][?@..['b']]]`, `$[?@..[*]]`, `$[?@..[?@['a']]]`}

// TestDescendantSegmentInFilter tests [QRY-003.06].
func TestDescendantSegmentInFilter(t *testing.T) {
	for _, text := range descendantInFilterTexts {
		t.Run(text, func(t *testing.T) { _ = compileError(t, text) })
	}
}

// TestTextThatIsNotAQuery tests [QRY-003.02].
func TestTextThatIsNotAQuery(t *testing.T) {
	if e := compileError(t, `$['a'`); e.Offset != 5 {
		t.Errorf("the offset is %d, want 5", e.Offset)
	}
	for _, text := range []string{"", " ", "$ x", "hello", "$[", `$['a`, "$['a']\x00", "$[\x00]"} {
		_ = compileError(t, text)
	}
}

// badPatternTexts are queries with a match pattern that is not an I-Regexp. FuzzCompile uses them as seeds.
var badPatternTexts = []string{
	`$[?match(@['a'], '\\d')]`, `$[?match(@['a'], '(?:a)')]`, `$[?match(@['a'], 'a*?')]`, `$[?match(@['a'], '[')]`,
	`$[?match(@['a'], '\\pL')]`, `$[?!match(@['a'], '(a')]`, `$[?@['b'] && match(@['a'], 'a{3,2}')]`,
	`$[?match(@['a'], 'a{1001}')]`, `$[?match(@['a'], '[z-a]')]`,
}

// TestPatternThatIsNotAnIRegexp tests [QRY-003.03]: the engine gives an error for the pattern, and builds no query.
func TestPatternThatIsNotAnIRegexp(t *testing.T) {
	for _, text := range badPatternTexts {
		t.Run(text, func(t *testing.T) {
			e := compileError(t, text)
			if e.Offset < 0 || e.Offset >= len(text) || text[e.Offset] != '\'' {
				t.Errorf("the offset %d is not the start of the pattern in %q", e.Offset, text)
			}
		})
	}
	// An I-Regexp compiles, and the pattern follows the rules of [IRX-001].
	compile(t, `$[?match(@['a'], '#(.|\\n|\\r)*')]`)
	compile(t, `$[?match(@['a'], "[0-9]{3}")]`)
}

// TestOneBadTextOfAUnionGivesNoQuery checks that a union with one bad text gives an error and no query.
func TestOneBadTextOfAUnionGivesNoQuery(t *testing.T) {
	q, err := Compile(`$['a']`, `$[*]`, `$[-1]`, `$['b']`)
	if err == nil || q != nil {
		t.Fatalf("Compile gives %v and %v, want an error and no query", q, err)
	}
	if e, ok := errors.AsType[*CompileError](err); !ok || e.Text != 2 || e.Offset != 2 {
		t.Errorf("the error is %#v, want the text 2 and the offset 2", err)
	}
}
