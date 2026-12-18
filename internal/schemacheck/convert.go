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

import "github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"

// convert turns a tree into the values that the JSON Schema library takes: map[string]any, []any, json.Number, string,
// bool and nil. A number goes to the library as its stand-in [design decision 8]. The conversion loses the order of the
// members. The checker does not need it, because it resolves locations on the tree.
func convert(v jsontree.Value) any {
	switch v := v.(type) {
	case jsontree.Null:
		return nil
	case jsontree.Bool:
		return bool(v)
	case jsontree.Number:
		return classOf(string(v)).standIn()
	case jsontree.String:
		return string(v)
	case jsontree.Array:
		items := make([]any, len(v))
		for i, item := range v {
			items[i] = convert(item)
		}
		return items
	case jsontree.Object:
		members := make(map[string]any, len(v))
		for _, m := range v {
			members[m.Key] = convert(m.Value)
		}
		return members
	}
	panic("schemacheck: unknown kind of tree node")
}
