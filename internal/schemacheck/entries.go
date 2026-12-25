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

package schemacheck

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// printer gives the messages of the leaf errors of the library.
var printer = message.NewPrinter(language.English)

// fault is one entry before the sort. A fault has the position of its location in the tree, so the faults sort in the
// pre-order of the tree.
type fault struct {
	path      jsontree.Path
	position  []int
	rank      int // 0 for a missing name, 1 for an unknown name, 2 for a rejected value
	order     int // the order inside one rank
	message   string
	row       *departureRow // the row of [PRS-030] that can give a departure, or nil
	value     jsontree.Value
	departure string
}

const (
	rankMissing = iota
	rankUnknown
	rankValue
)

type builder struct {
	ck        *checker
	root      jsontree.Value
	index     requirementIndex // nil when the result is not a parse error, so no fault gets a departure
	prefix    []string         // the steps from root to the value that the library validated
	faults    []fault
	seenValue map[string]int  // the index in faults of the first value fault at each location
	seenName  map[string]bool // the missing and unknown names that already have a fault
}

// failures sorts the faults and gives the entries [design decision 4]. A failed validation has at least one fault. When
// the walk finds none, NewValidationError panics, as it does for each bug of the binding.
func (b *builder) failures() []oscalerr.Failure {
	if b.index != nil {
		for i := range b.faults {
			f := &b.faults[i]
			if f.row != nil {
				f.departure = b.departureOf(f.row, f.value)
			}
		}
	}
	slices.SortStableFunc(b.faults, func(x, y fault) int {
		if c := slices.Compare(x.position, y.position); c != 0 {
			return c
		}
		if c := cmp.Compare(x.rank, y.rank); c != 0 {
			return c
		}
		return cmp.Compare(x.order, y.order)
	})
	out := make([]oscalerr.Failure, len(b.faults))
	for i, f := range b.faults {
		out[i] = oscalerr.Failure{
			Location:  f.path.String(),
			Message:   f.message,
			Departure: f.departure,
		}
	}
	return out
}

// locate finds the node at the location of a library error, in the tree of the builder.
func (b *builder) locate(e *jsonschema.ValidationError) (path jsontree.Path, position []int, node jsontree.Value, ok bool) {
	return resolve(b.root, append(slices.Clone(b.prefix), e.InstanceLocation...))
}

// resolve finds the node at the location that the library gives. A step of the library is a string, so the step "0" can
// be an index or a member name. The tree decides.
func resolve(root jsontree.Value, loc []string) (path jsontree.Path, position []int, node jsontree.Value, ok bool) {
	node = root
	for _, step := range loc {
		switch v := node.(type) {
		case jsontree.Object:
			i := slices.IndexFunc(v, func(m jsontree.Member) bool { return m.Key == step })
			if i < 0 {
				return nil, nil, nil, false
			}
			path = append(path, jsontree.Step{Name: step})
			position = append(position, i)
			node = v[i].Value
		case jsontree.Array:
			i, err := strconv.Atoi(step)
			if err != nil || i < 0 || i >= len(v) {
				return nil, nil, nil, false
			}
			path = append(path, jsontree.Step{Index: i, IsIndex: true})
			position = append(position, i)
			node = v[i]
		default:
			return nil, nil, nil, false
		}
	}
	return path, position, node, true
}

func (b *builder) add(e *jsonschema.ValidationError, rank, order int, name, text string) {
	path, position, node, ok := b.locate(e)
	if !ok {
		panic(fmt.Sprintf("schemacheck: the location %v is not in the tree", e.InstanceLocation))
	}
	f := fault{path: path, position: position, rank: rank, order: order, message: text}
	if b.index != nil {
		switch rank {
		case rankValue:
			f.row = datatypeRows[pointerOf(e.SchemaURL)]
		case rankMissing:
			f.row = b.missingRow(pointerOf(e.SchemaURL), name)
		}
		if f.row != nil {
			f.value = node
		}
	}
	b.addFault(f, name)
}

// addFault adds f unless the builder has a fault of the same kind at its location already. A name fault (a rank other
// than rankValue) is the same as another when its location, rank and name are equal. A value fault is the same as
// another when its location is equal, so the first value fault at a location stays.
func (b *builder) addFault(f fault, name string) {
	key := f.path.String()
	if f.rank != rankValue {
		key += "\x00" + strconv.Itoa(f.rank) + "\x00" + name
		if b.seenName[key] {
			return
		}
		b.seenName[key] = true
	} else {
		if i, seen := b.seenValue[key]; seen {
			// The first value fault stays. The row of a dropped fault at the same location replaces an empty row
			// of the kept fault, so a fault that names no requirement can still take the departure of one. The
			// version row is the exception: the schema rejects a malformed version, so the NIST schema does not
			// accept it and the kept schema fault gets no departure.
			if f.row != nil && !f.row.version && b.faults[i].row == nil {
				b.faults[i].row = f.row
				b.faults[i].value = f.value
			}
			return
		}
		b.seenValue[key] = len(b.faults)
	}
	b.faults = append(b.faults, f)
}

// walk goes through the error tree of the library and adds the faults.
func (b *builder) walk(e *jsonschema.ValidationError) {
	switch k := e.ErrorKind.(type) {
	case *kind.Required:
		for i, name := range k.Missing {
			b.add(e, rankMissing, i, name, fmt.Sprintf("missing required property %q", name))
		}
		return
	case *kind.AdditionalProperties:
		// The library lists the names from a map, so the order of its list changes between runs. The order of the
		// members in the tree gives the order of the faults.
		_, _, node, _ := b.locate(e)
		obj, _ := node.(jsontree.Object)
		for _, name := range k.Properties {
			order := slices.IndexFunc(obj, func(m jsontree.Member) bool { return m.Key == name })
			b.add(e, rankUnknown, order, name, fmt.Sprintf("unknown property %q", name))
		}
		return
	case *kind.AnyOf:
		b.walkAnyOf(e)
		return
	}
	if len(e.Causes) > 0 {
		for _, c := range e.Causes {
			b.walk(c)
		}
		return
	}
	b.add(e, rankValue, 0, "", e.ErrorKind.LocalizedString(printer))
}

// pointerOf returns the pointer part of a schema location of the library.
func pointerOf(schemaURL string) string {
	_, pointer, _ := strings.Cut(schemaURL, "#")
	return "#" + pointer
}

// branchOf finds the index of the branch of the anyOf of holder that a cause belongs to. A branch that has one error has
// no node of its own, so the cause has a deeper location. The index is the text after holder/anyOf/. It returns -1 for a
// cause that is not in a branch.
func branchOf(c *jsonschema.ValidationError, holder string) int {
	rest, ok := strings.CutPrefix(pointerOf(c.SchemaURL), holder+"/anyOf/")
	if !ok {
		return -1
	}
	rest, _, _ = strings.Cut(rest, "/")
	n, err := strconv.Atoi(rest)
	if err != nil {
		return -1
	}
	return n
}

// walkAnyOf applies the branch rule of the kind of the anyOf [design decision 5].
func (b *builder) walkAnyOf(e *jsonschema.ValidationError) {
	holderPointer := pointerOf(e.SchemaURL)
	h, known := b.ck.model.holders[holderPointer]
	if !known {
		// A kind that the checker does not know. A test of the schema finds this case. The walk reports each failure.
		for _, c := range e.Causes {
			b.walk(c)
		}
		return
	}
	_, _, node, _ := b.locate(e)
	want := func(branch int) bool { return false }
	switch h.kind {
	case kindUnion:
		obj, _ := node.(jsontree.Object)
		var candidates []int
		for property, branch := range h.branches {
			if slices.ContainsFunc(obj, func(m jsontree.Member) bool { return m.Key == property }) {
				candidates = append(candidates, branch)
			}
		}
		if len(candidates) == 0 {
			for _, c := range e.Causes {
				candidates = append(candidates, branchOf(c, holderPointer))
			}
		}
		first := slices.Min(candidates)
		want = func(branch int) bool { return branch == first }
	case kindOpenEnum:
		want = func(branch int) bool { return branch != h.enumBranch }
	case kindSingleOrMany:
		_, isList := node.(jsontree.Array)
		want = func(branch int) bool { return (branch == h.listBranch) == isList }
	}
	for _, c := range e.Causes {
		if want(branchOf(c, holderPointer)) {
			b.walk(c)
			return
		}
	}
	// No cause is in the wanted branch. Report each failure, so that no failure is lost.
	for _, c := range e.Causes {
		b.walk(c)
	}
}
