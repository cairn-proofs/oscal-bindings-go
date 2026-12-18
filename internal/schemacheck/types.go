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
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Cursor is the set of the schema objects that apply at one location of a document. A walk of a document starts at
// [Root] and follows [Cursor.Member] and [Cursor.Item], one step for each location. The zero Cursor is the empty set: it
// names no type, and each step from it gives the empty set again. A Cursor is a small value that is safe to copy and to
// share between goroutines.
type Cursor struct{ id int32 }

// ScalarTypes is the set of scalar types that the `type` keywords of a [Cursor] name. It is a bit set of [String],
// [Number] and [Boolean].
type ScalarTypes uint8

// The scalar types of a location, in the order in which the contract [YML-004] tries them.
const (
	// String is the type "string".
	String ScalarTypes = 1 << iota
	// Number is the type "number" or the type "integer".
	Number
	// Boolean is the type "boolean".
	Boolean
)

// Root returns the cursor of the root of a document. The first call builds the table of all cursors from the embedded
// schema, which takes a few milliseconds. Root panics when the schema has a `$ref` that is not local or that names no
// definition, because the schema is a byte copy of the pinned archive and such a schema is a defect of the binding.
func Root() Cursor { return Cursor{id: typeTable().root} }

// Member returns the cursor of the member name of an object at the location of c. It returns the empty cursor when no
// schema object of c defines name.
func (c Cursor) Member(name string) Cursor {
	return Cursor{id: typeTable().cursors[c.id].members[name]}
}

// Item returns the cursor of an item of an array at the location of c. It returns the empty cursor when no schema
// object of c has an `items` keyword.
func (c Cursor) Item() Cursor { return Cursor{id: typeTable().cursors[c.id].item} }

// Types returns the scalar types that the schema objects of c name with a `type` keyword. It returns 0 when no object
// names a scalar type, which is the case for the empty cursor.
func (c Cursor) Types() ScalarTypes { return typeTable().cursors[c.id].types }

// cursorNode is one entry of the table of cursors.
type cursorNode struct {
	// types is the scalar types that the set names.
	types ScalarTypes
	// members maps a property name to the id of the cursor of that property. A name that is not in the map goes to the
	// cursor 0.
	members map[string]int32
	// item is the id of the cursor of an item of an array.
	item int32
}

// table is the read-only table of all cursors of the schema. It is built once, and no method writes to it afterwards,
// so any number of goroutines can read it with no lock.
type table struct {
	// root is the id of the cursor of the root of a document.
	root int32
	// cursors is indexed by the id of a cursor. The entry 0 is the empty set.
	cursors []cursorNode
}

// typeTable builds the table on the first call, and returns the same table on each later call.
var typeTable = sync.OnceValue(func() *table {
	var schema map[string]any
	if err := json.Unmarshal(schemaJSON, &schema); err != nil {
		panic("schemacheck: " + err.Error())
	}
	b := &tableBuilder{schema: schema, ids: map[string]int32{}, sets: [][]string{nil}}
	b.t.cursors = append(b.t.cursors, cursorNode{members: map[string]int32{}})
	b.t.root = b.intern([]string{""})
	b.build()
	return &b.t
})

// tableBuilder holds the state of the one build of the table.
type tableBuilder struct {
	// schema is the decoded schema.
	schema map[string]any
	// ids maps the key of a closed set of pointers to the id of its cursor. The empty set is not in the map.
	ids map[string]int32
	// sets holds the closed set of each cursor, indexed by the id of the cursor. The entry 0 is nil.
	sets [][]string
	// t is the table in construction.
	t table
}

// build expands each cursor in id order. Expanding a cursor can add cursors, and the loop ends because the number of
// distinct closed sets is finite: the closure of a set depends only on the pointers of the set.
func (b *tableBuilder) build() {
	for id := 1; id < len(b.sets); id++ {
		set := b.sets[id]
		var types ScalarTypes
		names := map[string][]string{}
		var items []string
		for _, p := range set {
			obj, ok := b.lookup(p).(map[string]any)
			if !ok {
				continue
			}
			types |= scalarTypesOf(obj["type"])
			if props, ok := obj["properties"].(map[string]any); ok {
				for name := range props {
					names[name] = append(names[name], p+"/properties/"+escapePointer(name))
				}
			}
			if _, ok := obj["items"].(map[string]any); ok {
				items = append(items, p+"/items")
			}
		}
		memberIDs := make(map[string]int32, len(names))
		for name, seeds := range names {
			memberIDs[name] = b.intern(seeds)
		}
		itemID := b.intern(items)
		// intern can grow the slice of cursors, so the entry is written by index.
		b.t.cursors[id].types = types
		b.t.cursors[id].members = memberIDs
		b.t.cursors[id].item = itemID
	}
}

// intern returns the id of the cursor for the closure of seeds, and adds the cursor when the set is new. No seed gives
// the cursor 0.
func (b *tableBuilder) intern(seeds []string) int32 {
	if len(seeds) == 0 {
		return 0
	}
	set := b.close(seeds)
	if len(set) == 0 {
		return 0
	}
	key := strings.Join(set, "\x00")
	if id, ok := b.ids[key]; ok {
		return id
	}
	id := int32(len(b.t.cursors))
	b.ids[key] = id
	b.sets = append(b.sets, set)
	b.t.cursors = append(b.t.cursors, cursorNode{})
	return id
}

// close returns the sorted set of the pointers of the schema objects that apply with seeds: the seeds, the target of a
// `$ref` and each item of `allOf`, `anyOf` and `oneOf`, repeated until no pointer is new. The set holds only an object
// that has a `type`, `properties` or `items` keyword, because no other object changes a cursor. So two locations that
// reach the same objects through different references have the same set. The sort makes the key of the set independent
// of the order of the seeds.
func (b *tableBuilder) close(seeds []string) []string {
	seen := map[string]bool{}
	queue := slices.Clone(seeds)
	for len(queue) > 0 {
		p := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		if seen[p] {
			continue
		}
		seen[p] = true
		obj, ok := b.lookup(p).(map[string]any)
		if !ok {
			continue
		}
		if ref, ok := obj["$ref"].(string); ok {
			target, local := strings.CutPrefix(ref, "#")
			if !local || b.lookup(target) == nil {
				panic(fmt.Sprintf("schemacheck: the $ref %q at %q is not a local reference to a schema object", ref, p))
			}
			queue = append(queue, target)
		}
		for _, kw := range [...]string{"allOf", "anyOf", "oneOf"} {
			if list, ok := obj[kw].([]any); ok {
				for i := range list {
					queue = append(queue, p+"/"+kw+"/"+strconv.Itoa(i))
				}
			}
		}
	}
	set := make([]string, 0, len(seen))
	for p := range seen {
		if obj, ok := b.lookup(p).(map[string]any); ok && contributes(obj) {
			set = append(set, p)
		}
	}
	slices.Sort(set)
	return set
}

// lookup returns the schema value at the JSON pointer p, or nil when the pointer names no value. The empty pointer is the
// root. It follows the tokens of p from the root of the schema, and a token that is not a member of an object or an index
// of an array gives nil.
func (b *tableBuilder) lookup(p string) any {
	var cur any = b.schema
	if p == "" {
		return cur
	}
	if !strings.HasPrefix(p, "/") {
		return nil
	}
	for _, tok := range strings.Split(p[1:], "/") {
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		switch v := cur.(type) {
		case map[string]any:
			next, ok := v[tok]
			if !ok {
				return nil
			}
			cur = next
		case []any:
			i, err := strconv.Atoi(tok)
			if err != nil || i < 0 || i >= len(v) {
				return nil
			}
			cur = v[i]
		default:
			return nil
		}
	}
	return cur
}

// contributes reports whether the schema object obj has a keyword that [tableBuilder.build] reads.
func contributes(obj map[string]any) bool {
	for _, kw := range [...]string{"type", "properties", "items"} {
		if _, ok := obj[kw]; ok {
			return true
		}
	}
	return false
}

// escapePointer escapes a property name as a token of a JSON pointer.
func escapePointer(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}

// scalarTypesOf maps the value of a `type` keyword to the scalar types that it names. The value is a string in the
// schema. A value that names an object, an array, or nothing gives 0.
func scalarTypesOf(v any) ScalarTypes {
	switch v {
	case "string":
		return String
	case "number", "integer":
		return Number
	case "boolean":
		return Boolean
	}
	return 0
}
