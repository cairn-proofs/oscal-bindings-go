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
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
)

// The documents of the tests of the groups hold a list a of objects. The entries use the context $['a'][*].
const (
	ctxA = "$['a'][*]"
)

// TestAllowedValues tests [CNS-008], [CNS-025] and [CEV-003].
func TestAllowedValues(t *testing.T) {
	target := "$[0]['n']"
	t.Run("a value that another entry of the set lists (CNS-008.01)", func(t *testing.T) {
		entries := build(t,
			allowedEntry("closed", false, ctxA, target, "other"),
			allowedEntry("open", true, ctxA, target, "objective"))
		want(t, entries, `{"a":[{"n":"objective"}]}`)
	})
	t.Run("a value that no entry of the set lists (CNS-008.02)", func(t *testing.T) {
		entries := build(t,
			allowedEntry("closed-1", false, ctxA, target, "x"),
			allowedEntry("closed-2", false, ctxA, target, "y"),
			allowedEntry("open", true, ctxA, target, "z"))
		want(t, entries, `{"a":[{"n":"nope"}]}`,
			"closed-1 $['a'][0]['n']", "closed-2 $['a'][0]['n']")
	})
	t.Run("a value that differs from a listed value only in case (CNS-025.01)", func(t *testing.T) {
		entries := build(t, allowedEntry("only", false, ctxA, target, "TEST"))
		want(t, entries, `{"a":[{"n":"test"}]}`, "only $['a'][0]['n']")
		want(t, entries, `{"a":[{"n":"TEST"}]}`)
	})
	t.Run("a closed entry with no id (CEV-003.01)", func(t *testing.T) {
		entries := build(t, allowedEntry("", false, ctxA, target, "x"))
		want(t, entries, `{"a":[{"n":"y"}]}`)
	})
	t.Run("an entry with no id lists the value (CEV-003.02)", func(t *testing.T) {
		entries := build(t,
			allowedEntry("with-id", false, ctxA, target, "y"),
			allowedEntry("", false, ctxA, target, "x"))
		want(t, entries, `{"a":[{"n":"x"}]}`)
	})
	t.Run("an entry with no id fails for a node and the other entry of the set gives the failure", func(t *testing.T) {
		entries := build(t,
			allowedEntry("with-id", false, ctxA, target, "y"),
			allowedEntry("", false, ctxA, target, "x"))
		want(t, entries, `{"a":[{"n":"z"}]}`, "with-id $['a'][0]['n']")
	})
	t.Run("a node that holds no string", func(t *testing.T) {
		closed := build(t, allowedEntry("closed", false, ctxA, target, "5", "true", "null"))
		want(t, closed, `{"a":[{"n":5},{"n":true},{"n":null},{"n":["x"]},{"n":{}}]}`,
			"closed $['a'][0]['n']", "closed $['a'][1]['n']", "closed $['a'][2]['n']", "closed $['a'][3]['n']",
			"closed $['a'][4]['n']")
		open := build(t, allowedEntry("open", true, ctxA, target, "x"))
		want(t, open, `{"a":[{"n":5}]}`)
	})
	t.Run("a node that two context nodes select gives one failure", func(t *testing.T) {
		entries := build(t, allowedEntry("closed", false, "$..['c']", "$[0]..['n']", "x"))
		want(t, entries, `{"c":{"c":{"n":"bad"}}}`, "closed $['c']['c']['n']")
	})
	t.Run("two entries select a node from different contexts", func(t *testing.T) {
		entries := build(t,
			allowedEntry("one", false, "$['p']", "$[0]['n']", "x"),
			allowedEntry("two", true, "$['q']", "$[0]['n']", "bad"))
		want(t, entries, `{"p":{"n":"bad"},"q":{"n":"bad"}}`, "one $['p']['n']")
	})
	t.Run("a target of an entry with no context", func(t *testing.T) {
		entries := build(t, `{"kind":"allowed-values","id":"x","allow-other":false,"context":{"document":[]},`+
			`"target":["$[0]['n']"],"values":["a"]}`)
		want(t, entries, `{"n":"b"}`)
	})
}

// TestCardinality tests [CNS-011].
func TestCardinality(t *testing.T) {
	target := "$[0]['p'][*]"
	t.Run("no target node (CNS-011.01)", func(t *testing.T) {
		entries := build(t, cardinalityEntry("card", ctxA, target, 1, -1))
		want(t, entries, `{"a":[{"p":[1]},{}]}`, "card $['a'][1]")
	})
	t.Run("a count above the maximum", func(t *testing.T) {
		entries := build(t, cardinalityEntry("card", ctxA, target, -1, 1))
		want(t, entries, `{"a":[{"p":[1,2]},{"p":[1]},{}]}`, "card $['a'][0]")
	})
	t.Run("an entry that omits one bound", func(t *testing.T) {
		onlyMin := build(t, cardinalityEntry("min", ctxA, target, 2, -1))
		want(t, onlyMin, `{"a":[{"p":[1,2,3,4,5]},{"p":[1]}]}`, "min $['a'][1]")
		onlyMax := build(t, cardinalityEntry("max", ctxA, target, -1, 2))
		want(t, onlyMax, `{"a":[{}, {"p":[]},{"p":[1,2,3]}]}`, "max $['a'][2]")
	})
	t.Run("a count inside the bounds", func(t *testing.T) {
		entries := build(t, cardinalityEntry("card", ctxA, target, 1, 2))
		want(t, entries, `{"a":[{"p":[1]},{"p":[1,2]}]}`)
	})
	t.Run("the failure is at the context node", func(t *testing.T) {
		entries := build(t, cardinalityEntry("card", "$['x']['y']", "$[0]['p'][*]", 1, -1))
		want(t, entries, `{"x":{"y":{}}}`, "card $['x']['y']")
	})
	t.Run("a target node under two nested context nodes counts for each of them", func(t *testing.T) {
		entries := build(t, cardinalityEntry("card", "$..['c']", "$[0]..['n']", -1, 0))
		want(t, entries, `{"c":{"c":{"n":1}}}`, "card $['c']", "card $['c']['c']")
	})
	t.Run("a failure of an entry with no id", func(t *testing.T) {
		entries := build(t, cardinalityEntry("", ctxA, target, 1, -1))
		want(t, entries, `{"a":[{}]}`)
	})
}

// TestMatchesAndExpect tests [CNS-010] and [CNS-016].
func TestMatchesAndExpect(t *testing.T) {
	t.Run("a string that the pattern does not match (CNS-010.01)", func(t *testing.T) {
		entries := build(t, matchesEntry("hash", ctxA, "$[0]['v']", "[0-9a-f]{4}"))
		want(t, entries, `{"a":[{"v":"abc"},{"v":"abcd"}]}`, "hash $['a'][0]['v']")
	})
	t.Run("a target node that is not a string", func(t *testing.T) {
		entries := build(t, matchesEntry("m", ctxA, "$[0]['v']", ".*"))
		want(t, entries, `{"a":[{"v":1},{"v":true},{"v":null},{"v":[]},{"v":{}},{"v":""}]}`,
			"m $['a'][0]['v']", "m $['a'][1]['v']", "m $['a'][2]['v']", "m $['a'][3]['v']", "m $['a'][4]['v']")
	})
	t.Run("a pattern that matches only a part of the string", func(t *testing.T) {
		entries := build(t, matchesEntry("m", ctxA, "$[0]['v']", "[0-9]+"))
		want(t, entries, `{"a":[{"v":"12ab"},{"v":"ab12"},{"v":"1212"}]}`, "m $['a'][0]['v']", "m $['a'][1]['v']")
	})
	t.Run("a node that two context nodes select gives one failure", func(t *testing.T) {
		entries := build(t, matchesEntry("m", "$..['c']", "$[0]..['v']", "x"))
		want(t, entries, `{"c":{"c":{"v":"y"}}}`, "m $['c']['c']['v']")
	})
	t.Run("a test that selects a node (CNS-016.01)", func(t *testing.T) {
		entries := build(t, expectEntry("dep", ctxA, "$[0]", "$[?!@['depends-on']]"))
		want(t, entries, `{"a":[{"depends-on":"x"},{"other":1}]}`, "dep $['a'][0]")
	})
	t.Run("a test with a filter that compares a string", func(t *testing.T) {
		entries := build(t, expectEntry("e", ctxA, "$[0]", "$[?@['k'] == 'ok']"))
		want(t, entries, `{"a":[{"k":"ok"},{"k":"no"},{}]}`, "e $['a'][1]", "e $['a'][2]")
	})
	t.Run("a node that two context nodes select gives one failure", func(t *testing.T) {
		entries := build(t, expectEntry("e", "$..['c']", "$[0]..['v']", "$[?@ == 'x']"))
		want(t, entries, `{"c":{"c":{"v":"y"}}}`, "e $['c']['c']['v']")
	})
}

// TestUnique tests [CNS-013].
func TestUnique(t *testing.T) {
	entries := build(t, keyedEntry("is-unique", "uniq", "", false, "$['d']", "$[0]['items'][*]", "$[0]['k']"))
	t.Run("three nodes with the same key (CNS-013.01)", func(t *testing.T) {
		want(t, entries, `{"d":{"items":[{"k":"1"},{"k":"1"},{"k":"1"}]}}`,
			"uniq $['d']['items'][1]", "uniq $['d']['items'][2]")
	})
	t.Run("a node with no key", func(t *testing.T) {
		want(t, entries, `{"d":{"items":[{},{},{"k":5},{"k":5}]}}`)
	})
	t.Run("different keys", func(t *testing.T) {
		want(t, entries, `{"d":{"items":[{"k":"1"},{"k":"2"}]}}`)
	})
	t.Run("three nodes of one key in an order that differs from the order of the locations", func(t *testing.T) {
		members := build(t, keyedEntry("is-unique", "uniq", "", false, "$['d']", "$[0]['m'][*]", "$[0]['k']"))
		// The members are in the order b, a, c in the document. ComparePaths orders the locations a, b, c.
		want(t, members, `{"d":{"m":{"b":{"k":"1"},"a":{"k":"1"},"c":{"k":"1"}}}}`,
			"uniq $['d']['m']['b']", "uniq $['d']['m']['c']")
	})
	t.Run("the key is checked for each context node", func(t *testing.T) {
		each := build(t, keyedEntry("is-unique", "uniq", "", false, "$['d'][*]", "$[0]['items'][*]", "$[0]['k']"))
		want(t, each, `{"d":[{"items":[{"k":"1"}]},{"items":[{"k":"1"}]}]}`)
	})
	t.Run("a node under two nested context nodes gives one failure", func(t *testing.T) {
		nested := build(t, keyedEntry("is-unique", "uniq", "", false, "$..['c']", "$[0]['i'][*]", "$[0]['k']"))
		want(t, nested, `{"c":{"i":[{"k":"1"},{"k":"1"}],"c":{"i":[{"k":"2"}]}}}`, "uniq $['c']['i'][1]")
	})
}

// TestIndexAndHasKey tests [CNS-014] and [CNS-015].
func TestIndexAndHasKey(t *testing.T) {
	index := keyedEntry("index", "idx", "ids", false, "$['cat']", "$[0]['ps'][*]", "$[0]['id']")
	t.Run("two parties with the same identifier (CNS-014.01)", func(t *testing.T) {
		want(t, build(t, index), `{"cat":{"ps":[{"id":"1"},{"id":"1"},{"id":"2"},{}]}}`, "idx $['cat']['ps'][1]")
	})
	t.Run("two nodes in different members of an object (CNS-014.03)", func(t *testing.T) {
		members := build(t, keyedEntry("index", "idx", "ids", false, "$['cat']", "$[0]['ps'][*]", "$[0]['id']"))
		want(t, members, `{"cat":{"ps":{"b":{"id":"1"},"a":{"id":"1"}}}}`, "idx $['cat']['ps']['b']")
	})
	t.Run("a node inside an earlier node (CNS-014.04)", func(t *testing.T) {
		nested := build(t, keyedEntry("index", "idx", "ids", false, "$", "$[0]..['cs'][*]", "$[0]['id']"))
		want(t, nested, `{"cs":[{"id":"x","cs":[{"id":"y"}]},{"id":"y"}]}`, "idx $['cs'][1]")
	})
	t.Run("two entries of one name that select one node", func(t *testing.T) {
		two := build(t,
			keyedEntry("index", "first", "ids", false, "$['cat']", "$[0]['ps'][*]", "$[0]['id']"),
			keyedEntry("index", "second", "ids", false, "$['cat']", "$[0]['ps'][*]", "$[0]['id']"))
		want(t, two, `{"cat":{"ps":[{"id":"1"},{"id":"2"}]}}`)
		want(t, two, `{"cat":{"ps":[{"id":"1"},{"id":"1"}]}}`, "first $['cat']['ps'][1]")
	})
	t.Run("two entries of one name whose nodes have one key", func(t *testing.T) {
		two := build(t,
			keyedEntry("index", "first", "ids", false, "$['cat']", "$[0]['ps'][*]", "$[0]['id']"),
			keyedEntry("index", "second", "ids", false, "$['cat']", "$[0]['qs'][*]", "$[0]['id']"))
		want(t, two, `{"cat":{"ps":[{"id":"1"}],"qs":[{"id":"1"}]}}`, "second $['cat']['qs'][0]")
	})
	t.Run("a reference to a party that does not exist (CNS-015.01)", func(t *testing.T) {
		both := build(t, index,
			keyedEntry("index-has-key", "ref", "ids", false, "$['refs'][*]", "$[0]", "$[0]['ids'][*]"))
		want(t, both, `{"cat":{"ps":[{"id":"a"}]},"refs":[{"ids":["a","b"]}]}`, "ref $['refs'][0]")
	})
	t.Run("an index with a part in another document (CNS-015.02)", func(t *testing.T) {
		partial := build(t,
			withRemote(keyedEntry("index", "idx", "ids", true, "$['cat']", "$[0]['ps'][*]", "$[0]['id']")),
			keyedEntry("index-has-key", "ref", "ids", false, "$['refs'][*]", "$[0]", "$[0]['ids'][*]"))
		want(t, partial, `{"cat":{"ps":[]},"refs":[{"ids":["b"]}]}`)
	})
	t.Run("a remote key completes the index", func(t *testing.T) {
		entries := build(t,
			keyedEntry("index", "idx", "ids", false, "$['cat']", "$[0]['ps'][*]", "$[0]['id']"),
			keyedEntry("index-has-key", "ref", "ids", false, "$['refs'][*]", "$[0]", "$[0]['ids'][*]"))
		keyRun := newRun([]Entry{entries[0]}, nil, big.Work)
		keys := keyRun.keysOf(&entries[0], query.Ref{Value: tree(t, `{"id":"a"}`)})
		if len(keys) != 1 {
			t.Fatalf("keysOf gives %q, want one key", keys)
		}
		entries[0].RemoteKeys = map[string]struct{}{keys[0]: {}}
		want(t, entries, `{"cat":{"ps":[]},"refs":[{"ids":["a"]}]}`)
	})
	t.Run("a local node with the same key as a remote key gives no failure", func(t *testing.T) {
		entries := build(t,
			keyedEntry("index", "idx", "ids", false, "$['cat']", "$[0]['ps'][*]", "$[0]['id']"),
			keyedEntry("index-has-key", "ref", "ids", false, "$['refs'][*]", "$[0]", "$[0]['ids'][*]"))
		keyRun := newRun([]Entry{entries[0]}, nil, big.Work)
		keys := keyRun.keysOf(&entries[0], query.Ref{Value: tree(t, `{"id":"a"}`)})
		if len(keys) != 1 {
			t.Fatalf("keysOf gives %q, want one key", keys)
		}
		entries[0].RemoteKeys = map[string]struct{}{keys[0]: {}}
		want(t, entries, `{"cat":{"ps":[{"id":"a"}]},"refs":[{"ids":["a"]}]}`)
	})
	t.Run("an index-has-key entry with two keys", func(t *testing.T) {
		both := build(t, index,
			keyedEntry("index-has-key", "ref", "ids", false, "$['refs'][*]", "$[0]", "$[0]['ids'][*]"))
		want(t, both, `{"cat":{"ps":[]},"refs":[{"ids":["a","b"]}]}`, "ref $['refs'][0]", "ref $['refs'][0]")
	})
	t.Run("a node with no key gives no failure", func(t *testing.T) {
		both := build(t, index,
			keyedEntry("index-has-key", "ref", "ids", false, "$['refs'][*]", "$[0]", "$[0]['ids'][*]"))
		want(t, both, `{"cat":{"ps":[]},"refs":[{}]}`)
	})
	t.Run("a key with a prefix", func(t *testing.T) {
		both := build(t,
			keyedEntry("index", "idx", "res", false, "$", "$[0]['rs'][*]", "$[0]['uuid']"),
			keyedEntry("index-has-key", "ref", "res", false, "$", "$[0]['ls'][*]", "#:$[0]['href']"))
		want(t, both, `{"rs":[{"uuid":"a1"}],"ls":[{"href":"#a1"},{"href":"#b2"},{"href":"c3"}]}`, "ref $['ls'][1]")
	})
	t.Run("an index-has-key entry with no index of its name", func(t *testing.T) {
		alone := build(t, keyedEntry("index-has-key", "ref", "none", false, "$", "$[0]['ls'][*]", "$[0]['k']"))
		want(t, alone, `{"ls":[{"k":"a"}]}`, "ref $['ls'][0]")
	})
}
