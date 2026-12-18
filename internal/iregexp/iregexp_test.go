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

package iregexp

import (
	"errors"
	"strings"
	"testing"
)

// r makes a string from code points, so that this file holds no escape that a tool can turn into a character.
func r(codes ...rune) string { return string(codes) }

func mustCompile(t *testing.T, pattern string) interface{ MatchString(string) bool } {
	t.Helper()
	re, err := Compile(pattern)
	if err != nil {
		t.Fatalf("Compile(%q): %v", pattern, err)
	}
	return re
}

// checkMatches compiles the pattern, and checks that each string in yes matches and each string in no does not.
func checkMatches(t *testing.T, pattern string, yes, no []string) {
	t.Helper()
	re := mustCompile(t, pattern)
	for _, s := range yes {
		if !re.MatchString(s) {
			t.Errorf("pattern %q does not match %q", pattern, s)
		}
	}
	for _, s := range no {
		if re.MatchString(s) {
			t.Errorf("pattern %q matches %q", pattern, s)
		}
	}
}

// TestFullStringOnly tests [IRX-001.01], [IRX-001.02] and [IRX-001.03].
func TestFullStringOnly(t *testing.T) {
	t.Run("a part of the string", func(t *testing.T) {
		checkMatches(t, `[0-9]{3}`, []string{"123"}, []string{"1234", "a123", "12"})
	})
	t.Run("an alternation", func(t *testing.T) {
		checkMatches(t, `a|bc`, []string{"a", "bc"}, []string{"abc", "ab", "b", ""})
	})
	t.Run("the empty pattern", func(t *testing.T) {
		checkMatches(t, ``, []string{""}, []string{"a", " "})
	})
	t.Run("an empty branch", func(t *testing.T) {
		checkMatches(t, `a|`, []string{"a", ""}, []string{"b", "aa"})
	})
	t.Run("a group keeps the alternation inside", func(t *testing.T) {
		checkMatches(t, `x(a|b)y`, []string{"xay", "xby"}, []string{"xa", "ay", "xaby"})
	})
}

// TestDot tests [IRX-002.01], [IRX-002.02] and [IRX-002.03].
func TestDot(t *testing.T) {
	t.Run("a carriage return", func(t *testing.T) {
		checkMatches(t, `a.b`, []string{"axb"}, []string{r('a', 0x0D, 'b'), r('a', 0x0A, 'b')})
	})
	t.Run("a pattern that lists the two characters", func(t *testing.T) {
		checkMatches(t, `#(.|\n|\r)*`, []string{"#", "#x", r('#', 'x', 0x0D, 0x0A, 'y')}, []string{"x#", ""})
	})
	t.Run("a character outside the Basic Multilingual Plane", func(t *testing.T) {
		checkMatches(t, `a.b`, []string{r('a', 0x1F600, 'b')}, []string{r('a', 0x1F600, 0x1F600, 'b')})
	})
	t.Run("the other line terminators of Unicode", func(t *testing.T) {
		checkMatches(t, `a.b`, []string{r('a', 0x2028, 'b'), r('a', 0x85, 'b')}, nil)
	})
}

// TestAnchorsAreCharacters tests [IRX-003.01] and [IRX-003.02].
func TestAnchorsAreCharacters(t *testing.T) {
	t.Run("a dollar sign", func(t *testing.T) {
		checkMatches(t, `a$`, []string{"a$"}, []string{"a"})
	})
	t.Run("a circumflex", func(t *testing.T) {
		checkMatches(t, `^a`, []string{"^a"}, []string{"a"})
	})
	t.Run("in the middle of a pattern", func(t *testing.T) {
		checkMatches(t, `a^b$c`, []string{"a^b$c"}, []string{"abc"})
	})
	t.Run("in a class", func(t *testing.T) {
		checkMatches(t, `[$^]+`, []string{"$^$"}, []string{"a", ""})
	})
}

// TestEscapesClassesAndCategories tests [IRX-004.01] to [IRX-004.04].
func TestEscapesClassesAndCategories(t *testing.T) {
	t.Run("an escaped bracket and a dash at the end of a class (IRX-004.01)", func(t *testing.T) {
		checkMatches(t, `[a-c\]-]+`, []string{"a]-b", "-", "]"}, []string{"d", "[", ""})
	})
	t.Run("a category escape (IRX-004.02)", func(t *testing.T) {
		checkMatches(t, `\p{Lu}`, []string{r(0xC9), "E"}, []string{"e", r(0xE9), "1"})
	})
	t.Run("a complement category escape (IRX-004.03)", func(t *testing.T) {
		checkMatches(t, `\P{Nd}`, []string{"x"}, []string{"7", r(0x663)})
	})
	t.Run("a quantity with no upper bound (IRX-004.04)", func(t *testing.T) {
		checkMatches(t, `a{2,}`, []string{"aa", "aaaaa"}, []string{"a", ""})
	})
	t.Run("each quantifier", func(t *testing.T) {
		checkMatches(t, `ab*c+d?e{2}f{1,2}`, []string{"acee" + "f", "abbcccdeeff"}, []string{"abeef" + "fff", "ac"})
	})
	t.Run("each single-character escape", func(t *testing.T) {
		checkMatches(t, `\(\)\*\+\-\.\?\[\\\]\^\n\r\t\{\|\}`,
			[]string{`()*+-.?[\]^` + r(0x0A, 0x0D, 0x09) + `{|}`}, []string{""})
	})
	t.Run("a category escape in a class", func(t *testing.T) {
		checkMatches(t, `[\p{Lu}\P{L}x]+`, []string{"A1x", "1"}, []string{"a", ""})
	})
	t.Run("a negated class", func(t *testing.T) {
		checkMatches(t, `[^a-c]`, []string{"d", r(0x0A)}, []string{"a", "c", ""})
	})
	t.Run("a dash first and a range with an escape", func(t *testing.T) {
		checkMatches(t, `[-a\n-\r]+`, []string{"-a" + r(0x0A, 0x0D)}, []string{"b"})
	})
	t.Run("characters that are special in Go and not in I-Regexp", func(t *testing.T) {
		checkMatches(t, `[a&&b]+`, []string{"a", "&", "ab&"}, []string{"c", ""})
	})
}

// TestEachCategoryOfTheABNF checks that each name in the ABNF of RFC 9485 compiles, with \p and with \P.
func TestEachCategoryOfTheABNF(t *testing.T) {
	names := strings.Fields(`L Ll Lm Lo Lt Lu M Mc Me Mn N Nd Nl No P Pc Pd Pe Pf Pi Po Ps Z Zl Zp Zs S Sc Sk Sm So ` +
		`C Cc Cf Cn Co`)
	if len(names) != 36 {
		t.Fatalf("the test lists %d categories, want 36", len(names))
	}
	for _, name := range names {
		for _, kind := range []string{`\p`, `\P`} {
			if _, err := Compile(kind + `{` + name + `}`); err != nil {
				t.Errorf("%s{%s}: %v", kind, name, err)
			}
		}
	}
	for _, name := range []string{"", "Cs", "Lx", "Greek", "IsGreek", "l", "LC", "Lu "} {
		if _, err := Compile(`\p{` + name + `}`); err == nil {
			t.Errorf(`\p{%s} compiles, want an error`, name)
		}
	}
}

// TestOtherDialectsGiveAnError tests [IRX-005.01].
func TestOtherDialectsGiveAnError(t *testing.T) {
	for _, pattern := range []string{`\d`, `\w`, `\pL`, `(?:a)`, `a*?`, `[]`, `[^]`, `a|*`, `a{,2}`,
		// More text that RFC 9485 does not allow.
		`a**`, `a{2}{3}`, `a+?`, `a{1`, `a{x}`, `(a`, `a)`, `[a`, `[a-`, `[[]`, `[a-c-e]`, `[\p{L}-z]`, `[a-\p{L}]`,
		`\`, `\a`, `\s`, `\/`, `\$`, `\x41`, "\\" + "u" + "0041", `{`, `}`, `]`, `*`, `+`, `?`, `(?i)a`, `a{1,2`, `\p`, `\p{L`, `\p{`,
		"\xed\xa0\x80", "a" + string([]byte{0xFF}), `[a-` + string([]byte{0xC3})} {
		if re, err := Compile(pattern); err == nil {
			t.Errorf("Compile(%q) gives a matcher %v, want an error", pattern, re)
		}
	}
}

// TestErrorOffset tests [IRX-005.02].
func TestErrorOffset(t *testing.T) {
	cases := []struct {
		pattern string
		offset  int
	}{
		{`[ab`, 3},
		{`\d`, 1},
		{`a|*`, 2},
		{`a{,2}`, 2},
		{`(a`, 2},
		{`ab)`, 2},
		{`a` + string([]byte{0xFF}), 1},
	}
	for _, c := range cases {
		_, err := Compile(c.pattern)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("Compile(%q) error is %v, want an *Error", c.pattern, err)
			continue
		}
		if e.Offset != c.offset {
			t.Errorf("Compile(%q) offset is %d, want %d", c.pattern, e.Offset, c.offset)
		}
	}
}

// TestCountLimit tests [IRX-005.03].
func TestCountLimit(t *testing.T) {
	if _, err := Compile(`(a{100}){10}`); err != nil {
		t.Errorf("(a{100}){10} gives an error: %v", err)
	}
	if _, err := Compile(`a{1000}`); err != nil {
		t.Errorf("a{1000} gives an error: %v", err)
	}
	for _, pattern := range []string{`a{1001}`, `(a{100}){11}`, `a{99999999999999999999999}`, `a{1,99999999999999999999999}`} {
		_, err := Compile(pattern)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("Compile(%q) error is %v, want an *Error", pattern, err)
			continue
		}
		if e.Offset != -1 || e.Unwrap() == nil {
			t.Errorf("Compile(%q): offset %d and cause %v, want -1 and the error of the regexp package", pattern, e.Offset, e.Unwrap())
		}
	}
}

// TestReversedBoundsHaveAnOffset tests [IRX-005.04]: the mapping, and not the regexp package, finds each fault.
func TestReversedBoundsHaveAnOffset(t *testing.T) {
	cases := []struct {
		pattern string
		offset  int
	}{
		{`[z-a]`, 1},
		{`x[z-a]`, 2},
		{`[a-c0-\n]`, 4},
		{`a{3,2}`, 1},
		{`xy{10,9}`, 2},
	}
	for _, c := range cases {
		_, err := Compile(c.pattern)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("Compile(%q) error is %v, want an *Error", c.pattern, err)
			continue
		}
		if e.Offset != c.offset {
			t.Errorf("Compile(%q) offset is %d, want %d", c.pattern, e.Offset, c.offset)
		}
	}
	// A range with equal bounds, and a count with equal bounds, are valid.
	for _, pattern := range []string{`[a-a]`, `a{2,2}`} {
		if _, err := Compile(pattern); err != nil {
			t.Errorf("Compile(%q): %v", pattern, err)
		}
	}
}

// TestErrorText checks the text of an error.
func TestErrorText(t *testing.T) {
	_, err := Compile(`[ab`)
	if got, want := err.Error(), "i-regexp: offset 3: a class needs a closing ]"; got != want {
		t.Errorf("error text is %q, want %q", got, want)
	}
	_, err = Compile(`a{1001}`)
	if !strings.HasPrefix(err.Error(), "i-regexp: the Go regexp package rejects the pattern: ") {
		t.Errorf("error text is %q", err.Error())
	}
}
