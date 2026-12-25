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
	"errors"

	"github.com/cairn-proofs/oscal-bindings-go/internal/constraint"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	refops "github.com/cairn-proofs/oscal-bindings-go/internal/reference"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

// CheckRemoteConstraints checks the constraints that read another document [CNS-028]. The document doc is the local
// document. The operation resolves each document link that the remote entries of the constraint manifest select in
// doc, adds the keys of the target nodes to the index of each entry, and returns the failures of the index-has-key
// entries of those indexes [CNS-015].
//
// An empty baseURI means no base URI. The resolver reads each target. The operation uses the steps of
// [ResolveDocumentLink] for each link, including the base URI check [REF-002], the read through resolver, and the
// parse of the target. Thus a target must meet the schema and the constraint manifest. The URI schemes come from
// resolver. This package offers no resolver.
//
// When strict is false, a link that does not resolve leaves its index incomplete. That index gives no failure. When
// strict is true, the operation returns the error of the first link that does not resolve, in the order of locations
// [CNS-030]. It does not resolve a later link. The operation does not read a document link of a target [CNS-029].
//
// The operation checks doc against the schema first. A document that does not conform gives the parse error of that
// check with its failure entries, and the operation does not call resolver [ROP-010]. As for [Parse], the error carries
// the version property when the oscal-version of doc is not the active release [PRS-027]. A nil document or resolver gives
// an error with no category. An error of [Serialize] is unchanged.
//
// The categories are [ErrReference] for a base URI or href that the operation cannot follow, [ErrNotFound] or
// [ErrRead] from the resolver, [ErrRead] for a retrieval URI that is not an absolute URI, [ErrIntegrity] when a hash of
// an rlink differs or has an algorithm that the binding does not support, [ErrParse] when a target is not JSON or fails the parse path, [ErrDocumentTypeMismatch] when a
// target has another document type, and [ErrAccess] when a selected location is not a document link. A strict call
// reports the category of the first unresolved link. A non-strict call reports no error for such a link.
//
// A target whose first byte is not `{` is YAML [REF-009]. The operation reads a YAML target, and uses an rlink or a
// base64 object with a YAML media type as a candidate [REF-006], only when the program imports the package
// oscal/v1/yaml [ROP-012]. Without that import, a target that is not JSON gives [ErrParse] for that link. With the
// import, the limits yaml-alias-nodes and yaml-alias-bytes apply to a YAML target, as docs/limits.md states.
//
// When ctx is done before or during a call of resolver, the operation stops with [ErrRead] that wraps the error of ctx,
// also when strict is false [ROP-011]. Work over the limit constraint-work gives [ErrLimitExceeded] with that limit and
// no failure. The operation has no failure limit. The result is in the order of the locations [CEV-004].
//
// Each call writes doc, reads the JSON again, and checks it against the schema. For each document link it scans the
// document-link table and parses the target. It keeps nothing between calls. The operation is safe for use from
// several goroutines when resolver is safe.
//
// No failure that the operation returns carries a departure: the Departure of each failure is the empty string
// [ROP-013]. A parse error that the operation returns carries its departures as each parse error does.
func CheckRemoteConstraints(ctx context.Context, doc OscalDocument, baseURI string, resolver Resolver,
	strict bool) ([]Failure, error) {
	if err := checkResolveArguments(doc, resolver, "CheckRemoteConstraints"); err != nil {
		return nil, err
	}
	if err := resolveBaseURI(baseURI); err != nil {
		return nil, err
	}
	tree, err := resolveDocumentTree(doc)
	if err != nil {
		return nil, err
	}
	// The constraint evaluation needs a tree that conforms to the schema [CEV-002]. The caller can build a value that
	// does not, so this operation owns the schema check [ROP-010].
	if err := schemacheck.Check(tree); err != nil {
		return nil, withVersion(err, tree)
	}
	resolve := func(location jsontree.Path) (jsontree.Value, bool, error) {
		if err := ctx.Err(); err != nil {
			return nil, true, oscalerr.NewReadError(location.String(), err)
		}
		target, err := refops.DocumentLink(tree, location.String(), baseURI, fetchWith(ctx, resolver), checkDocument)
		// A resolver can cancel ctx and then return data or its own error. Neither gives a result, and the non-strict
		// mode must not turn that stop into an empty result [ROP-011].
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, true, oscalerr.NewReadError(location.String(), ctxErr)
		}
		if err != nil {
			return nil, false, err
		}
		return target.Tree, false, nil
	}
	res, err := constraint.CheckRemote(constraintEvaluator, tree, resolve, strict)
	if errors.Is(err, constraint.ErrWorkLimit) {
		return nil, oscalerr.NewLimitExceeded(constraint.WorkLimitName)
	}
	if err != nil {
		return nil, err
	}
	return resultEntriesOf(res.Failures), nil
}
