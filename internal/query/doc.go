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

// Package query compiles the queries of the constraint manifest and selects nodes from a JSON tree.
//
// A query has the syntax of RFC 9535 that the pinned manifest uses: the root, child segments and descendant segments
// with a name, an index, a wildcard or a filter. A filter has existence tests, comparisons of a node with a string
// literal, calls of match(), and the operators !, && and ||. Compile gives an error for other syntax [QRY-003].
//
// Compile takes one text or several. For several texts, the query is their union. A query selects each node once, and
// a union selects each node once [QRY-006]. Select reads the tree in one pass, and it does not scan the items of an
// array to find an index [QRY-008]. Each selected node carries its location [QRY-005]. ComparePaths orders locations
// [QRY-007].
//
// The requirements of this package are in openspec/specs/query-engine/spec.md.
package query
