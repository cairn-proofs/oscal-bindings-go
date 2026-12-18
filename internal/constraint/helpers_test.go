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

package constraint

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// tree reads JSON text into a tree.
func tree(t testing.TB, text string) jsontree.Value {
	t.Helper()
	v, err := jsontree.Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse %s: %v", text, err)
	}
	return v
}

// quote writes a JSON string.
func quote(s string) string { return fmt.Sprintf("%q", s) }

// list writes a JSON array of strings.
func list(items ...string) string {
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = quote(s)
	}
	return "[" + strings.Join(q, ",") + "]"
}

// idMember writes the member id of an entry. An empty id gives the JSON null, as the manifest does.
func idMember(id string) string {
	if id == "" {
		return `"id":null`
	}
	return `"id":` + quote(id)
}

// allowedEntry writes an allowed-values entry. The context and the target are one query each.
func allowedEntry(id string, allowOther bool, ctx, target string, values ...string) string {
	return fmt.Sprintf(`{"kind":"allowed-values",%s,"allow-other":%t,"context":{"document":%s},"target":%s,"values":%s}`,
		idMember(id), allowOther, list(ctx), list(target), list(values...))
}

// cardinalityEntry writes a has-cardinality entry. A negative bound is left out.
func cardinalityEntry(id, ctx, target string, minOccurs, maxOccurs int) string {
	bounds := ""
	if minOccurs >= 0 {
		bounds += fmt.Sprintf(`,"min-occurs":%d`, minOccurs)
	}
	if maxOccurs >= 0 {
		bounds += fmt.Sprintf(`,"max-occurs":%d`, maxOccurs)
	}
	return fmt.Sprintf(`{"kind":"has-cardinality",%s,"context":{"document":%s},"target":%s%s}`,
		idMember(id), list(ctx), list(target), bounds)
}

// matchesEntry writes a matches entry.
func matchesEntry(id, ctx, target, pattern string) string {
	return fmt.Sprintf(`{"kind":"matches",%s,"context":{"document":%s},"target":%s,"pattern":%s}`,
		idMember(id), list(ctx), list(target), quote(pattern))
}

// expectEntry writes an expect entry.
func expectEntry(id, ctx, target, test string) string {
	return fmt.Sprintf(`{"kind":"expect",%s,"context":{"document":%s},"target":%s,"test":%s}`,
		idMember(id), list(ctx), list(target), quote(test))
}

// keyFields writes the key-fields member. A field is a query, and a field that starts with "#:" has the prefix "#".
func keyFields(fields ...string) string {
	var parts []string
	for _, f := range fields {
		if rest, ok := strings.CutPrefix(f, "#:"); ok {
			parts = append(parts, fmt.Sprintf(`{"target":%s,"prefix":"#"}`, list(rest)))
		} else {
			parts = append(parts, fmt.Sprintf(`{"target":%s}`, list(f)))
		}
	}
	return `"key-fields":[` + strings.Join(parts, ",") + `]`
}

// keyedEntry writes an is-unique, index or index-has-key entry.
func keyedEntry(kind, id, name string, partial bool, ctx, target string, fields ...string) string {
	extra := ""
	if kind != "is-unique" {
		extra = fmt.Sprintf(`,"index-name":%s,"partial":%t`, quote(name), partial)
	}
	return fmt.Sprintf(`{"kind":%s,%s,"context":{"document":%s},"target":%s,%s%s}`,
		quote(kind), idMember(id), list(ctx), list(target), keyFields(fields...), extra)
}

// withRemote adds the member remote to a JSON entry. The queries are placeholders for tests that do not resolve a
// link.
func withRemote(entry string) string {
	return strings.TrimSuffix(entry, "}") +
		`,"remote":{"link":["$[0]['links'][*]"],"target":["$[0]['items'][*]"]}}`
}

// build compiles the entries that the JSON texts hold.
func build(t testing.TB, entries ...string) []Entry {
	t.Helper()
	return buildEntries([]byte(`{"format":1,"entries":[` + strings.Join(entries, ",") + `]}`))
}

// big is the limits of a test that does not test a limit.
var big = Limits{Work: math.MaxInt64, Failures: math.MaxInt32}

// failures runs Default.Check, and returns each failure as "id location".
func failures(t testing.TB, entries []Entry, doc string) []string {
	t.Helper()
	res, err := Default.Check(entries, tree(t, doc), big)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if res.Incomplete {
		t.Fatal("Check: the result is incomplete")
	}
	out := make([]string, len(res.Failures))
	for i, f := range res.Failures {
		out[i] = f.ID + " " + f.Location.String()
	}
	return out
}

// want checks the failures of a document against the expected texts, in order.
func want(t *testing.T, entries []Entry, doc string, expected ...string) {
	t.Helper()
	got := failures(t, entries, doc)
	if expected == nil {
		expected = []string{}
	}
	if fmt.Sprint(got) != fmt.Sprint(expected) {
		t.Errorf("document %s: the failures are %q, want %q", doc, got, expected)
	}
}
