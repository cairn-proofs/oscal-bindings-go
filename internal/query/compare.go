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

// ComparePaths orders two locations of one document [QRY-007]. It returns a negative number when a comes first, a
// positive number when b comes first, and zero when the locations are the same ([CNS-026]).
//
// The function compares the steps from the start. The first pair of steps that differ decides the order. Two indexes
// compare as numbers. Two names compare by Unicode code point: the tree holds only Unicode scalar values [JTR-008], and
// the byte order of the UTF-8 text of valid names is the order of their code points. A location that is a prefix of
// the other comes first.
//
// A node is an array or an object, so two locations of one document never have an index and a name at one position.
// ComparePaths panics when they do. That marks a call with locations of two documents.
func ComparePaths(a, b jsontree.Path) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		sa, sb := a[i], b[i]
		if sa.IsIndex != sb.IsIndex {
			panic("query: ComparePaths got an index and a name at one position, so the locations are not of one document")
		}
		var c int
		if sa.IsIndex {
			c = cmp.Compare(sa.Index, sb.Index)
		} else {
			c = strings.Compare(sa.Name, sb.Name)
		}
		if c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}
