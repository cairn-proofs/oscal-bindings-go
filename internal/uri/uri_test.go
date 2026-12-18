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

import "testing"

// TestURIGrammar tests the productions of RFC 3986 with a table. The expected results follow from the ABNF of the RFC.
func TestURIGrammar(t *testing.T) {
	cases := []struct {
		in          string
		uri, uriRef bool
		note        string
	}{
		{in: "http://example.org/a?b#c", uri: true, uriRef: true},
		{in: "http:", uri: true, uriRef: true, note: "path-empty after the scheme"},
		{in: "mailto:a@b.example", uri: true, uriRef: true},
		{in: "urn:example:ns", uri: true, uriRef: true},
		{in: "a+b-c.d:x", uri: true, uriRef: true},
		{in: "1a:x", note: "a scheme starts with a letter, and a first segment has no colon"},
		{in: ":x"},
		{in: "", uriRef: true, note: "an empty relative-ref"},
		{in: "#", uriRef: true},
		{in: "?", uriRef: true},
		{in: "?a?b/c", uriRef: true, note: "a query holds ? and /"},
		{in: "#a#b"},
		{in: "?a#b?c/d", uriRef: true},
		{in: "//h", uriRef: true},
		{in: "///p", uriRef: true, note: "an empty host"},
		{in: "http:///p", uri: true, uriRef: true},
		{in: "//u@h:80/", uriRef: true},
		{in: "//u@@h/"},
		{in: "//h:80a/"},
		{in: "//h:/", uriRef: true, note: "an empty port"},
		{in: "//h h/"},
		{in: "//[::1]/", uriRef: true},
		{in: "//[::1]:80/", uriRef: true},
		{in: "//[::1]x/"},
		{in: "//[1:2:3:4:5:6:7:8]/", uriRef: true},
		{in: "//[1:2:3:4:5:6:7::]/", uriRef: true},
		{in: "//[1:2:3:4:5:6:7:8:9]/"},
		{in: "//[1:2:3:4:5:6:7:8::]/"},
		{in: "//[::ffff:192.168.0.1]/", uriRef: true},
		{in: "//[::192.168.0.256]/"},
		{in: "//[::192.168.01.1]/"},
		{in: "//[1.2.3.4::]/"},
		{in: "//[:::1]/"},
		{in: "//[1::2::3]/"},
		{in: "//[12345::]/"},
		{in: "//[v1.a:b]/", uriRef: true},
		{in: "//[v.a]/"},
		{in: "//[v1.]/"},
		{in: "//[]/"},
		{in: "//1.2.3.4/", uriRef: true},
		{in: "/a/b/", uriRef: true},
		{in: "/a b"},
		{in: "a/b:c", uriRef: true, note: "a colon after the first segment"},
		{in: "a:b/c", uri: true, uriRef: true},
		{in: "./a:b", uriRef: true},
		{in: "a%2", note: "a short escape"},
		{in: "a%2g"},
		{in: "a%41b", uriRef: true},
		{in: "a\\b"},
		{in: "a\tb"},
		{in: "a\x7fb"},
		{in: "é"},
		{in: "http://é/"},
		{in: "a<b"},
		{in: "a{b}"},
		{in: "a|b"},
		{in: "a^b"},
		{in: "a`b"},
		{in: `a"b`},
		{in: "a[b"},
		{in: "a]b"},
		{in: "!$&'()*+,;=-._~:@", uriRef: false, note: "a first segment of a relative-ref has no colon"},
		{in: "a!$&'()*+,;=-._~@", uriRef: true},
	}
	for _, c := range cases {
		if got := IsURI(c.in); got != c.uri {
			t.Errorf("IsURI(%q) = %v, want %v %s", c.in, got, c.uri, c.note)
		}
		if got := IsReference(c.in); got != c.uriRef {
			t.Errorf("IsReference(%q) = %v, want %v %s", c.in, got, c.uriRef, c.note)
		}
	}
}
