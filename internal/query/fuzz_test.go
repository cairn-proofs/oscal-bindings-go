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

package query

import (
	"errors"
	"reflect"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// fuzzTree is a small tree that holds the names, indexes and string values that the seeds use.
const fuzzTree = `{"a":{"a":[1,{"b":"x"},"y"],"b":{"a":{"a":1}}},"b":[{"ns":"u","n":"x"},{"ns":"v"},{},"s"],` +
	`"h":"#a\rb","parts":[{"name":"a","parts":[{"name":"b"}]}],"":{"a b":null,"é":true},"n":"x"}`

// nodeAt returns the node at the location in the tree.
func nodeAt(root jsontree.Value, p jsontree.Path) (jsontree.Value, bool) {
	v := root
	for _, s := range p {
		switch n := v.(type) {
		case jsontree.Array:
			if !s.IsIndex || s.Index < 0 || s.Index >= len(n) {
				return nil, false
			}
			v = n[s.Index]
		case jsontree.Object:
			found := false
			for _, m := range n {
				if !s.IsIndex && m.Key == s.Name {
					v, found = m.Value, true
					break
				}
			}
			if !found {
				return nil, false
			}
		default:
			return nil, false
		}
	}
	return v, true
}

// FuzzCompile checks that no text makes Compile panic, that an error has an offset in the text, and that a query that
// compiles selects from a small fixed tree with no panic. A node is in the result once, it is at its location, and a
// union of the text with itself selects the same nodes. The seeds are the distinct queries of the manifest and the texts of
// the unit tests.
func FuzzCompile(f *testing.F) {
	for _, text := range distinctManifestQueries(f) {
		f.Add(text)
	}
	for _, text := range segmentTexts {
		f.Add(esc(text))
	}
	for _, g := range unsupportedGroups {
		for _, text := range g.texts {
			f.Add(text)
		}
	}
	for _, list := range [][]string{disallowedTexts, descendantInFilterTexts, badPatternTexts} {
		for _, text := range list {
			f.Add(text)
		}
	}
	tree := parseTree(f, fuzzTree)
	f.Fuzz(func(t *testing.T, text string) {
		q, err := Compile(text)
		if err != nil {
			var e *CompileError
			if !errors.As(err, &e) || e.Offset < 0 || e.Offset > len(text) {
				t.Fatalf("Compile(%q) error is %#v, want a *CompileError with an offset in the text", text, err)
			}
			return
		}
		nodes := q.Select(tree)
		seen := map[string]bool{}
		for _, n := range nodes {
			loc := n.Path.String()
			if seen[loc] {
				t.Fatalf("%q selects the location %s twice", text, loc)
			}
			seen[loc] = true
			if v, ok := nodeAt(tree, n.Path); !ok || !reflect.DeepEqual(v, n.Value) {
				t.Fatalf("%q: the node at %s is not the node that the tree has there", text, loc)
			}
		}
		union, err := Compile(text, text)
		if err != nil {
			t.Fatalf("Compile(%q, %q) fails, and Compile(%q) does not: %v", text, text, text, err)
		}
		if again := union.Select(tree); len(again) != len(nodes) {
			t.Fatalf("the union of %q with itself selects %d nodes, the query selects %d", text, len(again), len(nodes))
		}
	})
}
