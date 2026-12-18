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

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// The patterns of the schema are regular expressions of ECMA-262, as draft-07 of JSON Schema defines. The engine of Go
// is RE2. This file maps the first to the second [PRS-007]. docs/regex.md documents the mapping.

// ecmaWhiteSpace is the set of the characters that the class \s of ECMA-262 holds: the WhiteSpace and the
// LineTerminator productions. It is written as the inside of a class of RE2.
const ecmaWhiteSpace = `\t\n\x0b\f\r \x{a0}\x{feff}\x{2028}\x{2029}\p{Zs}`

// ecmaLineTerminators is the set of the characters that the dot of ECMA-262 does not match.
const ecmaLineTerminators = `\n\r\x{2028}\x{2029}`

// knownEscapes are the escapes of a letter that have the same meaning in ECMA-262 and in RE2 for the strings that the
// tree holds: the classes \d \D \w \W, the boundaries \b \B, the controls, and the Unicode property classes \p \P. The
// escape \S has its own rewrite. Any other escape of a letter has another meaning, or none, in one of the two engines.
const knownEscapes = "dDwWbBnrtfvpP"

// translate rewrites a pattern of ECMA-262 to a pattern of RE2 that accepts the same strings. It rewrites \S and the dot
// outside a class. It returns an error for each construct whose meaning differs and that it does not rewrite.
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
				out.WriteString(`[^` + ecmaWhiteSpace + `]`)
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
				// ECMA-262 reads [] as an empty class. RE2 reads the bracket as a member.
				return "", fmt.Errorf("the pattern %q has an empty class, which this mapping does not know", pattern)
			}
		case r == ']' && inClass:
			inClass = false
			out.WriteRune(r)
		case r == '.' && !inClass:
			out.WriteString(`[^` + ecmaLineTerminators + `]`)
		default:
			out.WriteRune(r)
		}
	}
	return out.String(), nil
}

func isLetter(c rune) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// ecmaRegexp is a pattern of the schema, compiled with the engine of Go after the mapping.
type ecmaRegexp struct {
	source string
	*regexp.Regexp
}

// String gives the pattern as the schema writes it.
func (e ecmaRegexp) String() string { return e.source }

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
	return ecmaRegexp{source: pattern, Regexp: re}, nil
}
