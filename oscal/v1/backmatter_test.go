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
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// builderError checks that err is a builder error with no entry and no limit property.
func builderError(t *testing.T, err error) *Error {
	t.Helper()
	var oerr *Error
	if !errors.As(err, &oerr) || !errors.Is(err, ErrBuilder) {
		t.Fatalf("error = %v (%T), want a builder error", err, err)
	}
	if len(oerr.Entries) != 0 || oerr.Limit != "" {
		t.Errorf("builder error has entries %+v and limit %q, want none", oerr.Entries, oerr.Limit)
	}
	return oerr
}

// checkUUID checks the text form, the version and the variant of a UUID that a builder generated.
func checkUUID(t *testing.T, text string, version byte) {
	t.Helper()
	if len(text) != 36 || text != strings.ToLower(text) {
		t.Fatalf("uuid %q is not a lowercase UUID in text form", text)
	}
	for _, i := range []int{8, 13, 18, 23} {
		if text[i] != '-' {
			t.Fatalf("uuid %q is not in text form", text)
		}
	}
	b, err := hex.DecodeString(strings.ReplaceAll(text, "-", ""))
	if err != nil {
		t.Fatalf("uuid %q is not hexadecimal: %v", text, err)
	}
	if b[6]>>4 != version {
		t.Errorf("uuid %q has version %d, want %d", text, b[6]>>4, version)
	}
	if b[8]>>6 != 2 {
		t.Errorf("uuid %q has variant %d, want 2", text, b[8]>>6)
	}
}

// TestHashDefaultAlgorithm tests BOP-001.01.
func TestHashDefaultAlgorithm(t *testing.T) {
	value := strings.Repeat("a", 64)
	got, err := NewHash(value)
	if err != nil {
		t.Fatal(err)
	}
	want := Hash{Algorithm: HashAlgorithmSha256, Value: value}
	if got != want {
		t.Errorf("NewHash gives %+v, want %+v", got, want)
	}
}

// TestHashAlgorithmConstant tests BOP-001.02.
func TestHashAlgorithmConstant(t *testing.T) {
	value := strings.Repeat("b", 128)
	got, err := NewHash(value, WithAlgorithm(HashAlgorithmSha512))
	if err != nil {
		t.Fatal(err)
	}
	if got.Algorithm != HashAlgorithmSha512 || got.Value != value {
		t.Errorf("NewHash gives %+v, want algorithm SHA-512 and the value", got)
	}
}

// TestHashAlgorithmString tests BOP-001.03.
func TestHashAlgorithmString(t *testing.T) {
	value := strings.Repeat("c", 64)
	got, err := NewHash(value, WithAlgorithm("SHA-999"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Algorithm != HashAlgorithm("SHA-999") || got.Value != value {
		t.Errorf("NewHash gives %+v, want algorithm SHA-999 and the value", got)
	}
}

// TestRlinkReferenceOnly tests BOP-002.01.
func TestRlinkReferenceOnly(t *testing.T) {
	const href = "https://example.org/a.pdf"
	got, err := NewRlink(href)
	if err != nil {
		t.Fatal(err)
	}
	if got.Href != href || got.MediaType != nil || got.Hashes != nil {
		t.Errorf("NewRlink gives %+v, want only the href", got)
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"href":"https://example.org/a.pdf"}`; string(data) != want {
		t.Errorf("the JSON is %s, want %s", data, want)
	}
}

// TestRlinkMediaTypeAndHash tests BOP-002.02.
func TestRlinkMediaTypeAndHash(t *testing.T) {
	hash, err := NewHash(strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	got, err := NewRlink("https://example.org/a.pdf", WithMediaType("application/pdf"), WithHashes(hash))
	if err != nil {
		t.Fatal(err)
	}
	if got.MediaType == nil || *got.MediaType != "application/pdf" || len(got.Hashes) != 1 || got.Hashes[0] != hash {
		t.Errorf("NewRlink gives %+v, want the media type and hash", got)
	}
}

// TestResourceGeneratedIdentifier tests BOP-003.01.
func TestResourceGeneratedIdentifier(t *testing.T) {
	first, err := NewResource(WithTitle("Access Control Policy"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewResource(WithTitle("Access Control Policy"))
	if err != nil {
		t.Fatal(err)
	}
	checkUUID(t, first.Uuid, 4)
	checkUUID(t, second.Uuid, 4)
	if first.Uuid == second.Uuid {
		t.Errorf("two resources have the same identifier %q", first.Uuid)
	}
}

// TestResourceIdentifierAndTitle tests BOP-003.02.
func TestResourceIdentifierAndTitle(t *testing.T) {
	const identifier = "0c6b8f1e-4a2d-4b7e-9c3f-5d6e7f8a9b0c"
	got, err := NewResource(WithIdentifier(identifier), WithTitle("Access Control Policy"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Uuid != identifier || got.Title == nil || *got.Title != "Access Control Policy" {
		t.Errorf("NewResource gives %+v, want the identifier and title", got)
	}
	if got.Description != nil || got.Rlinks != nil || got.DocumentIds != nil {
		t.Errorf("NewResource gives %+v, want the omitted fields nil", got)
	}
}

// TestResourceKeyIdentifier tests BOP-004.01.
func TestResourceKeyIdentifier(t *testing.T) {
	got, err := NewResource(WithKey("https://example.org/policies/access-control"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "51beb3e9-30bb-535f-ba49-e68d4661aaa9"; got.Uuid != want {
		t.Errorf("Uuid = %q, want %q", got.Uuid, want)
	}
}

// TestResourceKeyCaseChangesIdentifier tests BOP-004.02.
func TestResourceKeyCaseChangesIdentifier(t *testing.T) {
	upper, err := NewResource(WithKey("https://example.org/A"))
	if err != nil {
		t.Fatal(err)
	}
	lower, err := NewResource(WithKey("https://example.org/a"))
	if err != nil {
		t.Fatal(err)
	}
	checkUUID(t, upper.Uuid, 5)
	checkUUID(t, lower.Uuid, 5)
	if upper.Uuid == lower.Uuid {
		t.Errorf("the keys that differ in case give the same identifier %q", upper.Uuid)
	}
}

// TestHashNilOption tests BOP-005.01.
func TestHashNilOption(t *testing.T) {
	got, err := NewHash(strings.Repeat("e", 64), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Algorithm != HashAlgorithmSha256 {
		t.Errorf("algorithm = %q, want SHA-256", got.Algorithm)
	}
}

// TestResourceLaterOptionReplaces tests BOP-005.02.
func TestResourceLaterOptionReplaces(t *testing.T) {
	got, err := NewResource(WithTitle("A"), WithTitle("B"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Title == nil || *got.Title != "B" {
		t.Errorf("title = %v, want B", got.Title)
	}
}

// TestRlinkResultDoesNotShareHashes tests BOP-005.03.
func TestRlinkResultDoesNotShareHashes(t *testing.T) {
	value := strings.Repeat("1", 64)
	hashes := []Hash{{Algorithm: HashAlgorithmSha256, Value: value}}
	got, err := NewRlink("https://example.org/a.pdf", WithHashes(hashes...))
	if err != nil {
		t.Fatal(err)
	}
	hashes[0].Value = strings.Repeat("2", 64)
	if got.Hashes[0].Value != value {
		t.Errorf("the value of the hash changed to %q, want %q", got.Hashes[0].Value, value)
	}
}

// TestHashRejectsAlgorithm tests BOP-006.01.
func TestHashRejectsAlgorithm(t *testing.T) {
	got, err := NewHash(strings.Repeat("f", 64), WithAlgorithm(" SHA-256"))
	if got != (Hash{}) {
		t.Errorf("NewHash gives %+v, want the zero Hash", got)
	}
	_ = builderError(t, err)
	if errors.Is(err, ErrParse) {
		t.Error("the builder error is a parse error")
	}
}

// TestHashConstraintFailure tests BOP-006.02.
func TestHashConstraintFailure(t *testing.T) {
	got, err := NewHash(strings.Repeat("a", 63))
	if got != (Hash{}) {
		t.Errorf("NewHash gives %+v, want the zero Hash", got)
	}
	oerr := builderError(t, err)
	if !strings.Contains(oerr.Error(), "$[0]['value']") {
		t.Errorf("the error %q does not name $[0]['value']", oerr)
	}
}

// TestResourceEmptyRlinks tests BOP-006.03.
func TestResourceEmptyRlinks(t *testing.T) {
	got, err := NewResource(WithRlinks())
	if !reflect.DeepEqual(got, BackMatterResource{}) {
		t.Errorf("NewResource gives %+v, want the zero value", got)
	}
	_ = builderError(t, err)
}

// TestRlinkEmptyHashes tests BOP-006.07.
func TestRlinkEmptyHashes(t *testing.T) {
	got, err := NewRlink("https://example.org/a.pdf", WithHashes())
	if !reflect.DeepEqual(got, BackMatterResourceRlink{}) {
		t.Errorf("NewRlink gives %+v, want the zero value", got)
	}
	_ = builderError(t, err)
}

// TestResourceEmptyNestedHashes tests BOP-006.09.
func TestResourceEmptyNestedHashes(t *testing.T) {
	rlink := BackMatterResourceRlink{Href: "https://example.org/a.pdf", Hashes: []Hash{}}
	got, err := NewResource(WithRlinks(rlink))
	if !reflect.DeepEqual(got, BackMatterResource{}) {
		t.Errorf("NewResource gives %+v, want the zero value", got)
	}
	_ = builderError(t, err)
}

// TestResourceEmptyDocumentIDs tests BOP-006.08.
func TestResourceEmptyDocumentIDs(t *testing.T) {
	got, err := NewResource(WithDocumentIDs())
	if !reflect.DeepEqual(got, BackMatterResource{}) {
		t.Errorf("NewResource gives %+v, want the zero value", got)
	}
	_ = builderError(t, err)
}

// TestResourceKeyAndIdentifierRejected tests BOP-006.04.
func TestResourceKeyAndIdentifierRejected(t *testing.T) {
	got, err := NewResource(WithKey("k"), WithIdentifier("0c6b8f1e-4a2d-4b7e-9c3f-5d6e7f8a9b0c"))
	if !reflect.DeepEqual(got, BackMatterResource{}) {
		t.Errorf("NewResource gives %+v, want the zero value", got)
	}
	_ = builderError(t, err)
}

// TestResourceInvalidUTF8Key tests BOP-006.05.
func TestResourceInvalidUTF8Key(t *testing.T) {
	got, err := NewResource(WithKey("\xff"))
	if !reflect.DeepEqual(got, BackMatterResource{}) {
		t.Errorf("NewResource gives %+v, want the zero value", got)
	}
	_ = builderError(t, err)
}

// TestResourceInvalidUTF8Title tests BOP-006.06.
func TestResourceInvalidUTF8Title(t *testing.T) {
	got, err := NewResource(WithTitle("\xff"))
	if !reflect.DeepEqual(got, BackMatterResource{}) {
		t.Errorf("NewResource gives %+v, want the zero value", got)
	}
	_ = builderError(t, err)
}

// TestBuilderWorkLimit tests BOP-007.01.
func TestBuilderWorkLimit(t *testing.T) {
	replaceEvaluator(t, workLimitEvaluator{})
	got, err := NewResource(WithTitle("Access Control Policy"))
	if !reflect.DeepEqual(got, BackMatterResource{}) {
		t.Errorf("NewResource gives %+v, want the zero value", got)
	}
	var oerr *Error
	if !errors.As(err, &oerr) || !errors.Is(err, ErrLimitExceeded) || oerr.Limit != "constraint-work" {
		t.Fatalf("error = %v, want ErrLimitExceeded with constraint-work", err)
	}
	if errors.Is(err, ErrBuilder) {
		t.Error("the limit error is a builder error")
	}
}

// TestBuilderElementTypes checks that each element type of the builders is in ElementTypes.
func TestBuilderElementTypes(t *testing.T) {
	types := ElementTypes()
	for _, name := range []string{"hash", "back-matter-resource-rlink", "back-matter-resource"} {
		if !slices.Contains(types, name) {
			t.Errorf("ElementTypes does not hold %q", name)
		}
	}
}
