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
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// engineFor compiles the mapping of pattern with the engine of Go, with no matcher written by hand.
func engineFor(t testing.TB, pattern string) *regexp.Regexp {
	t.Helper()
	translated, err := translate(pattern)
	if err != nil {
		t.Fatal(err)
	}
	return regexp.MustCompile(translated)
}

// handMatcherSamples are characters of the classes that the hand matchers tell apart: ASCII letters, digits and
// punctuation, the XML Schema white space and the other white space, letters and numbers out of ASCII, marks, which
// are neither, and bytes that are not valid UTF-8.
var handMatcherSamples = []string{
	"a", "Z", "_", "0", "9", ".", "-", ":", "+", "@", "#", "/", " ", "\t", "\n", "\r", "\v", "\f", "\x00", "\x7f",
	"é", "ß", "Ω", "я", "中", "ｱ", "ǅ", "ʰ", "\u00a0", "\u2028", "\u3000", "\ufeff",
	"٣", "²", "½", "Ⅻ", "𝟘", // numbers: Nd out of ASCII, No, Nl and a digit out of the BMP
	"\u0301", "\u0903", "\u20dd", // marks: Mn, Mc and Me
	"\ufffd", "\xff", "\xc3", "\xed\xa0\x80", // U+FFFD, a lone byte, a cut sequence and an encoded surrogate
	"𝐀", "😀", // a letter and a symbol out of the BMP
}

// TestHandMatchersAgreeWithTheEngine compares each matcher written by hand with the engine of Go: on each string of up
// to three samples, and on random strings of samples.
func TestHandMatchersAgreeWithTheEngine(t *testing.T) {
	for pattern, match := range handMatchers {
		re := engineFor(t, pattern)
		check := func(s string) {
			if got, want := match(s), re.MatchString(s); got != want {
				t.Errorf("%s: %q: the hand matcher gives %v, the engine gives %v", pattern, s, got, want)
			}
		}
		check("")
		for _, a := range handMatcherSamples {
			check(a)
			for _, b := range handMatcherSamples {
				check(a + b)
				for _, c := range handMatcherSamples {
					check(a + b + c)
				}
			}
		}
		rng := rand.New(rand.NewPCG(1, 2))
		for range 20000 {
			var b strings.Builder
			for range 1 + rng.IntN(12) {
				b.WriteString(handMatcherSamples[rng.IntN(len(handMatcherSamples))])
			}
			check(b.String())
		}
	}
}

// TestHandMatchersArePatternsOfTheSchema checks that each pattern of handMatchers is a pattern of the schema, so that
// a new schema with another text of the pattern does not leave a matcher unused.
func TestHandMatchersArePatternsOfTheSchema(t *testing.T) {
	var patterns []string
	for _, p := range schemaPatterns(loaded().schema) {
		patterns = append(patterns, p)
	}
	for pattern := range handMatchers {
		if !slices.Contains(patterns, pattern) {
			t.Errorf("the schema has no pattern %q", pattern)
		}
	}
}

// FuzzHandMatchers compares each matcher written by hand with the engine of Go on any string.
func FuzzHandMatchers(f *testing.F) {
	for _, s := range handMatcherSamples {
		f.Add(s)
		f.Add("a" + s + "b")
	}
	engines := map[string]*regexp.Regexp{}
	for pattern := range handMatchers {
		engines[pattern] = engineFor(f, pattern)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for pattern, match := range handMatchers {
			if got, want := match(s), engines[pattern].MatchString(s); got != want {
				t.Errorf("%s: %q: the hand matcher gives %v, the engine gives %v", pattern, s, got, want)
			}
		}
	})
}
