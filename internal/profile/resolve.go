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
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/reference"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

type chainEntry struct {
	uuid string
	uris map[string]bool
}

type trackedURIError struct {
	uri string
}

func (e *trackedURIError) Error() string {
	return "the import URI " + e.uri + " is on the profile chain"
}

type bodyResult struct {
	body     *object
	versions []string
}

type resolver struct {
	fetch     reference.Fetch
	parse     reference.Parse
	done      func() error
	timestamp string
}

// Resolve resolves the profile in root to a catalog tree [PRR-001]. An empty baseURI means no base URI. The result is
// a JSON object with the member "catalog". The operation reads targets only through fetch. An embedded target makes no
// call of fetch, so the operation calls done for each one, and stops with a read error when done gives an error.
func Resolve(root jsontree.Value, baseURI, timestamp string, fetch reference.Fetch, parse reference.Parse,
	done func() error) (jsontree.Value, error) {
	if err := reference.BaseURIError(baseURI); err != nil {
		return nil, err
	}
	baseURI = withoutFragment(baseURI)
	key, body, ok := documentBody(root)
	if !ok || key != "profile" {
		return nil, oscalerr.NewAccessError("the input is not a profile")
	}
	profileUUID, _ := body.str("uuid")
	// The major number of the profile decides the error before the first import, so an import that fails to parse
	// cannot hide the resolution error [PRR-041].
	metadata, _ := body.object("metadata")
	if metadata != nil {
		if version, ok := metadata.str("oscal-version"); ok {
			if err := CheckMajor(version); err != nil {
				return nil, err
			}
		}
	}
	chain := []chainEntry{{uuid: profileUUID, uris: map[string]bool{}}}
	if baseURI != "" {
		chain[0].uris[baseURI] = true
	}
	r := &resolver{fetch: fetch, parse: parse, done: done, timestamp: timestamp}
	result, err := r.resolveBody(root, body, baseURI, chain)
	if err != nil {
		return nil, err
	}
	catalog, err := assemble(result.body, "")
	if err != nil {
		return nil, err
	}
	return jsontree.Object{{Key: "catalog", Value: toTree(catalog)}}, nil
}

func withoutFragment(uri string) string {
	if before, _, ok := strings.Cut(uri, "#"); ok {
		return before
	}
	return uri
}

func documentBody(root jsontree.Value) (string, *object, bool) {
	rootObject, ok := root.(jsontree.Object)
	if !ok {
		return "", nil, false
	}
	for _, member := range rootObject {
		if member.Key == "$schema" {
			continue
		}
		body, ok := fromTree(member.Value).(*object)
		return member.Key, body, ok
	}
	return "", nil, false
}

func trackedURI(chain []chainEntry, uri string) bool {
	for _, entry := range chain {
		if entry.uris[uri] {
			return true
		}
	}
	return false
}

func trackedUUID(chain []chainEntry, uuid string) bool {
	if uuid == "" {
		return false
	}
	for _, entry := range chain {
		if entry.uuid == uuid {
			return true
		}
	}
	return false
}

func targetContext(baseURI, uuid string) string {
	if baseURI != "" {
		return baseURI
	}
	return "#" + uuid
}

func (r *resolver) resolveImport(root jsontree.Value, importNode *object, index int, baseURI string, chain []chainEntry) (*imported, error) {
	location := fmt.Sprintf("$['profile']['imports'][%d]['href']", index)
	requestURI := ""
	fetch := func(uri string) ([]byte, string, error) {
		if trackedURI(chain, uri) {
			return nil, "", &trackedURIError{uri: uri}
		}
		requestURI = uri
		return r.fetch(uri)
	}
	target, err := reference.Import(root, location, baseURI, fetch, r.parse)
	if err != nil {
		if tracked, ok := errors.AsType[*trackedURIError](err); ok {
			return nil, oscalerr.NewResolutionError(fmt.Sprintf(
				"the import %q reads %q, which a profile on the import chain has", location, tracked.uri))
		}
		return nil, err
	}
	if requestURI == "" {
		if err := r.done(); err != nil {
			return nil, oscalerr.NewReadError(location, err)
		}
	}
	key, targetBody, ok := documentBody(target.Tree)
	if !ok {
		return nil, oscalerr.NewParseError("the target has no OSCAL document")
	}
	if key == "catalog" {
		version, _ := targetBody.object("metadata")
		var versions []string
		if version != nil {
			if text, ok := version.str("oscal-version"); ok {
				versions = []string{text}
			}
		}
		return &imported{
			catalog:   targetBody,
			selection: newSelection(targetBody, importNode),
			loose:     collectLoose(targetBody, index),
			groups:    collectGroups(targetBody),
			versions:  versions,
		}, nil
	}
	if key != "profile" {
		mismatch := oscalerr.NewDocumentTypeMismatch("catalog or profile")
		mismatch.Version = schemacheck.VersionProperty(target.Tree)
		return nil, mismatch
	}

	targetUUID, _ := targetBody.str("uuid")
	if trackedUUID(chain, targetUUID) {
		return nil, oscalerr.NewResolutionError(fmt.Sprintf("the profile %q is already on the import chain", targetUUID))
	}
	targetBase := withoutFragment(target.BaseURI)
	retrieval := ""
	if requestURI != "" {
		retrieval = targetBase
	}
	if retrieval != "" && trackedURI(chain, retrieval) {
		return nil, oscalerr.NewResolutionError(fmt.Sprintf("the retrieval URI %q is already on the import chain", retrieval))
	}
	entry := chainEntry{uuid: targetUUID, uris: map[string]bool{}}
	if requestURI != "" {
		entry.uris[requestURI] = true
	}
	if retrieval != "" {
		entry.uris[retrieval] = true
	}
	chain = append(chain, entry)
	child, err := r.resolveBody(target.Tree, targetBody, targetBase, chain)
	chain = chain[:len(chain)-1]
	if err != nil {
		return nil, err
	}
	context := targetContext(retrieval, targetUUID)
	if _, err := assemble(child.body, context); err != nil {
		return nil, err
	}
	versions := make([]string, 0, 1+len(child.versions))
	metadata, _ := targetBody.object("metadata")
	if metadata != nil {
		if text, ok := metadata.str("oscal-version"); ok {
			versions = append(versions, text)
		}
	}
	versions = append(versions, child.versions...)
	return &imported{
		catalog:   child.body,
		selection: newSelection(child.body, importNode),
		loose:     collectLoose(child.body, index),
		groups:    collectGroups(child.body),
		versions:  versions,
	}, nil
}

func (r *resolver) resolveBody(root jsontree.Value, body *object, baseURI string, chain []chainEntry) (*bodyResult, error) {
	var imported []*imported
	ownVersion := ""
	hasOwnVersion := false
	metadata, _ := body.object("metadata")
	if metadata != nil {
		ownVersion, hasOwnVersion = metadata.str("oscal-version")
	}
	var versions []string
	if hasOwnVersion {
		versions = append(versions, ownVersion)
	}
	for index, importNode := range body.objects("imports") {
		item, err := r.resolveImport(root, importNode, index, baseURI, chain)
		if err != nil {
			return nil, err
		}
		imported = append(imported, item)
		versions = append(versions, item.versions...)
	}

	merged := merge(body, imported)
	modifyValue, _ := body.get("modify")
	applyModify(merged.body, modifyValue, merged.modifyParams)
	resultMetadata, err := buildMetadata(body, imported, r.timestamp, baseURI)
	if err != nil {
		return nil, err
	}
	resultBody := &object{}
	resultBody.set("metadata", resultMetadata)
	for _, key := range []string{"params", "controls", "groups"} {
		if value, ok := merged.body.get(key); ok {
			resultBody.set(key, value)
		}
	}
	if resources := mergeResources(body, imported); len(resources) > 0 {
		backMatter := &object{}
		backMatter.setObjects("resources", resources)
		resultBody.set("back-matter", backMatter)
	}
	prune(resultBody, merged)
	return &bodyResult{body: resultBody, versions: versions}, nil
}
