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

package uuid

import "testing"

// TestV5RFC9562 checks the version 5 example of RFC 9562, Appendix A.4.
func TestV5RFC9562(t *testing.T) {
	dns := UUID{0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
	if got := V5(dns, []byte("www.example.com")).String(); got != "2ed6657d-e927-568b-95e1-2665a8aea6a2" {
		t.Errorf("V5 gives %s, want 2ed6657d-e927-568b-95e1-2665a8aea6a2", got)
	}
}

// TestV5ResourceKeys checks BMB-004.01 and BMB-004.03.
func TestResolvedCatalogNamespace(t *testing.T) {
	if got := ResolvedCatalogNamespace.String(); got != "97163b2a-fc30-5474-beff-01068438979c" {
		t.Errorf("ResolvedCatalogNamespace = %s", got)
	}
}

func TestV5ResourceKeys(t *testing.T) {
	for key, want := range map[string]string{
		"https://example.org/policies/access-control": "51beb3e9-30bb-535f-ba49-e68d4661aaa9",
		"https://example.org/policies/données":        "daa01937-2576-5dc8-9fb0-4da240946a5e",
	} {
		if got := V5(ResourceKeyNamespace, []byte(key)).String(); got != want {
			t.Errorf("V5 for %q gives %s, want %s", key, got, want)
		}
	}
}

// TestV4 checks the version and variant of 1,000 random identifiers, and that no two are equal.
func TestV4(t *testing.T) {
	seen := make(map[UUID]bool, 1000)
	for range 1000 {
		u := V4()
		if u[6]>>4 != 4 {
			t.Fatalf("V4 gives version %d in %s, want 4", u[6]>>4, u)
		}
		if u[8]>>6 != 2 {
			t.Fatalf("V4 gives variant %d in %s, want 2", u[8]>>6, u)
		}
		if seen[u] {
			t.Fatalf("V4 gives %s two times", u)
		}
		seen[u] = true
	}
}
