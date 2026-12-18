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

package constraint

import (
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
)

// KeyTargets returns the locations of the target nodes of each index-has-key entry whose index is index. It selects
// the document context nodes and then the target nodes on one location table, and gives each target location once, in
// the order of selection. It applies no limit of the constraint check [QRY-008].
func KeyTargets(root jsontree.Value, index string) []jsontree.Path {
	table := query.NewTable()
	var paths []jsontree.Path
	var seen keySet
	for i := range Entries() {
		e := &Entries()[i]
		if e.Kind != IndexHasKey || e.IndexName != index || e.Context == nil {
			continue
		}
		for _, ctx := range e.Context.SelectKeys(table, root) {
			for _, target := range e.Target.SelectKeysFrom(table, ctx) {
				if seen.add(target.Key) {
					paths = append(paths, table.Path(target.Key))
				}
			}
		}
	}
	return paths
}
