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
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/constraint"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
	"github.com/cairn-proofs/oscal-bindings-go/internal/uri"
)

// BaseURIError returns the reference error for a base URI that is not empty and not an absolute URI [REF-002].
func BaseURIError(baseURI string) error {
	if baseURI != "" && !uri.IsURI(baseURI) {
		return oscalerr.NewReferenceError(fmt.Sprintf("the base URI %q is not an absolute URI", baseURI))
	}
	return nil
}

type earlierResult struct {
	target Target
	err    error
}

// resolution holds the state of one call. The earlier map lives for one call, so an earlier import resolves at most
// once [REF-013].
type resolution struct {
	root    jsontree.Value
	baseURI string
	fetch   Fetch
	parse   Parse
	earlier map[int]earlierResult
}

// Import resolves one import reference at location [REF-010].
func Import(root jsontree.Value, location, baseURI string, fetch Fetch, parse Parse) (Target, error) {
	if err := BaseURIError(baseURI); err != nil {
		return Target{}, err
	}
	r := &resolution{root: root, baseURI: baseURI, fetch: fetch, parse: parse, earlier: map[int]earlierResult{}}
	return r.importAt(location)
}

// DocumentLink resolves one document link at location [REF-016].
func DocumentLink(root jsontree.Value, location, baseURI string, fetch Fetch, parse Parse) (Target, error) {
	if err := BaseURIError(baseURI); err != nil {
		return Target{}, err
	}
	node, row, err := documentLinkLocation(root, location)
	if err != nil {
		return Target{}, err
	}
	href, ok := stringValue(node.Value, "href")
	if !ok {
		return Target{}, oscalerr.NewAccessError(fmt.Sprintf("the location %q names no document link", location))
	}
	r := &resolution{root: root, baseURI: baseURI, fetch: fetch, parse: parse, earlier: map[int]earlierResult{}}
	return r.resolveHref(href, row, 0)
}

// Link returns the back-matter resource that the link at location names [REF-011]. It reads no target.
func Link(root jsontree.Value, location string) (jsontree.Value, error) {
	node, err := locationNode(root, location)
	if err != nil {
		return nil, err
	}
	if _, ok := node.Value.(jsontree.Object); !ok {
		return nil, noResourceLink(location)
	}
	found := false
	for _, target := range constraint.KeyTargets(root, "index-back-matter-resource") {
		if target.String() == location {
			found = true
			break
		}
	}
	if !found {
		return nil, noResourceLink(location)
	}
	href, ok := stringValue(node.Value, "href")
	if !ok || !strings.HasPrefix(href, "#") {
		return nil, noResourceLink(location)
	}
	if !uri.IsReference(href) {
		return nil, oscalerr.NewReferenceError(fmt.Sprintf("the href %q is not a URI reference", href))
	}
	resource, ok := findResource(root, href[1:])
	if !ok {
		return nil, noResource(href)
	}
	return resource, nil
}

func noResourceLink(location string) error {
	return oscalerr.NewAccessError(fmt.Sprintf("the location %q names no link to a back-matter resource", location))
}

func noResource(href string) error {
	return oscalerr.NewNotFound(href, errors.New("no back-matter resource has this uuid"))
}

func (r *resolution) importAt(location string) (Target, error) {
	node, row, err := importLocation(r.root, location)
	if err != nil {
		return Target{}, err
	}
	href, _ := node.Value.(jsontree.String) // importLocation checked the type
	return r.resolveHref(string(href), row, importIndex(node.Path))
}

// importIndex returns the index of an import href in its import array. Only a component-definition import has more
// than one import, and its location holds the index as its last index step.
func importIndex(path jsontree.Path) int {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i].IsIndex {
			return path[i].Index
		}
	}
	return 0
}

// earlierImport resolves the import at index, with the base URI and Fetch of the call. The result is kept for the call
// [REF-013].
func (r *resolution) earlierImport(index int) (Target, error) {
	if result, ok := r.earlier[index]; ok {
		return result.target, result.err
	}
	location := fmt.Sprintf("$['component-definition']['import-component-definitions'][%d]['href']", index)
	target, err := r.importAt(location)
	r.earlier[index] = earlierResult{target: target, err: err}
	return target, err
}

// resolveHref runs the steps for one href. row is the import or document link row, and index is the import index.
func (r *resolution) resolveHref(href string, row referenceRow, index int) (Target, error) {
	if !uri.IsReference(href) {
		return Target{}, oscalerr.NewReferenceError(fmt.Sprintf("the href %q is not a URI reference", href))
	}
	if strings.HasPrefix(href, "#") {
		resource, resourceBase, err := r.findResource(href, row, index)
		if err != nil {
			return Target{}, err
		}
		return r.resolveResource(href, resource, resourceBase, row)
	}
	targetURI, err := resolveURI(r.baseURI, href)
	if err != nil {
		return Target{}, err
	}
	data, retrievalURI, err := r.fetchTarget(targetURI)
	if err != nil {
		return Target{}, err
	}
	tree, err := parseTarget(data, r.parse, targetURI)
	if err != nil {
		return Target{}, err
	}
	return checkTargetType(tree, retrievalURI, row)
}

// findResource finds the first back-matter resource with the uuid of the fragment, in the document and then, for a
// component-definition import, in the targets of the earlier imports [REF-005] [REF-013].
func (r *resolution) findResource(href string, row referenceRow, index int) (jsontree.Object, string, error) {
	uuid := href[1:]
	if resource, ok := findResource(r.root, uuid); ok {
		return resource, r.baseURI, nil
	}
	if row.EarlierImports {
		for i := 0; i < index; i++ {
			target, err := r.earlierImport(i)
			if err != nil {
				return nil, "", err
			}
			if resource, ok := findResource(target.Tree, uuid); ok {
				return resource, target.BaseURI, nil
			}
		}
	}
	return nil, "", noResource(href)
}

// resolveResource reads the candidate of a resource and parses the target [REF-006] to [REF-009].
func (r *resolution) resolveResource(href string, resource jsontree.Object, resourceBase string, row referenceRow) (Target, error) {
	uuid := href[1:]
	candidate, ok := firstCandidate(resource)
	if !ok {
		return Target{}, oscalerr.NewReferenceError(fmt.Sprintf(
			"the resource %q has no rlink or base64 object that this binding reads", uuid))
	}
	switch candidate.kind {
	case rlinkCandidate:
		targetURI, err := resolveURI(resourceBase, candidate.href)
		if err != nil {
			return Target{}, err
		}
		data, retrievalURI, err := r.fetchTarget(targetURI)
		if err != nil {
			return Target{}, err
		}
		if err := checkHashes(candidate.hashes, data, targetURI); err != nil {
			return Target{}, err
		}
		tree, err := parseTarget(data, r.parse, targetURI)
		if err != nil {
			return Target{}, err
		}
		return checkTargetType(tree, retrievalURI, row)
	case base64Candidate:
		data, err := base64Bytes(uuid, candidate)
		if err != nil {
			return Target{}, err
		}
		tree, err := parseTarget(data, r.parse, href)
		if err != nil {
			return Target{}, err
		}
		return checkTargetType(tree, resourceBase, row)
	default:
		panic("reference: unknown candidate kind")
	}
}

// resolveURI checks href and resolves it against baseURI. An empty base URI needs an absolute href [REF-003].
func resolveURI(baseURI, href string) (string, error) {
	if !uri.IsReference(href) {
		return "", oscalerr.NewReferenceError(fmt.Sprintf("the href %q is not a URI reference", href))
	}
	if baseURI == "" && !uri.IsURI(href) {
		return "", oscalerr.NewReferenceError(fmt.Sprintf(
			"the href %q is relative, and the document has no base URI", href))
	}
	return uri.Resolve(baseURI, href), nil
}

// fetchTarget reads uri through Fetch and checks the retrieval URI [REF-010].
func (r *resolution) fetchTarget(targetURI string) ([]byte, string, error) {
	data, retrievalURI, err := r.fetch(targetURI)
	if err != nil {
		if errors.Is(err, oscalerr.ErrNotFound) {
			return nil, "", oscalerr.NewNotFound(targetURI, err)
		}
		return nil, "", oscalerr.NewReadError(targetURI, err)
	}
	if !uri.IsURI(retrievalURI) {
		return nil, "", oscalerr.NewReadError(targetURI,
			fmt.Errorf("the retrieval URI %q is not an absolute URI", retrievalURI))
	}
	return data, retrievalURI, nil
}

// checkTargetType checks the root key of the target against the allowed root keys of row [REF-004] [REF-015].
func checkTargetType(tree jsontree.Value, baseURI string, row referenceRow) (Target, error) {
	if key := rootKey(tree); !slices.Contains(row.RootKeys, key) {
		// The mismatch is a parse error [ERR-009], so it carries the version property of a target that has another
		// declared version than the active release [PRS-027].
		mismatch := oscalerr.NewDocumentTypeMismatch(strings.Join(row.RootKeys, " or "))
		mismatch.Version = schemacheck.VersionProperty(tree)
		return Target{}, mismatch
	}
	return Target{Tree: tree, BaseURI: baseURI}, nil
}

// stringValue returns the string value of name in the object value.
func stringValue(value jsontree.Value, name string) (string, bool) {
	object, ok := value.(jsontree.Object)
	if !ok {
		return "", false
	}
	member, ok := member(object, name)
	if !ok {
		return "", false
	}
	s, ok := member.(jsontree.String)
	return string(s), ok
}

// findResource returns the first resource in the back-matter of root whose uuid is uuid.
func findResource(root jsontree.Value, uuid string) (jsontree.Object, bool) {
	typeObject, ok := root.(jsontree.Object)
	if !ok {
		return nil, false
	}
	document, ok := member(typeObject, rootKey(root))
	if !ok {
		return nil, false
	}
	documentObject, ok := document.(jsontree.Object)
	if !ok {
		return nil, false
	}
	backMatterValue, ok := member(documentObject, "back-matter")
	if !ok {
		return nil, false
	}
	backMatter, ok := backMatterValue.(jsontree.Object)
	if !ok {
		return nil, false
	}
	resourcesValue, ok := member(backMatter, "resources")
	if !ok {
		return nil, false
	}
	resources, ok := resourcesValue.(jsontree.Array)
	if !ok {
		return nil, false
	}
	for _, item := range resources {
		resource, ok := item.(jsontree.Object)
		if ok && stringMember(resource, "uuid") == uuid {
			return resource, true
		}
	}
	return nil, false
}
