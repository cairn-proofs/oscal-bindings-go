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
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	refops "github.com/cairn-proofs/oscal-bindings-go/internal/reference"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

type resolveCase struct {
	ID               string                     `json:"id"`
	Operation        string                     `json:"operation"`
	Input            string                     `json:"input"`
	Reference        string                     `json:"reference"`
	ExpectedCategory string                     `json:"expected-category"`
	ExpectedElement  json.RawMessage            `json:"expected-element"`
	Resolver         map[string]resolveCaseFile `json:"resolver"`
}

type resolveCaseFile struct {
	Input        string `json:"input"`
	RetrievalURI string `json:"retrieval-uri"`
	Category     string `json:"category"`
}

func resolveCorpus(t *testing.T) (string, []resolveCase) {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	corpus, err := conformance.LoadCorpus(archive, dir)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(corpus.Dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index struct {
		Cases []resolveCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &index); err != nil {
		t.Fatal(err)
	}
	return corpus.Dir, index.Cases
}

func resolveCaseByID(t *testing.T, id string) (string, resolveCase) {
	t.Helper()
	dir, cases := resolveCorpus(t)
	for _, c := range cases {
		if c.ID == id {
			return dir, c
		}
	}
	t.Fatalf("the corpus has no case %s", id)
	return "", resolveCase{}
}

func resolveCaseInput(t *testing.T, dir string, c resolveCase) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(c.Input)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func resolveCorpusFile(t *testing.T, dir, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func resolveProfile(t *testing.T, href string) *ProfileDocument {
	t.Helper()
	doc, err := ParseString(minimalProfile)
	if err != nil {
		t.Fatal(err)
	}
	profile := doc.(*ProfileDocument)
	profile.Profile.Imports[0].(*ImportWithIncludeAll).Href = &href
	return profile
}

func resolveNoCategory(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("the error is nil")
	}
	for _, category := range []Category{
		ErrParse, ErrDocumentTypeMismatch, ErrNotFound, ErrAccess, ErrUnknownElementType,
		ErrLimitExceeded, ErrRead, ErrBuilder, ErrReference, ErrIntegrity, ErrResolution,
	} {
		if errors.Is(err, category) {
			t.Fatalf("error = %v, has category %v, want no category", err, category)
		}
	}
}

func TestResolveImportResolverResults(t *testing.T) {
	const uri = "https://example.org/c/catalog.json"
	t.Run("ROP-001.01 a category value as the error", func(t *testing.T) {
		profile := resolveProfile(t, uri)
		resolver := func(context.Context, string) ([]byte, string, error) {
			return nil, "", ErrNotFound
		}
		target, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
		if target != nil || !errors.Is(err, ErrNotFound) {
			t.Fatalf("target = %T, error = %v, want ErrNotFound", target, err)
		}
		if !strings.Contains(err.Error(), uri) {
			t.Fatalf("message = %q, want the URI", err)
		}
	})
	t.Run("ROP-001.02 a wrapped read error", func(t *testing.T) {
		profile := resolveProfile(t, uri)
		resolver := func(context.Context, string) ([]byte, string, error) {
			return nil, "", fmt.Errorf("denied: %w", ErrRead)
		}
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
		if !errors.Is(err, ErrRead) || !strings.Contains(err.Error(), "denied") {
			t.Fatalf("error = %v, want a read error that names denied", err)
		}
	})
	t.Run("ROP-001.03 an error with no category", func(t *testing.T) {
		profile := resolveProfile(t, uri)
		resolver := func(context.Context, string) ([]byte, string, error) {
			return nil, "", context.Canceled
		}
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
		if !errors.Is(err, ErrRead) {
			t.Fatalf("error = %v, want ErrRead", err)
		}
	})
	type contextKey struct{}
	t.Run("ROP-001.04 the context of the caller", func(t *testing.T) {
		profile := resolveProfile(t, uri)
		ctx := context.WithValue(context.Background(), contextKey{}, "value")
		called := false
		resolver := func(ctx context.Context, uri string) ([]byte, string, error) {
			called = true
			if ctx.Value(contextKey{}) != "value" {
				t.Errorf("the resolver context lost the caller's value")
			}
			return []byte(minimalCatalog), uri, nil
		}
		if _, _, err := ResolveImport(ctx, profile, "$['profile']['imports'][0]['href']", "", resolver); err != nil {
			t.Fatal(err)
		}
		if !called {
			t.Fatal("the resolver was not called")
		}
	})
}

func TestResolveImportLocation(t *testing.T) {
	profile := resolveProfile(t, "https://example.org/c/catalog.json")
	called := false
	resolver := func(context.Context, string) ([]byte, string, error) {
		called = true
		return []byte(minimalCatalog), "https://example.org/c/catalog.json", nil
	}
	t.Run("ROP-002.01 a query that is not a Normalized Path", func(t *testing.T) {
		called = false
		_, _, err := ResolveImport(context.Background(), profile, "$.profile.imports[0].href", "", resolver)
		if !errors.Is(err, ErrAccess) || called {
			t.Fatalf("error = %v, called = %v, want ErrAccess and no call", err, called)
		}
	})
	t.Run("ROP-002.02 a location with no node", func(t *testing.T) {
		called = false
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][1]['href']", "", resolver)
		if !errors.Is(err, ErrAccess) || called {
			t.Fatalf("error = %v, called = %v, want ErrAccess and no call", err, called)
		}
	})
}

func TestResolveImportScenarios(t *testing.T) {
	t.Run("ROP-003.01 a profile imports a catalog", func(t *testing.T) {
		const uri = "https://example.org/c/catalog.json"
		profile := resolveProfile(t, uri)
		resolver := func(context.Context, string) ([]byte, string, error) {
			return []byte(minimalCatalog), uri, nil
		}
		target, baseURI, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := target.(*CatalogDocument); !ok || baseURI != uri {
			t.Fatalf("target = %T, base URI = %q", target, baseURI)
		}
	})
	t.Run("ROP-003.02 the location of the import object", func(t *testing.T) {
		profile := resolveProfile(t, "https://example.org/c/catalog.json")
		called := false
		resolver := func(context.Context, string) ([]byte, string, error) {
			called = true
			return []byte(minimalCatalog), "", nil
		}
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]", "", resolver)
		if !errors.Is(err, ErrAccess) || called {
			t.Fatalf("error = %v, called = %v", err, called)
		}
	})
	t.Run("ROP-003.03 a base64 target with no base URI", func(t *testing.T) {
		profile := resolveProfile(t, "#r")
		profile.Profile.BackMatter = &BackMatter{Resources: []BackMatterResource{{
			Uuid:   "r",
			Base64: &BackMatterResourceBase64{Value: base64.StdEncoding.EncodeToString([]byte(minimalCatalog))},
		}}}
		target, baseURI, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']",
			"", func(context.Context, string) ([]byte, string, error) {
				t.Fatal("the resolver was called for a base64 target")
				return nil, "", nil
			})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := target.(*CatalogDocument); !ok || baseURI != "" {
			t.Fatalf("target = %T, base URI = %q", target, baseURI)
		}
	})
	t.Run("ROP-003.04 the check of the base URI comes first", func(t *testing.T) {
		profile := resolveProfile(t, "https://example.org/c/catalog.json")
		called := false
		resolver := func(context.Context, string) ([]byte, string, error) {
			called = true
			return nil, "", nil
		}
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['metadata']", "p/profile.json", resolver)
		if !errors.Is(err, ErrReference) || called {
			t.Fatalf("error = %v, called = %v", err, called)
		}
	})
}

func TestResolveDocumentLinkScenario(t *testing.T) {
	t.Run("ROP-004.01 a leveraged authorization links a system security plan", func(t *testing.T) {
		dir, c := resolveCaseByID(t, "resolve-document-link/absolute-href")
		doc, err := Parse(resolveCaseInput(t, dir, c))
		if err != nil {
			t.Fatal(err)
		}
		targetBytes := resolveCorpusFile(t, dir, c.Resolver["https://example.org/l/ssp.json"].Input)
		const uri = "https://example.org/l/ssp.json"
		resolver := func(context.Context, string) ([]byte, string, error) {
			return targetBytes, uri, nil
		}
		target, baseURI, err := ResolveDocumentLink(context.Background(), doc, c.Reference, "", resolver)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := target.(*SystemSecurityPlanDocument); !ok || baseURI != uri {
			t.Fatalf("target = %T, base URI = %q", target, baseURI)
		}
	})
}

func TestResolveLinkScenarios(t *testing.T) {
	t.Run("ROP-005.01 the result is a copy", func(t *testing.T) {
		dir, c := resolveCaseByID(t, "resolve-link/reference-link-to-resource")
		doc, err := Parse(resolveCaseInput(t, dir, c))
		if err != nil {
			t.Fatal(err)
		}
		resource, err := ResolveLink(doc, c.Reference)
		if err != nil {
			t.Fatal(err)
		}
		title := "Changed"
		resource.Title = &title
		catalog := doc.(*CatalogDocument)
		original := catalog.Catalog.BackMatter.Resources[0].Title
		if original == nil || *original != "Policy" {
			t.Fatalf("the title in doc = %v, want Policy", original)
		}
	})
	t.Run("ROP-005.02 an error gives the zero value", func(t *testing.T) {
		dir, c := resolveCaseByID(t, "resolve-link/ssp-link-to-component")
		doc, err := Parse(resolveCaseInput(t, dir, c))
		if err != nil {
			t.Fatal(err)
		}
		resource, err := ResolveLink(doc, c.Reference)
		if !errors.Is(err, ErrAccess) {
			t.Fatalf("error = %v, want ErrAccess", err)
		}
		if !reflect.DeepEqual(resource, BackMatterResource{}) {
			t.Fatalf("resource = %+v, want the zero value", resource)
		}
	})
}

func TestResolveMissingArguments(t *testing.T) {
	t.Run("ROP-006.01 a nil resolver", func(t *testing.T) {
		profile := resolveProfile(t, "https://example.org/c/catalog.json")
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "p/profile.json", nil)
		resolveNoCategory(t, err)
	})
	t.Run("ROP-006.02 a nil document", func(t *testing.T) {
		var profile *ProfileDocument
		_, err := ResolveLink(profile, "$['profile']['imports'][0]['href']")
		resolveNoCategory(t, err)
	})
}

func TestResolveInvalidHref(t *testing.T) {
	t.Run("ROP-007.01 an href with a space", func(t *testing.T) {
		profile := resolveProfile(t, "catalog file.json")
		called := false
		resolver := func(context.Context, string) ([]byte, string, error) {
			called = true
			return []byte(minimalCatalog), "", nil
		}
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']",
			"https://example.org/p/profile.json", resolver)
		if !errors.Is(err, ErrReference) || called {
			t.Fatalf("error = %v, called = %v", err, called)
		}
	})
}

func TestResolveHashAlgorithms(t *testing.T) {
	target := []byte(minimalCatalog)
	rlink := func(hashes ...Hash) BackMatterResourceRlink {
		return BackMatterResourceRlink{Href: "https://example.org/c/catalog.json", Hashes: hashes}
	}
	withResource := func(hashes ...Hash) *ProfileDocument {
		profile := resolveProfile(t, "#r")
		profile.Profile.BackMatter = &BackMatter{Resources: []BackMatterResource{{
			Uuid: "r", Rlinks: []BackMatterResourceRlink{rlink(hashes...)},
		}}}
		return profile
	}
	resolver := func(context.Context, string) ([]byte, string, error) {
		return target, "https://example.org/c/catalog.json", nil
	}
	t.Run("ROP-008.01 a SHA3-512 hash that differs", func(t *testing.T) {
		profile := withResource(Hash{Algorithm: HashAlgorithmSha3512, Value: strings.Repeat("0", 128)})
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
		if !errors.Is(err, ErrIntegrity) {
			t.Fatalf("error = %v, want ErrIntegrity", err)
		}
	})
	t.Run("ROP-008.02 an algorithm that the binding does not support", func(t *testing.T) {
		profile := withResource(Hash{Algorithm: HashAlgorithm("SHA-999"), Value: "00"})
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
		if !errors.Is(err, ErrIntegrity) {
			t.Fatalf("error = %v, want ErrIntegrity", err)
		}
		if !strings.Contains(err.Error(), "SHA-999") {
			t.Errorf("error = %q, want the algorithm", err)
		}
	})
	t.Run("ROP-008.03 one of two hashes differs", func(t *testing.T) {
		sha256sum := sha256.Sum256(target)
		profile := withResource(
			Hash{Algorithm: HashAlgorithmSha256, Value: hex.EncodeToString(sha256sum[:])},
			Hash{Algorithm: HashAlgorithmSha512, Value: strings.Repeat("0", hex.EncodedLen(sha512.Size))})
		_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
		if !errors.Is(err, ErrIntegrity) {
			t.Fatalf("error = %v, want ErrIntegrity", err)
		}
	})
}

func TestResolveDocumentLinkUnsupportedHashAlgorithm(t *testing.T) {
	dir, c := resolveCaseByID(t, "resolve-document-link/absolute-href")
	doc, err := Parse(resolveCaseInput(t, dir, c))
	if err != nil {
		t.Fatal(err)
	}
	ssp := doc.(*SystemSecurityPlanDocument)
	ssp.SystemSecurityPlan.BackMatter.Resources[0].Rlinks[0].Hashes = []Hash{{
		Algorithm: HashAlgorithm("SHA-999"),
		Value:     strings.Repeat("0", 64),
	}}
	target := resolveCorpusFile(t, dir, "documents/valid/system-security-plan.json")
	var requests []string
	resolver := func(_ context.Context, uri string) ([]byte, string, error) {
		requests = append(requests, uri)
		return target, uri, nil
	}
	const link = "$['system-security-plan']['system-implementation']['leveraged-authorizations'][0]['links'][1]"
	_, _, err = ResolveDocumentLink(context.Background(), ssp, link, "https://example.org/s/ssp.json", resolver)
	if !errors.Is(err, ErrIntegrity) {
		t.Fatalf("error = %v, want ErrIntegrity", err)
	}
	if !strings.Contains(err.Error(), "SHA-999") {
		t.Errorf("error = %q, want the algorithm", err)
	}
	wantRequests := []string{"https://example.org/s/leveraged.json"}
	if !slices.Equal(requests, wantRequests) {
		t.Fatalf("requests = %v, want %v", requests, wantRequests)
	}
}

func TestResolveHashAlgorithmList(t *testing.T) {
	want := []string{
		string(HashAlgorithmSha224), string(HashAlgorithmSha256), string(HashAlgorithmSha384),
		string(HashAlgorithmSha512), string(HashAlgorithmSha3224), string(HashAlgorithmSha3256),
		string(HashAlgorithmSha3384), string(HashAlgorithmSha3512),
	}
	if got := refops.HashAlgorithms(); !slices.Equal(got, want) {
		t.Fatalf("HashAlgorithms() = %v, want %v", got, want)
	}
}

func TestResolveAbsoluteWithoutBase(t *testing.T) {
	const wantURI = "https://example.org/c/catalog.json"
	t.Run("an absolute import href with a fragment and dot segments", func(t *testing.T) {
		profile := resolveProfile(t, "https://example.org/a/../c/catalog.json#part")
		var requests []string
		resolver := func(_ context.Context, uri string) ([]byte, string, error) {
			requests = append(requests, uri)
			return []byte(minimalCatalog), uri, nil
		}
		_, baseURI, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(requests, []string{wantURI}) || baseURI != wantURI {
			t.Fatalf("requests = %v, base URI = %q", requests, baseURI)
		}
	})
	t.Run("an absolute rlink href with a fragment and dot segments", func(t *testing.T) {
		profile := resolveProfile(t, "#r")
		profile.Profile.BackMatter = &BackMatter{Resources: []BackMatterResource{{
			Uuid: "r", Rlinks: []BackMatterResourceRlink{{Href: "https://example.org/a/../c/catalog.json#part"}},
		}}}
		var requests []string
		resolver := func(_ context.Context, uri string) ([]byte, string, error) {
			requests = append(requests, uri)
			return []byte(minimalCatalog), uri, nil
		}
		if _, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(requests, []string{wantURI}) {
			t.Fatalf("requests = %v", requests)
		}
	})
	t.Run("an absolute document-link href with a fragment and dot segments", func(t *testing.T) {
		dir, c := resolveCaseByID(t, "resolve-document-link/absolute-href")
		doc, err := Parse(resolveCaseInput(t, dir, c))
		if err != nil {
			t.Fatal(err)
		}
		ssp := doc.(*SystemSecurityPlanDocument)
		ssp.SystemSecurityPlan.SystemImplementation.LeveragedAuthorizations[0].Links[0].Href =
			"https://example.org/a/../l/ssp.json#part"
		targetBytes := resolveCorpusFile(t, dir, c.Resolver["https://example.org/l/ssp.json"].Input)
		const want = "https://example.org/l/ssp.json"
		var requests []string
		resolver := func(_ context.Context, uri string) ([]byte, string, error) {
			requests = append(requests, uri)
			return targetBytes, uri, nil
		}
		_, baseURI, err := ResolveDocumentLink(context.Background(), doc, c.Reference, "", resolver)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(requests, []string{want}) || baseURI != want {
			t.Fatalf("requests = %v, base URI = %q", requests, baseURI)
		}
	})
}

func TestResolveInvalidBaseBeforeSerialize(t *testing.T) {
	profile := resolveProfile(t, "https://example.org/c/catalog.json")
	profile.Profile.Metadata.Title = "\xff"
	called := false
	resolver := func(context.Context, string) ([]byte, string, error) {
		called = true
		return nil, "", nil
	}
	target, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "p/profile.json", resolver)
	if target != nil || !errors.Is(err, ErrReference) || called {
		t.Fatalf("target = %T, error = %v, called = %v", target, err, called)
	}
}

func TestResolveImportKeepsTheCauseOfTheResolver(t *testing.T) {
	profile := resolveProfile(t, "https://example.org/c/catalog.json")
	resolver := func(ctx context.Context, _ string) ([]byte, string, error) {
		return nil, "", context.Canceled
	}
	_, _, err := ResolveImport(context.Background(), profile, "$['profile']['imports'][0]['href']", "", resolver)
	if !errors.Is(err, ErrRead) || !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want ErrRead that wraps context.Canceled", err)
	}
}
