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

package oscal_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
)

// Test the category of an error with errors.Is, also on a wrapped error. Read the failure entries with errors.As.
func ExampleError() {
	// A parse operation reports an error like this one.
	var err error = &oscal.Error{
		Category: oscal.ErrParse,
		Entries: []oscal.Failure{
			{Location: "$['catalog']['metadata']", Message: "missing property title"},
			{Location: "$['catalog']['controls'][0]", Message: "bad value", ConstraintID: "control-id-format"},
		},
	}
	err = fmt.Errorf("load catalog: %w", err)

	fmt.Println(errors.Is(err, oscal.ErrParse))
	fmt.Println(errors.Is(err, oscal.ErrNotFound))

	if oscalErr, ok := errors.AsType[*oscal.Error](err); ok {
		fmt.Printf("limit %q, incomplete %t\n", oscalErr.Limit, oscalErr.Incomplete)
		for _, f := range oscalErr.Entries {
			fmt.Printf("%s: %s (constraint %q)\n", f.Location, f.Message, f.ConstraintID)
		}
	}
	// Output:
	// true
	// false
	// limit "", incomplete false
	// $['catalog']['metadata']: missing property title (constraint "")
	// $['catalog']['controls'][0]: bad value (constraint "control-id-format")
}

// Parse bytes. Use a type switch to read the document type.
func ExampleParse() {
	data := []byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "Example catalog", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`)
	doc, err := oscal.Parse(data)
	if err != nil {
		fmt.Println(err)
		return
	}
	if catalog, ok := doc.(*oscal.CatalogDocument); ok {
		fmt.Println(catalog.Catalog.Metadata.Title)
	}
	// Output: Example catalog
}

// Parse text. The result is the same as the result of Parse for the same content.
func ExampleParseString() {
	doc, err := oscal.ParseString(`{"catalog": {"unknown": 1}}`)
	var oscalErr *oscal.Error
	fmt.Println(doc == nil, errors.Is(err, oscal.ErrParse), errors.As(err, &oscalErr))
	// Output: true true true
}

// Parse a file. A path that does not exist gives an error in the category ErrNotFound.
func ExampleParseFile() {
	dir, err := os.MkdirTemp("", "oscal-example")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "catalog.json")
	text := `{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "File catalog", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		fmt.Println(err)
		return
	}
	doc, err := oscal.ParseFile(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(doc.(*oscal.CatalogDocument).Catalog.Metadata.Title)

	_, err = oscal.ParseFile(filepath.Join(dir, "missing.json"))
	fmt.Println(errors.Is(err, oscal.ErrNotFound))
	// Output:
	// File catalog
	// true
}

// Valid reports the result as a boolean, and never reports an error.
func ExampleValid() {
	fmt.Println(oscal.Valid([]byte(`{"catalog": {`)))
	fmt.Println(oscal.Valid([]byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`)))
	// Output:
	// false
	// true
}

// ParseCatalog returns the catalog wrapper, or an error in the category ErrDocumentTypeMismatch for a document of
// another type. The seven other typed parsers have the same form: ParseProfile, ParseComponentDefinition,
// ParseSystemSecurityPlan, ParseAssessmentPlan, ParseAssessmentResults, ParsePlanOfActionAndMilestones and
// ParseMappingCollection.
func ExampleParseCatalog() {
	catalog, err := oscal.ParseCatalog([]byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "Typed catalog", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(catalog.Catalog.Metadata.Title)

	_, err = oscal.ParseCatalog([]byte(`{"profile": {"uuid": "22222222-2222-4222-8222-222222222222", "metadata": {` +
		`"title": "P", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}, ` +
		`"imports": [{"href": "#a", "include-all": {}}]}}`))
	fmt.Println(errors.Is(err, oscal.ErrDocumentTypeMismatch))
	// Output:
	// Typed catalog
	// true
}

// A getter accepts a nil receiver, so a chain of getters through optional objects needs no nil check. The catalog here
// has no back-matter and no remarks.
func ExampleCatalog_GetBackMatter() {
	doc, err := oscal.ParseCatalog([]byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "Getter catalog", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	catalog := &doc.Catalog
	fmt.Println(len(catalog.GetBackMatter().GetResources()))
	fmt.Printf("%q\n", catalog.GetMetadata().GetRemarks())
	fmt.Println(catalog.GetMetadata().GetTitle())
	// Output:
	// 0
	// ""
	// Getter catalog
}

// The getter of an optional scalar gives the zero value for an absent member. Read the field to tell an absent member
// from an empty one: an absent End means that the result is still open.
func ExampleResult_GetEnd() {
	open := &oscal.Result{Start: "2024-01-02T03:04:05Z"}
	closed := &oscal.Result{Start: "2024-01-02T03:04:05Z", End: new("2024-01-03T03:04:05Z")}
	for _, r := range []*oscal.Result{open, closed} {
		fmt.Printf("end %q, open %t\n", r.GetEnd(), r.End == nil)
	}
	// Output:
	// end "", open true
	// end "2024-01-03T03:04:05Z", open false
}

// Set an optional field with new and an expression. The field Remarks is a *string.
func ExampleProperty() {
	prop := oscal.Property{Name: "label", Value: "AC-1", Remarks: new("Set with new.")}
	fmt.Println(prop.GetRemarks())
	// Output:
	// Set with new.
}

// Serialize writes a document in the pretty form by default.
func ExampleSerialize() {
	doc, err := oscal.Parse([]byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	out, err := oscal.Serialize(doc)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(out))
	// Output:
	// {
	//   "catalog": {
	//     "uuid": "11111111-1111-4111-8111-111111111111",
	//     "metadata": {
	//       "title": "T",
	//       "last-modified": "2024-01-02T03:04:05Z",
	//       "version": "1",
	//       "oscal-version": "1.2.3"
	//     }
	//   }
	// }
}

// Compact selects the compact form, which has no white space outside strings.
func ExampleCompact() {
	doc, err := oscal.Parse([]byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	out, err := oscal.Serialize(doc, oscal.Compact())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(out))
	// Output: {"catalog":{"uuid":"11111111-1111-4111-8111-111111111111","metadata":{"title":"T","last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"1.2.3"}}}
}

// ResolveImport follows the import of a profile. The resolver reads from a map, so this example uses no network and
// no file.
func ExampleResolveImport() {
	const catalogURI = "https://example.org/catalog.json"
	documents := map[string][]byte{
		catalogURI: []byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
			`"title": "Example catalog", "last-modified": "2024-01-02T03:04:05Z", ` +
			`"version": "1", "oscal-version": "1.2.3"}}}`),
	}
	profile, err := oscal.ParseString(`{"profile": {"uuid": "22222222-2222-4222-8222-222222222222", "metadata": {` +
		`"title": "Example profile", "last-modified": "2024-01-02T03:04:05Z", ` +
		`"version": "1", "oscal-version": "1.2.3"}, "imports": [{"href": "` + catalogURI + `", ` +
		`"include-all": {}}]}}`)
	if err != nil {
		fmt.Println(err)
		return
	}
	resolver := func(_ context.Context, uri string) ([]byte, string, error) {
		data, ok := documents[uri]
		if !ok {
			return nil, "", fmt.Errorf("no document at %s: %w", uri, oscal.ErrNotFound)
		}
		return data, uri, nil
	}
	target, baseURI, err := oscal.ResolveImport(context.Background(), profile,
		"$['profile']['imports'][0]['href']", "", resolver)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(baseURI)
	fmt.Println(target.(*oscal.CatalogDocument).Catalog.Metadata.Title)
	// Output:
	// https://example.org/catalog.json
	// Example catalog
}

// Build a resource from a key, a title and an rlink with a hash. The key gives the same identifier on each call.
func ExampleNewResource() {
	hash, err := oscal.NewHash("9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08")
	if err != nil {
		fmt.Println(err)
		return
	}
	rlink, err := oscal.NewRlink("https://example.org/policies/access-control.pdf",
		oscal.WithMediaType("application/pdf"), oscal.WithHashes(hash))
	if err != nil {
		fmt.Println(err)
		return
	}
	resource, err := oscal.NewResource(
		oscal.WithKey("https://example.org/policies/access-control"),
		oscal.WithTitle("Access Control Policy"),
		oscal.WithRlinks(rlink))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(*resource.Title)
	fmt.Println(resource.Uuid)
	fmt.Println(resource.Rlinks[0].Href)
	fmt.Println(resource.Rlinks[0].Hashes[0].Algorithm)
	// Output:
	// Access Control Policy
	// 51beb3e9-30bb-535f-ba49-e68d4661aaa9
	// https://example.org/policies/access-control.pdf
	// SHA-256
}

// ResolveProfile resolves a profile with a resolver over a map. The result is a catalog that the profile selects.
func ExampleResolveProfile() {
	const catalogURI = "https://example.org/catalog.json"
	documents := map[string][]byte{
		catalogURI: []byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
			`"title": "Example catalog", "last-modified": "2024-01-02T03:04:05Z", ` +
			`"version": "1", "oscal-version": "1.2.3"}, ` +
			`"controls": [{"id": "ac-1", "title": "AC-1"}]}}`),
	}
	profile, err := oscal.ParseString(`{"profile": {"uuid": "22222222-2222-4222-8222-222222222222", "metadata": {` +
		`"title": "Example profile", "last-modified": "2024-01-02T03:04:05Z", ` +
		`"version": "1", "oscal-version": "1.2.3"}, "imports": [{"href": "` + catalogURI + `", ` +
		`"include-all": {}}]}}`)
	if err != nil {
		fmt.Println(err)
		return
	}
	resolver := func(_ context.Context, uri string) ([]byte, string, error) {
		data, ok := documents[uri]
		if !ok {
			return nil, "", fmt.Errorf("no document at %s: %w", uri, oscal.ErrNotFound)
		}
		return data, uri, nil
	}
	catalog, err := oscal.ResolveProfile(context.Background(), profile, "https://example.org/profile.json",
		resolver, "2026-01-02T00:00:00Z")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(catalog.Catalog.Metadata.Title)
	fmt.Println(catalog.Catalog.Controls[0].Id)
	fmt.Println(catalog.Catalog.Metadata.LastModified)
	// Output:
	// Example profile
	// ac-1
	// 2026-01-02T00:00:00Z
}
