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

package oscal

import (
	"context"
	"fmt"
	"reflect"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	refops "github.com/cairn-proofs/oscal-bindings-go/internal/reference"
)

// Resolver reads the bytes of a target URI for [ResolveImport], [ResolveDocumentLink], [ResolveProfile] and
// [CheckRemoteConstraints]. The uri argument is an absolute URI with no fragment. The result is the bytes, the
// retrieval URI that the resolver read them from, and an error. The retrieval URI must be an absolute URI.
//
// A caller can return [ErrNotFound], [ErrRead], or an error that wraps one of them with %w. An operation reports the
// category of that error. It reports each other error as [ErrRead]. The error that the operation returns wraps the
// error of the resolver, so errors.Is(err, context.Canceled) holds when the resolver returns context.Canceled. The
// package offers no resolver: the caller decides which URI schemes to read, for example with os.ReadFile or net/http. A
// caller must not return data from a different
// URI than the retrieval URI names.
//
// The bytes of a target are JSON, or YAML when the program imports the package oscal/v1/yaml. That import sets the hook
// that makes each operation convert a target that is not JSON from YAML to JSON text [ROP-012]. The hook is part of
// the program, not of a call, so a resolver cannot turn it on or off.
//
// An operation gives its context to each call. A resolver is safe for use from several goroutines when the caller's
// function is safe.
type Resolver func(ctx context.Context, uri string) (data []byte, retrievalURI string, err error)

// ResolveImport resolves the import reference at reference [REF-010]. The reference is a location in the JSON that
// [Serialize] writes for doc: an RFC 9535 Normalized Path that names the href of an import, for example
// "$['profile']['imports'][0]['href']". An empty baseURI means no base URI. The result is the target document and its
// base URI, where the empty string means no base URI.
//
// The operation writes doc as [Serialize] does, finds the import reference, resolves its href against baseURI, and
// reads the target only through resolver. A target goes through the parse path, so the limits json-depth,
// constraint-work and constraint-failures apply to it. The URI schemes come from resolver; this package offers no
// resolver.
//
// The categories are [ErrReference] for a base URI or href that the operation cannot follow, [ErrNotFound] or
// [ErrRead] from the resolver, [ErrRead] for a retrieval URI that is not an absolute URI, [ErrIntegrity] when a hash of
// an rlink differs or has an algorithm that the binding does not support, [ErrParse] when the target is not JSON (or not YAML, when the program imports oscal/v1/yaml) or fails
// the parse path,
// [ErrDocumentTypeMismatch] when the target has another document type, and [ErrAccess] when the location names no
// import reference. A nil document or resolver gives an error with no category. An error of [Serialize] is unchanged.
//
// A target whose first byte is not `{` (after a byte order mark and white space) is YAML [REF-009]. The operation reads
// a YAML target, and uses an rlink or a base64 object with a YAML media type as a candidate [REF-006], only when the
// program imports the package oscal/v1/yaml [ROP-012]. Without that import, a target that is not JSON gives [ErrParse]
// with a message that names the package, and the only YAML rlink of a resource gives [ErrReference]. With the import,
// the limits yaml-alias-nodes and yaml-alias-bytes apply to a YAML target, as docs/limits.md states.
//
// Each call costs time and memory in proportion to the size of doc, because it writes doc and reads the JSON again, and
// it keeps nothing between calls. To resolve N references of one large document, the cost is N times the size of the
// document. See docs/performance.md.
// The operation is safe for use from several goroutines when resolver is safe.
func ResolveImport(ctx context.Context, doc OscalDocument, reference, baseURI string, resolver Resolver) (OscalDocument, string, error) {
	if err := checkResolveArguments(doc, resolver, "ResolveImport"); err != nil {
		return nil, "", err
	}
	if err := resolveBaseURI(baseURI); err != nil {
		return nil, "", err
	}
	tree, err := resolveDocumentTree(doc)
	if err != nil {
		return nil, "", err
	}
	target, err := refops.Import(tree, reference, baseURI, fetchWith(ctx, resolver), checkDocument)
	if err != nil {
		return nil, "", err
	}
	return decodeOscalDocument(target.Tree), target.BaseURI, nil
}

// ResolveDocumentLink resolves the document link at link [REF-016]. The link is a location in the JSON that
// [Serialize] writes for doc: an RFC 9535 Normalized Path that names the link object, for example
// "$['system-security-plan']['system-implementation']['leveraged-authorizations'][0]['links'][0]". An empty baseURI
// means no base URI. The result is the target document and its base URI, where the empty string means no base URI.
//
// The operation checks baseURI before the location. It writes doc as [Serialize] does, finds the link, resolves its
// href against baseURI, and reads the target only through resolver. A target goes through the parse path, so the
// limits json-depth, constraint-work and constraint-failures apply to it. The URI schemes come from resolver; this
// package offers no resolver.
//
// The categories are [ErrReference] for a base URI or href that the operation cannot follow, [ErrNotFound] or
// [ErrRead] from the resolver, [ErrRead] for a retrieval URI that is not an absolute URI, [ErrIntegrity] when a hash of
// an rlink differs or has an algorithm that the binding does not support, [ErrParse] when the target is not JSON (or not YAML, when the program imports oscal/v1/yaml) or fails
// the parse path,
// [ErrDocumentTypeMismatch] when the target has another document type, and [ErrAccess] when the location names no
// document link. A nil document or resolver gives an error with no category. An error of [Serialize] is unchanged.
//
// A target whose first byte is not `{` (after a byte order mark and white space) is YAML [REF-009]. The operation reads
// a YAML target, and uses an rlink or a base64 object with a YAML media type as a candidate [REF-006], only when the
// program imports the package oscal/v1/yaml [ROP-012]. Without that import, a target that is not JSON gives [ErrParse]
// with a message that names the package, and the only YAML rlink of a resource gives [ErrReference]. With the import,
// the limits yaml-alias-nodes and yaml-alias-bytes apply to a YAML target, as docs/limits.md states.
//
// Each call costs time and memory in proportion to the size of doc, because it writes doc and reads the JSON again, and
// it keeps nothing between calls. To resolve N references of one large document, the cost is N times the size of the
// document. See docs/performance.md.
// The operation is safe for use from several goroutines when resolver is safe.
func ResolveDocumentLink(ctx context.Context, doc OscalDocument, link, baseURI string, resolver Resolver) (OscalDocument, string, error) {
	if err := checkResolveArguments(doc, resolver, "ResolveDocumentLink"); err != nil {
		return nil, "", err
	}
	if err := resolveBaseURI(baseURI); err != nil {
		return nil, "", err
	}
	tree, err := resolveDocumentTree(doc)
	if err != nil {
		return nil, "", err
	}
	target, err := refops.DocumentLink(tree, link, baseURI, fetchWith(ctx, resolver), checkDocument)
	if err != nil {
		return nil, "", err
	}
	return decodeOscalDocument(target.Tree), target.BaseURI, nil
}

// ResolveLink returns a copy of the back-matter resource that the link at link names [REF-011]. The link is a location
// in the JSON that [Serialize] writes for doc: an RFC 9535 Normalized Path that names a link object selected for the
// index "index-back-matter-resource", for example "$['catalog']['metadata']['links'][0]".
// It reads no target and takes no resolver.
//
// The result shares no memory with doc. On an error, the result is the zero [BackMatterResource]. The categories are
// [ErrAccess] when the location names no link to a back-matter resource, [ErrReference] when the href is not a URI
// reference, and [ErrNotFound] when no resource has the uuid. A nil document gives an error with no category. An error
// of [Serialize] is unchanged.
//
// Each call costs time and memory in proportion to the size of doc, because it writes doc, reads the JSON again, and
// selects the links of the document. It keeps nothing between calls. To resolve N links of one large document, the cost
// is N times the size of the document. See docs/performance.md.
// The operation is safe for use from several goroutines.
func ResolveLink(doc OscalDocument, link string) (BackMatterResource, error) {
	if err := checkResolveDocument(doc, "ResolveLink"); err != nil {
		return BackMatterResource{}, err
	}
	tree, err := resolveDocumentTree(doc)
	if err != nil {
		return BackMatterResource{}, err
	}
	resource, err := refops.Link(tree, link)
	if err != nil {
		return BackMatterResource{}, err
	}
	return decodeBackMatterResource(resource), nil
}

// checkResolveArguments checks the arguments that must be present before each other step of ROP-006.
func checkResolveArguments(doc OscalDocument, resolver Resolver, function string) error {
	if err := checkResolveDocument(doc, function); err != nil {
		return err
	}
	if resolver == nil {
		return fmt.Errorf("oscal: %s needs a resolver, and received nil", function)
	}
	return nil
}

// checkResolveDocument rejects a nil document or a nil pointer to a document wrapper with an error that has no
// category [ROP-006].
func checkResolveDocument(doc OscalDocument, function string) error {
	if doc == nil {
		return fmt.Errorf("oscal: %s needs a document, and received nil", function)
	}
	value := reflect.ValueOf(doc)
	if value.Kind() == reflect.Pointer && value.IsNil() {
		return fmt.Errorf("oscal: %s needs a document, and received nil", function)
	}
	return nil
}

// resolveBaseURI checks baseURI before an operation writes the document [REF-002].
func resolveBaseURI(baseURI string) error {
	return refops.BaseURIError(baseURI)
}

// resolveDocumentTree writes doc with the encoder in the compact form and reads the result [design decision 4]. A
// failure to read the output of the encoder is a defect, so it panics.
func resolveDocumentTree(doc OscalDocument) (jsontree.Value, error) {
	data, err := Serialize(doc, Compact())
	if err != nil {
		return nil, err
	}
	tree, err := jsontree.Parse(data)
	if err != nil {
		panic("oscal: the output of Serialize does not parse: " + err.Error())
	}
	return tree, nil
}

// fetchWith makes the Fetch of internal/reference from the caller's resolver.
func fetchWith(ctx context.Context, resolver Resolver) refops.Fetch {
	return func(uri string) ([]byte, string, error) {
		return resolver(ctx, uri)
	}
}
