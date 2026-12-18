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

package jsontree

// Value is a node of the tree. Each Value is one of the types Null, Bool, Number, String, Array and Object. The
// interface has an unexported method, so no other package can add a kind of node.
type Value interface {
	isValue()
}

// Null is the JSON value null.
type Null struct{}

// Bool is a JSON boolean.
type Bool bool

// Number is a JSON number. It holds the text of the number as the input wrote it [JTR-001].
type Number string

// String is a JSON string. It holds only Unicode scalar values [JTR-008].
type String string

// Array is a JSON array. It holds its items in input order [JTR-001].
type Array []Value

// Object is a JSON object. It holds its members in input order [JTR-001]. A lookup of a key scans the members.
type Object []Member

// Member is one member of an Object.
type Member struct {
	Key   string
	Value Value
}

func (Null) isValue()   {}
func (Bool) isValue()   {}
func (Number) isValue() {}
func (String) isValue() {}
func (Array) isValue()  {}
func (Object) isValue() {}

// Step is one step of a Path. It is a member name or an array index.
type Step struct {
	// Name is the member name. It is used when IsIndex is false.
	Name string
	// Index is the array index. It is used when IsIndex is true.
	Index int
	// IsIndex is true for an array index and false for a member name.
	IsIndex bool
}

// Path is the location of a node: the list of steps from the root. The root has the empty Path [JTR-002].
type Path []Step

// Walk calls fn for each node of the tree rooted at root. It visits the nodes in pre-order. It visits the members of an
// object and the items of an array in input order [JTR-002]. A nil root has no nodes.
//
// Walk uses one buffer for the path. The Path that fn receives is valid only during that call. A caller that keeps a
// location must copy it, for example with slices.Clone.
func Walk(root Value, fn func(Path, Value)) {
	if root == nil {
		return
	}
	walk(make(Path, 0, 16), root, fn)
}

func walk(path Path, v Value, fn func(Path, Value)) {
	fn(path, v)
	switch v := v.(type) {
	case Array:
		for i, item := range v {
			walk(append(path, Step{Index: i, IsIndex: true}), item, fn)
		}
	case Object:
		for _, m := range v {
			walk(append(path, Step{Name: m.Key}), m.Value, fn)
		}
	}
}
