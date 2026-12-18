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

package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

type resolveResponse struct {
	data         []byte
	retrievalURI string
	err          error
}

// resolverFor builds the Resolve of a case from its resolver table and records the requests in requests [REF-001]. An
// entry with input gives the bytes of that file and the retrieval URI of the entry, or the key. An entry with category
// gives a not-found or read-error. A URI that is not in the table gives not-found.
func (c *Corpus) resolverFor(cs Case, requests *[]string) (Resolve, error) {
	responses := make(map[string]resolveResponse, len(cs.Resolver))
	for uri, entry := range cs.Resolver {
		response := resolveResponse{}
		switch {
		case entry.Category != "":
			switch entry.Category {
			case "not-found":
				response.err = oscalerr.NewNotFound(uri, nil)
			case "read-error":
				response.err = oscalerr.NewReadError(uri, nil)
			default:
				return nil, fmt.Errorf("case %s: resolver category %q is not not-found or read-error", cs.ID, entry.Category)
			}
		case entry.Input != "":
			data, err := os.ReadFile(filepath.Join(c.Dir, filepath.FromSlash(entry.Input)))
			if err != nil {
				return nil, fmt.Errorf("case %s: read resolver input %s: %w", cs.ID, entry.Input, err)
			}
			response.data = data
			response.retrievalURI = entry.RetrievalURI
			if response.retrievalURI == "" {
				response.retrievalURI = uri
			}
		default:
			return nil, fmt.Errorf("case %s: resolver entry for %q has no input or category", cs.ID, uri)
		}
		responses[uri] = response
	}
	return func(uri string) ([]byte, string, error) {
		*requests = append(*requests, uri)
		response, ok := responses[uri]
		if !ok {
			return nil, "", oscalerr.NewNotFound(uri, nil)
		}
		return response.data, response.retrievalURI, response.err
	}, nil
}

// resolveImport runs a resolve-import case.
func (c *Corpus) resolveImport(cs Case, a Adapter, in Input) error {
	return c.resolveDocument(cs, a, in, "resolve-import")
}

// resolveDocumentLink runs a resolve-document-link case.
func (c *Corpus) resolveDocumentLink(cs Case, a Adapter, in Input) error {
	return c.resolveDocument(cs, a, in, "resolve-document-link")
}

// resolveDocument runs the common checks of resolve-import and resolve-document-link: the category, or the canonical
// form of the target and its base URI, and the list of requests [design decision 12].
func (c *Corpus) resolveDocument(cs Case, a Adapter, in Input, operation string) error {
	var requests []string
	resolve, err := c.resolverFor(cs, &requests)
	if err != nil {
		return err
	}
	var out []byte
	var baseURI *string
	switch operation {
	case "resolve-import":
		out, baseURI, err = a.ResolveImport(in.Text, cs.Reference, cs.BaseURI, resolve)
	case "resolve-document-link":
		out, baseURI, err = a.ResolveDocumentLink(in.Text, cs.Reference, cs.BaseURI, resolve)
	default:
		return fmt.Errorf("unsupported operation %q", operation)
	}

	var resultErr error
	switch {
	case cs.ExpectedCategory != "":
		resultErr = c.expectError(cs, err)
	default:
		if resultErr = noError(err); resultErr == nil {
			var want []byte
			if want, resultErr = c.readExpected(cs); resultErr == nil {
				if resultErr = sameCanonical("target", out, want); resultErr == nil {
					resultErr = sameBaseURI(cs, baseURI)
				}
			}
		}
	}
	if resultErr != nil {
		return resultErr
	}
	if cs.ExpectedRequests != nil && !slices.Equal(requests, cs.ExpectedRequests) {
		return fmt.Errorf("requests = %v, want %v", requests, cs.ExpectedRequests)
	}
	return nil
}

// resolveProfile runs a resolve-profile case: the category, or the canonical form of the catalog, and the requests.
func (c *Corpus) resolveProfile(cs Case, a Adapter, in Input) error {
	var requests []string
	resolve, err := c.resolverFor(cs, &requests)
	if err != nil {
		return err
	}
	out, err := a.ResolveProfile(in.Text, cs.BaseURI, resolve, cs.Timestamp)
	var resultErr error
	if cs.ExpectedCategory != "" {
		resultErr = c.expectError(cs, err)
	} else if resultErr = noError(err); resultErr == nil {
		var body, want []byte
		if body, resultErr = catalogBody(out); resultErr == nil {
			if want, resultErr = c.readExpected(cs); resultErr == nil {
				resultErr = sameCanonical("catalog", body, want)
			}
		}
	}
	if resultErr != nil {
		return resultErr
	}
	if cs.ExpectedRequests != nil && !slices.Equal(requests, cs.ExpectedRequests) {
		return fmt.Errorf("requests = %v, want %v", requests, cs.ExpectedRequests)
	}
	return nil
}

// catalogBody returns the catalog member of the JSON document in data.
func catalogBody(data []byte) ([]byte, error) {
	var wrapper map[string]json.RawMessage
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, fmt.Errorf("the catalog is not JSON: %w", err)
	}
	body, ok := wrapper["catalog"]
	if !ok {
		return nil, errors.New("the result has no catalog member")
	}
	return body, nil
}

// sameBaseURI checks the base URI of a target. The case must have expected-base-uri; null means no base URI.
func sameBaseURI(cs Case, got *string) error {
	if !cs.HasExpectedBaseURI {
		return errors.New("the case has no expected-base-uri")
	}
	want := cs.ExpectedBaseURI
	switch {
	case got == nil && want == nil:
		return nil
	case got == nil:
		return fmt.Errorf("the base URI is empty, want %q", *want)
	case want == nil:
		return fmt.Errorf("the base URI is %q, want an empty base URI", *got)
	case *got != *want:
		return fmt.Errorf("the base URI is %q, want %q", *got, *want)
	}
	return nil
}

// resolveLink runs a resolve-link case.
func (c *Corpus) resolveLink(cs Case, a Adapter, in Input) error {
	out, err := a.ResolveLink(in.Text, cs.Reference)
	if cs.ExpectedCategory != "" {
		return c.expectError(cs, err)
	}
	if err := noError(err); err != nil {
		return err
	}
	if cs.ExpectedElement == nil {
		return errors.New("the case has no expected-element")
	}
	return sameCanonical("element", out, cs.ExpectedElement)
}

// checkRemoteConstraints runs a check-remote-constraints case. It checks the category or the constraint failures,
// and then the list of requests [design decision 9].
func (c *Corpus) checkRemoteConstraints(cs Case, a Adapter, in Input) error {
	var requests []string
	resolve, err := c.resolverFor(cs, &requests)
	if err != nil {
		return err
	}
	failures, err := a.CheckRemoteConstraints(in.Text, cs.BaseURI, resolve, cs.Strict)
	var resultErr error
	if cs.ExpectedCategory != "" {
		resultErr = c.expectError(cs, err)
	} else if resultErr = noError(err); resultErr == nil {
		resultErr = sameConstraints(cs.ExpectedConstraints, failures)
	}
	if resultErr != nil {
		return resultErr
	}
	if cs.ExpectedRequests != nil && !slices.Equal(requests, cs.ExpectedRequests) {
		return fmt.Errorf("requests = %v, want %v", requests, cs.ExpectedRequests)
	}
	return nil
}
