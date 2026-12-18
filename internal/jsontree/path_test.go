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

package jsontree

import (
	"fmt"
	"strings"
	"testing"
)

func name(n string) Step { return Step{Name: n} }
func idx(i int) Step     { return Step{Index: i, IsIndex: true} }

func TestPathString(t *testing.T) {
	tests := []struct {
		id   string
		path Path
		want string
	}{
		{"JTR-004.02 root", Path{}, `$`},
		{"root as nil", nil, `$`},
		{"JTR-004.01 member and item", Path{name("catalog"), name("controls"), idx(0)}, `$['catalog']['controls'][0]`},
		{"JTR-003.01 quote and backslash", Path{name(`it's a\b`)}, `$['it\'s a\\b']`},
		{"JTR-003.02 control characters", Path{name("\n\x01\x1f")}, `$['\n\u0001\u001f']`},
		{"JTR-003.03 characters that stay", Path{name("/\"\x7fé")}, "$['/\"\x7fé']"},
		{"empty name", Path{name("")}, `$['']`},
		{"name that looks like an index", Path{name("0")}, `$['0']`},
		{"astral character", Path{name("\U0001F600")}, "$['\U0001F600']"},
		{"index 0, 7 and 10", Path{idx(0), idx(7), idx(10)}, `$[0][7][10]`},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			if got := tt.path.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestNameEscapesAgainstRFC9535 checks each character from U+0000 to U+007F against a table that this test writes out
// from the grammar of RFC 9535 section 2.7, not from the function under test.
//
// The grammar of a name in a Normalized Path says:
//
//	normal-escapable = %x62 / %x66 / %x6E / %x72 / %x74 / "'" / "\" / (%x75 normal-hexchar)
//	normal-hexchar   = "00" ( ("0" %x30-37) / ("0" %x62) / ("0" %x65-66) / ("1" normal-HEXDIG) )
//	normal-HEXDIG    = DIGIT / %x61-66
//
// A character that a short escape names (b, f, n, r, t, ' and \) uses its short escape. The hex form covers U+0000 to
// U+0007, U+000B, U+000E, U+000F and U+0010 to U+001F. Every other character of this range is unescaped.
func TestNameEscapesAgainstRFC9535(t *testing.T) {
	short := map[rune]string{
		0x08: `\b`, 0x0c: `\f`, 0x0a: `\n`, 0x0d: `\r`, 0x09: `\t`,
		'\'': `\'`, '\\': `\\`,
	}
	hexForm := map[rune]bool{0x0b: true, 0x0e: true, 0x0f: true}
	for c := rune(0); c <= 0x07; c++ {
		hexForm[c] = true
	}
	for c := rune(0x10); c <= 0x1f; c++ {
		hexForm[c] = true
	}
	// The two escape sets must cover U+0000 to U+001F with no gap and no overlap.
	for c := rune(0); c < 0x20; c++ {
		_, isShort := short[c]
		if isShort == hexForm[c] {
			t.Fatalf("the test table is wrong for U+%04X: short=%v hex=%v", c, isShort, hexForm[c])
		}
	}
	for c := rune(0); c <= 0x7f; c++ {
		var want string
		switch {
		case short[c] != "":
			want = short[c]
		case hexForm[c]:
			want = fmt.Sprintf(`\u%04x`, c)
		default:
			want = string(c)
		}
		got := Path{name(string(c))}.String()
		if exp := "$['" + want + "']"; got != exp {
			t.Errorf("U+%04X: got %q, want %q", c, got, exp)
		}
		// The text of a name has no raw control character and no raw quote or backslash.
		inner := strings.TrimSuffix(strings.TrimPrefix(got, "$['"), "']")
		if c != '\'' && c != '\\' && c >= 0x20 && inner != string(c) {
			t.Errorf("U+%04X: unescaped character changed to %q", c, inner)
		}
	}
}
