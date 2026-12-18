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
	"cmp"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// Key names one location in one Table. In one table, two selections of one location have the same key [QRY-009].
type Key uint32

// Root is the key of the root location, the empty Path.
const Root Key = 0

// Ref is a node that a keyed run selects. It carries a key, and it carries no copy of the location.
type Ref struct {
	Value jsontree.Value
	Key   Key
}

// locNode is one distinct location of a table: its parent and its last step.
type locNode struct {
	parent Key
	step   jsontree.Step
	depth  int32
}

// Table holds the distinct locations that the keyed runs of one evaluation select. Each location is one entry, a
// parent and one step, so a location that many selections share costs no copy [QRY-009]. A Table is for one goroutine.
type Table struct {
	nodes    []locNode
	children map[uint64]Key
	reads    int64
	steps    int64
}

// NewTable makes a table that holds the root location only.
func NewTable() *Table {
	return &Table{nodes: []locNode{{}}, children: map[uint64]Key{}}
}

// Intern returns the key of the location that is the location of parent followed by step. It adds the location to the
// table when the table does not hold it. pos is the position of the child in its parent: the index of an item of an
// array, or the position of a member in its object. A document has no two members of one name in an object, so a parent
// and a position name one child, and the table finds a child by two integers and not by the text of a name.
func (t *Table) Intern(parent Key, step jsontree.Step, pos int) Key {
	ik := uint64(parent)<<32 | uint64(uint32(pos))
	if k, ok := t.children[ik]; ok {
		return k
	}
	k := Key(len(t.nodes))
	t.nodes = append(t.nodes, locNode{parent: parent, step: step, depth: t.nodes[parent].depth + 1})
	t.children[ik] = k
	return k
}

// Path builds the location of a key. The result is a copy that the caller can keep. It is the location that Select
// gives for the same node [QRY-005].
func (t *Table) Path(k Key) jsontree.Path {
	n := int(t.nodes[k].depth)
	p := make(jsontree.Path, n)
	for i := n - 1; i >= 0; i-- {
		p[i] = t.nodes[k].step
		k = t.nodes[k].parent
	}
	return p
}

// Reads returns the number of children that the keyed runs of this table read. A read is the event that selectCounting
// counts for Select [QRY-008]. A comparison does not add to it.
func (t *Table) Reads() int64 { return t.reads }

// CompareSteps returns the number of steps that the calls of Compare read.
func (t *Table) CompareSteps() int64 { return t.steps }

// Compare orders two keys as ComparePaths orders their locations [QRY-007] [QRY-011]. It builds no location. It reads
// at most the steps of the two locations after their common prefix, and it adds that count to CompareSteps. It panics
// when the two locations have an index and a name at one position, as ComparePaths does.
func (t *Table) Compare(a, b Key) int {
	if a == b {
		return 0
	}
	da, db := t.nodes[a].depth, t.nodes[b].depth
	depthA, depthB := da, db
	var steps int64
	for da > db {
		a = t.nodes[a].parent
		da--
		steps++
	}
	for db > da {
		b = t.nodes[b].parent
		db--
		steps++
	}
	if a == b { // one location is a prefix of the other, and the prefix comes first
		t.steps += steps
		return cmp.Compare(depthA, depthB)
	}
	for t.nodes[a].parent != t.nodes[b].parent {
		a, b = t.nodes[a].parent, t.nodes[b].parent
		steps += 2
	}
	steps++
	t.steps += steps
	sa, sb := t.nodes[a].step, t.nodes[b].step
	if sa.IsIndex != sb.IsIndex {
		panic("query: Compare got an index and a name at one position, so the locations are not of one document")
	}
	if sa.IsIndex {
		return cmp.Compare(sa.Index, sb.Index)
	}
	return strings.Compare(sa.Name, sb.Name)
}
