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

package yaml_test

import (
	"context"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
	"github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
)

// importLocation is the location of the href of the first import of a profile.
const importLocation = "$['profile']['imports'][0]['href']"

// profileWithImport returns a profile whose first import has the given href, and the lines of its back-matter.
func profileWithImport(t *testing.T, href, backMatter string) oscal.OscalDocument {
	t.Helper()
	in := `profile:
  uuid: 22222222-2222-4222-8222-222222222222
  metadata:
` + metadataYAML + `  imports:
    - href: "` + href + `"
      include-all: {}
` + backMatter
	doc, err := yaml.Parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// recordingResolver returns a resolver that gives data for each URI, and records the URIs that it receives.
func recordingResolver(data string, uris *[]string) oscal.Resolver {
	return func(_ context.Context, uri string) ([]byte, string, error) {
		*uris = append(*uris, uri)
		return []byte(data), uri, nil
	}
}

func TestResolveImportReadsAYAMLTarget(t *testing.T) { // ROP-012.01
	const href = "https://example.org/c/catalog.yaml"
	doc := profileWithImport(t, href, "")
	var uris []string
	got, base, err := oscal.ResolveImport(context.Background(), doc, importLocation,
		"https://example.org/p/profile.yaml", recordingResolver(catalogYAML, &uris))
	if err != nil {
		t.Fatal(err)
	}
	want, err := yaml.Parse([]byte(catalogYAML))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.(*oscal.CatalogDocument); !ok {
		t.Fatalf("ResolveImport gave %T, want *oscal.CatalogDocument", got)
	}
	requireEqualDocuments(t, got, want)
	if base != href || !slices.Equal(uris, []string{href}) {
		t.Errorf("base URI %q and calls %v, want %q once", base, uris, href)
	}
}

func TestResolveImportCallsTheYAMLRlinkBeforeTheBase64Object(t *testing.T) { // ROP-012.02
	const href = "https://example.org/c/catalog.yaml"
	doc := profileWithImport(t, "#11111111-1111-4111-8111-111111111111", `  back-matter:
    resources:
      - uuid: 11111111-1111-4111-8111-111111111111
        rlinks:
          - href: `+href+`
            media-type: application/yaml
        base64:
          value: e30=
`)
	var uris []string
	got, _, err := oscal.ResolveImport(context.Background(), doc, importLocation,
		"https://example.org/p/profile.yaml", recordingResolver(catalogYAML, &uris))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.(*oscal.CatalogDocument); !ok {
		t.Errorf("ResolveImport gave %T, want *oscal.CatalogDocument", got)
	}
	if !slices.Equal(uris, []string{href}) {
		t.Errorf("resolver calls %v, want the href of the YAML rlink", uris)
	}
}

func TestResolveImportRejectsABadYAMLTarget(t *testing.T) { // ROP-012.03
	doc := profileWithImport(t, "https://example.org/c/catalog.yaml", "")
	var uris []string
	got, _, err := oscal.ResolveImport(context.Background(), doc, importLocation,
		"https://example.org/p/profile.yaml", recordingResolver(catalogYAML+"---\n"+catalogYAML, &uris))
	if got != nil || !errors.Is(err, oscal.ErrParse) {
		t.Fatalf("ResolveImport = %v, %v, want no document and ErrParse", got, err)
	}
	if oe := asOscalError(t, err); len(oe.Entries) != 0 {
		t.Errorf("error has %d entries, want none", len(oe.Entries))
	}
}

func TestAliasLimitAppliesToAYAMLTarget(t *testing.T) {
	doc := profileWithImport(t, "https://example.org/c/catalog.yaml", "")
	var b strings.Builder
	b.WriteString("l0: &l0 [a]\n")
	for level := 1; level <= 7; level++ {
		prev := "*l" + string(rune('0'+level-1))
		b.WriteString("l" + string(rune('0'+level)) + ": &l" + string(rune('0'+level)) + " [" +
			strings.Repeat(prev+", ", 9) + prev + "]\n")
	}
	var uris []string
	got, _, err := oscal.ResolveImport(context.Background(), doc, importLocation,
		"https://example.org/p/profile.yaml", recordingResolver(catalogYAML+b.String(), &uris))
	if got != nil || !errors.Is(err, oscal.ErrParse) {
		t.Fatalf("ResolveImport = %v, %v, want no document and ErrParse", got, err)
	}
	if oe := asOscalError(t, err); oe.Limit != "yaml-alias-nodes" {
		t.Errorf("limit %q, want yaml-alias-nodes", oe.Limit)
	}
}

func TestResolveDocumentLinkReadsAYAMLTarget(t *testing.T) {
	local, err := oscal.Parse(corpusFile(t, "documents/resolution/ssp-leveraged-links.json"))
	if err != nil {
		t.Fatal(err)
	}
	localYAML, err := yaml.Serialize(local)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := yaml.Parse(localYAML)
	if err != nil {
		t.Fatal(err)
	}
	const location = "$['system-security-plan']['system-implementation']['leveraged-authorizations'][0]['links'][0]"
	const targetURI = "https://example.org/l/ssp.json"
	targetYAML := corpusFile(t, "documents/valid/system-security-plan.yaml")

	t.Run("a YAML target", func(t *testing.T) {
		want, err := yaml.Parse(targetYAML)
		if err != nil {
			t.Fatal(err)
		}
		var uris []string
		got, base, err := oscal.ResolveDocumentLink(context.Background(), doc, location, "", recordingResolver(string(targetYAML), &uris))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := got.(*oscal.SystemSecurityPlanDocument); !ok {
			t.Fatalf("ResolveDocumentLink gave %T, want *oscal.SystemSecurityPlanDocument", got)
		}
		requireEqualDocuments(t, got, want)
		if base != targetURI || !slices.Equal(uris, []string{targetURI}) {
			t.Errorf("base URI %q and calls %v, want %q once", base, uris, targetURI)
		}
	})

	t.Run("a fault of the YAML reader", func(t *testing.T) {
		var uris []string
		got, _, err := oscal.ResolveDocumentLink(context.Background(), doc, location, "",
			recordingResolver("a: 1\n---\nb: 2\n", &uris))
		if got != nil || !errors.Is(err, oscal.ErrParse) {
			t.Fatalf("ResolveDocumentLink = %v, %v, want no document and ErrParse", got, err)
		}
	})
}

func TestResolveProfileReadsAYAMLTarget(t *testing.T) {
	const targetURI = "https://example.org/c/catalog.yaml"
	doc := profileWithImport(t, targetURI, "")
	target, err := yaml.Parse([]byte(catalogYAML))
	if err != nil {
		t.Fatal(err)
	}
	targetJSON, err := oscal.Serialize(target)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("a YAML target", func(t *testing.T) {
		var jsonURIs []string
		want, err := oscal.ResolveProfile(context.Background(), doc, "https://example.org/p/profile.yaml",
			recordingResolver(string(targetJSON), &jsonURIs), "2026-01-02T00:00:00Z")
		if err != nil {
			t.Fatal(err)
		}
		var uris []string
		got, err := oscal.ResolveProfile(context.Background(), doc, "https://example.org/p/profile.yaml",
			recordingResolver(catalogYAML, &uris), "2026-01-02T00:00:00Z")
		if err != nil {
			t.Fatal(err)
		}
		requireEqualDocuments(t, got, want)
		if !slices.Equal(uris, []string{targetURI}) {
			t.Errorf("resolver calls %v, want %q once", uris, targetURI)
		}
	})

	t.Run("a fault of the YAML reader", func(t *testing.T) {
		var uris []string
		catalog, err := oscal.ResolveProfile(context.Background(), doc, "https://example.org/p/profile.yaml",
			recordingResolver(catalogYAML+"---\n"+catalogYAML, &uris), "2026-01-02T00:00:00Z")
		if catalog != nil || !errors.Is(err, oscal.ErrParse) {
			t.Fatalf("ResolveProfile = %v, %v, want no catalog and ErrParse", catalog, err)
		}
	})
}

func TestCheckRemoteConstraintsReadsAYAMLTarget(t *testing.T) {
	local, err := oscal.Parse(corpusFile(t, "documents/resolution/ssp-remote-satisfied.json"))
	if err != nil {
		t.Fatal(err)
	}
	target, err := oscal.Parse(corpusFile(t, "documents/resolution/ssp-leveraged-remote-key.json"))
	if err != nil {
		t.Fatal(err)
	}
	targetYAML, err := yaml.Serialize(target)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("a YAML target", func(t *testing.T) {
		var uris []string
		failures, err := oscal.CheckRemoteConstraints(context.Background(), local, "",
			recordingResolver(string(targetYAML), &uris), false)
		if err != nil {
			t.Fatal(err)
		}
		if len(failures) != 0 {
			t.Errorf("failures = %v, want none", failures)
		}
		if !slices.Contains(uris, "https://example.org/l/ssp.json") {
			t.Errorf("resolver calls %v, want the leveraged SSP", uris)
		}
	})

	t.Run("a strict call reports a fault of the YAML reader", func(t *testing.T) {
		var uris []string
		failures, err := oscal.CheckRemoteConstraints(context.Background(), local, "",
			recordingResolver("a: 1\n---\nb: 2\n", &uris), true)
		if failures != nil || !errors.Is(err, oscal.ErrParse) {
			t.Fatalf("CheckRemoteConstraints = %v, %v, want no failure and ErrParse", failures, err)
		}
	})
}

func TestResolveImportReadsAYAMLBase64Target(t *testing.T) {
	const resourceUUID = "11111111-1111-4111-8111-111111111111"
	resolve := func(t *testing.T, target string) (oscal.OscalDocument, []string, error) {
		t.Helper()
		doc := profileWithImport(t, "#"+resourceUUID, `  back-matter:
    resources:
      - uuid: `+resourceUUID+`
        base64:
          media-type: application/yaml
          value: `+base64.StdEncoding.EncodeToString([]byte(target))+`
`)
		var uris []string
		got, _, err := oscal.ResolveImport(context.Background(), doc, importLocation,
			"https://example.org/p/profile.yaml", recordingResolver("", &uris))
		return got, uris, err
	}

	t.Run("a YAML base64 target", func(t *testing.T) {
		got, uris, err := resolve(t, catalogYAML)
		if err != nil {
			t.Fatal(err)
		}
		want, err := yaml.Parse([]byte(catalogYAML))
		if err != nil {
			t.Fatal(err)
		}
		requireEqualDocuments(t, got, want)
		if len(uris) != 0 {
			t.Errorf("resolver calls %v, want none for an embedded target", uris)
		}
	})

	t.Run("a fault of the YAML reader", func(t *testing.T) {
		got, uris, err := resolve(t, catalogYAML+"---\n"+catalogYAML)
		if got != nil || !errors.Is(err, oscal.ErrParse) {
			t.Fatalf("ResolveImport = %v, %v, want no document and ErrParse", got, err)
		}
		if len(uris) != 0 {
			t.Errorf("resolver calls %v, want none for an embedded target", uris)
		}
	})
}
