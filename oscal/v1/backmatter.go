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
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/uuid"
)

// HashOption changes the input of [NewHash]. Make an option with [WithAlgorithm]. A nil option has no effect. A later
// option of one kind replaces an earlier option of that kind.
type HashOption func(*hashInput)

type hashInput struct {
	algorithm *HashAlgorithm
}

// RlinkOption changes the input of [NewRlink]. Make an option with [WithMediaType] or [WithHashes]. A nil option has
// no effect. A later option of one kind replaces an earlier option of that kind.
type RlinkOption func(*rlinkInput)

type rlinkInput struct {
	mediaType *string
	hashes    []Hash
	hashesSet bool
}

// ResourceOption changes the input of [NewResource]. Make an option with [WithTitle], [WithDescription],
// [WithRlinks], [WithIdentifier], [WithKey] or [WithDocumentIDs]. A nil option has no effect. A later option of one
// kind replaces an earlier option of that kind.
type ResourceOption func(*resourceInput)

type resourceInput struct {
	title         *string
	description   *string
	rlinks        []BackMatterResourceRlink
	rlinksSet     bool
	identifier    *string
	key           *string
	documentIDs   []DocumentId
	documentIDSet bool
}

// WithAlgorithm returns a [HashOption] that sets the algorithm of a hash [BMB-001]. The default is
// [HashAlgorithmSha256]. Each algorithm that the schema accepts is valid, also one that is not a constant of
// [HashAlgorithm]. A constant needs no cast, for example WithAlgorithm(HashAlgorithmSha512) or
// WithAlgorithm("SHA-512"). A string variable needs a conversion: WithAlgorithm(HashAlgorithm(s)).
func WithAlgorithm(algorithm HashAlgorithm) HashOption {
	return func(in *hashInput) { in.algorithm = &algorithm }
}

// WithMediaType returns a [RlinkOption] that sets the media type of an rlink [BMB-002].
func WithMediaType(mediaType string) RlinkOption {
	return func(in *rlinkInput) { in.mediaType = &mediaType }
}

// WithHashes returns a [RlinkOption] that sets the hashes of an rlink [BMB-002]. The list must have at least one
// item. An empty list gives an error in the category [ErrBuilder].
func WithHashes(hashes ...Hash) RlinkOption {
	return func(in *rlinkInput) {
		in.hashes = slices.Clone(hashes)
		in.hashesSet = true
	}
}

// WithTitle returns a [ResourceOption] that sets the title of a resource [BMB-003].
func WithTitle(title string) ResourceOption {
	return func(in *resourceInput) { in.title = &title }
}

// WithDescription returns a [ResourceOption] that sets the description of a resource [BMB-003].
func WithDescription(description string) ResourceOption {
	return func(in *resourceInput) { in.description = &description }
}

// WithRlinks returns a [ResourceOption] that sets the rlinks of a resource [BMB-003]. The list must have at least one
// item. An empty list gives an error in the category [ErrBuilder].
func WithRlinks(rlinks ...BackMatterResourceRlink) ResourceOption {
	return func(in *resourceInput) {
		in.rlinks = slices.Clone(rlinks)
		in.rlinksSet = true
	}
}

// WithIdentifier returns a [ResourceOption] that sets the identifier of a resource [BMB-003]. The identifier keeps its
// case. It must conform to the UUID datatype of the schema. Do not give it with [WithKey].
func WithIdentifier(identifier string) ResourceOption {
	return func(in *resourceInput) { in.identifier = &identifier }
}

// WithKey returns a [ResourceOption] that sets the key of a resource [BMB-004]. The builder derives the identifier as
// a UUID version 5 of the namespace 3942257f-e1cf-5e06-9c6f-eeb97ecabe77 and the UTF-8 bytes of the key. The key is
// used as the caller gives it, with no change to its case, its white space or its Unicode form. It must not be empty,
// must be valid UTF-8, and must not occur with [WithIdentifier]. Each of these faults gives an error in the category
// [ErrBuilder].
func WithKey(key string) ResourceOption {
	return func(in *resourceInput) { in.key = &key }
}

// WithDocumentIDs returns a [ResourceOption] that sets the document identifiers of a resource [BMB-003]. The list must
// have at least one item. An empty list gives an error in the category [ErrBuilder].
func WithDocumentIDs(documentIDs ...DocumentId) ResourceOption {
	return func(in *resourceInput) {
		in.documentIDs = slices.Clone(documentIDs)
		in.documentIDSet = true
	}
}

// NewHash builds a hash from the digest value and the options [BMB-001]. The default algorithm is [HashAlgorithmSha256].
//
// Invalid input gives an *[Error] in the category [ErrBuilder] with no entry and no limit property. The limit
// constraint-work gives an *[Error] in the category [ErrLimitExceeded] with that limit property. An unexpected failure
// of the shared element check is returned as it is, the same error that [ValidateElement] returns.
func NewHash(value string, opts ...HashOption) (Hash, error) {
	var in hashInput
	for _, opt := range opts {
		if opt != nil {
			opt(&in)
		}
	}
	algorithm := HashAlgorithmSha256
	if in.algorithm != nil {
		algorithm = *in.algorithm
	}
	hash := Hash{Algorithm: algorithm, Value: value}
	data, err := renderBuilderElement("hash", func(e *encoder) { encodeHash(e, &hash) })
	if err != nil {
		return Hash{}, err
	}
	return buildElement(data, "hash", decodeHash)
}

// NewRlink builds an rlink for the target reference href and the options [BMB-002]. An option that the caller does not
// give leaves its field nil.
//
// Invalid input gives an *[Error] in the category [ErrBuilder] with no entry and no limit property. The limit
// constraint-work gives an *[Error] in the category [ErrLimitExceeded] with that limit property. An unexpected failure
// of the shared element check is returned as it is, the same error that [ValidateElement] returns.
func NewRlink(href string, opts ...RlinkOption) (BackMatterResourceRlink, error) {
	var in rlinkInput
	for _, opt := range opts {
		if opt != nil {
			opt(&in)
		}
	}
	if in.hashesSet && len(in.hashes) == 0 {
		return BackMatterResourceRlink{}, oscalerr.NewBuilderError("the list hashes has no item")
	}
	rlink := BackMatterResourceRlink{Href: href, MediaType: in.mediaType, Hashes: in.hashes}
	data, err := renderBuilderElement("back-matter-resource-rlink", func(e *encoder) {
		encodeBackMatterResourceRlink(e, &rlink)
	})
	if err != nil {
		return BackMatterResourceRlink{}, err
	}
	return buildElement(data, "back-matter-resource-rlink", decodeBackMatterResourceRlink)
}

// NewResource builds a resource from the options [BMB-003]. An option that the caller does not give leaves its field
// nil. With no identifier and no key, the identifier is a random UUID version 4. [WithKey] gives a UUID version 5
// instead [BMB-004].
//
// Invalid input gives an *[Error] in the category [ErrBuilder] with no entry and no limit property. The limit
// constraint-work gives an *[Error] in the category [ErrLimitExceeded] with that limit property. An unexpected failure
// of the shared element check is returned as it is, the same error that [ValidateElement] returns.
func NewResource(opts ...ResourceOption) (BackMatterResource, error) {
	var in resourceInput
	for _, opt := range opts {
		if opt != nil {
			opt(&in)
		}
	}
	if in.rlinksSet && len(in.rlinks) == 0 {
		return BackMatterResource{}, oscalerr.NewBuilderError("the list rlinks has no item")
	}
	if in.documentIDSet && len(in.documentIDs) == 0 {
		return BackMatterResource{}, oscalerr.NewBuilderError("the list document-ids has no item")
	}
	for i := range in.rlinks {
		if in.rlinks[i].Hashes != nil && len(in.rlinks[i].Hashes) == 0 {
			return BackMatterResource{}, oscalerr.NewBuilderError(fmt.Sprintf("the list hashes of rlink %d has no item", i))
		}
	}
	if in.key != nil && in.identifier != nil {
		return BackMatterResource{}, oscalerr.NewBuilderError("a resource takes a key or an identifier, not both")
	}

	var identifier string
	switch {
	case in.key != nil:
		if *in.key == "" {
			return BackMatterResource{}, oscalerr.NewBuilderError("the key is empty")
		}
		if !utf8.ValidString(*in.key) {
			return BackMatterResource{}, oscalerr.NewBuilderError("the key is not valid UTF-8")
		}
		identifier = uuid.V5(uuid.ResourceKeyNamespace, []byte(*in.key)).String()
	case in.identifier != nil:
		identifier = *in.identifier
	default:
		identifier = uuid.V4().String()
	}
	resource := BackMatterResource{
		Uuid:        identifier,
		Title:       in.title,
		Description: in.description,
		Rlinks:      in.rlinks,
		DocumentIds: in.documentIDs,
	}
	data, err := renderBuilderElement("back-matter-resource", func(e *encoder) {
		encodeBackMatterResource(e, &resource)
	})
	if err != nil {
		return BackMatterResource{}, err
	}
	return buildElement(data, "back-matter-resource", decodeBackMatterResource)
}

// renderBuilderElement writes the element in the compact form. An encoder fault is bad input, because the encoder
// checks each string for valid UTF-8.
func renderBuilderElement(elementType string, write func(*encoder)) ([]byte, error) {
	data, err := render(false, write)
	if err != nil {
		return nil, oscalerr.NewBuilderError(fmt.Sprintf("the %s cannot be written: %v", elementType, err))
	}
	return data, nil
}

// buildElement runs the shared element check and decodes the tree that it accepted. An error of the check passes on
// unchanged, as it does for [ValidateElement]: a limit error, or an unexpected failure, which is a defect because the
// builder makes the element type and the encoder makes valid JSON. An invalid result gives a builder error with the
// first failure.
func buildElement[T any](data []byte, elementType string, decode func(jsontree.Value) T) (T, error) {
	tree, result, err := validateElement(elementType, data)
	if err != nil {
		var zero T
		return zero, err
	}
	if !result.Valid {
		var zero T
		return zero, oscalerr.NewBuilderError(invalidBuilderResult(elementType, result))
	}
	return decode(tree), nil
}

// invalidBuilderResult gives the message of a builder error for an invalid element. The limit constraint-failures
// stops the list, so its count is a lower bound.
func invalidBuilderResult(elementType string, result ElementResult) string {
	count := fmt.Sprintf("%d failures", len(result.Failures))
	if result.Incomplete {
		count += " or more"
	}
	first := result.Failures[0]
	return fmt.Sprintf("the %s is not valid: %s, first at %s: %s", elementType, count, first.Location, first.Message)
}
