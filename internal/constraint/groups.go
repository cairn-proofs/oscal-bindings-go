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

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
)

// A group is the function of one group of kinds. It takes the entries and the tree of its run, and it adds the records
// of the failures to the run [design decision 2]. The groups are the six groups of the evaluator of the archive. A
// group stops when the work is over the limit.
type group func(r *run)

// groups lists the six groups.
var groups = []group{
	(*run).allowedValues,
	(*run).hasCardinality,
	(*run).isUnique,
	(*run).indexes,
	(*run).expect,
	(*run).matches,
}

// pair is a target node of an allowed-values entry, with the entry.
type pair struct {
	node  query.Key
	entry int32
	value jsontree.Value
}

// allowedValues is the group of the kind allowed-values [CNS-008] [CNS-025]. The pairs of one node and an entry are
// the applicable sets: the pairs of one node are the set of that node. An entry with no id takes part in the sets and
// gives no failure [CEV-003].
func (r *run) allowedValues() {
	var pairs []pair
	for i := range r.entries {
		e := &r.entries[i]
		if e.Kind != AllowedValues {
			continue
		}
		var seen keySet
		for _, ctx := range r.contextNodes(e) {
			for _, n := range r.targetNodes(e, ctx) {
				if seen.add(n.Key) {
					pairs = append(pairs, pair{node: n.Key, entry: int32(i), value: n.Value})
				}
			}
			if r.err != nil {
				return
			}
		}
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		if a.node != b.node {
			return int(int64(a.node) - int64(b.node))
		}
		return int(a.entry - b.entry)
	})
	for lo := 0; lo < len(pairs); {
		hi := lo
		for hi < len(pairs) && pairs[hi].node == pairs[lo].node {
			hi++
		}
		set := pairs[lo:hi]
		lo = hi
		s, isString := set[0].value.(jsontree.String)
		listed, closed := false, false
		for _, p := range set {
			e := &r.entries[p.entry]
			if isString && e.lists(string(s)) {
				listed = true
			}
			if !e.AllowOther {
				closed = true
			}
		}
		if listed || !closed {
			continue
		}
		for _, p := range set {
			if !r.entries[p.entry].AllowOther {
				r.fail(int(p.entry), p.node, "")
			}
		}
	}
}

// hasCardinality is the group of the kind has-cardinality [CNS-011]. The failure is at the context node.
func (r *run) hasCardinality() {
	for i := range r.entries {
		e := &r.entries[i]
		if e.Kind != HasCardinality {
			continue
		}
		for _, ctx := range r.contextNodes(e) {
			count := len(r.targetNodes(e, ctx))
			if r.err != nil {
				return
			}
			if (e.HasMin && count < e.MinOccurs) || (e.HasMax && count > e.MaxOccurs) {
				r.fail(i, ctx.Key, "")
			}
		}
	}
}

// isUnique is the group of the kind is-unique [CNS-013]. For each context node, the first node of a key by location
// gives no failure, and each other node of the key gives one. The code keeps the first node of each key, so it does not
// sort the nodes.
func (r *run) isUnique() {
	for i := range r.entries {
		e := &r.entries[i]
		if e.Kind != IsUnique {
			continue
		}
		for _, ctx := range r.contextNodes(e) {
			first := map[string]query.Key{}
			for _, n := range r.targetNodes(e, ctx) {
				for _, key := range r.keysOf(e, n) {
					r.firstOfKey(first, key, n.Key, func(loc query.Key) { r.fail(i, loc, key) })
				}
			}
			if r.err != nil {
				return
			}
		}
	}
}

// firstOfKey keeps the first node by location for each key. When a node comes that is not the first of its key, it calls
// fail for that node. When a node comes that is before the kept one, it calls fail for the kept one and keeps the new one.
func (r *run) firstOfKey(first map[string]query.Key, key string, node query.Key, fail func(query.Key)) {
	kept, ok := first[key]
	switch {
	case !ok:
		first[key] = node
	case r.table.Compare(node, kept) < 0:
		fail(kept)
		first[key] = node
	default:
		fail(node)
	}
}

// firstNode is the first node of a key in an index, with the entry that selected it.
type firstNode struct {
	node  query.Key
	entry int
}

// index is the index of one name [CNS-014].
type index struct {
	first   map[string]firstNode
	partial bool
	// remote holds the keys that resolved target nodes give. A remote key has no node, so it gives no failure and does
	// not replace a local node as the first node of the key [CNS-029].
	remote map[string]struct{}
}

// indexes is the group of the kinds index and index-has-key [CNS-014] [CNS-015]. It builds one index for each name from
// all the index entries of that name, over the whole document. A node is in an index once. The first node of a key gives
// no failure. Each other node gives one failure, with the id of the first entry of the manifest that selects the node.
func (r *run) indexes() {
	byName := map[string]*index{}
	seen := map[string]*keySet{}
	for i := range r.entries {
		e := &r.entries[i]
		if e.Kind != Index {
			continue
		}
		idx := byName[e.IndexName]
		if idx == nil {
			idx = &index{first: map[string]firstNode{}, remote: map[string]struct{}{}}
			byName[e.IndexName] = idx
			seen[e.IndexName] = &keySet{}
		}
		idx.partial = idx.partial || e.Partial
		// A remote key is data of the entry. The index keeps it for each index name, but only CheckRemote fills this
		// field [CNS-027].
		for key := range e.RemoteKeys {
			idx.remote[key] = struct{}{}
		}
		for _, ctx := range r.contextNodes(e) {
			for _, n := range r.targetNodes(e, ctx) {
				if !seen[e.IndexName].add(n.Key) {
					continue
				}
				for _, key := range r.keysOf(e, n) {
					r.addToIndex(idx, i, key, n.Key)
				}
			}
			if r.err != nil {
				return
			}
		}
	}
	for i := range r.entries {
		e := &r.entries[i]
		if e.Kind != IndexHasKey {
			continue
		}
		idx := byName[e.IndexName]
		if idx != nil && idx.partial {
			continue // the keys of another document can complete the index [CNS-015]
		}
		var seenNodes keySet
		for _, ctx := range r.contextNodes(e) {
			for _, n := range r.targetNodes(e, ctx) {
				if !seenNodes.add(n.Key) {
					continue
				}
				for _, key := range r.keysOf(e, n) {
					if idx == nil {
						r.fail(i, n.Key, key)
					} else if _, ok := idx.first[key]; !ok {
						if _, remote := idx.remote[key]; !remote {
							r.fail(i, n.Key, key)
						}
					}
				}
			}
			if r.err != nil {
				return
			}
		}
	}
}

// addToIndex adds the node with the key to the index.
func (r *run) addToIndex(idx *index, entry int, key string, node query.Key) {
	kept, ok := idx.first[key]
	switch {
	case !ok:
		idx.first[key] = firstNode{node: node, entry: entry}
	case r.table.Compare(node, kept.node) < 0:
		r.fail(kept.entry, kept.node, key)
		idx.first[key] = firstNode{node: node, entry: entry}
	default:
		r.fail(entry, node, key)
	}
}

// expect is the group of the kind expect [CNS-016]. A target node passes when the test, run on an array that holds the
// node, selects at least one node.
func (r *run) expect() {
	for i := range r.entries {
		e := &r.entries[i]
		if e.Kind != Expect {
			continue
		}
		var seen keySet
		for _, ctx := range r.contextNodes(e) {
			for _, n := range r.targetNodes(e, ctx) {
				if !seen.add(n.Key) {
					continue
				}
				selected := e.Test.SelectValuesFrom(r.scratch, n.Value)
				r.selections += int64(len(selected))
				if r.over() {
					return
				}
				if len(selected) == 0 {
					r.fail(i, n.Key, "")
				}
			}
			if r.err != nil {
				return
			}
		}
	}
}

// matches is the group of the kind matches [CNS-010]. A target node passes when it holds a string that the pattern
// matches in full.
func (r *run) matches() {
	for i := range r.entries {
		e := &r.entries[i]
		if e.Kind != Matches {
			continue
		}
		var seen keySet
		for _, ctx := range r.contextNodes(e) {
			for _, n := range r.targetNodes(e, ctx) {
				if !seen.add(n.Key) {
					continue
				}
				if s, ok := n.Value.(jsontree.String); !ok || !e.Pattern.MatchString(string(s)) {
					r.fail(i, n.Key, "")
				}
			}
			if r.err != nil {
				return
			}
		}
	}
}
