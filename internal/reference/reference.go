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

package reference

import (
	"fmt"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
)

// Fetch reads the bytes of uri and gives them, the retrieval URI and an error.
type Fetch func(uri string) (data []byte, retrievalURI string, err error)

// Parse parses the bytes of a target with the parse path of the binding.
type Parse func(data []byte) (jsontree.Value, error)

// Target is the tree of a resolved target and its base URI. An empty BaseURI is no base URI.
type Target struct {
	Tree    jsontree.Value
	BaseURI string
}

// locationNode returns the one node at location, when location is an RFC 9535 Normalized Path of the tree.
func locationNode(root jsontree.Value, location string) (query.Node, error) {
	// The shape check comes first, so that a caller's filter query does no work on the document.
	if hasPathShape(location) {
		if q, err := query.Compile(location); err == nil {
			nodes := q.Select(root)
			if len(nodes) == 1 && nodes[0].Path.String() == location {
				return nodes[0], nil
			}
		}
	}
	return query.Node{}, oscalerr.NewAccessError(fmt.Sprintf("the location %q names no node of the document", location))
}

// hasPathShape reports whether location has the shape of an RFC 9535 Normalized Path: "$" and then bracketed
// segments, each a single-quoted name or an index. It is a cheap screen that is a little wider than the grammar, for
// example in the escapes it accepts. The comparison with the path of the selected node makes the exact check.
func hasPathShape(location string) bool {
	if location == "" || location[0] != '$' {
		return false
	}
	for i := 1; i < len(location); {
		if location[i] != '[' {
			return false
		}
		i++
		if i < len(location) && location[i] == '\'' {
			for i++; ; i++ {
				if i >= len(location) {
					return false
				}
				if location[i] == '\\' {
					i++
				} else if location[i] == '\'' {
					break
				}
			}
			i++
		} else {
			start := i
			for i < len(location) && location[i] >= '0' && location[i] <= '9' {
				i++
			}
			if i == start {
				return false
			}
		}
		if i >= len(location) || location[i] != ']' {
			return false
		}
		i++
	}
	return true
}

// locationFor returns the node at location only when a row selects it. description is the noun of the error message.
func locationFor(root jsontree.Value, location, description string, rows []referenceRow) (query.Node, referenceRow, error) {
	node, err := locationNode(root, location)
	if err != nil {
		return query.Node{}, referenceRow{}, err
	}
	for _, row := range rows {
		for _, selected := range row.Query.Select(root) {
			if selected.Path.String() == location {
				return node, row, nil
			}
		}
	}
	return query.Node{}, referenceRow{}, oscalerr.NewAccessError(
		fmt.Sprintf("the location %q names no %s", location, description))
}

// importLocation returns the href node of an import reference at location [REF-004].
func importLocation(root jsontree.Value, location string) (query.Node, referenceRow, error) {
	node, row, err := locationFor(root, location, "import reference", importReferences)
	if err != nil {
		return query.Node{}, referenceRow{}, err
	}
	if _, ok := node.Value.(jsontree.String); !ok {
		return query.Node{}, referenceRow{}, oscalerr.NewAccessError(
			fmt.Sprintf("the location %q names no import reference", location))
	}
	return node, row, nil
}

// documentLinkLocation returns the link object of a document link at location [REF-015].
func documentLinkLocation(root jsontree.Value, location string) (query.Node, referenceRow, error) {
	node, row, err := locationFor(root, location, "document link", documentLinks)
	if err != nil {
		return query.Node{}, referenceRow{}, err
	}
	if _, ok := node.Value.(jsontree.Object); !ok {
		return query.Node{}, referenceRow{}, oscalerr.NewAccessError(
			fmt.Sprintf("the location %q names no document link", location))
	}
	return node, row, nil
}

// rootKey returns the key of the document type of root. It ignores the optional $schema member.
func rootKey(root jsontree.Value) string {
	object, ok := root.(jsontree.Object)
	if !ok {
		return ""
	}
	for _, member := range object {
		if member.Key != "$schema" {
			return member.Key
		}
	}
	return ""
}

// member returns the first member with name in object.
func member(object jsontree.Object, name string) (jsontree.Value, bool) {
	for _, m := range object {
		if m.Key == name {
			return m.Value, true
		}
	}
	return nil, false
}
