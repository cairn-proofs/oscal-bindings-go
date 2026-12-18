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
	"slices"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// Select implements Query.
func (c *compiled) Select(root jsontree.Value) []Node {
	nodes, _ := c.selectCounting(root)
	return nodes
}

// childState is a state that selects the child at the position pos of its parent. The evaluator finds it by a lookup.
type childState struct {
	pos  int
	next int32
}

// evaluator is the state of one call of Select. It reads the tree in pre-order, as jsontree.Walk does, with the set of
// states of each node [design decision 2]. A set is a list with each state once. The evaluator keeps one list for each
// depth of the walk, and reuses them.
type evaluator struct {
	c     *compiled
	out   []Node
	path  jsontree.Path
	poss  []int // poss[i] is the position of the child that path[i] names in its parent
	reads int   // the number of children that the evaluator read, for the tests of [QRY-008]

	// The keyed mode [QRY-009]. table is nil in the plain mode of Select. In the keyed mode, the evaluator copies no
	// path. It keeps the steps of the walk in path, and it interns a step in the table only when a node below it is
	// selected: keys[i] is the key of the first i+1 steps after the first skip steps, and resolved of them are valid.
	// base is the key of the location that the skipped steps stand for.
	table *Table
	refs  []Ref
	each  [][]Ref           // the nodes of each query of a union, in SelectKeysEach
	vals  *[]jsontree.Value // the selected values, in SelectValuesFrom
	acc   []int32           // the queries that select the node that visit reads

	base     Key
	skip     int
	keys     []Key
	resolved int

	// A descendant state is active for the whole subtree of the node where it starts. active[s] is true while the state s
	// is active. The evaluator does not copy an active state into the set of each child: a child takes the next state of
	// a name state by a lookup in descByName, and of another descendant state by a test of each state in other.
	active []bool
	named  []int32 // the active states of descendant segments with a name selector, in the order of their activation
	other  []int32 // the active states of the other descendant segments

	lists [][]int32      // lists[d] is the set of the node at depth d, without the active descendant states
	pairs [][]childState // pairs[d] is the scratch list of the lookup at depth d
	mark  []uint32       // mark[s] == gen when the state s is in the list that is under construction
	gen   uint32
}

// selectCounting runs the query. It also returns the number of children that the evaluator read: one for each child
// that it tested or entered in an enumeration, one for each child that it found by a lookup, and one for each step of a
// comparison, a match call or an existence test in a filter. The tests use the count to check [QRY-008].
func (c *compiled) selectCounting(root jsontree.Value) ([]Node, int) {
	if root == nil {
		return nil, 0
	}
	e := c.newEvaluator()
	e.run(root)
	out, reads := e.out, e.reads
	c.release(e)
	return out, reads
}

// newEvaluator takes an evaluator from the pool, or makes one. Its scratch lists keep the capacity of earlier calls.
func (c *compiled) newEvaluator() *evaluator {
	if e, ok := c.pool.Get().(*evaluator); ok {
		return e
	}
	return &evaluator{c: c, path: make(jsontree.Path, 0, 16), mark: make([]uint32, len(c.states)),
		active: make([]bool, len(c.states))}
}

// release gives the evaluator back. It drops the result and the table, which the caller owns, and keeps the scratch.
func (c *compiled) release(e *evaluator) {
	e.out, e.refs, e.each, e.vals, e.acc, e.table = nil, nil, nil, nil, e.acc[:0], nil
	e.reads, e.base, e.skip, e.resolved = 0, 0, 0, 0
	e.path, e.poss, e.named, e.other = e.path[:0], e.poss[:0], e.named[:0], e.other[:0]
	c.pool.Put(e)
}

// run reads the tree from the root.
func (e *evaluator) run(root jsontree.Value) {
	e.ensure(0)
	e.lists[0] = append(e.lists[0][:0], e.c.starts...)
	e.visit(root, 0)
}

// SelectKeys implements Query.
func (c *compiled) SelectKeys(t *Table, root jsontree.Value) []Ref {
	if root == nil {
		return nil
	}
	e := c.newEvaluator()
	e.table, e.base = t, Root
	e.run(root)
	t.reads += int64(e.reads)
	refs := e.refs
	c.release(e)
	return refs
}

// SelectKeysEach implements Query.
func (c *compiled) SelectKeysEach(t *Table, root jsontree.Value) [][]Ref {
	each := make([][]Ref, len(c.starts))
	if root == nil {
		return each
	}
	e := c.newEvaluator()
	e.table, e.base, e.each = t, Root, each
	e.run(root)
	t.reads += int64(e.reads)
	c.release(e)
	return each
}

// SelectKeysFrom implements Query. It runs the query on an array that holds the start node. The first step of each
// location, $[0], stands for the start node, and the key of a selected node is the key of the start node followed by
// the later steps [QRY-010].
func (c *compiled) SelectKeysFrom(t *Table, start Ref) []Ref {
	e := c.newEvaluator()
	e.table, e.base, e.skip = t, start.Key, 1
	e.run(jsontree.Array{start.Value})
	t.reads += int64(e.reads)
	refs := e.refs
	c.release(e)
	return refs
}

// SelectValuesFrom implements Query. It runs the query as SelectKeysFrom does, and returns the selected values. It
// gives no key, so it interns no location [QRY-013].
func (c *compiled) SelectValuesFrom(t *Table, start jsontree.Value) []jsontree.Value {
	vals := []jsontree.Value{}
	e := c.newEvaluator()
	e.table, e.vals, e.skip = t, &vals, 1
	e.run(jsontree.Array{start})
	t.reads += int64(e.reads)
	c.release(e)
	return vals
}

// keyAt returns the key of the node at depth d. The steps of its location are in e.path. It interns the steps that it
// has not interned yet. Selected nodes share the steps above them, so each step is interned once for each branch.
func (e *evaluator) keyAt(d int) Key {
	n := d - e.skip // the steps after the skipped ones
	if n <= 0 {
		return e.base
	}
	for e.resolved < n {
		parent := e.base
		if e.resolved > 0 {
			parent = e.keys[e.resolved-1]
		}
		k := e.table.Intern(parent, e.path[e.skip+e.resolved], e.poss[e.skip+e.resolved])
		if e.resolved < len(e.keys) {
			e.keys[e.resolved] = k
		} else {
			e.keys = append(e.keys, k)
		}
		e.resolved++
	}
	return e.keys[n-1]
}

// push enters a child step of the walk.
func (e *evaluator) push(step jsontree.Step, pos int) {
	e.path = append(e.path, step)
	e.poss = append(e.poss, pos)
}

// pop leaves the last step. The keys of the steps that were above it stay valid, and the others do not.
func (e *evaluator) pop() {
	e.path = e.path[:len(e.path)-1]
	e.poss = e.poss[:len(e.poss)-1]
	if n := max(len(e.path)-e.skip, 0); e.resolved > n {
		e.resolved = n
	}
}

// ensure makes the lists of the depth d and of the depth d+1.
func (e *evaluator) ensure(d int) {
	for len(e.lists) <= d+1 {
		e.lists = append(e.lists, nil)
		e.pairs = append(e.pairs, nil)
	}
}

// nextGen starts a new list under construction.
func (e *evaluator) nextGen() uint32 {
	e.gen++
	if e.gen == 0 { // the counter wrapped: no mark may equal the new value
		clear(e.mark)
		e.gen = 1
	}
	return e.gen
}

// visit reads the node v at depth d. Its set of states is e.lists[d], and the active descendant states also apply to it.
func (e *evaluator) visit(v jsontree.Value, d int) {
	selected, lookupOnly, open := false, true, 0
	e.acc = e.acc[:0]
	named, other := len(e.named), len(e.other)
	for _, s := range e.lists[d] {
		st := &e.c.states[s]
		if st.accept {
			selected = true
			if e.each != nil {
				e.acc = append(e.acc, st.q)
			}
			continue
		}
		open++
		if st.seg.descendant {
			lookupOnly = false
			e.activate(s, st)
		} else if !st.lookup {
			lookupOnly = false
		}
	}
	if selected {
		switch {
		case e.table == nil:
			e.out = append(e.out, Node{Value: v, Path: append(make(jsontree.Path, 0, len(e.path)), e.path...)})
		case e.vals != nil:
			if d >= e.skip {
				*e.vals = append(*e.vals, v)
			}
		case e.each != nil:
			ref := Ref{Value: v, Key: e.keyAt(d)}
			for _, q := range e.acc {
				e.each[q] = append(e.each[q], ref)
			}
		case d >= e.skip: // the array that holds a start node has no key
			e.refs = append(e.refs, Ref{Value: v, Key: e.keyAt(d)})
		}
	}
	if open > 0 || len(e.named)+len(e.other) > 0 {
		e.ensure(d)
		lookupOnly = lookupOnly && len(e.named)+len(e.other) == 0
		switch v := v.(type) {
		case jsontree.Array:
			if lookupOnly {
				e.lookupArray(v, d)
			} else {
				e.enumerateArray(v, d)
			}
		case jsontree.Object:
			if lookupOnly {
				e.lookupObject(v, d)
			} else {
				e.enumerateObject(v, d)
			}
		}
	}
	for _, s := range e.named[named:] {
		e.active[s] = false
	}
	for _, s := range e.other[other:] {
		e.active[s] = false
	}
	e.named, e.other = e.named[:named], e.other[:other]
}

// activate makes the state s of a descendant segment active until the visit of this node ends. A state that is active
// already stays as it is.
func (e *evaluator) activate(s int32, st *state) {
	if e.active[s] {
		return
	}
	e.active[s] = true
	if st.seg.sel.kind == selName {
		e.named = append(e.named, s)
	} else {
		e.other = append(e.other, s)
	}
}

// lookupArray finds the child of each state by a subscript. It does not read the other items.
func (e *evaluator) lookupArray(v jsontree.Array, d int) {
	pairs := e.pairs[d][:0]
	for _, s := range e.lists[d] {
		st := &e.c.states[s]
		if st.accept || st.seg.sel.kind != selIndex {
			continue // a name selector selects no item of an array
		}
		if i := st.seg.sel.index; i < int64(len(v)) {
			pairs = append(pairs, childState{pos: int(i), next: s + 1})
		}
	}
	e.pairs[d] = pairs
	e.enterFound(d, pairs, func(pos int) (jsontree.Value, jsontree.Step) {
		return v[pos], jsontree.Step{Index: pos, IsIndex: true}
	})
}

// lookupObject finds the child of each state by a lookup of a name in this one object.
func (e *evaluator) lookupObject(v jsontree.Object, d int) {
	pairs := e.pairs[d][:0]
	for _, s := range e.lists[d] {
		st := &e.c.states[s]
		if st.accept || st.seg.sel.kind != selName {
			continue // an index selector selects no member of an object
		}
		for pos := range v {
			if v[pos].Key == st.seg.sel.name {
				pairs = append(pairs, childState{pos: pos, next: s + 1})
				break
			}
		}
	}
	e.pairs[d] = pairs
	e.enterFound(d, pairs, func(pos int) (jsontree.Value, jsontree.Step) {
		return v[pos].Value, jsontree.Step{Name: v[pos].Key}
	})
}

// enterFound enters each child that a lookup found, once. States that found the same child give one set [QRY-006].
func (e *evaluator) enterFound(d int, pairs []childState, child func(pos int) (jsontree.Value, jsontree.Step)) {
	if len(pairs) > 1 {
		slices.SortStableFunc(pairs, func(a, b childState) int { return a.pos - b.pos })
	}
	for i := 0; i < len(pairs); {
		j := i
		next := e.lists[d+1][:0]
		for ; j < len(pairs) && pairs[j].pos == pairs[i].pos; j++ {
			next = append(next, pairs[j].next)
		}
		e.lists[d+1] = next
		v, step := child(pairs[i].pos)
		e.reads++
		e.push(step, pairs[i].pos)
		e.visit(v, d+1)
		e.pop()
		i = j
	}
}

// enumerateArray reads each item once. For each item, it decides which states select it.
func (e *evaluator) enumerateArray(v jsontree.Array, d int) {
	for i, item := range v {
		e.reads++
		if !e.childSet(d, item, true, i, "") {
			continue
		}
		e.push(jsontree.Step{Index: i, IsIndex: true}, i)
		e.visit(item, d+1)
		e.pop()
	}
}

// enumerateObject reads each member once. For each member, it decides which states select it.
func (e *evaluator) enumerateObject(v jsontree.Object, d int) {
	for i, m := range v {
		e.reads++
		if !e.childSet(d, m.Value, false, 0, m.Key) {
			continue
		}
		e.push(jsontree.Step{Name: m.Key}, i)
		e.visit(m.Value, d+1)
		e.pop()
	}
}

// childSet builds the set of a child in e.lists[d+1], and reports whether the child needs a visit. A state that selects
// the child gives the next state. A descendant segment applies to the child through its active state, so it is not in
// the set. A state is in the set once. The child needs a visit when its set is not empty or a descendant state is active.
func (e *evaluator) childSet(d int, child jsontree.Value, inArray bool, index int, name string) bool {
	gen := e.nextGen()
	next := e.lists[d+1][:0]
	for _, s := range e.lists[d] {
		st := &e.c.states[s]
		if st.accept || st.seg.descendant {
			continue
		}
		if e.selects(&st.seg.sel, child, inArray, index, name) && e.mark[s+1] != gen {
			e.mark[s+1] = gen
			next = append(next, s+1)
		}
	}
	if !inArray && len(e.named) > 0 {
		for _, s := range e.c.descByName[name] {
			if e.active[s] && e.mark[s+1] != gen {
				e.mark[s+1] = gen
				next = append(next, s+1)
			}
		}
	}
	for _, s := range e.other {
		if e.selects(&e.c.states[s].seg.sel, child, inArray, index, name) && e.mark[s+1] != gen {
			e.mark[s+1] = gen
			next = append(next, s+1)
		}
	}
	e.lists[d+1] = next
	return len(next) > 0 || len(e.named)+len(e.other) > 0
}

// selects reports whether the selector selects the child. A filter tests the child.
func (e *evaluator) selects(sel *selector, child jsontree.Value, inArray bool, index int, name string) bool {
	switch sel.kind {
	case selName:
		return !inArray && name == sel.name
	case selIndex:
		return inArray && int64(index) == sel.index
	case selWildcard:
		return true
	}
	return sel.filter.eval(e, child)
}

// The filter expressions.

func (x existsExpr) eval(e *evaluator, v jsontree.Value) bool { return e.exists(v, x) }

func (x notExpr) eval(e *evaluator, v jsontree.Value) bool { return !x.x.eval(e, v) }

func (x andExpr) eval(e *evaluator, v jsontree.Value) bool {
	for _, t := range x {
		if !t.eval(e, v) {
			return false
		}
	}
	return true
}

func (x orExpr) eval(e *evaluator, v jsontree.Value) bool {
	for _, t := range x {
		if t.eval(e, v) {
			return true
		}
	}
	return false
}

func (x equalsExpr) eval(e *evaluator, v jsontree.Value) bool {
	n, ok := e.follow(v, x.steps)
	s, isString := n.(jsontree.String)
	return ok && isString && string(s) == x.lit
}

func (x matchExpr) eval(e *evaluator, v jsontree.Value) bool {
	n, ok := e.follow(v, x.steps)
	s, isString := n.(jsontree.String)
	return ok && isString && x.re.MatchString(string(s))
}

// follow goes from v along name and index steps. It reports false when a step finds no node.
func (e *evaluator) follow(v jsontree.Value, steps []selector) (jsontree.Value, bool) {
	for _, st := range steps {
		child, ok := e.step(v, &st)
		if !ok {
			return nil, false
		}
		v = child
	}
	return v, true
}

// step finds the child of v that a name selector or an index selector selects.
func (e *evaluator) step(v jsontree.Value, sel *selector) (jsontree.Value, bool) {
	switch v := v.(type) {
	case jsontree.Object:
		if sel.kind == selName {
			for _, m := range v {
				if m.Key == sel.name {
					e.reads++
					return m.Value, true
				}
			}
		}
	case jsontree.Array:
		if sel.kind == selIndex && sel.index < int64(len(v)) {
			e.reads++
			return v[sel.index], true
		}
	}
	return nil, false
}

// exists reports whether the child segments select at least one node from v. A query of child segments reaches a node
// by one chain only, so the search needs no set of states, and it stops at the first node that it finds.
func (e *evaluator) exists(v jsontree.Value, segs []segment) bool {
	if len(segs) == 0 {
		return true
	}
	sel, rest := &segs[0].sel, segs[1:]
	if sel.kind == selName || sel.kind == selIndex {
		child, ok := e.step(v, sel)
		return ok && e.exists(child, rest)
	}
	test := func(child jsontree.Value) bool {
		e.reads++
		return (sel.kind == selWildcard || sel.filter.eval(e, child)) && e.exists(child, rest)
	}
	switch v := v.(type) {
	case jsontree.Array:
		for _, item := range v {
			if test(item) {
				return true
			}
		}
	case jsontree.Object:
		for _, m := range v {
			if test(m.Value) {
				return true
			}
		}
	}
	return false
}
