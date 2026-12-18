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
	"maps"
	"regexp"
	"slices"
	"strconv"
)

// namesEntry is the part of an entry of names.json that the checker reads.
type namesEntry struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	Sites     []string `json:"sites"`
	BodyField string   `json:"body-field"`
	Item      string   `json:"item"`
	Closed    bool     `json:"closed"`
	Variants  []struct {
		Property string `json:"property"`
		Type     string `json:"type"`
	} `json:"variants"`
}

// model holds what the checker reads from names.json.
type model struct {
	// wrappers maps the body field of a document wrapper to the index N of its schema #/oneOf/N.
	wrappers map[string]int
	// holders maps the pointer of a schema that holds an anyOf to the kind of that anyOf.
	holders map[string]holder
	// elements maps the element-type name to what the checker knows of the type [SCC-006].
	elements map[string]elementType
	// names holds the element-type names in code-point order [EOP-001].
	names []string
}

// anyOfKind is the kind of an anyOf keyword of the schema [design decision 5].
type anyOfKind int

const (
	// kindUnion is an object union. The branches are the variants of the union.
	kindUnion anyOfKind = iota + 1
	// kindOpenEnum is an open enum: a branch for the enum and a branch for the base datatype.
	kindOpenEnum
	// kindSingleOrMany is a single-or-many property: a branch for the item and a branch for the list.
	kindSingleOrMany
)

// holder describes the anyOf keyword of one schema.
type holder struct {
	kind anyOfKind
	// branches maps the distinguishing property of a union to the index of its branch. It is set for kindUnion.
	branches map[string]int
	// enumBranch is the index of the enum branch. It is set for kindOpenEnum.
	enumBranch int
	// listBranch is the index of the branch whose type is array. It is set for kindSingleOrMany by resolveListBranches.
	listBranch int
}

var branchSite = regexp.MustCompile(`^(.*)/anyOf/([0-9]+)$`)

// branchIn finds, among the sites of a type, the site that is a branch of the anyOf of holder. It returns the index of
// the branch.
func branchIn(holder string, sites []string) (int, bool) {
	for _, site := range sites {
		if match := branchSite.FindStringSubmatch(site); match != nil && match[1] == holder {
			n, _ := strconv.Atoi(match[2])
			return n, true
		}
	}
	return 0, false
}

// readModel reads the wrappers, the unions, the open enums and the single-or-many properties from names.json.
func readModel(names []byte) (*model, error) {
	var manifest struct {
		Types []namesEntry `json:"types"`
	}
	if err := json.Unmarshal(names, &manifest); err != nil {
		return nil, fmt.Errorf("names.json: %w", err)
	}
	m := &model{wrappers: map[string]int{}, holders: map[string]holder{}, elements: map[string]elementType{}}
	sites := map[string][]string{}
	for _, t := range manifest.Types {
		sites[t.Name] = t.Sites
	}
	for _, t := range manifest.Types {
		if err := m.addElement(t); err != nil {
			return nil, err
		}
		switch t.Kind {
		case "document":
			var n int
			if _, err := fmt.Sscanf(t.Sites[0], "#/oneOf/%d", &n); err != nil {
				return nil, fmt.Errorf("names.json: the site %q of %s is not #/oneOf/N", t.Sites[0], t.Name)
			}
			m.wrappers[t.BodyField] = n
		case "union":
			for _, site := range t.Sites {
				h := holder{kind: kindUnion, branches: map[string]int{}}
				for _, v := range t.Variants {
					n, ok := branchIn(site, sites[v.Type])
					if !ok {
						return nil, fmt.Errorf("names.json: %s has no site that is a branch of %s", v.Type, site)
					}
					h.branches[v.Property] = n
				}
				m.holders[site] = h
			}
		case "enum":
			if t.Closed {
				continue
			}
			// An open enum has a site for each place that uses it. The site is the branch of an anyOf.
			for _, site := range t.Sites {
				match := branchSite.FindStringSubmatch(site)
				if match == nil {
					return nil, fmt.Errorf("names.json: the site %q of %s is not a branch of an anyOf", site, t.Name)
				}
				n, _ := strconv.Atoi(match[2])
				m.holders[match[1]] = holder{kind: kindOpenEnum, enumBranch: n}
			}
		case "single-or-many":
			for _, site := range t.Sites {
				m.holders[site] = holder{kind: kindSingleOrMany}
			}
		}
	}
	m.names = slices.Sorted(maps.Keys(m.elements))
	return m, nil
}
