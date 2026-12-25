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
}

// String gives the pattern as the schema writes it.
func (e schemaRegexp) String() string { return e.source }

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
	return schemaRegexp{source: pattern, Regexp: re}, nil
}
