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
	"cmp"
	"slices"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
)

// ResolveLink resolves the document link at location and returns the tree of its target. When stop is true,
// CheckRemote returns err at once, in each mode. strict is then irrelevant.
type ResolveLink func(location jsontree.Path) (target jsontree.Value, stop bool, err error)

// CheckRemote runs the steps of [CNS-028] to [CNS-030] on root, which must have passed the schema check. It resolves
// the document links of each index entry that has remote queries, adds the keys of the target nodes to the index, and
// returns the failures of the index-has-key entries of those indexes. resolve returns the target of a link. strict
// selects the error of the first link that does not resolve. Without strict, such a link leaves its index incomplete,
// and that index gives no failure.
//
// CheckRemote uses the entries of the pinned manifest. It gives no failure limit to the evaluation, but the work limit
// [CEV-007] applies to the link selection, to the evaluation of root, and to the key selection of each target.
func CheckRemote(ev Evaluator, root jsontree.Value, resolve ResolveLink, strict bool) (Result, error) {
	return checkRemote(ev, Entries(), root, resolve, strict, WorkPerNode)
}

// remoteLink is one document link that a remote entry selects. entry is the index of the entry in the list of the
// check.
type remoteLink struct {
	link  query.Key
	entry int
}

// checkRemote is CheckRemote with the entries and the work limit for each node of a tree. A test gives entries from a
// manifest and a small workPerNode to exercise the work limit.
func checkRemote(ev Evaluator, entries []Entry, root jsontree.Value, resolve ResolveLink, strict bool,
	workPerNode int64) (Result, error) {
	// One run selects the links of all remote entries. Its location table orders the links and names their locations
	// [CNS-026].
	r := newRun(entries, root, workFor(root, workPerNode))
	r.shareContexts()
	if r.err != nil {
		return Result{}, r.err
	}
	var links []remoteLink
	remoteNames := map[string]bool{}
	for i := range entries {
		e := &entries[i]
		if e.Remote == nil {
			continue
		}
		remoteNames[e.IndexName] = true
		for _, ctx := range r.contextNodes(e) {
			// SelectKeysFrom puts the context location before the steps after $[0], so the key is the location of the
			// link object in root [CNS-024].
			selected := e.Remote.Link.SelectKeysFrom(r.table, ctx)
			r.selections += int64(len(selected))
			if r.over() {
				return Result{}, r.err
			}
			for _, ref := range selected {
				links = append(links, remoteLink{link: ref.Key, entry: i})
			}
		}
		if r.err != nil {
			return Result{}, r.err
		}
	}
	slices.SortFunc(links, func(a, b remoteLink) int {
		if c := r.table.Compare(a.link, b.link); c != 0 {
			return c
		}
		return cmp.Compare(a.entry, b.entry)
	})
	if r.over() {
		return Result{}, r.err
	}

	// A map of remote keys exists for each name that has a remote entry. A name that no link selects gets an empty
	// set, so its index is complete and its index-has-key entries give failures [CNS-028].
	remoteKeys := make(map[string]map[string]struct{}, len(remoteNames))
	for name := range remoteNames {
		remoteKeys[name] = map[string]struct{}{}
	}
	incomplete := map[string]bool{}
	var (
		haveLast   bool
		lastLink   query.Key
		lastTarget jsontree.Value
		lastStop   bool
		lastErr    error
	)
	for _, link := range links {
		e := &entries[link.entry]
		if !haveLast || link.link != lastLink {
			// The sort puts equal locations next to each other. The result of the first pair at a location serves
			// each later pair at that location, so a location reaches the resolver once.
			haveLast, lastLink = true, link.link
			lastTarget, lastStop, lastErr = resolve(r.table.Path(link.link))
			if lastStop {
				return Result{}, lastErr
			}
			if lastErr != nil && strict {
				// The sort makes this the first unresolved link in the order of locations [CNS-030].
				return Result{}, lastErr
			}
		}
		if lastErr != nil {
			incomplete[e.IndexName] = true
			continue
		}
		keys, err := remoteTargetKeys(e, lastTarget, workPerNode)
		if err != nil {
			return Result{}, err
		}
		for key := range keys {
			remoteKeys[e.IndexName][key] = struct{}{}
		}
	}

	// Build only the entries of the complete remote indexes. The copies of the index entries have no id, so they
	// give no failure of their own [CEV-003]. The copies of the index-has-key entries keep their ids and give the
	// failures of the result. The loop keeps the order of the manifest [CEV-004].
	evalEntries := make([]Entry, 0)
	hasRemoteKeys := map[string]bool{}
	for i := range entries {
		e := entries[i]
		if !remoteNames[e.IndexName] || incomplete[e.IndexName] {
			continue
		}
		switch e.Kind {
		case Index:
			e.ID = ""
			e.Partial = false
			e.RemoteKeys = nil
			if !hasRemoteKeys[e.IndexName] {
				e.RemoteKeys = remoteKeys[e.IndexName]
				hasRemoteKeys[e.IndexName] = true
			}
		case IndexHasKey:
			e.Partial = false
			e.RemoteKeys = nil
		default:
			continue
		}
		evalEntries = append(evalEntries, e)
	}
	return ev.Check(evalEntries, root, Limits{Work: workFor(root, workPerNode), Failures: -1})
}

// workFor returns the work limit [CEV-007] of a tree at workPerNode units for each node. A nil tree has no node.
func workFor(root jsontree.Value, workPerNode int64) int64 {
	nodes := int64(0)
	jsontree.Walk(root, func(jsontree.Path, jsontree.Value) { nodes++ })
	return nodes * workPerNode
}

// remoteTargetKeys selects the target nodes of a resolved target and returns their keys [CNS-012]. The target query
// runs on an array that holds only the value of the root key of the target. The first non-$schema member gives that
// value, as it gives the document type of a target in internal/reference. A target with no such member gives no key.
func remoteTargetKeys(entry *Entry, target jsontree.Value, workPerNode int64) (map[string]struct{}, error) {
	keys := map[string]struct{}{}
	value := remoteRootValue(target)
	if value == nil {
		return keys, nil
	}
	// The query's first step $[0] denotes value. The run holds value as its root, so the selected keys get locations
	// relative to it. Only the values of those nodes matter for the keys.
	r := newRun([]Entry{*entry}, value, workFor(value, workPerNode))
	refs := entry.Remote.Target.SelectKeysFrom(r.table, query.Ref{Value: value, Key: query.Root})
	r.selections += int64(len(refs))
	if r.over() {
		return nil, r.err
	}
	for _, ref := range refs {
		for _, key := range r.keysOf(entry, ref) {
			keys[key] = struct{}{}
		}
		if r.over() {
			return nil, r.err
		}
	}
	return keys, nil
}

// remoteRootValue returns the value of the first member of the root object whose key is not $schema. It returns nil
// when root is not an object or has no such member.
func remoteRootValue(root jsontree.Value) jsontree.Value {
	object, ok := root.(jsontree.Object)
	if !ok {
		return nil
	}
	for _, member := range object {
		if member.Key != "$schema" {
			return member.Value
		}
	}
	return nil
}
