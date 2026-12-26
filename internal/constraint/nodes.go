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
	"strconv"
	"strings"
	"sync"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
)

// selectionWeight is the number of units that a selected node adds to the work [CEV-007].
const selectionWeight = 32

// record is one failure before its location is built [design decision 11]. It holds no location.
type record struct {
	entry int32     // the index of the entry in the list that Check got
	loc   query.Key // the node of the failure
	key   string    // the text of the key of [CNS-012], or empty
}

// run is the state of one call of Check.
type run struct {
	entries []Entry
	root    jsontree.Value
	// table holds the locations of the nodes of the document. scratch holds the relative locations of the key fields and
	// of the tests: each such run starts at the key query.Root of the scratch table.
	table, scratch *query.Table
	limit          int64
	selections     int64
	// shared holds the nodes of each distinct document context query, from one read of the tree [CEV-009]. slots maps
	// the text of a query to its index in shared.
	shared  [][]query.Ref
	slots   map[string]int
	records []record
	err     error
}

func newRun(entries []Entry, root jsontree.Value, limit int64) *run {
	return &run{entries: entries, root: root, table: query.NewTable(), scratch: query.NewTable(), limit: limit}
}

// work returns the units of work that the run used so far [CEV-007].
func (r *run) work() int64 {
	return r.table.Reads() + r.scratch.Reads() + r.table.CompareSteps() + selectionWeight*r.selections
}

// over sets the error of the run when the work is over its limit. It returns true when the run has an error.
func (r *run) over() bool {
	if r.err == nil && r.work() > r.limit {
		r.err = ErrWorkLimit
	}
	return r.err != nil
}

// fail adds a record.
func (r *run) fail(entry int, loc query.Key, key string) {
	if r.entries[entry].ID == "" {
		return // a failure carries the id of its entry [CEV-003]
	}
	r.records = append(r.records, record{entry: int32(entry), loc: loc, key: key})
}

// shareContexts reads the tree once with the distinct document context queries of all entries [CEV-009]. An entry then
// takes the nodes of its queries from the result, and no entry reads the tree for its own context.
func (r *run) shareContexts() {
	p := planOf(r.entries)
	if p.union == nil {
		return
	}
	r.slots = p.slots
	r.shared = p.union.SelectKeysEach(r.table, r.root)
	r.over()
}

// contextPlan is the union of the distinct document context queries of one list of entries. It depends only on the
// list, so a call of Check takes it from plans and does not build it again.
type contextPlan struct {
	// union is the compiled union of the distinct texts, or nil when the entries have no document context query.
	union query.Query
	// slots maps each distinct text to the index of its query in union.
	slots map[string]int
	// texts holds the ContextTexts of each entry when the plan was built. planOf compares them to see that a cached
	// plan still describes the list.
	texts [][]string
}

// plans caches a contextPlan for each list of entries that Check gets. The key is the first entry and the length of
// the list. The lists are the manifest list and the lists of the element types, which do not change.
var plans sync.Map

type planKey struct {
	first *Entry
	n     int
}

// planOf returns the plan of entries. It builds the plan when the cache holds no plan for the list, or when the plan
// that it holds was built from other context texts.
func planOf(entries []Entry) *contextPlan {
	if len(entries) == 0 {
		return &contextPlan{}
	}
	key := planKey{first: &entries[0], n: len(entries)}
	if v, ok := plans.Load(key); ok {
		if p := v.(*contextPlan); p.describes(entries) {
			return p
		}
	}
	p := buildPlan(entries)
	plans.Store(key, p)
	return p
}

// describes reports whether the plan was built from the context texts of entries. It compares the slices by their
// first element, so it does not read the texts.
func (p *contextPlan) describes(entries []Entry) bool {
	for i := range entries {
		a, b := entries[i].ContextTexts, p.texts[i]
		if len(a) != len(b) || len(a) > 0 && &a[0] != &b[0] {
			return false
		}
	}
	return true
}

func buildPlan(entries []Entry) *contextPlan {
	p := &contextPlan{slots: map[string]int{}, texts: make([][]string, len(entries))}
	var texts []string
	for i := range entries {
		p.texts[i] = entries[i].ContextTexts
		for _, t := range entries[i].ContextTexts {
			if _, ok := p.slots[t]; !ok {
				p.slots[t] = len(texts)
				texts = append(texts, t)
			}
		}
	}
	if len(texts) == 0 {
		return p
	}
	q, err := query.Compile(texts...)
	if err != nil {
		panic("constraint: a context query does not compile: " + err.Error()) // the entries compiled it already
	}
	p.union = q
	return p
}

// sharedNodes returns the nodes of the document context query text from the shared read. A text that no entry of the
// run holds has no nodes.
func (r *run) sharedNodes(text string) []query.Ref {
	if i, ok := r.slots[text]; ok {
		return r.shared[i]
	}
	return nil
}

// contextNodes returns the document context nodes of the entry. The result holds each context node once. An entry with
// no document context query has no context node [CEV-003].
func (r *run) contextNodes(e *Entry) []query.Ref {
	if e.Context == nil || r.err != nil {
		return nil
	}
	var refs []query.Ref
	switch {
	case r.shared != nil && len(e.ContextTexts) == 1:
		refs = r.sharedNodes(e.ContextTexts[0])
	case r.shared != nil && len(e.ContextTexts) > 1:
		var seen keySet
		for _, t := range e.ContextTexts {
			for _, ref := range r.sharedNodes(t) {
				if seen.add(ref.Key) {
					refs = append(refs, ref)
				}
			}
		}
	default:
		refs = e.Context.SelectKeys(r.table, r.root)
	}
	r.selections += int64(len(refs))
	r.over()
	return refs
}

// targetNodes runs the target queries of the entry on an array that holds the context node. The location of a target
// node is the location of the context node followed by the steps after $[0] [CNS-024]. The caller reads one context
// node at a time and drops the result before the next one, so the memory does not grow with the nesting of the context
// nodes [design decision 3].
func (r *run) targetNodes(e *Entry, ctx query.Ref) []query.Ref {
	if r.err != nil {
		return nil
	}
	refs := e.Target.SelectKeysFrom(r.table, ctx)
	r.selections += int64(len(refs))
	r.over()
	return refs
}

// keySet is a set of keys of the location table. It holds one bit for each key.
type keySet struct{ bits []uint64 }

// add adds the key. It reports whether the key was not in the set.
func (s *keySet) add(k query.Key) bool {
	word, bit := int(k>>6), uint64(1)<<(k&63)
	if word >= len(s.bits) {
		s.bits = slices.Grow(s.bits, word+1-len(s.bits))[:word+1]
	}
	if s.bits[word]&bit != 0 {
		return false
	}
	s.bits[word] |= bit
	return true
}

// keyValue is the value of a key field. null is true for no value.
type keyValue struct {
	s    string
	null bool
}

// encode appends the text of a value. The text of a list of values is the same only for the same list: a null is a tilde,
// and a string is its length, a colon and its bytes.
func (v keyValue) encode(b *strings.Builder) {
	if v.null {
		b.WriteByte('~')
		return
	}
	b.WriteString(strconv.Itoa(len(v.s)))
	b.WriteByte(':')
	b.WriteString(v.s)
}

// fieldValues returns the values of a key field for a target node [CNS-012]. The field runs on an array that holds the
// node. It gives one value for each node that it selects, and null when it selects none. A node that holds no string
// gives null. With a prefix, a value that does not start with it gives null, and another value loses the prefix.
func (r *run) fieldValues(f *KeyField, n query.Ref) []keyValue {
	refs := f.Query.SelectValuesFrom(r.scratch, n.Value)
	r.selections += int64(len(refs))
	r.over()
	if len(refs) == 0 {
		return []keyValue{{null: true}}
	}
	values := make([]keyValue, 0, len(refs))
	for _, ref := range refs {
		s, ok := ref.(jsontree.String)
		switch {
		case !ok:
			values = append(values, keyValue{null: true})
		case f.HasPrefix:
			if rest, found := strings.CutPrefix(string(s), f.Prefix); found {
				values = append(values, keyValue{s: rest})
			} else {
				values = append(values, keyValue{null: true})
			}
		default:
			values = append(values, keyValue{s: string(s)})
		}
	}
	return values
}

// keysOf returns the keys of a target node as texts [CNS-012]. A node has one key for each combination of the values of
// its fields, and no key when all values are null. Each key is in the result once.
func (r *run) keysOf(e *Entry, n query.Ref) []string {
	type combo struct {
		text    string
		nonNull bool
	}
	combos := []combo{{}}
	for i := range e.KeyFields {
		values := r.fieldValues(&e.KeyFields[i], n)
		next := make([]combo, 0, len(combos)*len(values))
		for _, c := range combos {
			for _, v := range values {
				var b strings.Builder
				b.WriteString(c.text)
				v.encode(&b)
				next = append(next, combo{text: b.String(), nonNull: c.nonNull || !v.null})
			}
		}
		combos = next
	}
	var keys []string
	for _, c := range combos {
		if c.nonNull && !slices.Contains(keys, c.text) {
			keys = append(keys, c.text)
		}
	}
	return keys
}
