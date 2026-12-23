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
	"sync"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// Node is a node that a query selects, with its location [QRY-005]. Path is a copy that the caller can keep.
type Node struct {
	Value jsontree.Value
	Path  jsontree.Path
}

// Query is a compiled query, or a compiled union of queries.
type Query interface {
	// Select reads the tree once and returns the nodes that the query selects. A node is in the result once [QRY-006].
	// The order of the nodes is not promised: a caller that needs an order sorts with ComparePaths. A nil root has no
	// nodes. Select can run on several goroutines at one time.
	Select(root jsontree.Value) []Node

	// SelectKeys reads the tree once, as Select does, and returns the selected nodes as keys of the table [QRY-009].
	// The root has the key Root. A selection copies no location: Table.Path builds it. SelectKeys adds its reads to the
	// table. It must not run on several goroutines with one table.
	SelectKeys(t *Table, root jsontree.Value) []Ref

	// SelectKeysFrom runs the query on an array that holds the start node, as the evaluation of an entry runs a target
	// query [QRY-010]. A query that begins with $[0] names the start node. The key of a selected node is the key of the
	// start node followed by the steps after $[0]. The array has no key, so a query that selects only the array gives no
	// node.
	SelectKeysFrom(t *Table, start Ref) []Ref

	// SelectValuesFrom runs the query as SelectKeysFrom does, and returns the selected values, with no key. It adds
	// its reads to the table and no location [QRY-013].
	SelectValuesFrom(t *Table, start jsontree.Value) []jsontree.Value

	// SelectKeysEach reads the tree once, with the queries of a union, and returns the nodes of each query as keys of
	// the table, in the order of the texts that Compile got [QRY-012]. A node is in the list of a query once. A
	// document with many queries costs one read of the tree, not one read for each query.
	SelectKeysEach(t *Table, root jsontree.Value) [][]Ref
}

// state is a position in the segment list of one query. A node has a set of states: "this node is the input of the
// segment at that position". The state after the last segment is the accept state.
type state struct {
	seg    *segment // nil for the accept state
	accept bool
	// q is the number of the query of an accept state.
	q int32
	// lookup is true for a child segment with a name or an index. The evaluator finds the child of such a state by a
	// subscript or by a lookup, and it does not enumerate the children.
	lookup bool
}

// compiled is the automaton of one query or of a union of queries. The states of the queries are numbered one after
// the other. For a state s that is not an accept state, the state s+1 is the next position of the same query.
type compiled struct {
	states []state
	starts []int32 // the first state of each query
	// descByName lists the states of a descendant segment with a name selector, by name. The evaluator finds the states
	// that a member selects by a lookup of its name, and does not test each active state [QRY-012].
	descByName map[string][]int32
	// descOther lists the states of the other descendant segments.
	descOther []int32
	// pool holds the evaluators that a finished call gives back, so a call that selects a few nodes allocates no scratch
	// lists. Select and its variants can run on several goroutines at one time.
	pool sync.Pool
}

// Compile compiles one query. With several texts, it compiles their union: the query selects each node that any of the
// texts selects, once [QRY-006]. It gives a *CompileError for a text that is not a query of [QRY-001] and [QRY-002]
// [QRY-003].
func Compile(texts ...string) (Query, error) {
	if len(texts) == 0 {
		return nil, &CompileError{Msg: "no query text"}
	}
	c := &compiled{}
	for i, text := range texts {
		segs, err := parseQuery(text)
		if err != nil {
			if e, ok := errors.AsType[*CompileError](err); ok {
				e.Text = i
			}
			return nil, err
		}
		c.starts = append(c.starts, int32(len(c.states)))
		for j := range segs {
			seg := &segs[j]
			c.states = append(c.states, state{
				seg:    seg,
				lookup: !seg.descendant && (seg.sel.kind == selName || seg.sel.kind == selIndex),
			})
		}
		c.states = append(c.states, state{accept: true, q: int32(i)})
	}
	c.descByName = map[string][]int32{}
	for s := range c.states {
		st := &c.states[s]
		switch {
		case st.accept || !st.seg.descendant:
		case st.seg.sel.kind == selName:
			c.descByName[st.seg.sel.name] = append(c.descByName[st.seg.sel.name], int32(s))
		default:
			c.descOther = append(c.descOther, int32(s))
		}
	}
	return c, nil
}
