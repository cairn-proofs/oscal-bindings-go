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

package profile

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

const (
	testUUIDA = "00000000-0000-4000-8000-000000000001"
	testUUIDB = "00000000-0000-4000-8000-000000000002"
	testBaseA = "https://example.org/a.json"
	testBaseB = "https://example.org/b.json"
)

func resolveTest(t *testing.T, profile, base, timestamp string, fetch *fakeFetch) (jsontree.Value, error) {
	t.Helper()
	tree, err := testParse([]byte(profile))
	if err != nil {
		t.Fatal(err)
	}
	return Resolve(tree, base, timestamp, fetch.fetch, testParse, func() error { return nil })
}

// TestResolveProfileOfAnotherMajorVersionCallsNoFetch checks [PRR-041] and [PRO-005]: a profile with oscal-version
// 2.0.0 gives the resolution error before the first call of fetch.
func TestResolveProfileOfAnotherMajorVersionCallsNoFetch(t *testing.T) {
	profile := strings.Replace(profileJSON(testUUIDA, `{"href":"`+testBaseA+`","include-all":{}}`, ""),
		`"oscal-version":"1.2.3"`, `"oscal-version":"2.0.0"`, 1)
	tree, err := jsontree.Parse([]byte(profile))
	if err != nil {
		t.Fatal(err)
	}
	fetch := func(uri string) ([]byte, string, error) {
		t.Fatalf("fetch called for %s", uri)
		return nil, "", nil
	}
	_, err = Resolve(tree, "", "2026-01-02T00:00:00Z", fetch, testParse, func() error { return nil })
	if !errors.Is(err, oscalerr.ErrResolution) || errors.Is(err, oscalerr.ErrParse) {
		t.Fatalf("error = %v, want ErrResolution and not ErrParse", err)
	}
}

func TestResolveSelfTrackedURI(t *testing.T) { // PRR-042.01
	profile := profileJSON(testUUIDA, `{"href":"`+testBaseA+`","include-all":{}}`, "")
	fetch := &fakeFetch{}
	_, err := resolveTest(t, profile, testBaseA, "2026-01-02T00:00:00Z", fetch)
	if !errors.Is(err, oscalerr.ErrResolution) {
		t.Fatalf("error = %v, want ErrResolution", err)
	}
	if len(fetch.requests) != 0 {
		t.Fatalf("requests = %v, want none", fetch.requests)
	}
}

func TestResolveRlinkTrackedURI(t *testing.T) { // PRR-042.02
	profile := profileJSON(testUUIDA, `{"href":"#00000000-0000-4000-8000-000000000010","include-all":{}}`,
		`"back-matter":{"resources":[{"uuid":"00000000-0000-4000-8000-000000000010","rlinks":[{"href":"`+testBaseA+`"}]}]}`)
	fetch := &fakeFetch{}
	_, err := resolveTest(t, profile, testBaseA, "2026-01-02T00:00:00Z", fetch)
	if !errors.Is(err, oscalerr.ErrResolution) {
		t.Fatalf("error = %v, want ErrResolution", err)
	}
	if len(fetch.requests) != 0 {
		t.Fatalf("requests = %v, want none", fetch.requests)
	}
}

func TestResolveProfileAlreadyOnChain(t *testing.T) { // PRR-040.01
	target := profileJSON(testUUIDA, `{"href":"`+testBaseA+`","include-all":{}}`, "")
	profile := profileJSON(testUUIDA, `{"href":"`+testBaseB+`","include-all":{}}`, "")
	fetch := &fakeFetch{documents: map[string]string{testBaseB: target}}
	_, err := resolveTest(t, profile, testBaseA, "2026-01-02T00:00:00Z", fetch)
	if !errors.Is(err, oscalerr.ErrResolution) {
		t.Fatalf("error = %v, want ErrResolution", err)
	}
	if len(fetch.requests) != 1 || fetch.requests[0] != testBaseB {
		t.Fatalf("requests = %v, want [%s]", fetch.requests, testBaseB)
	}
}

func TestResolveEmbeddedProfile(t *testing.T) { // PRR-040.02
	catalog := catalogJSON("C", `"controls":[{"id":"ac-1","title":"AC-1"}]`)
	child := profileJSON(testUUIDB, `{"href":"catalog.json","include-all":{}}`, "")
	encoded := base64.StdEncoding.EncodeToString([]byte(child))
	profile := profileJSON(testUUIDA, `{"href":"#00000000-0000-4000-8000-000000000011","include-all":{}}`,
		`"back-matter":{"resources":[{"uuid":"00000000-0000-4000-8000-000000000011","base64":{"media-type":"application/json","value":"`+encoded+`"}}]}`)
	fetch := &fakeFetch{documents: map[string]string{"https://example.org/p/catalog.json": catalog}}
	result, err := resolveTest(t, profile, "https://example.org/p/profile.json", "2026-01-02T00:00:00Z", fetch)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil {
		t.Fatal("no catalog")
	}
	if len(fetch.requests) != 1 || fetch.requests[0] != "https://example.org/p/catalog.json" {
		t.Fatalf("requests = %v, want the catalog only", fetch.requests)
	}
}

func TestResolveCycleChain(t *testing.T) { // PRR-004.01
	profileA := profileJSON(testUUIDA, `{"href":"`+testBaseB+`","include-all":{}}`, "")
	profileB := profileJSON(testUUIDB, `{"href":"`+testBaseA+`","include-all":{}}`, "")
	fetch := &fakeFetch{documents: map[string]string{testBaseB: profileB}}
	_, err := resolveTest(t, profileA, testBaseA, "2026-01-02T00:00:00Z", fetch)
	if !errors.Is(err, oscalerr.ErrResolution) {
		t.Fatalf("error = %v, want ErrResolution", err)
	}
	if len(fetch.requests) != 1 || fetch.requests[0] != testBaseB {
		t.Fatalf("requests = %v, want only the first target", fetch.requests)
	}
}

func TestResolvedCatalogUUID(t *testing.T) { // PRR-026.04
	catalog := catalogJSON("C", `"controls":[{"id":"ac-1","title":"AC-1"}]`)
	profile := profileJSON(testUUIDA, `{"href":"https://example.org/c.json","include-all":{}}`, "")
	fetch := &fakeFetch{documents: map[string]string{"https://example.org/c.json": catalog}}
	result, err := resolveTest(t, profile, "https://example.org/p/profile.json", "2026-01-02T00:00:00Z", fetch)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, ok := result.(jsontree.Object)
	if !ok {
		t.Fatalf("result is %T", result)
	}
	body := fromTree(wrapped[0].Value).(*object)
	if got, _ := body.str("uuid"); got != "5baeecf4-8287-5d31-8cdf-cba771b23982" {
		t.Fatalf("uuid = %q, want 5baeecf4-8287-5d31-8cdf-cba771b23982", got)
	}
}

func TestResolveSameInputGivesSameBytes(t *testing.T) {
	catalog := catalogJSON("C", `"controls":[{"id":"ac-1","title":"AC-1"}]`)
	profile := profileJSON(testUUIDA, `{"href":"https://example.org/c.json","include-all":{}}`, "")
	resolve := func() []byte {
		fetch := &fakeFetch{documents: map[string]string{"https://example.org/c.json": catalog}}
		result, err := resolveTest(t, profile, "https://example.org/p/profile.json", "2026-01-02T00:00:00Z", fetch)
		if err != nil {
			t.Fatal(err)
		}
		bytes, err := canonical.Tree(result)
		if err != nil {
			t.Fatal(err)
		}
		return bytes
	}
	first := resolve()
	second := resolve()
	if string(first) != string(second) {
		t.Fatal("two resolutions of one input differ")
	}
}

func TestResolveEmbeddedTargetStopsWhenDone(t *testing.T) {
	const resourceUUID = "00000000-0000-4000-8000-000000002000"
	catalog := base64.StdEncoding.EncodeToString([]byte(catalogJSON("C", `"controls":[{"id":"ac-1","title":"AC-1"}]`)))
	profile := profileJSON(testUUIDA, `{"href":"#`+resourceUUID+`","include-all":{}}`,
		`"back-matter":{"resources":[{"uuid":"`+resourceUUID+`","base64":{"value":"`+catalog+`"}}]}`)
	tree, err := testParse([]byte(profile))
	if err != nil {
		t.Fatal(err)
	}
	fetch := &fakeFetch{}
	_, err = Resolve(tree, "", "2026-01-02T00:00:00Z", fetch.fetch, testParse, func() error { return context.Canceled })
	if !errors.Is(err, oscalerr.ErrRead) || !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want ErrRead that wraps context.Canceled", err)
	}
}
