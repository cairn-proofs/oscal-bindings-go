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

// Package profile resolves an OSCAL profile to a catalog on JSON trees. It has no reference to oscal/v1 and reads a
// target only through internal/reference.
package profile

import (
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// object is a mutable JSON object. The pointer is the identity of the object.
type object struct {
	members []member
}

type member struct {
	key   string
	value any // *object, []any, string, jsontree.Number, bool or nil
}

func (o *object) get(key string) (any, bool) {
	for _, member := range o.members {
		if member.key == key {
			return member.value, true
		}
	}
	return nil, false
}

func (o *object) str(key string) (string, bool) {
	value, ok := o.get(key)
	if !ok {
		return "", false
	}
	s, ok := value.(string)
	return s, ok
}

func (o *object) object(key string) (*object, bool) {
	value, ok := o.get(key)
	if !ok {
		return nil, false
	}
	child, ok := value.(*object)
	return child, ok
}

func (o *object) objects(key string) []*object {
	value, ok := o.get(key)
	if !ok {
		return nil
	}
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]*object, 0, len(items))
	for _, item := range items {
		if child, ok := item.(*object); ok {
			out = append(out, child)
		}
	}
	return out
}

func (o *object) strings(key string) []string {
	value, ok := o.get(key)
	if !ok {
		return nil
	}
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func (o *object) boolValue(key string) bool {
	value, _ := o.get(key)
	b, _ := value.(bool)
	return b
}

func (o *object) set(key string, value any) {
	for i := range o.members {
		if o.members[i].key == key {
			o.members[i].value = value
			return
		}
	}
	o.members = append(o.members, member{key: key, value: value})
}

func (o *object) remove(key string) {
	for i := range o.members {
		if o.members[i].key == key {
			o.members = append(o.members[:i], o.members[i+1:]...)
			return
		}
	}
}

func (o *object) setObjects(key string, objects []*object) {
	if len(objects) == 0 {
		o.remove(key)
		return
	}
	items := make([]any, len(objects))
	for i, child := range objects {
		items[i] = child
	}
	o.set(key, items)
}

// fromTree converts a JSON tree to the mutable tree of this package.
func fromTree(value jsontree.Value) any {
	switch value := value.(type) {
	case nil, jsontree.Null:
		return nil
	case jsontree.Bool:
		return bool(value)
	case jsontree.Number:
		return jsontree.Number(value)
	case jsontree.String:
		return string(value)
	case jsontree.Array:
		items := make([]any, len(value))
		for i, item := range value {
			items[i] = fromTree(item)
		}
		return items
	case jsontree.Object:
		o := &object{}
		for _, item := range value {
			o.members = append(o.members, member{key: item.Key, value: fromTree(item.Value)})
		}
		return o
	default:
		panic("profile: unknown JSON tree value")
	}
}

// toTree converts the mutable tree of this package to a JSON tree.
func toTree(value any) jsontree.Value {
	switch value := value.(type) {
	case nil:
		return jsontree.Null{}
	case bool:
		return jsontree.Bool(value)
	case jsontree.Number:
		return value
	case string:
		return jsontree.String(value)
	case *object:
		members := make(jsontree.Object, 0, len(value.members))
		for _, member := range value.members {
			members = append(members, jsontree.Member{Key: member.key, Value: toTree(member.value)})
		}
		return members
	case []any:
		items := make(jsontree.Array, len(value))
		for i, item := range value {
			items[i] = toTree(item)
		}
		return items
	case []*object:
		items := make(jsontree.Array, len(value))
		for i, item := range value {
			items[i] = toTree(item)
		}
		return items
	default:
		panic("profile: unknown mutable value")
	}
}

func clone(value any) any {
	switch value := value.(type) {
	case *object:
		return cloneObject(value)
	case []any:
		items := make([]any, len(value))
		for i, item := range value {
			items[i] = clone(item)
		}
		return items
	case []*object:
		items := make([]*object, len(value))
		for i, item := range value {
			items[i] = cloneObject(item)
		}
		return items
	default:
		return value
	}
}

func cloneObject(value *object) *object {
	copy := &object{members: make([]member, 0, len(value.members))}
	for _, m := range value.members {
		copy.members = append(copy.members, member{key: m.key, value: clone(m.value)})
	}
	return copy
}

func cloneExcept(value *object, keys ...string) *object {
	omitted := make(map[string]bool, len(keys))
	for _, key := range keys {
		omitted[key] = true
	}
	copy := &object{}
	for _, m := range value.members {
		if !omitted[m.key] {
			copy.members = append(copy.members, member{key: m.key, value: clone(m.value)})
		}
	}
	return copy
}

func keepAlways(value *object) bool {
	for _, prop := range value.objects("props") {
		name, nameOK := prop.str("name")
		value, valueOK := prop.str("value")
		if nameOK && valueOK && name == "keep" && value == "always" {
			return true
		}
	}
	return false
}
