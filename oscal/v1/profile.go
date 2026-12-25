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

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/profile"
	refops "github.com/cairn-proofs/oscal-bindings-go/internal/reference"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

// ResolveProfile resolves doc, a profile, to a catalog [PRR-001]. An empty baseURI is no base URI. The operation
// resolves each import with the steps of [ResolveImport], then applies the selection, merge, modify, metadata,
// back-matter and pruning rules of profile resolution. It gives ctx to each call of resolver, and reports an error of
// resolver as [ResolveImport] does.
//
// The timestamp is the text of the last-modified member of the result. It must conform to
// DateTimeWithTimezoneDatatype. An invalid timestamp gives [ErrResolution] and does not call resolver. The operation
// checks baseURI before the document type and the timestamp. A document that is not a profile gives [ErrAccess].
// A nil doc or resolver gives an error with no category. An error of [Serialize] is unchanged.
//
// A target whose first byte is not `{` is YAML [REF-009]. The operation reads a YAML target, and uses an rlink or a
// base64 object with a YAML media type as a candidate [REF-006], only when the program imports the package
// oscal/v1/yaml [ROP-012]. Without that import, a target that is not JSON gives [ErrParse] with a message that names the
// package. With the import, the limits yaml-alias-nodes and yaml-alias-bytes apply to a YAML target, as docs/limits.md
// states.
//
// The result gets a schema check, and each catalog of an imported profile gets a schema check. The operation does not
// run the constraint manifest on a resolved catalog. A catalog that does not conform gives [ErrResolution]. The
// categories of an import are those of [ResolveImport], except a circular import, which gives [ErrResolution]. A URI
// on the import chain, a profile uuid on the chain, and a retrieval URI on the chain give [ErrResolution].
//
// Each target gets the JSON read and the schema check, so the limit json-depth applies to it, and an error of that read
// or check is the parse error of the target. The constraint manifest does not run on a target, so a target that fails
// only the manifest resolves.
//
// A target, or the profile, whose oscal-version has another major number than the active release gives [ErrResolution]
// and never [ErrParse], also when the target fails the schema, because the schema check does not run for it [PRR-041].
// [ResolveImport] gives [ErrParse] for the same target. A target that a limit of the read stops gives the parse error
// that names the limit. An oscal-version that is not three numbers without a leading zero, such as 1.0.0-rc2, is no
// fault and takes no part in the oscal-version of the result [PRR-027].
//
// The operation checks the major number of the profile before the first call of resolver [PRO-005].
//
// The operation stops before each call of resolver when ctx is done, and gives the error of ctx as an error of the
// resolver. It also stops at an embedded (base64) target when ctx is done, with [ErrRead].
//
// The operation reads a target once for each import that names it. Two imports of one target give two reads, and a
// profile that two imports name at each level of a chain gives a number of reads that doubles with the depth. The
// operation has no limit on the number of imports or on the length of the chain. A resolver can also give an endless
// chain of new profiles. The resolver and the caller's context must stop these: the caller caps the number of calls of
// resolver, and the bytes of each target. An embedded target makes no call of resolver, so only the context stops
// embedded profiles that two imports name at each level. The cost of one read is linear in the size of the profile and
// its target, plus the scan of references.
//
// The result shares no memory with doc. The operation keeps no state between calls. It is safe for use from several
// goroutines when resolver is safe.
func ResolveProfile(ctx context.Context, doc OscalDocument, baseURI string, resolver Resolver, timestamp string) (*CatalogDocument, error) {
	if err := checkResolveArguments(doc, resolver, "ResolveProfile"); err != nil {
		return nil, err
	}
	if err := resolveBaseURI(baseURI); err != nil {
		return nil, err
	}
	profileDocument, ok := doc.(*ProfileDocument)
	if !ok {
		return nil, oscalerr.NewAccessError(fmt.Sprintf("ResolveProfile needs a profile, and received a <%T of doc>", doc))
	}
	if !schemacheck.IsDateTimeWithTimezone(timestamp) {
		return nil, oscalerr.NewResolutionError(fmt.Sprintf(
			"the timestamp %q is not a DateTimeWithTimezoneDatatype value", timestamp))
	}
	tree, err := resolveDocumentTree(profileDocument)
	if err != nil {
		return nil, err
	}
	result, err := profile.Resolve(tree, baseURI, timestamp, fetchProfileTarget(ctx, resolver), parseProfileTarget, ctx.Err)
	if err != nil {
		return nil, err
	}
	return decodeResolvedCatalog(result), nil
}

// parseProfileTarget reads the bytes of a target and checks the tree against the schema. It does not run the constraint
// manifest, because a target is schema-valid and can fail the manifest [PRR-002]. The errors are those of the first two
// steps of checkDocument, with one exception [PRR-041]: a target whose declared version has another major number than
// the active release gives the resolution error of profile.CheckMajor, and the schema check does not run for it. So a
// target of another major version gives the same category, whether or not it also fails the schema. An error of the
// read, for example a limit, returns first and is a parse error.
func parseProfileTarget(data []byte) (jsontree.Value, error) {
	tree, err := jsontree.Parse(data)
	if err != nil {
		return nil, err
	}
	if _, declared, ok := schemacheck.DeclaredVersion(tree); ok {
		if err := profile.CheckMajor(declared); err != nil {
			return nil, err
		}
	}
	if err := schemacheck.Check(tree); err != nil {
		return nil, withVersion(err, tree)
	}
	return tree, nil
}

// fetchProfileTarget gives each call of resolver the context, and stops before the call when the context is done. The
// error is the error of the context, which the import step reports as an error of the resolver.
func fetchProfileTarget(ctx context.Context, resolver Resolver) refops.Fetch {
	return func(uri string) ([]byte, string, error) {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		return resolver(ctx, uri)
	}
}

func decodeResolvedCatalog(tree jsontree.Value) *CatalogDocument {
	catalog, _ := decodeOscalDocument(tree).(*CatalogDocument)
	return catalog
}
