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

package schemacheck

import (
	"strconv"
	"strings"
	"testing"
)

// patternMatches compiles pattern with the engine of the checker and matches s.
func patternMatches(t *testing.T, pattern, s string) bool {
	t.Helper()
	re, err := compilePattern(pattern)
	if err != nil {
		t.Fatalf("compilePattern(%q): %v", pattern, err)
	}
	return re.MatchString(s)
}

// TestBackslashSMatchesAsECMA262 checks \S. In ECMA-262 the class \s holds the WhiteSpace and LineTerminator
// productions: TAB, VT, FF, SP, U+00A0, U+FEFF and the category Zs, and LF, CR, U+2028 and U+2029. The class \S is
// the complement. The expected results come from these rules.
func TestBackslashSMatchesAsECMA262(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"letter", "a", true},
		{"letter outside ASCII", "é", true},
		{"zero width space, category Cf", "\u200b", true},
		{"next line U+0085, not white space in ECMA-262", "\u0085", true},
		{"character outside the BMP", "😀", true},
		{"U+00A0 is white space", "\u00a0", false},
		{"U+FEFF is white space", "\ufeff", false},
		{"U+2028 is a line terminator", "\u2028", false},
		{"U+2029 is a line terminator", "\u2029", false},
		{"VT is white space", "\v", false},
		{"CR is a line terminator", "\r", false},
		{"LF is a line terminator", "\n", false},
		{"FF is white space", "\f", false},
		{"TAB is white space", "\t", false},
		{"SP is white space", " ", false},
		{"U+3000 is in Zs", "\u3000", false},
		{"U+1680 is in Zs", "\u1680", false},
		{"U+2003 is in Zs", "\u2003", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := patternMatches(t, `^\S$`, c.in); got != c.want {
				t.Errorf("^\\S$ matches %q = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

// TestDotMatchesAsECMA262 checks the dot. In ECMA-262 the dot matches each character except the line terminators LF,
// CR, U+2028 and U+2029.
func TestDotMatchesAsECMA262(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"letter", "a", true},
		{"U+00A0", "\u00a0", true},
		{"U+FEFF", "\ufeff", true},
		{"VT is not a line terminator", "\v", true},
		{"FF is not a line terminator", "\f", true},
		{"U+0085 is not a line terminator", "\u0085", true},
		{"SP", " ", true},
		{"LF", "\n", false},
		{"CR", "\r", false},
		{"U+2028", "\u2028", false},
		{"U+2029", "\u2029", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := patternMatches(t, `^.$`, c.in); got != c.want {
				t.Errorf("^.$ matches %q = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

// TestDollarMatchesOnlyAtTheEnd checks that $ does not match before a final line feed, as ECMA-262 without the flag m.
func TestDollarMatchesOnlyAtTheEnd(t *testing.T) {
	if patternMatches(t, `^a$`, "a\n") {
		t.Error("^a$ matches a followed by a line feed")
	}
	if !patternMatches(t, `^a$`, "a") {
		t.Error("^a$ does not match a")
	}
}

// TestDotAndBackslashSInsideAClass checks that a dot in a class is a dot, and that \S in a class is an error.
func TestDotAndBackslashSInsideAClass(t *testing.T) {
	if !patternMatches(t, `^[.]$`, ".") || patternMatches(t, `^[.]$`, "a") {
		t.Error("[.] does not match only the dot")
	}
	if _, err := compilePattern(`[\S]`); err == nil {
		t.Error(`[\S] compiled, want an error`)
	}
}

// TestUnknownEscapeIsAnError checks that an escape of a letter that has another meaning in one of the engines is an
// error, and not a silent change.
func TestUnknownEscapeIsAnError(t *testing.T) {
	for _, pattern := range []string{`\s`, `\u0041`, `\x41`, `\k`, `a\cJ`, `[\s]`, `\`, `[]`, `[^]`} {
		if _, err := compilePattern(pattern); err == nil {
			t.Errorf("compilePattern(%q) succeeded, want an error", pattern)
		}
	}
	for _, pattern := range []string{`\p{L}`, `\d+`, `[\w.]`, `a\.b`, `[.\-_]`, `\+`, `^\S(.*\S)?$`} {
		if _, err := compilePattern(pattern); err != nil {
			t.Errorf("compilePattern(%q): %v", pattern, err)
		}
	}
}

// schemaPatterns returns the place and the text of each pattern keyword of the schema.
func schemaPatterns(schema any) map[string]string {
	found := map[string]string{}
	var walk func(node any, pointer string)
	walk = func(node any, pointer string) {
		switch n := node.(type) {
		case map[string]any:
			for key, value := range n {
				switch key {
				case "definitions", "properties", "patternProperties":
					for name, sub := range value.(map[string]any) {
						walk(sub, pointer+"/"+key+"/"+name)
					}
				case "enum", "const", "default", "examples":
				case "pattern":
					found[pointer] = value.(string)
				default:
					walk(value, pointer+"/"+key)
				}
			}
		case []any:
			for i, item := range n {
				walk(item, pointer+"/"+strconv.Itoa(i))
			}
		}
	}
	walk(schema, "#")
	return found
}

// TestEachPatternOfTheSchemaCompiles checks that the 10 patterns of the schema compile with the engine.
func TestEachPatternOfTheSchemaCompiles(t *testing.T) {
	patterns := schemaPatterns(loaded().schema)
	if len(patterns) != 10 {
		t.Fatalf("the schema has %d patterns, want 10", len(patterns))
	}
	for place, pattern := range patterns {
		if _, err := compilePattern(pattern); err != nil {
			t.Errorf("%s: %v", place, err)
		}
	}
}

// TestTranslationLeavesPatternsWithoutDotAndBackslashSUnchanged checks that a pattern with neither token maps to itself.
func TestTranslationLeavesPatternsWithoutDotAndBackslashSUnchanged(t *testing.T) {
	for place, pattern := range schemaPatterns(loaded().schema) {
		translated, err := translate(pattern)
		if err != nil {
			t.Fatal(err)
		}
		hasToken := strings.Contains(pattern, `\S`) || strings.Contains(removeClasses(pattern), ".")
		if !hasToken && translated != pattern {
			t.Errorf("%s: the pattern changed: %q to %q", place, pattern, translated)
		}
	}
}

// removeClasses removes the classes from a pattern, for the test above.
func removeClasses(pattern string) string {
	var b strings.Builder
	in := false
	escaped := false
	for _, r := range pattern {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
			if !in {
				b.WriteRune('\\')
			}
			continue
		case r == '[':
			in = true
		case r == ']':
			in = false
			continue
		}
		if !in {
			b.WriteRune(r)
		}
	}
	return b.String()
}
