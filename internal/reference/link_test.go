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
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

const linkDocument = `{"catalog":{"uuid":"c","controls":[{"id":"a","title":"A","links":[
	{"href":"#r1","rel":"reference"},
	{"href":"#r2","rel":"reference"},
	{"href":"https://example.org/x","rel":"reference"},
	{"href":"#a b","rel":"reference"}]}],
	"back-matter":{"resources":[{"uuid":"r1","title":"One"}]}}}`

const linkLocation = "$['catalog']['controls'][0]['links']"

func TestLinkResolvesAResource(t *testing.T) {
	resource, err := Link(referenceTree(t, linkDocument), linkLocation+"[0]")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := stringValue(resource, "uuid"); got != "r1" {
		t.Fatalf("uuid = %q, want r1", got)
	}
}

func TestLinkErrors(t *testing.T) {
	tree := referenceTree(t, linkDocument)
	tests := []struct {
		name     string
		location string
		category error
	}{
		{"no resource has the uuid", linkLocation + "[1]", oscalerr.ErrNotFound},
		{"an href that is not a fragment", linkLocation + "[2]", oscalerr.ErrAccess},
		{"a fragment that is not a URI reference", linkLocation + "[3]", oscalerr.ErrReference},
		{"a location that is not a link", "$['catalog']['uuid']", oscalerr.ErrAccess},
		{"a location with no node", linkLocation + "[9]", oscalerr.ErrAccess},
		{"a query that is not a normalized path", "$.catalog", oscalerr.ErrAccess},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource, err := Link(tree, tt.location)
			if !errors.Is(err, tt.category) {
				t.Fatalf("error = %v, want category %v", err, tt.category)
			}
			if resource != nil {
				t.Fatalf("resource = %v, want nil", resource)
			}
		})
	}
}

const documentLinkDocument = `{"system-security-plan":{"system-implementation":{"leveraged-authorizations":[
	{"links":[{"rel":"system-security-plan","href":"https://example.org/l/ssp.json"},{"rel":"reference","href":"https://example.org/l/other.json"}]}]}}}`

const documentLinkLocation0 = "$['system-security-plan']['system-implementation']['leveraged-authorizations'][0]['links'][0]"

func TestDocumentLinkResolves(t *testing.T) {
	replies := map[string]fetchReply{
		"https://example.org/l/ssp.json": {data: `{"system-security-plan":{}}`},
	}
	var requests []string
	target, err := DocumentLink(referenceTree(t, documentLinkDocument), documentLinkLocation0, "",
		recordingFetch(replies, &requests), parseTestTarget)
	if err != nil {
		t.Fatal(err)
	}
	if rootKey(target.Tree) != "system-security-plan" || target.BaseURI != "https://example.org/l/ssp.json" {
		t.Fatalf("target = %+v", target)
	}
	if len(requests) != 1 || requests[0] != "https://example.org/l/ssp.json" {
		t.Fatalf("requests = %v", requests)
	}
}

func TestDocumentLinkErrors(t *testing.T) {
	tree := referenceTree(t, documentLinkDocument)
	const href = "https://example.org/l/ssp.json"
	tests := []struct {
		name     string
		location string
		reply    fetchReply
		category error
	}{
		{"a target of another document type", documentLinkLocation0, fetchReply{data: `{"catalog":{}}`}, oscalerr.ErrDocumentTypeMismatch},
		{"a read error of the resolver", documentLinkLocation0, fetchReply{err: errors.New("boom")}, oscalerr.ErrRead},
		{"a retrieval URI that is not absolute", documentLinkLocation0, fetchReply{data: `{"system-security-plan":{}}`, retrieval: "rel/x"}, oscalerr.ErrRead},
		{"a target that is not JSON", documentLinkLocation0, fetchReply{data: `not json`}, oscalerr.ErrParse},
		{"a link with another rel", documentLinkLocation0[:len(documentLinkLocation0)-2] + "1]", fetchReply{}, oscalerr.ErrAccess},
		{"a location that is not a document link", "$['system-security-plan']", fetchReply{}, oscalerr.ErrAccess},
		{"a location with no node", "$['system-security-plan']['x']", fetchReply{}, oscalerr.ErrAccess},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests []string
			target, err := DocumentLink(tree, tt.location, "", recordingFetch(map[string]fetchReply{href: tt.reply}, &requests), parseTestTarget)
			if !errors.Is(err, tt.category) {
				t.Fatalf("error = %v, want category %v", err, tt.category)
			}
			if target.Tree != nil || target.BaseURI != "" {
				t.Fatalf("target = %+v, want the zero value", target)
			}
		})
	}
}

func TestDocumentLinkNotFoundKeepsTheTargetURI(t *testing.T) {
	var requests []string
	_, err := DocumentLink(referenceTree(t, documentLinkDocument), documentLinkLocation0, "",
		recordingFetch(nil, &requests), parseTestTarget)
	if !errors.Is(err, oscalerr.ErrNotFound) {
		t.Fatalf("error = %v, want the not-found category", err)
	}
}

func TestDocumentLinkInvalidBaseURI(t *testing.T) {
	var requests []string
	_, err := DocumentLink(referenceTree(t, documentLinkDocument), documentLinkLocation0, "p/ssp.json",
		recordingFetch(nil, &requests), parseTestTarget)
	if !errors.Is(err, oscalerr.ErrReference) || len(requests) != 0 {
		t.Fatalf("error = %v, requests = %v", err, requests)
	}
}

// A document-type mismatch is a parse error [ERR-009], so the error of a target of another release carries the version
// property [PRS-027]. A target of the active release carries none.
func TestDocumentTypeMismatchCarriesTheVersionProperty(t *testing.T) {
	tree := referenceTree(t, documentLinkDocument)
	const href = "https://example.org/l/ssp.json"
	target := func(version string) string {
		return `{"catalog":{"metadata":{"oscal-version":"` + version + `"}}}`
	}
	for _, tt := range []struct {
		name    string
		version string
		want    *oscalerr.VersionProperty
	}{
		{"an earlier release", "1.2.2", &oscalerr.VersionProperty{Declared: "1.2.2", Release: specpin.Release()}},
		{"the active release", specpin.Release(), nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var requests []string
			_, err := DocumentLink(tree, documentLinkLocation0, "",
				recordingFetch(map[string]fetchReply{href: {data: target(tt.version)}}, &requests), parseTestTarget)
			var e *oscalerr.Error
			if !errors.As(err, &e) || !errors.Is(err, oscalerr.ErrDocumentTypeMismatch) {
				t.Fatalf("error = %v, want an *oscalerr.Error in the document-type mismatch category", err)
			}
			if (e.Version == nil) != (tt.want == nil) || (e.Version != nil && *e.Version != *tt.want) {
				t.Errorf("Version = %+v, want %+v", e.Version, tt.want)
			}
		})
	}
}
