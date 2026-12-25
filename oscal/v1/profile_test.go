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
	"fmt"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

const (
	profileTestURI       = "https://example.org/c/catalog.json"
	profileTestTimestamp = "2026-01-02T00:00:00Z"
	profileTestCatalog   = `{"catalog":{"uuid":"11111111-1111-4111-8111-111111111111","metadata":{` +
		`"title":"C","last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"1.2.3"},` +
		`"controls":[{"id":"ac-1","title":"AC-1"}]}}`
	profileTestProfileB = `{"profile":{"uuid":"33333333-3333-4333-8333-333333333333","metadata":{` +
		`"title":"B","last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"1.2.3"},` +
		`"imports":[{"href":"c.json","include-all":{}}]}}`
)

func profileTestResolver(uri string, data []byte) Resolver {
	return func(context.Context, string) ([]byte, string, error) {
		return data, uri, nil
	}
}

func TestResolveProfileImportsCatalog(t *testing.T) { // PRO-001.01
	doc := resolveProfile(t, profileTestURI)
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		profileTestResolver(profileTestURI, []byte(profileTestCatalog)), profileTestTimestamp)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Catalog.Controls) != 1 || catalog.Catalog.Controls[0].Id != "ac-1" {
		t.Fatalf("controls = %+v, want ac-1", catalog.Catalog.Controls)
	}
}

func TestResolveProfileUnsupportedHashAlgorithm(t *testing.T) {
	doc := resolveProfile(t, "#00000000-0000-4000-8000-0000000000aa")
	doc.Profile.BackMatter = &BackMatter{Resources: []BackMatterResource{{
		Uuid: "00000000-0000-4000-8000-0000000000aa",
		Rlinks: []BackMatterResourceRlink{{
			Href: profileTestURI,
			Hashes: []Hash{{
				Algorithm: HashAlgorithm("SHA-999"),
				Value:     strings.Repeat("0", 64),
			}},
		}},
	}}}
	calls := 0
	resolver := func(context.Context, string) ([]byte, string, error) {
		calls++
		return []byte(profileTestCatalog), profileTestURI, nil
	}
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		resolver, profileTestTimestamp)
	if catalog != nil {
		t.Fatalf("catalog = %v, want nil", catalog)
	}
	if !errors.Is(err, ErrIntegrity) {
		t.Fatalf("error = %v, want ErrIntegrity", err)
	}
	if !strings.Contains(err.Error(), "SHA-999") {
		t.Errorf("error = %q, want the algorithm", err)
	}
	if calls != 1 {
		t.Errorf("resolver calls = %d, want 1", calls)
	}
}

func TestResolveProfileResultIsCopy(t *testing.T) { // PRO-001.02
	doc := resolveProfile(t, profileTestURI)
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		profileTestResolver(profileTestURI, []byte(profileTestCatalog)), profileTestTimestamp)
	if err != nil {
		t.Fatal(err)
	}
	catalog.Catalog.Metadata.Title = "changed"
	if doc.Profile.Metadata.Title != "T" {
		t.Fatalf("the profile title changed to %q", doc.Profile.Metadata.Title)
	}
}

func TestResolveProfileWrappedReadError(t *testing.T) { // PRO-001.03
	doc := resolveProfile(t, profileTestURI)
	resolver := func(context.Context, string) ([]byte, string, error) {
		return nil, "", fmt.Errorf("denied: %w", ErrRead)
	}
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json", resolver, profileTestTimestamp)
	if catalog != nil || !errors.Is(err, ErrRead) || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("catalog = %v, error = %v, want a read error that names denied", catalog, err)
	}
}

func TestResolveProfilePassesContext(t *testing.T) { // PRO-001.04
	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "value")
	doc := resolveProfile(t, "b.json")
	calls := 0
	resolver := func(got context.Context, uri string) ([]byte, string, error) {
		if got.Value(contextKey{}) != "value" {
			t.Errorf("resolver context lacks the caller's value")
		}
		calls++
		switch uri {
		case "https://example.org/a/b.json":
			return []byte(profileTestProfileB), uri, nil
		case "https://example.org/a/c.json":
			return []byte(profileTestCatalog), uri, nil
		default:
			return nil, "", fmt.Errorf("unexpected URI %s", uri)
		}
	}
	catalog, err := ResolveProfile(ctx, doc, "https://example.org/a/profile.json", resolver, profileTestTimestamp)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(catalog.Catalog.Controls) != 1 {
		t.Fatalf("calls = %d, controls = %d, want 2 and 1", calls, len(catalog.Catalog.Controls))
	}
}

func TestResolveProfileNilResolver(t *testing.T) { // PRO-002.01
	doc := resolveProfile(t, profileTestURI)
	catalog, err := ResolveProfile(context.Background(), doc, "p/profile.json", nil, profileTestTimestamp)
	if catalog != nil {
		t.Fatal("the catalog is not nil")
	}
	resolveNoCategory(t, err)
}

func TestResolveProfileNilDocument(t *testing.T) { // PRO-002.02
	var doc *ProfileDocument
	resolver := profileTestResolver(profileTestURI, []byte(profileTestCatalog))
	catalog, err := ResolveProfile(context.Background(), doc, "", resolver, profileTestTimestamp)
	if catalog != nil {
		t.Fatal("the catalog is not nil")
	}
	resolveNoCategory(t, err)
}

func TestResolveProfileTimestampWithoutTimezone(t *testing.T) { // PRO-003.01
	doc := resolveProfile(t, profileTestURI)
	calls := 0
	resolver := func(context.Context, string) ([]byte, string, error) {
		calls++
		return []byte(profileTestCatalog), profileTestURI, nil
	}
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json", resolver,
		"2026-01-02T00:00:00")
	if catalog != nil || !errors.Is(err, ErrResolution) || calls != 0 {
		t.Fatalf("catalog = %v, error = %v, resolver calls = %d", catalog, err, calls)
	}
}

func TestResolveProfileTimestampText(t *testing.T) { // PRO-003.02
	doc := resolveProfile(t, profileTestURI)
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		profileTestResolver(profileTestURI, []byte(profileTestCatalog)), "2026-01-02T00:00:00.500+00:00")
	if err != nil {
		t.Fatal(err)
	}
	if got := catalog.Catalog.Metadata.LastModified; got != "2026-01-02T00:00:00.500+00:00" {
		t.Fatalf("last-modified = %q", got)
	}
}

func TestResolveProfileBaseURICheckComesFirst(t *testing.T) { // PRO-003.03
	doc := resolveProfile(t, profileTestURI)
	calls := 0
	resolver := func(context.Context, string) ([]byte, string, error) {
		calls++
		return nil, "", nil
	}
	catalog, err := ResolveProfile(context.Background(), doc, "p/profile.json", resolver, "2026-01-02")
	if catalog != nil || !errors.Is(err, ErrReference) || calls != 0 {
		t.Fatalf("catalog = %v, error = %v, resolver calls = %d", catalog, err, calls)
	}
}

func TestResolveProfileImportNotJSON(t *testing.T) { // PRO-004.01
	doc := resolveProfile(t, profileTestURI)
	resolver := profileTestResolver(profileTestURI, []byte("["))
	_, _, importErr := ResolveImport(context.Background(), doc,
		"$['profile']['imports'][0]['href']", "https://example.org/p/profile.json", resolver)
	catalog, profileErr := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		resolver, profileTestTimestamp)
	if catalog != nil || !errors.Is(profileErr, ErrParse) {
		t.Fatalf("catalog = %v, error = %v, want ErrParse", catalog, profileErr)
	}
	if importErr == nil || profileErr.Error() != importErr.Error() {
		t.Fatalf("ResolveProfile error = %q, ResolveImport error = %q", profileErr, importErr)
	}
}

func TestResolveProfileCancelledImportedProfile(t *testing.T) { // PRO-004.02
	doc := resolveProfile(t, "b.json")
	resolver := func(_ context.Context, uri string) ([]byte, string, error) {
		switch uri {
		case "https://example.org/a/b.json":
			return []byte(profileTestProfileB), uri, nil
		case "https://example.org/a/c.json":
			return nil, "", context.Canceled
		default:
			return nil, "", fmt.Errorf("unexpected URI %s", uri)
		}
	}
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/a/profile.json", resolver, profileTestTimestamp)
	if catalog != nil || !errors.Is(err, ErrRead) || !errors.Is(err, context.Canceled) {
		t.Fatalf("catalog = %v, error = %v, want ErrRead that wraps context.Canceled", catalog, err)
	}
}

func TestResolveProfileTargetThatFailsOnlyTheManifest(t *testing.T) { // PRO-004.03
	// profileTestCatalog passes the schema and fails the constraint manifest, so ResolveImport gives ErrParse for it.
	doc := resolveProfile(t, profileTestURI)
	resolver := profileTestResolver(profileTestURI, []byte(profileTestCatalog))
	_, _, importErr := ResolveImport(context.Background(), doc,
		"$['profile']['imports'][0]['href']", "https://example.org/p/profile.json", resolver)
	if !errors.Is(importErr, ErrParse) {
		t.Fatalf("ResolveImport error = %v, want ErrParse (the fixture must fail the manifest)", importErr)
	}
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		resolver, profileTestTimestamp)
	if err != nil || catalog == nil {
		t.Fatalf("catalog = %v, error = %v, want a catalog", catalog != nil, err)
	}
}

func TestResolveProfileTargetThatFailsTheSchema(t *testing.T) { // PRO-004.04
	doc := resolveProfile(t, profileTestURI)
	resolver := profileTestResolver(profileTestURI, []byte(`{"catalog":{"uuid":"not a uuid"}}`))
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		resolver, profileTestTimestamp)
	if catalog != nil || !errors.Is(err, ErrParse) {
		t.Fatalf("catalog = %v, error = %v, want ErrParse", catalog != nil, err)
	}
}

func TestResolveProfileTargetOfAnotherMajorVersion(t *testing.T) { // PRO-004.06, PRR-041.02, PRR-041.04
	doc := resolveProfile(t, profileTestURI)
	otherMajor := strings.Replace(profileTestCatalog, `"oscal-version":"1.2.3"`, `"oscal-version":"2.0.0"`, 1)
	cases := map[string]string{
		"a valid document": otherMajor,
		"a schema fault":   strings.Replace(otherMajor, `"controls":`, `"unknown-field":1,"controls":`, 1),
	}
	for name, target := range cases {
		t.Run(name, func(t *testing.T) {
			resolver := profileTestResolver(profileTestURI, []byte(target))
			catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
				resolver, profileTestTimestamp)
			if catalog != nil || !errors.Is(err, ErrResolution) || errors.Is(err, ErrParse) {
				t.Fatalf("catalog = %v, error = %v, want ErrResolution and not ErrParse", catalog != nil, err)
			}
			_, _, importErr := ResolveImport(context.Background(), doc,
				"$['profile']['imports'][0]['href']", "https://example.org/p/profile.json", resolver)
			if !errors.Is(importErr, ErrParse) {
				t.Errorf("ResolveImport error = %v, want ErrParse", importErr)
			}
		})
	}
}

func TestResolveProfileStopsWhenTheContextIsDone(t *testing.T) { // PRO-004.05
	doc := resolveProfile(t, profileTestURI)
	calls := 0
	resolver := func(context.Context, string) ([]byte, string, error) {
		calls++
		return []byte(profileTestCatalog), profileTestURI, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	catalog, err := ResolveProfile(ctx, doc, "https://example.org/p/profile.json", resolver, profileTestTimestamp)
	if catalog != nil || !errors.Is(err, ErrRead) || !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("catalog = %v, error = %v, calls = %d, want ErrRead that wraps context.Canceled and no call",
			catalog != nil, err, calls)
	}
}

// TestResolveProfileTargetOfAnotherMajorVersionAtDepthLimit checks that the JSON depth limit stops the read before
// the major-version rule, so the operation returns the parse error of the limit [PRR-041.05].
//
//spec:proves PRR-041.05
func TestResolveProfileTargetOfAnotherMajorVersionAtDepthLimit(t *testing.T) {
	doc := resolveProfile(t, profileTestURI)
	nested := strings.Repeat("[", jsontree.MaxDepth+1) + "0" + strings.Repeat("]", jsontree.MaxDepth+1)
	target := `{"catalog":{"metadata":{"oscal-version":"2.0.0"},"deep":` + nested + `}}`
	resolver := profileTestResolver(profileTestURI, []byte(target))
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		resolver, profileTestTimestamp)
	var e *Error
	if catalog != nil || !errors.As(err, &e) || !errors.Is(err, ErrParse) || errors.Is(err, ErrResolution) {
		t.Fatalf("catalog = %v, error = %v, want ErrParse for the depth limit and not ErrResolution", catalog, err)
	}
	if e.Limit != "json-depth" || e.Version != nil {
		t.Errorf("Limit = %q, Version = %+v, want json-depth and nil", e.Limit, e.Version)
	}
}

// TestResolveProfileSchemaErrorOfAnotherReleaseHasTheVersionProperty checks that the schema error of a target of
// the active major version keeps the version property of another release in ResolveImport and ResolveProfile
// [PRO-004.04].
func TestResolveProfileSchemaErrorOfAnotherReleaseHasTheVersionProperty(t *testing.T) {
	doc := resolveProfile(t, profileTestURI)
	target := strings.Replace(profileTestCatalog, `"oscal-version":"1.2.3"`, `"oscal-version":"1.2.2"`, 1)
	target = strings.Replace(target, `"controls":`, `"unknown-field":1,"controls":`, 1)
	resolver := profileTestResolver(profileTestURI, []byte(target))
	_, _, importErr := ResolveImport(context.Background(), doc,
		"$['profile']['imports'][0]['href']", "https://example.org/p/profile.json", resolver)
	catalog, profileErr := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		resolver, profileTestTimestamp)
	if catalog != nil || !errors.Is(profileErr, ErrParse) || errors.Is(profileErr, ErrResolution) {
		t.Fatalf("catalog = %v, error = %v, want ErrParse and not ErrResolution", catalog, profileErr)
	}
	if importErr == nil || profileErr.Error() != importErr.Error() {
		t.Errorf("ResolveProfile error = %q, ResolveImport error = %q, want the same error", profileErr, importErr)
	}
	want := VersionProperty{Declared: "1.2.2", Release: "1.2.3"}
	if got := versionOf(t, importErr); got == nil || *got != want {
		t.Errorf("ResolveImport Version = %+v, want %+v", got, want)
	}
	if got := versionOf(t, profileErr); got == nil || *got != want {
		t.Errorf("ResolveProfile Version = %+v, want %+v", got, want)
	}
}

// TestProfileOfAnotherMajorVersionCallsNoResolver tests PRO-005.01: a profile with oscal-version 2.0.0 gives the
// resolution error before the first call of the resolver, also when the resolver would give a target that is not
// JSON.
func TestProfileOfAnotherMajorVersionCallsNoResolver(t *testing.T) {
	doc := resolveProfile(t, profileTestURI)
	doc.Profile.Metadata.OscalVersion = "2.0.0"
	calls := 0
	resolver := func(context.Context, string) ([]byte, string, error) {
		calls++
		return []byte("not json"), "", nil
	}
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		resolver, profileTestTimestamp)
	if catalog != nil || !errors.Is(err, ErrResolution) || errors.Is(err, ErrParse) || calls != 0 {
		t.Fatalf("catalog = %v, error = %v, resolver calls = %d, want ErrResolution, not ErrParse, and no call",
			catalog, err, calls)
	}
}

// TestProfileAndImportOfAnotherMajorVersion tests that the resolution error covers the profile and its import, both
// with oscal-version 2.0.0.
//
//spec:proves PRR-041.01
func TestProfileAndImportOfAnotherMajorVersion(t *testing.T) {
	doc := resolveProfile(t, profileTestURI)
	doc.Profile.Metadata.OscalVersion = "2.0.0"
	target := strings.Replace(profileTestCatalog, `"oscal-version":"1.2.3"`, `"oscal-version":"2.0.0"`, 1)
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		profileTestResolver(profileTestURI, []byte(target)), profileTestTimestamp)
	if catalog != nil || !errors.Is(err, ErrResolution) || errors.Is(err, ErrParse) {
		t.Fatalf("catalog = %v, error = %v, want ErrResolution and not ErrParse", catalog, err)
	}
}

// TestProfileOfAnotherMajorPreRelease tests that the major number of 2.0.0-rc1 gives the resolution error.
//
//spec:proves PRR-041.03
func TestProfileOfAnotherMajorPreRelease(t *testing.T) {
	doc := resolveProfile(t, profileTestURI)
	doc.Profile.Metadata.OscalVersion = "2.0.0-rc1"
	catalog, err := ResolveProfile(context.Background(), doc, "https://example.org/p/profile.json",
		profileTestResolver(profileTestURI, []byte(profileTestCatalog)), profileTestTimestamp)
	if catalog != nil || !errors.Is(err, ErrResolution) || errors.Is(err, ErrParse) {
		t.Fatalf("catalog = %v, error = %v, want ErrResolution and not ErrParse", catalog, err)
	}
}
