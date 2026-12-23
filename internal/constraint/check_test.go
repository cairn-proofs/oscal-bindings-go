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
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// realFailures returns the failures of the real manifest for a document.
func realFailures(t testing.TB, doc string) []string {
	t.Helper()
	return failures(t, Entries(), doc)
}

// TestCheckOrderOfTwoLocations tests [CEV-004.01]: a location with the index 2 comes before one with the index 10.
func TestCheckOrderOfTwoLocations(t *testing.T) {
	entries := build(t, matchesEntry("m", "$", "$[0]['a'][*]", "ok"))
	items := make([]string, 12)
	for i := range items {
		items[i] = `"ok"`
	}
	items[10], items[2] = `"bad"`, `"bad"`
	want(t, entries, `{"a":[`+strings.Join(items, ",")+`]}`, "m $['a'][2]", "m $['a'][10]")
}

// TestCheckOrderOfTwoEntriesAtOneLocation tests [CEV-004.02]: the failures at one location are in the order of their
// entries in the manifest.
func TestCheckOrderOfTwoEntriesAtOneLocation(t *testing.T) {
	doc := `{"catalog":{"controls":[{"id":"c","parts":[{"name":"bogus"}]}]}}`
	got := realFailures(t, doc)
	loc := "$['catalog']['controls'][0]['parts'][0]['name']"
	var ids []string
	for _, f := range got {
		if before, ok := strings.CutSuffix(f, " "+loc); ok {
			ids = append(ids, before)
		}
	}
	if len(ids) != 2 || ids[0] != "oscal-control-part-name" || ids[1] != "oscal-control-statement-part-name" {
		t.Errorf("the failures at %s are %q, want oscal-control-part-name and then oscal-control-statement-part-name", loc, ids)
	}
	// The same two entries in the opposite order of the manifest give the opposite order.
	var first, second Entry
	for _, e := range Entries() {
		switch e.ID {
		case "oscal-control-part-name":
			first = e
		case "oscal-control-statement-part-name":
			second = e
		}
	}
	res, err := Default.Check([]Entry{second, first}, tree(t, doc), big)
	if err != nil || len(res.Failures) != 2 || res.Failures[0].ID != second.ID {
		t.Errorf("with the entries in the order second, first: %v and %v", res.Failures, err)
	}
}

// TestCheckEntriesWithOneID tests [CEV-005.05]: two entries with one id that fail at one location give two failures.
func TestCheckEntriesWithOneID(t *testing.T) {
	entries := build(t,
		allowedEntry("same", false, "$", "$[0]['n']", "a"),
		allowedEntry("same", false, "$", "$[0]['n']", "b"))
	want(t, entries, `{"n":"z"}`, "same $['n']", "same $['n']")
}

// TestCheckNoEntry checks a run with no entry and a run with a nil tree.
func TestCheckNoEntry(t *testing.T) {
	want(t, nil, `{"a":1}`)
	res, err := Default.Check(Entries(), nil, big)
	if err != nil || len(res.Failures) != 0 {
		t.Errorf("a nil tree gives %v and %v", res, err)
	}
}

// fakeEvaluator is an evaluator that gives a fixed result.
type fakeEvaluator struct {
	res    Result
	err    error
	limits Limits
}

func (f *fakeEvaluator) Check(_ []Entry, _ jsontree.Value, limits Limits) (Result, error) {
	f.limits = limits
	return f.res, f.err
}

// TestRunPassesTheLimits tests [CEV-002.01] at the level of Run: Run calls the evaluator with the limits of the tree.
func TestRunPassesTheLimits(t *testing.T) {
	fake := &fakeEvaluator{res: Result{Failures: []Failure{{ID: "x", Location: jsontree.Path{{Name: "a"}}}}}}
	res, err := Run(fake, nil, tree(t, `{"a":[1,2]}`))
	if err != nil || len(res.Failures) != 1 {
		t.Fatalf("Run = %v and %v", res, err)
	}
	// The tree has four nodes: the object, the array and two numbers.
	if fake.limits.Work != 4*WorkPerNode || fake.limits.Failures != FailureLimit {
		t.Errorf("the limits are %+v, want work %d and failures %d", fake.limits, 4*WorkPerNode, FailureLimit)
	}
	fake.err = ErrWorkLimit
	if _, err := Run(fake, nil, tree(t, `{}`)); !errors.Is(err, ErrWorkLimit) {
		t.Errorf("Run gives the error %v, want ErrWorkLimit", err)
	}
}

// TestCns017 tests the rules of [CNS-017].
func TestCns017(t *testing.T) {
	t.Run("the location of a failure for a target node", func(t *testing.T) {
		entries := build(t, matchesEntry("m", "$['a'][*]", "$[0]['v']", "x"))
		want(t, entries, `{"a":[{"v":"x"},{"v":"y"}]}`, "m $['a'][1]['v']")
	})
	t.Run("the location of a failure for the context node of a has-cardinality entry", func(t *testing.T) {
		entries := build(t, cardinalityEntry("c", "$['a'][*]", "$[0]['p']", 1, -1))
		want(t, entries, `{"a":[{"p":1},{}]}`, "c $['a'][1]")
	})
	t.Run("at most one failure for one location", func(t *testing.T) {
		entries := build(t, allowedEntry("closed", false, "$..['c']", "$[0]..['n']", "x"))
		want(t, entries, `{"c":{"c":{"c":{"n":"bad"}}}}`, "closed $['c']['c']['c']['n']")
	})
	t.Run("one failure for one location and one key", func(t *testing.T) {
		entries := build(t,
			keyedEntry("index", "idx", "ids", false, "$", "$[0]['ps'][*]", "$[0]['id']"),
			keyedEntry("index-has-key", "ref", "ids", false, "$", "$[0]['rs'][*]", "$[0]['ids'][*]"))
		// One reference holds two keys that the index does not hold: two failures at one location. A repeated key gives one.
		want(t, entries, `{"ps":[],"rs":[{"ids":["a","b","b"]}]}`, "ref $['rs'][0]", "ref $['rs'][0]")
	})
	t.Run("a document with one failure (CNS-017.01)", func(t *testing.T) {
		entries := build(t, matchesEntry("m", "$", "$[0]['v']", "x"))
		want(t, entries, `{"v":"y"}`, "m $['v']")
	})
	t.Run("a document with no failure (CNS-017.02)", func(t *testing.T) {
		entries := build(t, matchesEntry("m", "$", "$[0]['v']", "x"))
		want(t, entries, `{"v":"x"}`)
	})
	t.Run("a target node of two context nodes (CNS-017.03)", func(t *testing.T) {
		doc := `{"catalog":{"controls":[{"id":"c","controls":[{"id":"e","parts":[{"name":"bogus"}]}]}]}}`
		n := 0
		for _, f := range realFailures(t, doc) {
			if strings.HasPrefix(f, "oscal-control-statement-part-name ") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("the entry oscal-control-statement-part-name gives %d failures, want 1", n)
		}
	})
}

// TestCheckNestedControls tests that a part of a nested control gives one failure for each entry, and no more. The
// corpus covers deduplication only for allowed-values.
func TestCheckNestedControls(t *testing.T) {
	var b strings.Builder
	// Four controls nested to depth four. Each control holds a part with a name that two entries reject.
	b.WriteString(`{"catalog":{"controls":[`)
	for i := range 4 {
		b.WriteString(`{"id":"c` + strconv.Itoa(i) + `","parts":[{"name":"bogus` + strconv.Itoa(i) + `"}],"controls":[`)
	}
	b.WriteString(`{"id":"leaf"}`)
	b.WriteString(strings.Repeat(`]}`, 4))
	b.WriteString(`]}}`)
	counts := map[string]int{}
	for _, f := range realFailures(t, b.String()) {
		if strings.HasPrefix(f, "oscal-control-part-name ") || strings.HasPrefix(f, "oscal-control-statement-part-name ") {
			counts[f]++
		}
	}
	if len(counts) != 8 {
		t.Errorf("the document gives %d failures of the two entries, want 8: %v", len(counts), counts)
	}
	for f, n := range counts {
		if n != 1 {
			t.Errorf("the failure %q appears %d times, want 1", f, n)
		}
	}
}

// TestCheckResultIsIncompleteAtTheLimit checks the failure limit at the level of Check.
func TestCheckResultIsIncompleteAtTheLimit(t *testing.T) {
	entries := build(t, matchesEntry("m", "$", "$[0]['a'][*]", "ok"))
	res, err := Default.Check(entries, tree(t, `{"a":["x","x","x","ok","x"]}`), Limits{Work: math.MaxInt64, Failures: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Incomplete || len(res.Failures) != 2 || res.Failures[1].Location.String() != "$['a'][1]" {
		t.Errorf("the result is %+v, want the first two failures and Incomplete", res)
	}
	res, err = Default.Check(entries, tree(t, `{"a":["x","x"]}`), Limits{Work: math.MaxInt64, Failures: 2})
	if err != nil || res.Incomplete || len(res.Failures) != 2 {
		t.Errorf("the result for two failures is %+v and %v, want both and no Incomplete", res, err)
	}
}
