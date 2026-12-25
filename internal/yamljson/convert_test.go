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

package yamljson

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// convert runs Convert and fails the test on an error.
func convert(t *testing.T, in string) string {
	t.Helper()
	out, err := Convert([]byte(in))
	if err != nil {
		t.Fatalf("Convert(%q) = %v", in, err)
	}
	if !json.Valid(out) {
		t.Fatalf("Convert(%q) = %q, which is not valid JSON", in, out)
	}
	return string(out)
}

// convertFault runs Convert, checks that the error is a parse error with no entry, and returns it.
func convertFault(t *testing.T, in []byte) *oscalerr.Error {
	t.Helper()
	out, err := Convert(in)
	if err == nil {
		t.Fatalf("Convert gave %q and no error", out)
	}
	if out != nil {
		t.Errorf("Convert gave output %q with an error", out)
	}
	var oe *oscalerr.Error
	if !errors.As(err, &oe) {
		t.Fatalf("error %v is not an *oscalerr.Error", err)
	}
	if oe.Category != oscalerr.ErrParse {
		t.Errorf("category %v, want ErrParse", oe.Category)
	}
	if len(oe.Entries) != 0 {
		t.Errorf("error has %d entries, want none", len(oe.Entries))
	}
	return oe
}

// metadata wraps the lines of the metadata of a catalog, each indented by four spaces, as a document.
func metadata(lines ...string) string {
	return "catalog:\n  metadata:\n    " + strings.Join(lines, "\n    ") + "\n"
}

// portRange wraps the lines of the first port range of a system security plan.
func portRange(lines ...string) string {
	return "system-security-plan:\n" +
		"  system-implementation:\n" +
		"    components:\n" +
		"      - protocols:\n" +
		"          - port-ranges:\n" +
		"              - " + strings.Join(lines, "\n                ") + "\n"
}

const (
	catalogMeta = `{"catalog":{"metadata":`
	portPrefix  = `{"system-security-plan":{"system-implementation":{"components":[{"protocols":[{"port-ranges":[`
	portSuffix  = `]}]}]}}}`
)

func TestScalarTypeFollowsTheSchema(t *testing.T) {
	tests := []struct {
		name string // the scenario of YML-004 or YML-009 that the case proves
		in   string
		want string
	}{
		{"YML-004.01 number form at a string location", metadata("version: 1.0"), catalogMeta + `{"version":"1.0"}}}`},
		{"YML-004.02 trailing zero", metadata("props:", "  - value: 1.10"), catalogMeta + `{"props":[{"value":"1.10"}]}}}`},
		{"YML-004.03 boolean form", metadata("title: yes"), catalogMeta + `{"title":"yes"}}}`},
		{
			"YML-004.04 null forms",
			metadata("props:", "  - remarks: null", "  - remarks: ~", "  - remarks:"),
			catalogMeta + `{"props":[{"remarks":"null"},{"remarks":"~"},{"remarks":""}]}}}`,
		},
		{"YML-004.05 scalar tag", metadata("props:", "  - value: !!int 7"), catalogMeta + `{"props":[{"value":"7"}]}}}`},
		{"YML-004.06 quoted scalar at a number location", portRange(`start: "443"`), portPrefix + `{"start":443}` + portSuffix},
		{"YML-004.07 hexadecimal form", portRange("start: 0x1BB"), portPrefix + `{"start":"0x1BB"}` + portSuffix},
		{
			"YML-004.08 boolean location, text yes",
			"profile:\n  merge:\n    as-is: yes\n",
			`{"profile":{"merge":{"as-is":"yes"}}}`,
		},
		{
			"YML-004.09 datetime text",
			metadata("last-modified: 2024-01-02T03:04:05.1234567Z"),
			catalogMeta + `{"last-modified":"2024-01-02T03:04:05.1234567Z"}}}`,
		},
		{"YML-004.10 plus sign", portRange("start: +443"), portPrefix + `{"start":"+443"}` + portSuffix},
		{"number text 443.0", portRange("start: 443.0"), portPrefix + `{"start":443.0}` + portSuffix},
		{"number with exponent", portRange("start: -1.5E+3"), portPrefix + `{"start":-1.5E+3}` + portSuffix},
		{"number zero", portRange("start: 0"), portPrefix + `{"start":0}` + portSuffix},
		{"leading zero", portRange("start: 01"), portPrefix + `{"start":"01"}` + portSuffix},
		{"bare fraction", portRange("start: .5"), portPrefix + `{"start":".5"}` + portSuffix},
		{"empty fraction", portRange("start: 1."), portPrefix + `{"start":"1."}` + portSuffix},
		{"empty exponent", portRange("start: 1e"), portPrefix + `{"start":"1e"}` + portSuffix},
		{"lone minus", portRange(`start: "-"`), portPrefix + `{"start":"-"}` + portSuffix},
		{"empty number", portRange("start:"), portPrefix + `{"start":""}` + portSuffix},
		{"boolean true", "profile:\n  merge:\n    as-is: true\n", `{"profile":{"merge":{"as-is":true}}}`},
		{"boolean false quoted", "profile:\n  merge:\n    as-is: \"false\"\n", `{"profile":{"merge":{"as-is":false}}}`},
		{"boolean capital", "profile:\n  merge:\n    as-is: True\n", `{"profile":{"merge":{"as-is":"True"}}}`},
		{"member the schema does not define", "catalog:\n  x: 1\n", `{"catalog":{"x":"1"}}`},
		{"document at the root", "7\n", `"7"`},
		{"tag on a sequence YML-009.03", "catalog:\n  groups: !!omap\n    - a: 1\n    - b: 2\n", `{"catalog":{"groups":[{"a":"1"},{"b":"2"}]}}`},
		{"tag on a mapping", "catalog: !!set\n  a: 1\n", `{"catalog":{"a":"1"}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := convert(t, tc.in); got != tc.want {
				t.Errorf("Convert =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

func TestStructure(t *testing.T) { // YML-003.01
	in := "a:\n  - b: 1\n    c: [x, y]\n  - d: {e: f}\ng: h\n"
	want := `{"a":[{"b":"1","c":["x","y"]},{"d":{"e":"f"}}],"g":"h"}`
	if got := convert(t, in); got != want {
		t.Errorf("Convert = %s, want %s", got, want)
	}
}

func TestStringsKeepTheirText(t *testing.T) {
	in := "a: \"q\\\" b\\\\ \\n \\t \\u0001 \\x7f é 日本\"\nb: |\n  one\n  two\nc: 'it''s'\n\"d\\\"e\": f\n"
	var got map[string]string
	if err := json.Unmarshal([]byte(convert(t, in)), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"a": "q\" b\\ \n \t \x01 \x7f é 日本", "b": "one\ntwo\n", "c": "it's", "d\"e": "f"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("member %q = %q, want %q", k, got[k], v)
		}
	}
}

func TestMemberOrderIsTheOrderOfTheInput(t *testing.T) {
	if got := convert(t, "z: 1\na: 2\nm: 3\n"); got != `{"z":"1","a":"2","m":"3"}` {
		t.Errorf("Convert = %s", got)
	}
}

func TestEachFaultIsAParseErrorWithNoEntry(t *testing.T) {
	tests := []struct {
		name     string
		in       []byte
		wantLine string // the position that the message must name, or "" for no position
	}{
		{"YML-002.01 syntax error", []byte("a: [b, c\n"), ""},
		{"YML-002.02 two documents", []byte("a: 1\n---\nb: 2\n"), ""},
		{"YML-002.03 comment only", []byte("# nothing\n"), ""},
		{"empty input", []byte(""), ""},
		{"YML-002.04 UTF-16 with a byte order mark", []byte("\xff\xfea\x00:\x00 \x001\x00"), ""},
		{"invalid byte", []byte("a: \xc3\x28\n"), ""},
		{"NUL byte", []byte("a: b\x00c\n"), ""},
		{"YML-003.02 sequence as a key", []byte("? [a, b]\n: c\n"), "line 1"},
		{"mapping as a key", []byte("{a: b}: c\n"), "line 1"},
		{"YML-003.03 same text", []byte("title: x\n\"title\": y\n"), "line 2, column 1"},
		{"same text, nested", []byte("m:\n  a: 1\n  b: 2\n  a: 3\n"), "line 4, column 3"},
		{"YML-009.02 alias in its own node", []byte("a: &a\n  b: *a\n"), "line 2, column 6"},
		{"alias in its own sequence", []byte("a: &a\n  - *a\n"), "line 2, column 5"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			oe := convertFault(t, tc.in)
			if oe.Limit != "" {
				t.Errorf("limit %q, want none", oe.Limit)
			}
			if tc.wantLine != "" && !strings.Contains(oe.Error(), tc.wantLine) {
				t.Errorf("message %q does not name %q", oe.Error(), tc.wantLine)
			}
		})
	}
}

func TestAliasIsReadAtItsOwnLocation(t *testing.T) { // YML-009.01
	in := "system-security-plan:\n  system-implementation:\n    components:\n      - protocols:\n          - port-ranges:\n" +
		"              - start: &n 443\n" +
		"      - props:\n          - value: *n\n"
	want := `{"system-security-plan":{"system-implementation":{"components":[{"protocols":[{"port-ranges":[{"start":443}]}]},` +
		`{"props":[{"value":"443"}]}]}}}`
	if got := convert(t, in); got != want {
		t.Errorf("Convert =\n%s\nwant\n%s", got, want)
	}
}

func TestAliasToAMappingAndAKey(t *testing.T) { // YML-009
	got := convert(t, "a: &m {x: 1}\nb: *m\n? &k key\n: v\n")
	if want := `{"a":{"x":"1"},"b":{"x":"1"},"key":"v"}`; got != want {
		t.Errorf("Convert = %s, want %s", got, want)
	}
	// The alias key *k has the text of the anchored key, which the mapping already holds.
	oe := convertFault(t, []byte("? &k key\n: v\n*k : w\n"))
	if !strings.Contains(oe.Error(), `"key"`) {
		t.Errorf("message %q does not name the key", oe.Error())
	}
}

func TestAnAliasOfAnAnchorOutsideThePathIsNoCycle(t *testing.T) {
	if got := convert(t, "a: &a {x: 1}\nb: [*a, *a]\n"); got != `{"a":{"x":"1"},"b":[{"x":"1"},{"x":"1"}]}` {
		t.Errorf("Convert = %s", got)
	}
}

func TestMergeKeyIsAnOrdinaryKey(t *testing.T) { // YML-009.04
	got := convert(t, "base: &b {x: 1}\ncatalog:\n  metadata:\n    <<: *b\n")
	want := `{"base":{"x":"1"},"catalog":{"metadata":{"<<":{"x":"1"}}}}`
	if got != want {
		t.Errorf("Convert = %s, want %s", got, want)
	}
}

// nestedFlow returns n nested flow sequences.
func nestedFlow(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }

func TestDepthLimit(t *testing.T) { // YOP-007.01, YOP-007.02
	t.Run("flow at the limit", func(t *testing.T) {
		convert(t, nestedFlow(jsontree.MaxDepth)+"\n")
	})
	t.Run("flow over the limit", func(t *testing.T) {
		oe := convertFault(t, []byte(nestedFlow(jsontree.MaxDepth+1)+"\n"))
		if oe.Limit != jsontree.DepthLimit {
			t.Errorf("limit %q, want %q", oe.Limit, jsontree.DepthLimit)
		}
	})
	t.Run("block sequences at the limit", func(t *testing.T) {
		convert(t, strings.Repeat("- ", jsontree.MaxDepth)+"x\n")
	})
	t.Run("block sequences over the limit", func(t *testing.T) {
		oe := convertFault(t, []byte(strings.Repeat("- ", jsontree.MaxDepth+1)+"x\n"))
		if oe.Limit != jsontree.DepthLimit {
			t.Errorf("limit %q, want %q", oe.Limit, jsontree.DepthLimit)
		}
	})
	t.Run("block mappings over the limit", func(t *testing.T) {
		var b strings.Builder
		for i := 0; i <= jsontree.MaxDepth; i++ {
			b.WriteString(strings.Repeat(" ", i) + "k:\n")
		}
		b.WriteString(strings.Repeat(" ", jsontree.MaxDepth+1) + "x\n")
		oe := convertFault(t, []byte(b.String()))
		if oe.Limit != jsontree.DepthLimit {
			t.Errorf("limit %q, want %q", oe.Limit, jsontree.DepthLimit)
		}
	})
	t.Run("through an alias", func(t *testing.T) {
		in := "a: &x " + nestedFlow(600) + "\nb: " + strings.Repeat("[", 500) + "*x" + strings.Repeat("]", 500) + "\n"
		oe := convertFault(t, []byte(in))
		if oe.Limit != jsontree.DepthLimit {
			t.Errorf("limit %q, want %q", oe.Limit, jsontree.DepthLimit)
		}
	})
	t.Run("an alias at the limit", func(t *testing.T) {
		// The root mapping is depth 1, the alias reads a sequence of depth 2 at depth 2, and the total is 3.
		convert(t, "a: &x [[]]\nb: [*x]\n")
	})
}

func TestAliasNodeLimit(t *testing.T) { // YOP-006
	// The alias b expands the sequence x, which holds n scalars: the expansion adds n+1 nodes.
	seq := func(n int) string {
		return "a: &x [" + strings.Repeat("0,", n-1) + "0]\nb: *x\n"
	}
	t.Run("exactly the limit", func(t *testing.T) {
		convert(t, seq(MaxAliasNodes-1))
	})
	t.Run("one over the limit", func(t *testing.T) {
		oe := convertFault(t, []byte(seq(MaxAliasNodes)))
		if oe.Limit != AliasNodesLimit {
			t.Errorf("limit %q, want %q", oe.Limit, AliasNodesLimit)
		}
	})
	t.Run("nested aliases", func(t *testing.T) { // YOP-006.01
		var b strings.Builder
		b.WriteString("l0: &l0 [a]\n")
		for level := 1; level <= 7; level++ {
			b.WriteString("l" + strconv.Itoa(level) + ": &l" + strconv.Itoa(level) + " [")
			for i := range 10 {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString("*l" + strconv.Itoa(level-1))
			}
			b.WriteString("]\n")
		}
		oe := convertFault(t, []byte(b.String()))
		if oe.Limit != AliasNodesLimit {
			t.Errorf("limit %q, want %q", oe.Limit, AliasNodesLimit)
		}
	})
	t.Run("many aliases under the limit", func(t *testing.T) { // YOP-006.02
		var b strings.Builder
		b.WriteString("a: &v text\n")
		for i := range 500 {
			b.WriteString("k" + strconv.Itoa(i) + ": *v\n")
		}
		convert(t, b.String())
	})
}

func TestAliasByteLimit(t *testing.T) { // YOP-008
	const mib = 1 << 20
	aliases := func(n int) []byte {
		var b strings.Builder
		b.WriteString("a: &v \"" + strings.Repeat("x", mib) + "\"\n")
		for i := range n {
			b.WriteString("k" + strconv.Itoa(i) + ": *v\n")
		}
		return []byte(b.String())
	}
	if MaxAliasBytes != 64*mib {
		t.Fatalf("MaxAliasBytes = %d, want 64 MiB", MaxAliasBytes)
	}
	t.Run("exactly the limit", func(t *testing.T) {
		if _, err := Convert(aliases(64)); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("one over the limit", func(t *testing.T) {
		oe := convertFault(t, aliases(65))
		if oe.Limit != AliasBytesLimit {
			t.Errorf("limit %q, want %q", oe.Limit, AliasBytesLimit)
		}
	})
	t.Run("keys count", func(t *testing.T) {
		// A key of 1 MiB that an alias gives to a mapping that an alias expands counts as bytes.
		in := "m: &m {\"" + strings.Repeat("k", mib) + "\": 1}\n"
		for i := range 65 {
			in += "n" + strconv.Itoa(i) + ": *m\n"
		}
		oe := convertFault(t, []byte(in))
		if oe.Limit != AliasBytesLimit {
			t.Errorf("limit %q, want %q", oe.Limit, AliasBytesLimit)
		}
	})
}

func TestConvertIsSafeForConcurrentUse(t *testing.T) {
	done := make(chan string, 4)
	for range 4 {
		go func() {
			out, err := Convert([]byte("a: &x [1]\nb: *x\n"))
			if err != nil {
				done <- err.Error()
				return
			}
			done <- string(out)
		}()
	}
	for range 4 {
		if got := <-done; got != `{"a":["1"],"b":["1"]}` {
			t.Errorf("Convert = %s", got)
		}
	}
}

func TestIsJSONNumber(t *testing.T) {
	for _, s := range []string{"0", "-0", "7", "10", "-12", "0.5", "1.25", "1e5", "1E-5", "2.5e+10", "0e0"} {
		if !isJSONNumber(s) {
			t.Errorf("isJSONNumber(%q) = false", s)
		}
	}
	for _, s := range []string{"", "-", "+1", "01", "00", ".5", "1.", "1e", "1e+", "0x1", "1_000", "NaN", "Infinity", " 1", "1 ", "--1", "1.2.3"} {
		if isJSONNumber(s) {
			t.Errorf("isJSONNumber(%q) = true", s)
		}
	}
}

// TestLimitsDocument checks that docs/limits.md names each limit of this package with its value, so the file and the code
// cannot differ unseen [PRS-010.04].
func TestLimitsDocument(t *testing.T) {
	data, err := os.ReadFile("../../docs/limits.md")
	if err != nil {
		t.Fatal(err)
	}
	flat := strings.Join(strings.Fields(string(data)), " ")
	for _, l := range []struct {
		name  string
		value int
	}{
		{AliasNodesLimit, MaxAliasNodes},
		{AliasBytesLimit, MaxAliasBytes},
	} {
		i := strings.Index(flat, "## "+l.name)
		if i < 0 {
			t.Errorf("docs/limits.md has no entry %q", l.name)
			continue
		}
		section := flat[i:]
		if want := "Name: `" + l.name + "`."; !strings.Contains(section, want) {
			t.Errorf("entry %q does not state %q", l.name, want)
		}
		if want := "Value: " + strconv.Itoa(l.value) + " "; !strings.Contains(section, want) {
			t.Errorf("entry %q does not state %q", l.name, want)
		}
	}
	if !strings.Contains(flat, "## "+jsontree.DepthLimit) {
		t.Errorf("docs/limits.md has no entry %q", jsontree.DepthLimit)
	}
}

func TestMixedBlockAndFlowDepthLimit(t *testing.T) {
	mixed := func(block, flow int) []byte {
		var b strings.Builder
		for i := range block {
			b.WriteString(strings.Repeat(" ", i) + "k:\n")
		}
		b.WriteString(strings.Repeat(" ", block) + nestedFlow(flow) + "\n")
		return []byte(b.String())
	}
	t.Run("at the limit", func(t *testing.T) {
		convert(t, string(mixed(500, 500)))
	})
	t.Run("over the limit", func(t *testing.T) {
		oe := convertFault(t, mixed(500, 501))
		if oe.Limit != jsontree.DepthLimit {
			t.Errorf("limit %q, want %q", oe.Limit, jsontree.DepthLimit)
		}
	})
}

func TestLimitOperationsAreDocumented(t *testing.T) {
	data, err := os.ReadFile("../../docs/limits.md")
	if err != nil {
		t.Fatal(err)
	}
	flat := strings.Join(strings.Fields(string(data)), " ")
	section := func(name string) string {
		t.Helper()
		marker := "## " + name
		start := strings.Index(flat, marker)
		if start < 0 {
			t.Fatalf("docs/limits.md has no entry %q", name)
		}
		rest := flat[start+len(marker):]
		if end := strings.Index(rest, " ## "); end >= 0 {
			rest = rest[:end]
		}
		return rest
	}
	yamlOperations := []string{
		"yaml.Parse", "yaml.ParseString", "yaml.ParseFile",
		"yaml.ParseReport", "yaml.ParseReportString", "yaml.ParseReportFile",
		"the eight typed YAML parsers", "the eight typed YAML report forms",
	}
	resolveOperations := []string{"ResolveImport", "ResolveDocumentLink", "CheckRemoteConstraints", "ResolveProfile"}
	for _, name := range []string{jsontree.DepthLimit, "constraint-work", "constraint-failures"} {
		text := section(name)
		for _, operation := range yamlOperations {
			if !strings.Contains(text, operation) {
				t.Errorf("the entry %q does not name %q", name, operation)
			}
		}
	}
	aliasNodes := section(AliasNodesLimit)
	for _, operation := range append(append([]string{}, yamlOperations...), resolveOperations...) {
		if !strings.Contains(aliasNodes, operation) {
			t.Errorf("the entry %q does not name %q", AliasNodesLimit, operation)
		}
	}
	if !strings.Contains(aliasNodes, "for each YAML target") {
		t.Errorf("the entry %q does not state the budget of each YAML target", AliasNodesLimit)
	}
	aliasBytes := section(AliasBytesLimit)
	if !strings.Contains(aliasBytes, "same operations as") || !strings.Contains(aliasBytes, AliasNodesLimit) {
		t.Errorf("the entry %q does not use the operation list of %q", AliasBytesLimit, AliasNodesLimit)
	}
}
