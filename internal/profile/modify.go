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

const oscalNamespace = "http://csrc.nist.gov/ns/oscal"

func paramsInOrder(body *object) []*object {
	var out []*object
	out = append(out, body.objects("params")...)
	var controlParams func(*object)
	controlParams = func(control *object) {
		out = append(out, control.objects("params")...)
		for _, child := range control.objects("controls") {
			controlParams(child)
		}
	}
	for _, control := range body.objects("controls") {
		controlParams(control)
	}
	var groupParams func(*object)
	groupParams = func(group *object) {
		out = append(out, group.objects("params")...)
		for _, control := range group.objects("controls") {
			controlParams(control)
		}
		for _, child := range group.objects("groups") {
			groupParams(child)
		}
	}
	for _, group := range body.objects("groups") {
		groupParams(group)
	}
	return out
}

func controlsInOrder(body *object) []*object {
	var out []*object
	var control func(*object)
	control = func(item *object) {
		out = append(out, item)
		for _, child := range item.objects("controls") {
			control(child)
		}
	}
	for _, item := range body.objects("controls") {
		control(item)
	}
	var group func(*object)
	group = func(item *object) {
		for _, child := range item.objects("controls") {
			control(child)
		}
		for _, nested := range item.objects("groups") {
			group(nested)
		}
	}
	for _, item := range body.objects("groups") {
		group(item)
	}
	return out
}

// firstByID maps each id to the first of the objects that has it, so the objects must be in document order [PRR-045].
func firstByID(objects []*object) map[string]*object {
	out := make(map[string]*object, len(objects))
	for _, item := range objects {
		if id, ok := item.str("id"); ok && out[id] == nil {
			out[id] = item
		}
	}
	return out
}

func setParameter(params map[string]*object, setting *object, modifyParams map[*object]bool) {
	paramID, ok := setting.str("param-id")
	if !ok {
		return
	}
	target := params[paramID]
	if target == nil {
		return
	}
	modifyParams[target] = true
	for _, key := range []string{"class", "depends-on", "label", "usage", "values", "select"} {
		if value, ok := setting.get(key); ok {
			target.set(key, clone(value))
		}
	}
	props := setting.objects("props")
	if len(props) > 0 {
		uuids := map[string]bool{}
		for _, prop := range props {
			if uuid, ok := prop.str("uuid"); ok {
				uuids[uuid] = true
			}
		}
		var kept []*object
		for _, prop := range target.objects("props") {
			uuid, ok := prop.str("uuid")
			if !ok || !uuids[uuid] {
				kept = append(kept, prop)
			}
		}
		kept = append(kept, cloneObjects(props)...)
		target.setObjects("props", kept)
	}
	for _, key := range []string{"links", "constraints", "guidelines"} {
		added := setting.objects(key)
		if len(added) == 0 {
			continue
		}
		combined := append(target.objects(key), cloneObjects(added)...)
		target.setObjects(key, combined)
	}
}

type found struct {
	object *object
	parent *object
	key    string
	index  int
}

func findInArray(holder *object, key, id string, nestedParts bool) *found {
	items := holder.objects(key)
	for i, item := range items {
		if itemID, ok := item.str("id"); ok && itemID == id {
			return &found{object: item, parent: holder, key: key, index: i}
		}
		if key == "parts" && nestedParts {
			if nested := findInPart(item, id); nested != nil {
				return nested
			}
		}
	}
	return nil
}

func findInPart(part *object, id string) *found {
	for _, key := range []string{"props", "links"} {
		if hit := findInArray(part, key, id, false); hit != nil {
			return hit
		}
	}
	return findInArray(part, "parts", id, true)
}

func findInControl(control *object, id string) *found {
	for _, key := range []string{"params", "props", "links"} {
		if hit := findInArray(control, key, id, false); hit != nil {
			return hit
		}
	}
	if hit := findInArray(control, "parts", id, true); hit != nil {
		return hit
	}
	children := control.objects("controls")
	for i, child := range children {
		if childID, ok := child.str("id"); ok && childID == id {
			return &found{object: child, parent: control, key: "controls", index: i}
		}
		if hit := findInControl(child, id); hit != nil {
			return hit
		}
	}
	return nil
}

func removeFromControl(control, removal *object) {
	id, hasID := removal.str("by-id")
	name, hasName := removal.str("by-name")
	ns, hasNS := removal.str("by-ns")
	className, hasClass := removal.str("by-class")
	itemName, hasItem := removal.str("by-item-name")
	if !hasID && !hasName && !hasNS && !hasClass && !hasItem {
		return
	}
	matches := func(candidate *object, kind string) bool {
		if hasID {
			candidateID, ok := candidate.str("id")
			if !ok || candidateID != id {
				return false
			}
		}
		if hasName {
			candidateName, ok := candidate.str("name")
			if !ok || candidateName != name {
				return false
			}
		}
		if hasNS {
			if kind != "part" && kind != "prop" {
				return false
			}
			candidateNS, ok := candidate.str("ns")
			if !ok {
				candidateNS = oscalNamespace
			}
			if candidateNS != ns {
				return false
			}
		}
		if hasClass {
			candidateClass, ok := candidate.str("class")
			if !ok || candidateClass != className {
				return false
			}
		}
		if hasItem && kind != itemName {
			return false
		}
		return true
	}
	filter := func(holder *object, key, kind string) {
		var kept []*object
		for _, item := range holder.objects(key) {
			if !matches(item, kind) {
				kept = append(kept, item)
			}
		}
		holder.setObjects(key, kept)
	}
	for _, param := range control.objects("params") {
		filter(param, "props", "prop")
		filter(param, "links", "link")
	}
	filter(control, "params", "param")
	filter(control, "props", "prop")
	filter(control, "links", "link")
	var filterParts func(*object)
	filterParts = func(holder *object) {
		var kept []*object
		for _, part := range holder.objects("parts") {
			filter(part, "props", "prop")
			filter(part, "links", "link")
			filterParts(part)
			if !matches(part, "part") {
				kept = append(kept, part)
			}
		}
		holder.setObjects("parts", kept)
	}
	filterParts(control)
}

func addToControl(control, add *object, modifyParams map[*object]bool) {
	byID, hasID := add.str("by-id")
	position, _ := add.str("position")
	if position == "" {
		position = "ending"
	}
	implicitPosition := position
	if implicitPosition == "before" {
		implicitPosition = "starting"
	} else if implicitPosition == "after" {
		implicitPosition = "ending"
	}
	content := map[string][]*object{}
	for _, key := range []string{"params", "props", "links", "parts"} {
		content[key] = cloneObjects(add.objects(key))
	}
	for _, param := range content["params"] {
		modifyParams[param] = true
	}

	if !hasID {
		if title, ok := add.get("title"); ok {
			control.set("title", clone(title))
		}
		for _, key := range []string{"params", "props", "links", "parts"} {
			if len(content[key]) == 0 {
				continue
			}
			existing := control.objects(key)
			if implicitPosition == "starting" {
				control.setObjects(key, append(content[key], existing...))
			} else {
				control.setObjects(key, append(existing, content[key]...))
			}
		}
		return
	}

	target := findInControl(control, byID)
	if target == nil {
		return
	}
	if position == "starting" || position == "ending" {
		// PRR-052: the title of an add with a by-id changes the target only, and only a model that has a title takes it.
		// A part and a nested control have a title. A param, a prop and a link have none.
		if title, ok := add.get("title"); ok && (target.key == "parts" || target.key == "controls") {
			target.object.set("title", clone(title))
		}
		for _, key := range []string{"params", "props", "links", "parts"} {
			if len(content[key]) == 0 {
				continue
			}
			existing := target.object.objects(key)
			if position == "starting" {
				target.object.setObjects(key, append(content[key], existing...))
			} else {
				target.object.setObjects(key, append(existing, content[key]...))
			}
		}
		return
	}
	before := position == "before"
	for _, key := range []string{"params", "props", "links", "parts"} {
		if len(content[key]) == 0 {
			continue
		}
		if key == target.key {
			items := target.parent.objects(key)
			at := target.index
			if !before {
				at++
			}
			merged := make([]*object, 0, len(items)+len(content[key]))
			merged = append(merged, items[:at]...)
			merged = append(merged, content[key]...)
			merged = append(merged, items[at:]...)
			target.parent.setObjects(key, merged)
		} else {
			items := target.parent.objects(key)
			if before {
				target.parent.setObjects(key, append(content[key], items...))
			} else {
				target.parent.setObjects(key, append(items, content[key]...))
			}
		}
	}
}

func applyModify(body *object, modifyValue any, modifyParams map[*object]bool) {
	modifyObject, _ := modifyValue.(*object)
	if modifyObject == nil {
		return
	}
	// No set-parameter or alter changes an id or adds a control, so each map is built once.
	params := firstByID(paramsInOrder(body))
	for _, setting := range modifyObject.objects("set-parameters") {
		setParameter(params, setting, modifyParams)
	}
	controls := firstByID(controlsInOrder(body))
	for _, alter := range modifyObject.objects("alters") {
		controlID, ok := alter.str("control-id")
		if !ok {
			continue
		}
		control := controls[controlID]
		if control == nil {
			continue
		}
		for _, removal := range alter.objects("removes") {
			removeFromControl(control, removal)
		}
		for _, add := range alter.objects("adds") {
			addToControl(control, add, modifyParams)
		}
	}
}
