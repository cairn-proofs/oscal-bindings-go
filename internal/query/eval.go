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
	reads int // the number of children that the evaluator read, for the tests of [QRY-008]

	lists [][]int32      // lists[d] is the set of the node at depth d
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
	e := &evaluator{c: c, path: make(jsontree.Path, 0, 16), mark: make([]uint32, len(c.states))}
	e.ensure(0)
	e.lists[0] = append(e.lists[0], c.starts...)
	e.visit(root, 0)
	return e.out, e.reads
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

// visit reads the node v at depth d. Its set of states is e.lists[d], and it is not empty.
func (e *evaluator) visit(v jsontree.Value, d int) {
	selected, lookupOnly, open := false, true, 0
	for _, s := range e.lists[d] {
		st := &e.c.states[s]
		if st.accept {
			selected = true
			continue
		}
		open++
		if !st.lookup {
			lookupOnly = false
		}
	}
	if selected {
		e.out = append(e.out, Node{Value: v, Path: append(make(jsontree.Path, 0, len(e.path)), e.path...)})
	}
	if open == 0 {
		return
	}
	e.ensure(d)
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
		e.path = append(e.path, step)
		e.visit(v, d+1)
		e.path = e.path[:len(e.path)-1]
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
		e.path = append(e.path, jsontree.Step{Index: i, IsIndex: true})
		e.visit(item, d+1)
		e.path = e.path[:len(e.path)-1]
	}
}

// enumerateObject reads each member once. For each member, it decides which states select it.
func (e *evaluator) enumerateObject(v jsontree.Object, d int) {
	for _, m := range v {
		e.reads++
		if !e.childSet(d, m.Value, false, 0, m.Key) {
			continue
		}
		e.path = append(e.path, jsontree.Step{Name: m.Key})
		e.visit(m.Value, d+1)
		e.path = e.path[:len(e.path)-1]
	}
}

// childSet builds the set of a child in e.lists[d+1], and reports whether it is not empty. A state that selects the
// child gives the next state. A descendant segment also gives itself, because the child is a descendant of the input.
// A state is in the set once.
func (e *evaluator) childSet(d int, child jsontree.Value, inArray bool, index int, name string) bool {
	gen := e.nextGen()
	next := e.lists[d+1][:0]
	for _, s := range e.lists[d] {
		st := &e.c.states[s]
		if st.accept {
			continue
		}
		if e.selects(&st.seg.sel, child, inArray, index, name) && e.mark[s+1] != gen {
			e.mark[s+1] = gen
			next = append(next, s+1)
		}
		if st.seg.descendant && e.mark[s] != gen {
			e.mark[s] = gen
			next = append(next, s)
		}
	}
	e.lists[d+1] = next
	return len(next) > 0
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
