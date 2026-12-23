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
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// esc turns the marker @u into a backslash and u. A tool can turn a literal backslash-u escape in this file into the
// character that it stands for, and then a test of an escape tests nothing. The tests write @u00e9 for the escape of é.
func esc(s string) string { return strings.ReplaceAll(s, "@u", `\u`) }

// parseTree reads JSON text into a tree. The text can hold the marker @u.
func parseTree(t testing.TB, text string) jsontree.Value {
	t.Helper()
	v, err := jsontree.Parse([]byte(esc(text)))
	if err != nil {
		t.Fatalf("parse %s: %v", text, err)
	}
	return v
}

// compile compiles the texts. The texts can hold the marker @u.
func compile(t testing.TB, texts ...string) Query {
	t.Helper()
	for i := range texts {
		texts[i] = esc(texts[i])
	}
	q, err := Compile(texts...)
	if err != nil {
		t.Fatalf("Compile(%q): %v", texts, err)
	}
	return q
}

// sortedPaths returns the locations of the nodes, in the order of ComparePaths.
func sortedPaths(nodes []Node) []string {
	sorted := slices.Clone(nodes)
	slices.SortFunc(sorted, func(a, b Node) int { return ComparePaths(a.Path, b.Path) })
	paths := make([]string, len(sorted))
	for i, n := range sorted {
		paths[i] = n.Path.String()
	}
	return paths
}

// selectPaths compiles the queries (their union), runs them on the tree, and returns the sorted locations.
func selectPaths(t testing.TB, treeText string, queries ...string) []string {
	t.Helper()
	return sortedPaths(compile(t, queries...).Select(parseTree(t, treeText)))
}

// wantPaths checks the sorted locations that the queries select.
func wantPaths(t *testing.T, treeText string, queries []string, want ...string) {
	t.Helper()
	got := selectPaths(t, treeText, queries...)
	if want == nil {
		want = []string{}
	}
	if !slices.Equal(got, want) {
		t.Errorf("%q on %s selects %q, want %q", queries, treeText, got, want)
	}
}

// compileError returns the error of Compile for the text, and fails when there is none.
func compileError(t testing.TB, text string) *CompileError {
	t.Helper()
	q, err := Compile(esc(text))
	if err == nil {
		t.Fatalf("Compile(%q) gives a query %v, want an error", text, q)
	}
	e, ok := errors.AsType[*CompileError](err)
	if !ok {
		t.Fatalf("Compile(%q) error is %T, want *CompileError", text, err)
	}
	return e
}
