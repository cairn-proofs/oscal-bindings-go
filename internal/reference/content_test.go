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

package reference

import (
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

func objectOf(t *testing.T, text string) jsontree.Object {
	t.Helper()
	value := referenceTree(t, text)
	object, ok := value.(jsontree.Object)
	if !ok {
		t.Fatalf("the test input is %T, not an object", value)
	}
	return object
}

func TestMediaTypes(t *testing.T) {
	cases := []struct {
		mediaType string
		json      bool
		yaml      bool
	}{
		{"application/json", true, false},
		{"Application/JSON; charset=utf-8", true, false},
		{"application/oscal.catalog+json", true, false},
		{"application/yaml", false, true},
		{"application/oscal.catalog+yaml", false, true},
		{"application/oscal.catalog+xml", false, false},
	}
	for _, c := range cases {
		if got := isJSONMediaType(c.mediaType); got != c.json {
			t.Errorf("isJSONMediaType(%q) = %v, want %v", c.mediaType, got, c.json)
		}
		if got := isYAMLMediaType(c.mediaType); got != c.yaml {
			t.Errorf("isYAMLMediaType(%q) = %v, want %v", c.mediaType, got, c.yaml)
		}
	}
}

func TestCandidatesWithoutYAML(t *testing.T) {
	t.Run("the first JSON rlink follows an XML rlink", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[
			{"href":"first","media-type":"application/oscal.catalog+xml"},
			{"href":"second","media-type":"Application/JSON; charset=utf-8"},
			{"href":"third","media-type":"application/oscal.catalog+json"}]}`)
		got := candidates(resource)
		if len(got) != 2 || got[0].href != "second" || got[1].href != "third" {
			t.Fatalf("candidates = %+v, want the second and third rlinks", got)
		}
		first, ok := firstCandidate(resource)
		if !ok || first.href != "second" {
			t.Fatalf("first candidate = %+v, %v", first, ok)
		}
	})
	t.Run("a YAML rlink before a JSON rlink is no candidate", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[
			{"href":"yaml","media-type":"application/yaml"},
			{"href":"json","media-type":"application/json"}]}`)
		first, ok := firstCandidate(resource)
		if !ok || first.href != "json" {
			t.Fatalf("first candidate = %+v, %v", first, ok)
		}
	})
	t.Run("base64 follows rlinks", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[{"href":"xml","media-type":"application/xml"}],
			"base64":{"value":"QQ=="}}`)
		got := candidates(resource)
		if len(got) != 1 || got[0].kind != base64Candidate {
			t.Fatalf("candidates = %+v, want only base64", got)
		}
	})
	t.Run("a YAML rlink and base64 without a media type", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[{"href":"yaml","media-type":"application/yaml"}],
			"base64":{"value":"QQ=="}}`)
		first, ok := firstCandidate(resource)
		if !ok || first.kind != base64Candidate {
			t.Fatalf("first candidate = %+v, %v", first, ok)
		}
	})
	t.Run("a YAML base64 object is no candidate", func(t *testing.T) {
		resource := objectOf(t, `{"base64":{"media-type":"application/yaml","value":"QQ=="}}`)
		if _, ok := firstCandidate(resource); ok {
			t.Fatal("a YAML base64 object is a candidate")
		}
	})
	t.Run("no candidate", func(t *testing.T) {
		resource := objectOf(t, `{"rlinks":[{"href":"zip","media-type":"application/oscal.catalog+zip"}]}`)
		if _, ok := firstCandidate(resource); ok {
			t.Fatal("a ZIP rlink is a candidate")
		}
	})
}

func TestBase64Bytes(t *testing.T) {
	c := candidate{base64: "SGVsbG8="}
	got, err := base64Bytes("u", c)
	if err != nil || string(got) != "Hello" {
		t.Fatalf("base64Bytes(valid) = %q, %v", got, err)
	}
	for _, value := range []string{"QQ", "QR==", "QQ==\r\n"} {
		_, err := base64Bytes("resource-uuid", candidate{base64: value})
		if !errors.Is(err, oscalerr.ErrReference) {
			t.Errorf("base64Bytes(%q) error = %v, want the reference category", value, err)
		}
		if err != nil && !strings.Contains(err.Error(), `resource "resource-uuid"`) {
			t.Errorf("base64Bytes(%q) message = %q, want the resource uuid", value, err)
		}
	}
}

func TestHashAlgorithmsAndChecks(t *testing.T) {
	wantNames := []string{"SHA-224", "SHA-256", "SHA-384", "SHA-512", "SHA3-224", "SHA3-256", "SHA3-384", "SHA3-512"}
	if got := HashAlgorithms(); !slices.Equal(got, wantNames) {
		t.Fatalf("HashAlgorithms() = %v, want %v", got, wantNames)
	}
	data := []byte("reference resolution")
	sha224 := sha256.Sum224(data)
	sha256sum := sha256.Sum256(data)
	sha384 := sha512.Sum384(data)
	sha512sum := sha512.Sum512(data)
	sha3224 := sha3.Sum224(data)
	sha3256 := sha3.Sum256(data)
	sha3384 := sha3.Sum384(data)
	sha3512 := sha3.Sum512(data)
	want := map[string]string{
		"SHA-224":  hex.EncodeToString(sha224[:]),
		"SHA-256":  hex.EncodeToString(sha256sum[:]),
		"SHA-384":  hex.EncodeToString(sha384[:]),
		"SHA-512":  hex.EncodeToString(sha512sum[:]),
		"SHA3-224": hex.EncodeToString(sha3224[:]),
		"SHA3-256": hex.EncodeToString(sha3256[:]),
		"SHA3-384": hex.EncodeToString(sha3384[:]),
		"SHA3-512": hex.EncodeToString(sha3512[:]),
	}
	for _, name := range wantNames {
		digest, ok := hashAlgorithms[name]
		if !ok {
			t.Errorf("the map has no %s", name)
			continue
		}
		if got := digest(data); got != want[name] {
			t.Errorf("the %s digest = %s, want %s", name, got, want[name])
		}
		if err := checkHashes([]hashValue{{Algorithm: name, Value: want[name]}}, data, "https://example.org/target"); err != nil {
			t.Errorf("checkHashes(%s) = %v", name, err)
		}
	}
	upper := strings.ToUpper(want["SHA-256"])
	if err := checkHashes([]hashValue{{Algorithm: "SHA-256", Value: upper}}, data, "https://example.org/target"); err != nil {
		t.Errorf("an uppercase digest was rejected: %v", err)
	}
	err := checkHashes([]hashValue{{Algorithm: "SHA-999", Value: "00"}}, data, "https://example.org/target")
	if !errors.Is(err, oscalerr.ErrIntegrity) {
		t.Errorf("an unsupported algorithm gives %v, want the integrity category", err)
	}
	if err != nil && !strings.Contains(err.Error(), "SHA-999") {
		t.Errorf("the integrity message = %q, want the algorithm", err)
	}
	err = checkHashes([]hashValue{
		{Algorithm: "SHA-256", Value: want["SHA-256"]},
		{Algorithm: "SHA-999", Value: "00"},
	}, data, "https://example.org/target")
	if !errors.Is(err, oscalerr.ErrIntegrity) {
		t.Errorf("a matching hash and an unsupported algorithm gives %v, want the integrity category", err)
	}
	if err != nil && !strings.Contains(err.Error(), "SHA-999") {
		t.Errorf("the integrity message = %q, want the algorithm of the unsupported hash", err)
	}
	err = checkHashes([]hashValue{
		{Algorithm: "SHA-999", Value: "00"},
		{Algorithm: "SHA-256", Value: strings.Repeat("0", 64)},
	}, data, "https://example.org/target")
	if !errors.Is(err, oscalerr.ErrIntegrity) {
		t.Errorf("an unsupported algorithm and a different digest gives %v, want the integrity category", err)
	}
	if err != nil && !strings.Contains(err.Error(), "SHA-999") {
		t.Errorf("the integrity message = %q, want the algorithm of the first hash", err)
	}
	if err != nil && strings.Contains(err.Error(), "the SHA-256 digest") {
		t.Errorf("the integrity message = %q, want the first hash in document order", err)
	}
	err = checkHashes([]hashValue{{Algorithm: "SHA-256", Value: strings.Repeat("0", 64)}},
		data, "https://example.org/target")
	if !errors.Is(err, oscalerr.ErrIntegrity) {
		t.Fatalf("a different digest gives %v, want the integrity category", err)
	}
	if err != nil && !strings.Contains(err.Error(), "the SHA-256 digest") {
		t.Errorf("the integrity message = %q", err)
	}
	t.Run("REF-008 an absent algorithm is not supported", func(t *testing.T) {
		err := checkHashes([]hashValue{{Value: "00"}}, data, "https://example.org/target")
		if !errors.Is(err, oscalerr.ErrIntegrity) {
			t.Fatalf("an absent algorithm gives %v, want the integrity category", err)
		}
		if err != nil && !strings.Contains(err.Error(), `the hash algorithm "" of "https://example.org/target"`) {
			t.Errorf("the integrity message = %q, want the empty algorithm", err)
		}
	})
	t.Run("REF-008 the first failure keeps document order", func(t *testing.T) {
		err := checkHashes([]hashValue{
			{Algorithm: "SHA-256", Value: strings.Repeat("0", 64)},
			{Algorithm: "SHA-999", Value: "00"},
		}, data, "https://example.org/target")
		if !errors.Is(err, oscalerr.ErrIntegrity) {
			t.Fatalf("a different digest and an unsupported algorithm gives %v, want the integrity category", err)
		}
		if err != nil && !strings.Contains(err.Error(), "the SHA-256 digest") {
			t.Errorf("the integrity message = %q, want the first hash in document order", err)
		}
		if err != nil && strings.Contains(err.Error(), "not one that this binding supports") {
			t.Errorf("the integrity message = %q, want the first hash in document order", err)
		}
	})
}

// TestFirstByte checks the first-byte selection of JSON and YAML.
func TestFirstByte(t *testing.T) {
	cases := []struct {
		data string
		json bool
	}{
		{"", false},
		{" \t\r\n", false},
		{"{}", true},
		{"\n{", true},
		{"\xef\xbb\xbf \n{", true},
		{" \xef\xbb\xbf{", false},
		{"catalog:", false},
		{"<?xml", false},
	}
	for _, c := range cases {
		if got := hasJSONFirstByte([]byte(c.data)); got != c.json {
			t.Errorf("hasJSONFirstByte(%q) = %v, want %v", c.data, got, c.json)
		}
	}
}

func TestParseTarget(t *testing.T) {
	called := false
	parse := func(data []byte) (jsontree.Value, error) {
		called = true
		return jsontree.String("parsed"), nil
	}
	tree, err := parseTarget([]byte(" \n{}"), parse, "https://example.org/target")
	if err != nil || tree != jsontree.String("parsed") || !called {
		t.Fatalf("parseTarget(JSON) = %v, %v, called %v", tree, err, called)
	}
	called = false
	_, err = parseTarget([]byte("catalog:"), parse, "https://example.org/target")
	if !errors.Is(err, oscalerr.ErrParse) || called {
		t.Fatalf("parseTarget(YAML) = %v, called %v", err, called)
	}
}
