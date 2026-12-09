package query

import "github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"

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
}

// state is a position in the segment list of one query. A node has a set of states: "this node is the input of the
// segment at that position". The state after the last segment is the accept state.
type state struct {
	seg    *segment // nil for the accept state
	accept bool
	// lookup is true for a child segment with a name or an index. The evaluator finds the child of such a state by a
	// subscript or by a lookup, and it does not enumerate the children.
	lookup bool
}

// compiled is the automaton of one query or of a union of queries. The states of the queries are numbered one after
// the other. For a state s that is not an accept state, the state s+1 is the next position of the same query.
type compiled struct {
	states []state
	starts []int32 // the first state of each query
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
			err.(*CompileError).Text = i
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
		c.states = append(c.states, state{accept: true})
	}
	return c, nil
}
