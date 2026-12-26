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
	"errors"
	"fmt"
	"io/fs"
	"path"
	"reflect"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// j writes the escape of a JSON string in a Go test source. It replaces each "@u" with a backslash and "u".
func j(s string) string { return strings.ReplaceAll(s, "@u", "\\u") }

func mustParse(t *testing.T, in string) Value {
	t.Helper()
	v, err := Parse([]byte(in))
	if err != nil {
		t.Fatalf("Parse(%q) error: %v", in, err)
	}
	return v
}

// wantParseError checks that Parse fails with a parse error that has no limit and no entries.
func wantParseError(t *testing.T, in string) *oscalerr.Error {
	t.Helper()
	v, err := Parse([]byte(in))
	if err == nil {
		t.Fatalf("Parse(%.60q) = %v, want a parse error", in, v)
	}
	var oe *oscalerr.Error
	if !errors.As(err, &oe) || !errors.Is(err, oscalerr.ErrParse) {
		t.Fatalf("Parse(%.60q) error %v is not a parse error", in, err)
	}
	if v != nil {
		t.Errorf("Parse(%.60q) returned a value with an error", in)
	}
	return oe
}

func wantPlainParseError(t *testing.T, in string) {
	t.Helper()
	oe := wantParseError(t, in)
	if oe.Limit != "" || len(oe.Entries) != 0 || oe.Incomplete {
		t.Errorf("Parse(%.60q): limit %q, %d entries, incomplete %v; want a plain parse error",
			in, oe.Limit, len(oe.Entries), oe.Incomplete)
	}
}

func wantLimitError(t *testing.T, in string) {
	t.Helper()
	oe := wantParseError(t, in)
	if oe.Limit != DepthLimit || len(oe.Entries) != 0 || oe.Incomplete {
		t.Errorf("Parse(%.60q): limit %q, %d entries, incomplete %v; want limit %q with no entries",
			in, oe.Limit, len(oe.Entries), oe.Incomplete, DepthLimit)
	}
}

// JTR-001.01
func TestParseNumberText(t *testing.T) {
	v := mustParse(t, `[1.0, 1e2, -0]`)
	want := Array{Number("1.0"), Number("1e2"), Number("-0")}
	if !reflect.DeepEqual(v, want) {
		t.Errorf("got %#v, want %#v", v, want)
	}
	for _, n := range []string{"0", "-1", "10", "0.5", "-0.0", "1E+2", "1e-2", "123456789012345678901234567890", "1.5e300"} {
		if got := mustParse(t, n); got != Number(n) {
			t.Errorf("Parse(%q) = %#v", n, got)
		}
	}
}

// JTR-001.02
func TestParseMemberOrder(t *testing.T) {
	v := mustParse(t, `{"b":1,"a":2}`)
	want := Object{{"b", Number("1")}, {"a", Number("2")}}
	if !reflect.DeepEqual(v, want) {
		t.Errorf("got %#v, want %#v", v, want)
	}
}

func TestParseKinds(t *testing.T) {
	tests := []struct {
		in   string
		want Value
	}{
		{`null`, Null{}},
		{`true`, Bool(true)},
		{`false`, Bool(false)},
		{`"x"`, String("x")},
		{`""`, String("")},
		{`[]`, Array{}},
		{`{}`, Object{}},
		{`[null,[true],{"a":[]}]`, Array{Null{}, Array{Bool(true)}, Object{{"a", Array{}}}}},
		{"\"\xef\xbf\xbd\"", String("�")}, // a literal U+FFFD in a string parses
		{`"\"\\\/\b\f\n\r\t"`, String("\"\\/\b\f\n\r\t")},
		{j(`"@u0041@u00e9@u00E9"`), String("A\u00e9\u00e9")},
		{`"\u0000"`, String("\x00")},
		{"\"\u00e9\U0001F600\"", String("\u00e9\U0001F600")}, // literal characters
		{j(`{"@u0061b":1}`), Object{{"ab", Number("1")}}},
	}
	for _, tt := range tests {
		got, err := Parse([]byte(tt.in))
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.in, err)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Parse(%q) = %#v, want %#v", tt.in, got, tt.want)
		}
	}
}

// JTR-005.01
func TestParseSurrogatePair(t *testing.T) {
	if got := mustParse(t, j(`"@ud83d@ude00"`)); got != String("\U0001F600") {
		t.Errorf("got %q, want U+1F600", got)
	}
	if got := mustParse(t, j(`"a@uD83D@uDE00b"`)); got != String("a\U0001F600b") {
		t.Errorf("got %q", got)
	}
}

// JTR-005.02
func TestParseWhiteSpace(t *testing.T) {
	want := Object{{"a", Array{Number("1")}}}
	for _, in := range []string{
		"\n{\"a\":[1]}\n",
		" \t\r\n{ \"a\" :\t[ 1 ]\r\n} \n",
		"\n\n[]\n",
	} {
		v := mustParse(t, in)
		if strings.Contains(in, "{") && !reflect.DeepEqual(v, want) {
			t.Errorf("Parse(%q) = %#v", in, v)
		}
	}
	// Only four characters are white space.
	for _, in := range []string{"\f[]", "[]\v", "\u00a0[]", "[\x0b]", "[\u2028]"} {
		wantPlainParseError(t, in)
	}
}

// JTR-006.01 to JTR-006.04 and the cases of task 2.2.
func TestParseRejects(t *testing.T) {
	tests := []struct{ name, in string }{
		{"JTR-006.01 0xFF in a string", "\"a\xffb\""},
		{"JTR-006.02 text after the document", `{} {}`},
		{"JTR-006.03 leading zero", `[01]`},
		{"JTR-006.04 byte order mark", "\xef\xbb\xbf{}"},
		{"leading zero at top level", `01`},
		{"plus sign", `+1`},
		{"no fraction digits", `1.`},
		{"no integer digits", `.5`},
		{"NaN", `NaN`},
		{"Infinity", `Infinity`},
		{"bare minus", `-`},
		{"minus then letter", `-a`},
		{"empty exponent", `1e`},
		{"exponent sign only", `1e+`},
		{"hex number", `0x10`},
		{"trailing comma in array", `[1,]`},
		{"leading comma in array", `[,1]`},
		{"missing value in object", `{"a"}`},
		{"trailing comma in object", `{"a":1,}`},
		{"single quotes", `'a'`},
		{"unquoted key", `{a:1}`},
		{"unterminated string", `"abc`},
		{"unterminated array", `[1,2`},
		{"unterminated object", `{"a":1`},
		{"empty input", ``},
		{"only white space", " \n"},
		{"raw newline in string", "\"a\nb\""},
		{"raw tab in string", "\"a\tb\""},
		{"raw NUL in string", "\"a\x00b\""},
		{"raw 0x1F in string", "\"a\x1fb\""},
		{"truncated multi-byte sequence before the closing quote", "\"a\xc3\""},
		{"truncated three-byte sequence", "\"a\xe2\x82\""},
		{"overlong encoding", "\"\xc0\x80\""},
		{"UTF-8 encoded surrogate", "\"\xed\xa0\x80\""},
		{"code point over U+10FFFF", "\"\xf4\x90\x80\x80\""},
		{"0xFF in a key", "{\"a\xff\":1}"},
		{"0xFF between tokens", "[1,\xff2]"},
		{"0xFF after the document", "{}\xff"},
		{"0xFF where a value starts", "\xff"},
		{"bad escape", `"\x41"`},
		{"escape at the end", `"\`},
		{"short unicode escape", `"\u12"`},
		{"bad hex digit", `"\u12G4"`},
		{"truncated literal", `nul`},
		{"wrong literal", `nulL`},
		{"True", `True`},
		{"comment", `[1 /* c */]`},
		{"missing colon", `{"a" 1}`},
		{"missing comma", `[1 2]`},
		{"two documents", `[]1`},
		{"literal then letter", `truex`},
		{"closing bracket alone", `]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantPlainParseError(t, tt.in) })
	}
}

func TestParseErrorMessageHasOffset(t *testing.T) {
	oe := wantParseError(t, `[1, ?]`)
	if !strings.Contains(oe.Error(), "byte 4") {
		t.Errorf("message %q does not name the byte offset 4", oe.Error())
	}
}

// JTR-007.01 to JTR-007.03
func TestParseDuplicateKeys(t *testing.T) {
	for _, in := range []string{
		`{"a":1,"a":2}`,
		j(`{"a":1,"@u0061":2}`),
		j(`{"@u0061":1,"a":2}`),
		`{"a":1,"b":2,"c":3,"a":4}`,                      // a key repeats after other members
		`{"x":{"a":1,"a":2}}`,                            // the duplicate is in a nested object
		`[{"a":1},{"b":1,"b":2}]`,                        // the duplicate is in a later item
		`{"a":{"a":1},"b":1,"a":3}`,                      // the same key at two levels, then a repeat
		j(`{"@ud83d@ude00":1,"`) + "\U0001F600" + `":2}`, // an escaped pair and the literal character
	} {
		wantPlainParseError(t, in)
	}
	for _, in := range []string{
		`[{"a":1},{"a":2}]`,
		`{"a":{"a":1}}`,
		`{"a":1,"A":2}`,
		`{"":1," ":2}`,
	} {
		mustParse(t, in)
	}
}

// TestParseDuplicateKeysInLargeObjects covers the objects whose keys the reader keeps in a map, from mapKeysAt members
// on, and the change from the scan to the map.
func TestParseDuplicateKeysInLargeObjects(t *testing.T) {
	object := func(n int, extra ...string) string {
		var b strings.Builder
		b.WriteString("{")
		for i := range n {
			fmt.Fprintf(&b, `"k%d":%d,`, i, i)
		}
		for _, k := range extra {
			fmt.Fprintf(&b, `"%s":0,`, k)
		}
		return strings.TrimSuffix(b.String(), ",") + "}"
	}
	for _, n := range []int{mapKeysAt - 1, mapKeysAt, mapKeysAt + 1, 3 * mapKeysAt} {
		for _, dup := range []string{"k0", fmt.Sprintf("k%d", n-1), fmt.Sprintf("k%d", n/2)} {
			wantPlainParseError(t, object(n, dup))
			wantPlainParseError(t, `[`+object(n, dup)+`]`)
		}
		wantPlainParseError(t, object(n, "x", "y", "x"))
		v := mustParse(t, object(n, "x", "y"))
		obj, ok := v.(Object)
		if !ok || len(obj) != n+2 {
			t.Fatalf("object of %d members: got %d members", n+2, len(obj))
		}
		for i := range n {
			if want := fmt.Sprintf("k%d", i); obj[i].Key != want {
				t.Fatalf("member %d: key %q, want %q", i, obj[i].Key, want)
			}
		}
	}
	// A large object in a large object: each keeps its own keys.
	inner := object(2 * mapKeysAt)
	mustParse(t, strings.Replace(object(2*mapKeysAt), `"k1":1`, `"k1":`+inner, 1))
}

// JTR-008.01 to JTR-008.04
func TestParseLoneSurrogates(t *testing.T) {
	for _, in := range []string{
		`"\ud800"`,
		`"\udbff"`,
		`"\ude00"`,
		`"\udfff"`,
		j(`"@ud800@u0041"`),
		`"\ud800x\udc00"`,
		j(`"@ud800@ud800@udc00"`),
		`"\udc00\ud800"`,
		`"\ud800"x`,
		`"\ud800`,
		`{"\ud800":1}`,
		`"\ud800\u"`,
	} {
		wantPlainParseError(t, in)
	}
}

// JTR-009.01 to JTR-009.05
func TestParseDepth(t *testing.T) {
	nest := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	nestObj := func(n int) string {
		return strings.Repeat(`{"a":`, n) + "1" + strings.Repeat("}", n)
	}
	// JTR-009.01
	mustParse(t, nest(MaxDepth))
	mustParse(t, nestObj(MaxDepth))
	// JTR-009.02
	wantLimitError(t, nest(MaxDepth+1))
	// JTR-009.03
	wantLimitError(t, nestObj(MaxDepth+1))
	// JTR-009.04
	wantLimitError(t, strings.Repeat("[", 100000))
	wantLimitError(t, strings.Repeat(`{"a":`, 100000))
	// JTR-009.05
	wantPlainParseError(t, strings.Repeat("[", MaxDepth)+"1[")
	// A scalar adds no depth.
	mustParse(t, strings.Repeat("[", MaxDepth-1)+"[1,2,\"x\",null,true]"+strings.Repeat("]", MaxDepth-1))
	// Siblings do not add depth.
	mustParse(t, "["+strings.Repeat("[],", 5000)+"[]]")
	if MaxDepth != 1000 {
		t.Errorf("MaxDepth = %d, want 1000", MaxDepth)
	}
}

func TestParseDepthLimitError(t *testing.T) {
	_, err := Parse([]byte(strings.Repeat("[", MaxDepth+1)))
	var oe *oscalerr.Error
	if !errors.As(err, &oe) {
		t.Fatalf("error %v is not an *oscalerr.Error", err)
	}
	if !errors.Is(err, oscalerr.ErrParse) || errors.Is(err, oscalerr.ErrLimitExceeded) {
		t.Errorf("error %v: want a parse error and not a limit-exceeded error", err)
	}
	if oe.Limit != "json-depth" || len(oe.Entries) != 0 || oe.Incomplete {
		t.Errorf("limit %q, entries %d, incomplete %v", oe.Limit, len(oe.Entries), oe.Incomplete)
	}
}

// JTR-010.01 to JTR-010.03
func TestParseFirstFault(t *testing.T) {
	deep := strings.Repeat("[", MaxDepth+1)
	// JTR-010.01
	wantPlainParseError(t, "[01,"+deep)
	// JTR-010.02
	wantLimitError(t, deep+"\xff")
	// JTR-010.03
	wantPlainParseError(t, `{"a":1,"a":`+strings.Repeat("[", MaxDepth))
	// More cases: a lone surrogate before and after the limit, an invalid byte before the limit.
	wantPlainParseError(t, `["\ud800",`+deep)
	wantPlainParseError(t, "[\"\xff\","+deep)
	wantLimitError(t, "["+deep+`"\ud800"`)
	wantLimitError(t, deep+`{"a":1,"a":2}`)
	wantPlainParseError(t, `{"a":1,"a":2}`+deep)
	// A second document after the first is a fault at the second document, before its depth.
	wantPlainParseError(t, "[] "+deep)
}

// archiveFS opens the pinned archive.
func archiveFS(t testing.TB) fs.FS {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

const corpusDocuments = "corpus/1.2.3/documents"

func TestParseCorpusValidDocuments(t *testing.T) {
	archive := archiveFS(t)
	dir := path.Join(corpusDocuments, "valid")
	files, err := fs.Glob(archive, dir+"/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no .json file in %s", dir)
	}
	for _, f := range files {
		data, err := fs.ReadFile(archive, f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(data); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func TestParseCorpusInvalidUTF8(t *testing.T) {
	archive := archiveFS(t)
	data, err := fs.ReadFile(archive, path.Join(corpusDocuments, "invalid", "invalid-utf8.json"))
	if err != nil {
		t.Fatal(err)
	}
	wantPlainParseError(t, string(data))
}
