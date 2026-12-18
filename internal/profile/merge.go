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

package profile

import (
	"slices"
)

type poolParam struct {
	param       *object
	group       *object
	importIndex int
}

type imported struct {
	catalog   *object
	selection *selection
	loose     []*poolParam
	groups    []*object
	versions  []string
}

type merged struct {
	body         *object
	customParams map[*object]bool
	modifyParams map[*object]bool
}

// glob matches the whole id. '*' matches zero or more characters, '?' one character, and each other character itself.
func glob(pattern, id string) bool {
	p := []rune(pattern)
	s := []rune(id)
	pi, si := 0, 0
	star, retry := -1, 0
	for si < len(s) {
		switch {
		case pi < len(p) && (p[pi] == '?' || p[pi] == s[si]):
			pi++
			si++
		case pi < len(p) && p[pi] == '*':
			star = pi
			retry = si
			pi++
		case star >= 0:
			pi = star + 1
			retry++
			si = retry
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}

func descendants(control *object) []*object {
	var out []*object
	for _, child := range control.objects("controls") {
		out = append(out, child)
		out = append(out, descendants(child)...)
	}
	return out
}

func collectGroups(catalog *object) []*object {
	var out []*object
	var walk func(*object)
	walk = func(group *object) {
		out = append(out, group)
		for _, child := range group.objects("groups") {
			walk(child)
		}
	}
	for _, group := range catalog.objects("groups") {
		walk(group)
	}
	return out
}

func collectLoose(catalog *object, importIndex int) []*poolParam {
	var out []*poolParam
	for _, param := range catalog.objects("params") {
		out = append(out, &poolParam{param: param, importIndex: importIndex})
	}
	var walk func(*object)
	walk = func(group *object) {
		for _, param := range group.objects("params") {
			out = append(out, &poolParam{param: param, group: group, importIndex: importIndex})
		}
		for _, child := range group.objects("groups") {
			walk(child)
		}
	}
	for _, group := range catalog.objects("groups") {
		walk(group)
	}
	return out
}

type index struct {
	controls []*object
	parent   map[*object]*object
	groups   []*object
}

func indexCatalog(catalog *object) *index {
	idx := &index{parent: map[*object]*object{}}
	var walkControl func(*object, *object)
	walkControl = func(control, parent *object) {
		idx.parent[control] = parent
		idx.controls = append(idx.controls, control)
		for _, child := range control.objects("controls") {
			walkControl(child, control)
		}
	}
	var walkGroup func(*object)
	walkGroup = func(group *object) {
		idx.groups = append(idx.groups, group)
		for _, control := range group.objects("controls") {
			walkControl(control, nil)
		}
		for _, child := range group.objects("groups") {
			walkGroup(child)
		}
	}
	for _, control := range catalog.objects("controls") {
		walkControl(control, nil)
	}
	for _, group := range catalog.objects("groups") {
		walkGroup(group)
	}
	return idx
}

type selection struct {
	catalog  *object
	included map[*object]bool
	excluded map[*object]bool
	parent   map[*object]*object
	controls []*object
	groups   []*object
	groupHas map[*object]bool
	order    map[*object]int
}

func newSelection(catalog, node *object) *selection {
	idx := indexCatalog(catalog)
	s := &selection{
		catalog:  catalog,
		included: map[*object]bool{},
		excluded: map[*object]bool{},
		parent:   idx.parent,
		controls: idx.controls,
		groups:   idx.groups,
		groupHas: map[*object]bool{},
		order:    map[*object]int{},
	}
	for i, control := range idx.controls {
		s.order[control] = i
	}
	included := map[*object]bool{}
	if _, ok := node.get("include-all"); ok {
		for _, control := range idx.controls {
			included[control] = true
		}
	}
	for _, selector := range node.objects("include-controls") {
		for _, control := range s.selectControls(selector) {
			included[control] = true
		}
	}
	excluded := map[*object]bool{}
	for _, selector := range node.objects("exclude-controls") {
		for _, control := range s.selectControls(selector) {
			excluded[control] = true
		}
	}
	s.excluded = excluded
	for control := range included {
		if !excluded[control] {
			s.included[control] = true
		}
	}
	for control := range s.included {
		parent := s.parent[control]
		for parent != nil {
			if !excluded[parent] {
				s.included[parent] = true
			}
			parent = s.parent[parent]
		}
	}
	for _, group := range idx.groups {
		s.computeGroup(group)
	}
	return s
}

func (s *selection) computeGroup(group *object) bool {
	if included, ok := s.groupHas[group]; ok {
		return included
	}
	included := false
	for _, control := range group.objects("controls") {
		if s.included[control] {
			included = true
			break
		}
		for _, descendant := range descendants(control) {
			if s.included[descendant] {
				included = true
				break
			}
		}
		if included {
			break
		}
	}
	if !included {
		for _, child := range group.objects("groups") {
			if s.computeGroup(child) {
				included = true
				break
			}
		}
	}
	s.groupHas[group] = included
	return included
}

func (s *selection) groupIncluded(group *object) bool {
	return s.computeGroup(group)
}

func (s *selection) selectControls(selector *object) []*object {
	ids := map[string]bool{}
	for _, id := range selector.strings("with-ids") {
		ids[id] = true
	}
	var patterns []string
	for _, matching := range selector.objects("matching") {
		if pattern, ok := matching.str("pattern"); ok {
			patterns = append(patterns, pattern)
		}
	}
	var base []*object
	for _, control := range s.controls {
		id, ok := control.str("id")
		if !ok {
			continue
		}
		matched := ids[id]
		if !matched {
			for _, pattern := range patterns {
				if glob(pattern, id) {
					matched = true
					break
				}
			}
		}
		if matched {
			base = append(base, control)
		}
	}
	if value, _ := selector.str("with-child-controls"); value != "yes" {
		return base
	}
	out := append([]*object(nil), base...)
	seen := map[*object]bool{}
	for _, control := range base {
		seen[control] = true
	}
	for _, control := range base {
		for _, descendant := range descendants(control) {
			if !seen[descendant] {
				seen[descendant] = true
				out = append(out, descendant)
			}
		}
	}
	return out
}

func (s *selection) selectIncluded(selector *object) []*object {
	selected := s.selectControls(selector)
	out := selected[:0]
	for _, control := range selected {
		if s.included[control] {
			out = append(out, control)
		}
	}
	return out
}

func emitControls(controls []*object, selected map[*object]bool, out []*object) []*object {
	for _, control := range controls {
		if selected[control] {
			copy := cloneExcept(control, "controls")
			children := emitControls(control.objects("controls"), selected, nil)
			copy.setObjects("controls", children)
			out = append(out, copy)
		} else {
			out = emitControls(control.objects("controls"), selected, out)
		}
	}
	return out
}

func emitFromGroup(group *object, selected map[*object]bool, out []*object) []*object {
	out = emitControls(group.objects("controls"), selected, out)
	for _, child := range group.objects("groups") {
		out = emitFromGroup(child, selected, out)
	}
	return out
}

func buildAsIsGroup(group *object, item *imported, held map[*poolParam]bool) *object {
	var groups []*object
	for _, child := range group.objects("groups") {
		if built := buildAsIsGroup(child, item, held); built != nil {
			groups = append(groups, built)
		}
	}
	if len(groups) == 0 && !item.selection.groupIncluded(group) && !keepAlways(group) {
		return nil
	}
	for _, entry := range item.loose {
		if entry.group == group {
			held[entry] = true
		}
	}
	copy := cloneExcept(group, "controls", "groups")
	copy.setObjects("controls", emitControls(group.objects("controls"), item.selection.included, nil))
	copy.setObjects("groups", groups)
	return copy
}

func compareIDs(a, b *object) int {
	aID, _ := a.str("id")
	bID, _ := b.str("id")
	switch {
	case aID < bID:
		return -1
	case aID > bID:
		return 1
	default:
		return 0
	}
}

func runInsertControls(node *object, imported []*imported) []*object {
	order, _ := node.str("order")
	if order == "" {
		order = "keep"
	}
	var out []*object
	for _, item := range imported {
		selected := map[*object]bool{}
		if _, ok := node.get("include-all"); ok {
			for control := range item.selection.included {
				selected[control] = true
			}
		}
		for _, selector := range node.objects("include-controls") {
			for _, control := range item.selection.selectIncluded(selector) {
				selected[control] = true
			}
		}
		for _, selector := range node.objects("exclude-controls") {
			for _, control := range item.selection.selectIncluded(selector) {
				delete(selected, control)
			}
		}
		if len(selected) == 0 {
			continue
		}
		nearest := func(control *object) *object {
			parent := item.selection.parent[control]
			for parent != nil {
				if selected[parent] {
					return parent
				}
				parent = item.selection.parent[parent]
			}
			return nil
		}
		sortControls := func(controls []*object) {
			slices.SortStableFunc(controls, func(a, b *object) int {
				if order == "keep" {
					return item.selection.order[a] - item.selection.order[b]
				}
				if order == "descending" {
					return compareIDs(b, a)
				}
				return compareIDs(a, b)
			})
		}
		// One walk puts each selected control under its nearest selected ancestor.
		var top []*object
		nested := map[*object][]*object{}
		for _, control := range item.selection.controls {
			if !selected[control] {
				continue
			}
			if parent := nearest(control); parent != nil {
				nested[parent] = append(nested[parent], control)
			} else {
				top = append(top, control)
			}
		}
		var build func(*object) *object
		build = func(control *object) *object {
			copy := cloneExcept(control, "controls")
			children := nested[control]
			sortControls(children)
			built := make([]*object, len(children))
			for i, child := range children {
				built[i] = build(child)
			}
			copy.setObjects("controls", built)
			return copy
		}
		sortControls(top)
		for _, control := range top {
			out = append(out, build(control))
		}
	}
	if order == "keep" {
		return out
	}
	slices.SortStableFunc(out, func(a, b *object) int {
		if order == "descending" {
			return compareIDs(b, a)
		}
		return compareIDs(a, b)
	})
	return out
}

// copyGroupMembers copies the members of an included group into a custom group [PRR-032]. The title and the class of the
// included group replace those of the custom group. The params, props, links and parts of the included group follow the
// items that the custom group has. A call for each included group in order leaves the last title and class, and the
// items in copy order.
func copyGroupMembers(custom, included *object) {
	if title, ok := included.get("title"); ok {
		custom.set("title", clone(title))
	}
	if class, ok := included.get("class"); ok {
		custom.set("class", clone(class))
	}
	for _, key := range []string{"params", "props", "links", "parts"} {
		theirs := included.objects(key)
		if len(theirs) == 0 {
			continue
		}
		custom.setObjects(key, append(custom.objects(key), cloneObjects(theirs)...))
	}
}

func buildCustomGroup(declaration *object, imports []*imported, held map[*poolParam]bool, customParams map[*object]bool) *object {
	copy := cloneExcept(declaration, "groups", "insert-controls")
	if id, hasID := declaration.str("id"); hasID {
		// PRR-032: copy the members of each included group with the id, in import order and then in document order.
		for _, source := range imports {
			for _, sourceGroup := range source.groups {
				groupID, ok := sourceGroup.str("id")
				if !ok || groupID != id || !source.selection.groupIncluded(sourceGroup) {
					continue
				}
				copyGroupMembers(copy, sourceGroup)
				for _, entry := range source.loose {
					if entry.group == sourceGroup {
						held[entry] = true
					}
				}
			}
		}
	}
	for _, param := range copy.objects("params") {
		customParams[param] = true
	}
	var groups []*object
	for _, child := range declaration.objects("groups") {
		groups = append(groups, buildCustomGroup(child, imports, held, customParams))
	}
	if len(groups) > 0 {
		copy.setObjects("groups", groups)
	}
	var controls []*object
	for _, node := range declaration.objects("insert-controls") {
		controls = append(controls, runInsertControls(node, imports)...)
	}
	if len(controls) > 0 {
		copy.setObjects("controls", controls)
	}
	return copy
}

func cloneObjects(objects []*object) []*object {
	out := make([]*object, len(objects))
	for i, object := range objects {
		out[i] = cloneObject(object)
	}
	return out
}

func merge(profileObject *object, imported []*imported) *merged {
	held := map[*poolParam]bool{}
	customParams := map[*object]bool{}
	modifyParams := map[*object]bool{}
	mergeNode, _ := profileObject.object("merge")
	var controls []*object
	var groups []*object

	if mergeNode != nil {
		if customValue, ok := mergeNode.get("custom"); ok {
			custom, _ := customValue.(*object)
			if custom == nil {
				custom = &object{}
			}
			for _, declaration := range custom.objects("groups") {
				groups = append(groups, buildCustomGroup(declaration, imported, held, customParams))
			}
			for _, node := range custom.objects("insert-controls") {
				controls = append(controls, runInsertControls(node, imported)...)
			}
		} else if mergeNode.boolValue("as-is") {
			for _, item := range imported {
				controls = emitControls(item.catalog.objects("controls"), item.selection.included, controls)
				for _, group := range item.catalog.objects("groups") {
					if built := buildAsIsGroup(group, item, held); built != nil {
						groups = append(groups, built)
					}
				}
			}
		} else {
			for _, item := range imported {
				controls = emitControls(item.catalog.objects("controls"), item.selection.included, controls)
				for _, group := range item.catalog.objects("groups") {
					controls = emitFromGroup(group, item.selection.included, controls)
				}
			}
		}
	} else {
		for _, item := range imported {
			controls = emitControls(item.catalog.objects("controls"), item.selection.included, controls)
			for _, group := range item.catalog.objects("groups") {
				controls = emitFromGroup(group, item.selection.included, controls)
			}
		}
	}

	var params []*object
	for _, item := range imported {
		for _, entry := range item.loose {
			if !held[entry] {
				params = append(params, cloneObject(entry.param))
			}
		}
	}
	body := &object{}
	body.setObjects("params", params)
	body.setObjects("controls", controls)
	body.setObjects("groups", groups)
	return &merged{body: body, customParams: customParams, modifyParams: modifyParams}
}
