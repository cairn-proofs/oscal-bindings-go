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
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
	"github.com/cairn-proofs/oscal-bindings-go/internal/uuid"
)

// version is a comparable oscal-version [PRR-027]: three runs of ASCII digits, none with a leading zero unless it is the
// single digit 0. The runs are text, so a run of any length compares exactly.
type version struct {
	parts []string
}

// parseVersion reads a comparable oscal-version [PRR-027]. It reports false for another value: a value with another
// number of runs than three, an empty run, a character that is not an ASCII digit, or a run of more than one digit that
// starts with 0.
func parseVersion(text string) (version, bool) {
	parts := strings.Split(text, ".")
	if len(parts) != 3 {
		return version{}, false
	}
	for _, part := range parts {
		if part == "" || len(part) > 1 && part[0] == '0' {
			return version{}, false
		}
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return version{}, false
			}
		}
	}
	return version{parts: parts}, true
}

// CheckMajor gives the resolution error of [PRR-041] for an oscal-version whose major number [PRS-025] is not the major
// number of the active release. It returns nil for a value that has no major number and for a value with the major
// number of the active release.
func CheckMajor(oscalVersion string) error {
	major, ok := schemacheck.MajorNumber(oscalVersion)
	if !ok {
		return nil
	}
	release := specpin.Release()
	active, ok := schemacheck.MajorNumber(release)
	if !ok {
		return oscalerr.NewResolutionError(fmt.Sprintf("the active release %q has no major number", release))
	}
	if major == active {
		return nil
	}
	return oscalerr.NewResolutionError(fmt.Sprintf("the oscal-version %q has another major version than the release %s",
		oscalVersion, release))
}

func compareVersions(a, b version) int {
	for i := 0; i < 3; i++ {
		switch {
		case len(a.parts[i]) < len(b.parts[i]):
			return -1
		case len(a.parts[i]) > len(b.parts[i]):
			return 1
		case a.parts[i] < b.parts[i]:
			return -1
		case a.parts[i] > b.parts[i]:
			return 1
		}
	}
	return 0
}

func versionText(v version) string {
	return strings.Join(v.parts, ".")
}

func buildMetadata(profileObject *object, imported []*imported, timestamp, baseURI string) (*object, error) {
	profileMetadata, _ := profileObject.object("metadata")
	if profileMetadata == nil {
		profileMetadata = &object{}
	}
	own, hasOwn := profileMetadata.str("oscal-version")
	var versions []string
	if hasOwn {
		versions = append(versions, own)
	}
	for _, item := range imported {
		versions = append(versions, item.versions...)
	}
	active, ok := parseVersion(specpin.Release())
	if !ok {
		return nil, oscalerr.NewResolutionError(fmt.Sprintf("the active release %q is not MAJOR.MINOR.PATCH", specpin.Release()))
	}
	parsed := make([]version, 0, len(versions))
	for _, text := range versions {
		if err := CheckMajor(text); err != nil {
			return nil, err
		}
		if v, ok := parseVersion(text); ok {
			parsed = append(parsed, v)
		}
	}
	highest := active
	if len(parsed) > 0 {
		highest = parsed[0]
		for _, v := range parsed[1:] {
			if compareVersions(v, highest) > 0 {
				highest = v
			}
		}
	}
	result := highest
	if compareVersions(result, active) > 0 {
		result = active
	}

	metadata := &object{}
	if value, ok := profileMetadata.get("title"); ok {
		metadata.set("title", clone(value))
	}
	metadata.set("last-modified", timestamp)
	if value, ok := profileMetadata.get("version"); ok {
		metadata.set("version", clone(value))
	}
	metadata.set("oscal-version", versionText(result))
	if baseURI != "" {
		link := &object{}
		link.set("href", baseURI)
		link.set("rel", "source-profile")
		metadata.setObjects("links", []*object{link})
	} else {
		prop := &object{}
		prop.set("name", "source-profile-uuid")
		profileUUID, _ := profileObject.str("uuid")
		prop.set("value", profileUUID)
		metadata.setObjects("props", []*object{prop})
	}
	var roles []*object
	var parties []*object
	for _, item := range imported {
		source, _ := item.catalog.object("metadata")
		if source == nil {
			continue
		}
		for _, role := range source.objects("roles") {
			if keepAlways(role) {
				roles = append(roles, cloneObject(role))
			}
		}
		for _, party := range source.objects("parties") {
			if keepAlways(party) {
				parties = append(parties, cloneObject(party))
			}
		}
	}
	metadata.setObjects("roles", roles)
	metadata.setObjects("parties", parties)
	return metadata, nil
}

func mergeResources(profileObject *object, imported []*imported) []*object {
	var all []*object
	for _, item := range imported {
		backMatter, _ := item.catalog.object("back-matter")
		if backMatter != nil {
			all = append(all, backMatter.objects("resources")...)
		}
	}
	backMatter, _ := profileObject.object("back-matter")
	if backMatter != nil {
		all = append(all, backMatter.objects("resources")...)
	}
	var out []*object
	indices := map[string]int{}
	for _, resource := range all {
		id, ok := resource.str("uuid")
		if !ok {
			out = append(out, cloneObject(resource))
			continue
		}
		index, found := indices[id]
		if !found {
			indices[id] = len(out)
			out = append(out, cloneObject(resource))
			continue
		}
		if keepAlways(out[index]) && !keepAlways(resource) {
			continue
		}
		out[index] = cloneObject(resource)
	}
	return out
}

type prunable struct {
	object *object
	kind   string
	ids    []string
}

func collectPrunables(body *object) []*prunable {
	var out []*prunable
	param := func(object *object) {
		id, ok := object.str("id")
		var ids []string
		if ok {
			ids = []string{id}
		}
		out = append(out, &prunable{object: object, kind: "param", ids: ids})
	}
	for _, object := range body.objects("params") {
		param(object)
	}
	var group func(*object)
	group = func(item *object) {
		for _, object := range item.objects("params") {
			param(object)
		}
		for _, child := range item.objects("groups") {
			group(child)
		}
	}
	for _, item := range body.objects("groups") {
		group(item)
	}
	backMatter, _ := body.object("back-matter")
	if backMatter != nil {
		for _, object := range backMatter.objects("resources") {
			id, ok := object.str("uuid")
			var ids []string
			if ok {
				ids = []string{id}
			}
			out = append(out, &prunable{object: object, kind: "resource", ids: ids})
		}
	}
	return out
}

func walkStrings(value any, out *[]string) {
	switch value := value.(type) {
	case string:
		*out = append(*out, value)
	case []any:
		for _, item := range value {
			walkStrings(item, out)
		}
	case *object:
		for _, member := range value.members {
			walkStrings(member.value, out)
		}
	}
}

// skippedMembers gives the names of the members that the strings of an object of the kind do not include. A control
// leaves out its nested controls, and a group leaves out its params, controls and groups, because each of them is a
// holder of its own strings.
func skippedMembers(kind string) map[string]bool {
	skip := map[string]bool{}
	switch kind {
	case "control":
		skip["controls"] = true
	case "group":
		skip["params"] = true
		skip["controls"] = true
		skip["groups"] = true
	}
	return skip
}

// stringsOf collects each string of the object, except those of the members that skippedMembers names for kind.
func stringsOf(value *object, kind string, out *[]string) {
	skip := skippedMembers(kind)
	for _, member := range value.members {
		if !skip[member.key] {
			walkStrings(member.value, out)
		}
	}
}

// walkMarkupStrings collects each string that is a value of a member named in markup. The key is the name of the member
// that holds value. An array takes the name of its member, so each string of a markup array is a markup value. A string
// of another member is not collected, for example the value of a prop [PRR-053].
func walkMarkupStrings(key string, value any, markup map[string]bool, out *[]string) {
	switch value := value.(type) {
	case string:
		if markup[key] {
			*out = append(*out, value)
		}
	case []any:
		for _, item := range value {
			walkMarkupStrings(key, item, markup, out)
		}
	case *object:
		for _, member := range value.members {
			walkMarkupStrings(member.key, member.value, markup, out)
		}
	}
}

// markupStringsOf collects each markup value of the object, from the same members as stringsOf. A markup value is a
// string of a member whose name is in markup [PRR-053].
func markupStringsOf(value *object, kind string, markup map[string]bool, out *[]string) {
	skip := skippedMembers(kind)
	for _, member := range value.members {
		if !skip[member.key] {
			walkMarkupStrings(member.key, member.value, markup, out)
		}
	}
}

var insertMarker = regexp.MustCompile(`\{\{\s*insert\s*:\s*param\s*,\s*([^\s}]+?)\s*\}\}`)

func collectIdentifiers(value any, identifiers map[string]bool) {
	switch value := value.(type) {
	case []any:
		for _, item := range value {
			collectIdentifiers(item, identifiers)
		}
	case *object:
		if id, ok := value.str("id"); ok {
			identifiers[id] = true
		}
		if id, ok := value.str("uuid"); ok {
			identifiers[id] = true
		}
		for _, member := range value.members {
			collectIdentifiers(member.value, identifiers)
		}
	}
}

type rootObject struct {
	object *object
	kind   string
}

func prune(body *object, merged *merged) {
	prunables := collectPrunables(body)
	byID := map[string][]*prunable{}
	for _, item := range prunables {
		for _, id := range item.ids {
			byID[id] = append(byID[id], item)
		}
	}
	identifierSet := map[string]bool{}
	collectIdentifiers(body, identifierSet)
	lengthSet := map[int]bool{}
	for id := range identifierSet {
		lengthSet[len(id)] = true
	}
	var lengths []int
	for length := range lengthSet {
		lengths = append(lengths, length)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(lengths)))

	used := map[*prunable]bool{}
	usedObjects := map[*object]bool{}
	var queue []rootObject
	root := func(object *object, kind string) {
		queue = append(queue, rootObject{object: object, kind: kind})
	}
	var controlRoots func(*object)
	controlRoots = func(control *object) {
		root(control, "control")
		for _, child := range control.objects("controls") {
			controlRoots(child)
		}
	}
	for _, control := range body.objects("controls") {
		controlRoots(control)
	}
	var groupRoots func(*object)
	groupRoots = func(group *object) {
		root(group, "group")
		for _, control := range group.objects("controls") {
			controlRoots(control)
		}
		for _, child := range group.objects("groups") {
			groupRoots(child)
		}
	}
	for _, group := range body.objects("groups") {
		groupRoots(group)
	}
	for _, item := range prunables {
		if keepAlways(item.object) || merged.customParams[item.object] || merged.modifyParams[item.object] {
			used[item] = true
			usedObjects[item.object] = true
			root(item.object, "other")
		}
	}
	metadata, _ := body.object("metadata")
	if metadata != nil {
		for _, role := range metadata.objects("roles") {
			if keepAlways(role) {
				root(role, "other")
			}
		}
		for _, party := range metadata.objects("parties") {
			if keepAlways(party) {
				root(party, "other")
			}
		}
	}

	markup := schemacheck.MarkupMembers()
	scanned := map[*object]bool{}
	for head := 0; head < len(queue); head++ {
		entry := queue[head]
		if scanned[entry.object] {
			continue
		}
		scanned[entry.object] = true
		var markupFound []string
		markupStringsOf(entry.object, entry.kind, markup, &markupFound)
		for _, text := range markupFound {
			for _, match := range insertMarker.FindAllStringSubmatch(text, -1) {
				for _, item := range byID[match[1]] {
					if item.kind != "param" || used[item] {
						continue
					}
					used[item] = true
					usedObjects[item.object] = true
					queue = append(queue, rootObject{object: item.object, kind: "other"})
				}
			}
		}
		var stringsFound []string
		stringsOf(entry.object, entry.kind, &stringsFound)
		for _, text := range stringsFound {
			for offset := 0; offset < len(text); {
				index := strings.IndexByte(text[offset:], '#')
				if index < 0 {
					break
				}
				at := offset + index
				rest := text[at+1:]
				longest := ""
				for _, length := range lengths {
					if length > len(rest) {
						continue
					}
					candidate := rest[:length]
					if identifierSet[candidate] {
						longest = candidate
						break
					}
				}
				if longest != "" {
					for _, item := range byID[longest] {
						if used[item] {
							continue
						}
						used[item] = true
						usedObjects[item.object] = true
						queue = append(queue, rootObject{object: item.object, kind: "other"})
					}
				}
				offset = at + 1
			}
		}
	}

	filterParams := func(holder *object) {
		var kept []*object
		for _, param := range holder.objects("params") {
			if usedObjects[param] {
				kept = append(kept, param)
			}
		}
		holder.setObjects("params", kept)
	}
	filterParams(body)
	var filterGroups func(*object)
	filterGroups = func(group *object) {
		filterParams(group)
		for _, child := range group.objects("groups") {
			filterGroups(child)
		}
	}
	for _, group := range body.objects("groups") {
		filterGroups(group)
	}
	backMatter, _ := body.object("back-matter")
	if backMatter != nil {
		var kept []*object
		for _, resource := range backMatter.objects("resources") {
			if usedObjects[resource] {
				kept = append(kept, resource)
			}
		}
		backMatter.setObjects("resources", kept)
		if len(backMatter.members) == 0 {
			body.remove("back-matter")
		}
	}
}

func assembledMessage(context, suffix string) string {
	if context == "" {
		return "the resolved catalog " + suffix
	}
	return fmt.Sprintf("the catalog of the profile at %q %s", context, suffix)
}

func assemble(body *object, context string) (*object, error) {
	name, err := canonical.Tree(toTree(body))
	if err != nil {
		return nil, oscalerr.NewResolutionError(assembledMessage(context, "has no canonical form: "+err.Error()))
	}
	catalog := &object{}
	catalog.set("uuid", uuid.V5(uuid.ResolvedCatalogNamespace, name).String())
	catalog.members = append(catalog.members, body.members...)
	wrapped := jsontree.Object{{Key: "catalog", Value: toTree(catalog)}}
	if err := schemacheck.Check(wrapped); err != nil {
		detail := err.Error()
		var parsed *oscalerr.Error
		if errors.As(err, &parsed) && len(parsed.Entries) > 0 {
			first := parsed.Entries[0]
			detail = fmt.Sprintf("%d failures, first at %s: %s", len(parsed.Entries), first.Location, first.Message)
		}
		return nil, oscalerr.NewResolutionError(assembledMessage(context, "is not schema-valid: "+detail))
	}
	return catalog, nil
}
