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
	"slices"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
)

// newTestRun makes a run on a document, with no limit.
func newTestRun(t *testing.T, entries []Entry, doc string) *run {
	t.Helper()
	return newRun(entries, tree(t, doc), 1<<62)
}

// locations builds the locations of the refs, in the order of the refs.
func locations(r *run, refs []query.Ref) []string {
	out := make([]string, len(refs))
	for i, ref := range refs {
		out[i] = r.table.Path(ref.Key).String()
	}
	return out
}

// TestNodesLocationOfATargetNode tests [CNS-024.01]: the location of a target node is the location of its context node
// followed by the steps after $[0].
func TestNodesLocationOfATargetNode(t *testing.T) {
	entries := build(t, matchesEntry("m", "$['a'][*]", "$[0]['b'][*]['c']", ".*"))
	r := newTestRun(t, entries, `{"a":[{"b":[{"c":"x"}]},{"b":[{"c":"y"},{"c":"z"}]}]}`)
	ctxs := r.contextNodes(&entries[0])
	if got := locations(r, ctxs); !slices.Equal(got, []string{"$['a'][0]", "$['a'][1]"}) {
		t.Fatalf("the context nodes are %q", got)
	}
	got := locations(r, r.targetNodes(&entries[0], ctxs[1]))
	if want := []string{"$['a'][1]['b'][0]['c']", "$['a'][1]['b'][1]['c']"}; !slices.Equal(got, want) {
		t.Errorf("the target nodes of the second context node are %q, want %q", got, want)
	}
}

// TestNodesTwoContextNodesOneTargetNode checks that two context nodes that select one target node give one location,
// and that the seen set holds it once [CNS-017.03].
func TestNodesTwoContextNodesOneTargetNode(t *testing.T) {
	entries := build(t, matchesEntry("m", "$..['c']", "$[0]..['n']", ".*"))
	r := newTestRun(t, entries, `{"c":{"c":{"n":"x"}}}`)
	ctxs := r.contextNodes(&entries[0])
	if len(ctxs) != 2 {
		t.Fatalf("there are %d context nodes, want 2", len(ctxs))
	}
	var seen keySet
	var fresh []string
	for _, ctx := range ctxs {
		for _, n := range r.targetNodes(&entries[0], ctx) {
			if seen.add(n.Key) {
				fresh = append(fresh, r.table.Path(n.Key).String())
			}
		}
	}
	if !slices.Equal(fresh, []string{"$['c']['c']['n']"}) {
		t.Errorf("the nodes that the set holds once are %q, want one node", fresh)
	}
}

// TestNodesNoContextQuery tests [CEV-003.03]: an entry with an empty list of context queries has no context node and
// gives no failure.
func TestNodesNoContextQuery(t *testing.T) {
	entries := build(t, `{"kind":"matches","id":"m","context":{"document":[]},"target":["$[0]"],"pattern":"a"}`)
	if entries[0].Context != nil {
		t.Fatal("the entry has a context query")
	}
	r := newTestRun(t, entries, `{"a":1}`)
	if got := r.contextNodes(&entries[0]); got != nil {
		t.Errorf("the context nodes are %v, want none", got)
	}
	want(t, entries, `{"a":1}`)
}

// TestKeySetHoldsEachKeyOnce checks the set of seen keys.
func TestKeySetHoldsEachKeyOnce(t *testing.T) {
	var s keySet
	for _, k := range []query.Key{0, 1, 63, 64, 1000} {
		if !s.add(k) {
			t.Errorf("add(%d) says the key was in the set", k)
		}
		if s.add(k) {
			t.Errorf("a second add(%d) says the key was not in the set", k)
		}
	}
}

// keysFor gives the keys of the target node at the location of a document, for the key fields. A key is a text.
func keysFor(t *testing.T, doc string, fields ...string) []string {
	t.Helper()
	entries := build(t, keyedEntry("index", "i", "n", false, "$", "$", fields...))
	r := newTestRun(t, entries, doc)
	return r.keysOf(&entries[0], query.Ref{Value: r.root, Key: query.Root})
}

// TestKeyOfANode tests [CNS-012.01] and [CNS-012.02] and the other rules of the key of a node.
func TestKeyOfANode(t *testing.T) {
	t.Run("a key field that selects nothing gives no key (CNS-012.01)", func(t *testing.T) {
		if got := keysFor(t, `{"x":"y"}`, "$[0]['id']"); got != nil {
			t.Errorf("keys = %q, want none", got)
		}
	})
	t.Run("a prefix that the value has (CNS-012.02)", func(t *testing.T) {
		got := keysFor(t, `{"href":"#a1b2"}`, "#:$[0]['href']")
		if want := []string{"4:a1b2"}; !slices.Equal(got, want) {
			t.Errorf("keys = %q, want %q", got, want)
		}
	})
	t.Run("a prefix that the value does not have gives no key", func(t *testing.T) {
		if got := keysFor(t, `{"href":"a1b2"}`, "#:$[0]['href']"); got != nil {
			t.Errorf("keys = %q, want none", got)
		}
	})
	t.Run("a node that holds no string gives null", func(t *testing.T) {
		if got := keysFor(t, `{"id":5}`, "$[0]['id']"); got != nil {
			t.Errorf("keys = %q, want none", got)
		}
		got := keysFor(t, `{"id":5,"b":"x"}`, "$[0]['id']", "$[0]['b']")
		if want := []string{"~1:x"}; !slices.Equal(got, want) {
			t.Errorf("keys = %q, want %q", got, want)
		}
	})
	t.Run("a key with one null value is a key", func(t *testing.T) {
		got := keysFor(t, `{"b":"x"}`, "$[0]['a']", "$[0]['b']")
		if want := []string{"~1:x"}; !slices.Equal(got, want) {
			t.Errorf("keys = %q, want %q", got, want)
		}
	})
	t.Run("one key for each combination of values", func(t *testing.T) {
		got := keysFor(t, `{"a":["p","q"],"b":["x","y"]}`, "$[0]['a'][*]", "$[0]['b'][*]")
		if len(got) != 4 || len(slices.Compact(slices.Sorted(slices.Values(got)))) != 4 {
			t.Errorf("keys = %q, want 4 different keys", got)
		}
	})
	t.Run("one key for a value that two nodes hold", func(t *testing.T) {
		got := keysFor(t, `{"a":["p","p"]}`, "$[0]['a'][*]")
		if want := []string{"1:p"}; !slices.Equal(got, want) {
			t.Errorf("keys = %q, want %q", got, want)
		}
	})
	t.Run("two lists that a naive join gives one text", func(t *testing.T) {
		a := keysFor(t, `{"a":"x,y","b":"z"}`, "$[0]['a']", "$[0]['b']")
		b := keysFor(t, `{"a":"x","b":"y,z"}`, "$[0]['a']", "$[0]['b']")
		c := keysFor(t, `{"a":"1:x","b":""}`, "$[0]['a']", "$[0]['b']")
		d := keysFor(t, `{"a":"1","b":"x"}`, "$[0]['a']", "$[0]['b']")
		texts := []string{a[0], b[0], c[0], d[0]}
		for i := range texts {
			for j := i + 1; j < len(texts); j++ {
				if texts[i] == texts[j] {
					t.Errorf("two different lists have the key text %q", texts[i])
				}
			}
		}
	})
	t.Run("the empty string and no value are different keys", func(t *testing.T) {
		empty := keysFor(t, `{"a":""}`, "$[0]['a']")
		if want := []string{"0:"}; !slices.Equal(empty, want) {
			t.Errorf("keys = %q, want %q", empty, want)
		}
	})
}

// TestKeyFieldOnTheTargetNodeItself checks that the key field $[0] reads the node.
func TestKeyFieldOnTheTargetNodeItself(t *testing.T) {
	entries := build(t, keyedEntry("is-unique", "u", "", false, "$", "$[0]['a'][*]", "$[0]"))
	want(t, entries, `{"a":["x","y","x"]}`, "u $['a'][2]")
}
