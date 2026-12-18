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

package uri

import (
	"strings"
	"testing"
	"time"
)

// TestResolveRFC3986Examples uses the normal and abnormal examples of RFC 3986, Section 5.4. The expected values hold
// no fragment, because Resolve removes it.
func TestResolveRFC3986Examples(t *testing.T) {
	const base = "http://a/b/c/d;p?q"
	cases := []struct{ ref, want string }{
		// Normal examples.
		{"g:h", "g:h"},
		{"g", "http://a/b/c/g"},
		{"./g", "http://a/b/c/g"},
		{"g/", "http://a/b/c/g/"},
		{"/g", "http://a/g"},
		{"//g", "http://g"},
		{"?y", "http://a/b/c/d;p?y"},
		{"g?y", "http://a/b/c/g?y"},
		{"#s", "http://a/b/c/d;p?q"},
		{"g#s", "http://a/b/c/g"},
		{"g?y#s", "http://a/b/c/g?y"},
		{";x", "http://a/b/c/;x"},
		{"g;x", "http://a/b/c/g;x"},
		{"g;x?y#s", "http://a/b/c/g;x?y"},
		{"", "http://a/b/c/d;p?q"},
		{".", "http://a/b/c/"},
		{"./", "http://a/b/c/"},
		{"..", "http://a/b/"},
		{"../", "http://a/b/"},
		{"../g", "http://a/b/g"},
		{"../..", "http://a/"},
		{"../../", "http://a/"},
		{"../../g", "http://a/g"},
		// Abnormal examples.
		{"../../../g", "http://a/g"},
		{"../../../../g", "http://a/g"},
		{"/./g", "http://a/g"},
		{"/../g", "http://a/g"},
		{"g.", "http://a/b/c/g."},
		{".g", "http://a/b/c/.g"},
		{"g..", "http://a/b/c/g.."},
		{"..g", "http://a/b/c/..g"},
		{"./../g", "http://a/b/g"},
		{"./g/.", "http://a/b/c/g/"},
		{"g/./h", "http://a/b/c/g/h"},
		{"g/../h", "http://a/b/c/h"},
		{"g;x=1/./y", "http://a/b/c/g;x=1/y"},
		{"g;x=1/../y", "http://a/b/c/y"},
		{"g?y/./x", "http://a/b/c/g?y/./x"},
		{"g?y/../x", "http://a/b/c/g?y/../x"},
		{"g#s/./x", "http://a/b/c/g"},
		{"g#s/../x", "http://a/b/c/g"},
		{"http:g", "http:g"},
	}
	for _, c := range cases {
		t.Run(c.ref, func(t *testing.T) {
			if got := Resolve(base, c.ref); got != c.want {
				t.Errorf("Resolve(%q, %q) = %q, want %q", base, c.ref, got, c.want)
			}
		})
	}
}

// TestResolveContractScenarios covers REF-002.03 and REF-003.01 to REF-003.08.
func TestResolveContractScenarios(t *testing.T) {
	cases := []struct{ id, base, ref, want string }{
		{"REF-002.03", "https://example.org/p/profile.json#top", "catalog.json", "https://example.org/p/catalog.json"},
		{"REF-003.01", "https://example.org/a/b/ssp.json", "../profiles/moderate.json", "https://example.org/a/profiles/moderate.json"},
		{"REF-003.02", "", "https://example.org/c/catalog.json", "https://example.org/c/catalog.json"},
		{"REF-003.04", "https://example.org/p/profile.json", "catalog.json#part-1", "https://example.org/p/catalog.json"},
		{"REF-003.05", "", "https://example.org/a/../c/catalog.json", "https://example.org/c/catalog.json"},
		{"REF-003.06", "", "https://EXAMPLE.org/c/catalog.json", "https://EXAMPLE.org/c/catalog.json"},
		{"REF-003.07", "https://example.org/b/c/profile.json", "../../../catalog.json", "https://example.org/catalog.json"},
		{"REF-003.08", "http://example.org/b/c/profile.json", "http:catalog.json", "http:catalog.json"},
	}
	for _, c := range cases {
		t.Run(c.id, func(t *testing.T) {
			if got := Resolve(c.base, c.ref); got != c.want {
				t.Errorf("Resolve(%q, %q) = %q, want %q", c.base, c.ref, got, c.want)
			}
		})
	}
}

// TestResolveAbsoluteWithEmptyBase checks that an empty base only normalizes an absolute reference.
func TestResolveAbsoluteWithEmptyBase(t *testing.T) {
	if got, want := Resolve("", "https://example.org/a/b/../c/catalog.json#part"), "https://example.org/a/c/catalog.json"; got != want {
		t.Errorf("Resolve with an empty base = %q, want %q", got, want)
	}
}

func TestResolvePanics(t *testing.T) {
	cases := []struct{ name, base, ref string }{
		{"base is relative", "p/profile.json", "catalog.json"},
		{"empty base and relative ref", "", "catalog.json"},
		{"ref is not a URI reference", "https://example.org/profile.json", "a b"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("Resolve(%q, %q) did not panic", c.base, c.ref)
				}
			}()
			Resolve(c.base, c.ref)
		})
	}
}

// TestResolveLongPathsRunInLinearTime resolves references of more than 1 MB made of many segments or of many "/../"
// steps. The time of a quadratic dot-segment removal is several seconds for each case, so the bound separates the two.
func TestResolveLongPathsRunInLinearTime(t *testing.T) {
	const base = "https://example.com/p.json"
	cases := []struct{ name, ref, want string }{
		{"segments", strings.Repeat("a/", 600_000) + "c.json", "https://example.com/" + strings.Repeat("a/", 600_000) + "c.json"},
		{"parent steps", strings.Repeat("a/", 300_000) + strings.Repeat("../", 300_000) + "c.json", "https://example.com/c.json"},
		{"absolute parent steps", strings.Repeat("/a", 300_000) + strings.Repeat("/..", 300_000) + "/c.json", "https://example.com/c.json"},
		{"current steps", strings.Repeat("./", 600_000) + "c.json", "https://example.com/c.json"},
	}
	for _, c := range cases {
		start := time.Now()
		got := Resolve(base, c.ref)
		elapsed := time.Since(start)
		if got != c.want {
			t.Errorf("%s: result differs from the expected URI (lengths %d and %d)", c.name, len(got), len(c.want))
		}
		if elapsed > time.Second {
			t.Errorf("%s: Resolve took %v for a reference of %d bytes; the time must be linear", c.name, elapsed, len(c.ref))
		}
	}
}
