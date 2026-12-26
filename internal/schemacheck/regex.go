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
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// The patterns of the schema are regular expressions of XML Schema, as the metaschema defines [PRS-007]. The engine
// of Go is RE2. This file maps the first to the second. docs/regex.md documents the mapping.

// xsdWhiteSpace is the set of the characters that the class \s of XML Schema holds: TAB, LF, CR and SPACE. It is
// written as the inside of a class of RE2.
const xsdWhiteSpace = `\t\n\r `

// xsdLineTerminators is the set of the characters that the dot of XML Schema does not match.
const xsdLineTerminators = `\n\r`

// knownEscapes are the escapes of a letter that have the same meaning in XML Schema and in RE2 for the strings that
// the tree holds: the controls \n \r \t, and the Unicode property classes \p \P. The escapes \s and \S have their
// own rewrite outside a class. Any other escape of a letter has another meaning, or none, in one of the two engines.
const knownEscapes = "nrtpP"

// translate rewrites a pattern of XML Schema to a pattern of RE2 that accepts the same strings. It rewrites \s, \S
// and the dot outside a class. It returns an error for each construct whose meaning differs and that it does not
// rewrite.
func translate(pattern string) (string, error) {
	var out strings.Builder
	inClass := false
	runes := []rune(pattern)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case r == '\\':
			if i+1 == len(runes) {
				return "", fmt.Errorf("the pattern %q ends with a backslash", pattern)
			}
			i++
			c := runes[i]
			switch {
			case c == 'S' && !inClass:
				out.WriteString(`[^` + xsdWhiteSpace + `]`)
			case c == 's' && !inClass:
				out.WriteString(`[` + xsdWhiteSpace + `]`)
			case isLetter(c) && !strings.ContainsRune(knownEscapes, c):
				return "", fmt.Errorf("the pattern %q has the escape \\%c, which this mapping does not know", pattern, c)
			default:
				out.WriteRune('\\')
				out.WriteRune(c)
			}
		case r == '[' && !inClass:
			inClass = true
			out.WriteRune(r)
			rest := string(runes[i+1:])
			if strings.HasPrefix(rest, "]") || strings.HasPrefix(rest, "^]") {
				// XML Schema reads [] as an empty class. RE2 reads the bracket as a member.
				return "", fmt.Errorf("the pattern %q has an empty class, which this mapping does not know", pattern)
			}
		case r == ']' && inClass:
			inClass = false
			out.WriteRune(r)
		case r == '.' && !inClass:
			out.WriteString(`[^` + xsdLineTerminators + `]`)
		default:
			out.WriteRune(r)
		}
	}
	return out.String(), nil
}

func isLetter(c rune) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// schemaRegexp is a pattern of the schema, compiled with the engine of Go after the mapping.
type schemaRegexp struct {
	source string
	*regexp.Regexp
	// match, when not nil, is a matcher written by hand that accepts the same strings as Regexp. A test compares the
	// two.
	match func(string) bool
}

// newSchemaRegexp returns the schemaRegexp of a pattern and its compiled mapping. It uses the matcher written by hand
// for a pattern of handMatchers.
func newSchemaRegexp(pattern string, re *regexp.Regexp) schemaRegexp {
	return schemaRegexp{source: pattern, Regexp: re, match: handMatchers[pattern]}
}

// String gives the pattern as the schema writes it.
func (e schemaRegexp) String() string { return e.source }

// MatchString reports whether s matches the pattern.
func (e schemaRegexp) MatchString(s string) bool {
	if e.match != nil {
		return e.match(s)
	}
	return e.Regexp.MatchString(s)
}

// Patterns that the schema check matches with a function written by hand. The schema check runs them on most strings
// of a document, and the engine of Go reads them slower than the function does: TokenDatatype has the classes \p{L} and
// \p{N}, which keep the engine off its one-pass path.
const (
	tokenPattern  = `^(\p{L}|_)(\p{L}|\p{N}|[.\-_])*$`
	stringPattern = `^\S(.*\S)?$`
)

// handMatchers maps a pattern of the schema to its matcher written by hand. Each matcher accepts the strings that the
// engine of Go accepts for the mapping of the pattern [PRS-007]. TestHandMatchersAgreeWithTheEngine and
// FuzzHandMatchers compare them.
var handMatchers = map[string]func(string) bool{
	tokenPattern:  matchToken,
	stringPattern: matchString,
}

// matchToken matches TokenDatatype: a letter or an underscore, then letters, numbers, periods, hyphens and
// underscores. A byte that is not valid UTF-8 decodes to U+FFFD, which is neither a letter nor a number, as in the
// engine of Go.
func matchToken(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r < utf8.RuneSelf:
			ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_'
			if i > 0 {
				ok = ok || r >= '0' && r <= '9' || r == '.' || r == '-'
			}
			if !ok {
				return false
			}
		case unicode.IsLetter(r):
		case i > 0 && unicode.IsNumber(r):
		default:
			return false
		}
	}
	return true
}

// matchString matches StringDatatype after the mapping, ^[^\t\n\r ]([^\n\r]*[^\t\n\r ])?$: a string with no LF and
// no CR, whose first and last characters are not TAB or SPACE. The four characters are ASCII, and a byte of a multibyte
// sequence is never ASCII, so the function reads bytes.
func matchString(s string) bool {
	if s == "" || isXSDSpace(s[0]) || isXSDSpace(s[len(s)-1]) {
		return false
	}
	return strings.IndexByte(s, '\n') < 0 && strings.IndexByte(s, '\r') < 0
}

func isXSDSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// compilePattern is the engine of the library for the keyword pattern.
func compilePattern(pattern string) (jsonschema.Regexp, error) {
	translated, err := translate(pattern)
	if err != nil {
		return nil, err
	}
	re, err := regexp.Compile(translated)
	if err != nil {
		return nil, err
	}
	return newSchemaRegexp(pattern, re), nil
}
