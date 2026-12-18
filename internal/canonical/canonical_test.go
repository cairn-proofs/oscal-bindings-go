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

package canonical

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

func TestCanonicalExamplesOfTheDocument(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	doc, err := fs.ReadFile(archive, "docs/canonical-json.md")
	if err != nil {
		t.Fatal(err)
	}
	examples := []struct{ in, want string }{
		{"2024-01-02T03:04:05+00:00", "2024-01-02T03:04:05Z"},
		{"2024-01-02T03:04:05.120000Z", "2024-01-02T03:04:05.12Z"},
		{"2024-01-02T03:04:05.000-05:00", "2024-01-02T03:04:05-05:00"},
		{"2024-01-02T03:04:05.1234567Z", "2024-01-02T03:04:05.1234567Z"},
	}
	for _, ex := range examples {
		if !strings.Contains(string(doc), "`"+ex.in+"`") || !strings.Contains(string(doc), "`"+ex.want+"`") {
			t.Errorf("the document has no example %q -> %q: update the test", ex.in, ex.want)
		}
		got, err := JSON([]byte(`{"start":"` + ex.in + `"}`))
		if err != nil {
			t.Fatal(err)
		}
		if want := `{"start":"` + ex.want + `"}`; string(got) != want {
			t.Errorf("JSON(%q) = %s, want %s", ex.in, got, want)
		}
	}
	if !strings.Contains(string(doc), "`0.50` and `0.5`") {
		t.Error("the document has no example 0.50 -> 0.5: update the test")
	}
}

func TestJSON(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"decimal", `{"confidence": 0.50}`, `{"confidence":0.5}`},
		{"integer start", `{"start": 443, "end": 80}`, `{"end":80,"start":443}`},
		{"non-datetime string", `{"start":"2024-01-02T03:04:05+00:00x","title":"2024-01-02T03:04:05+00:00"}`,
			`{"start":"2024-01-02T03:04:05+00:00x","title":"2024-01-02T03:04:05+00:00"}`},
		{"datetime without a zone", `{"date":"2024-01-02T03:04:05.50"}`, `{"date":"2024-01-02T03:04:05.5"}`},
		{"negative zero offset", `{"end":"2024-01-02T03:04:05-00:00"}`, `{"end":"2024-01-02T03:04:05Z"}`},
		{"nested datetime", `{"a":[{"last-modified":"2024-01-02T03:04:05.0Z"}]}`, `{"a":[{"last-modified":"2024-01-02T03:04:05Z"}]}`},
		{"array order", `[3,1,2]`, `[3,1,2]`},
		{"whitespace", " {\n \"b\" : [ ] , \"a\" : null }\n", `{"a":null,"b":[]}`},
		{"string escapes", `{"s":"a\"b\\c\n\u0001\u007fé\/"}`, "{\"s\":\"a\\\"b\\\\c\\n\\u0001\x7fé/\"}"},
		{"large number", `[1e21, 1E-7, 100000, 1.0, -0, 0.000001, 123456789012345680000]`,
			`[1e+21,1e-7,100000,1,0,0.000001,123456789012345680000]`},
		// U+FF5E is the code unit FF5E. U+1F600 is the code units D83D DE00, so it sorts first.
		{"utf-16 key order", "{\"～\":1,\"\U0001f600\":2,\"a\":3}", "{\"a\":3,\"\U0001f600\":2,\"～\":1}"},
	}
	for _, tt := range tests {
		got, err := JSON([]byte(tt.in))
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		if string(got) != tt.want {
			t.Errorf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}

func TestCanonicalErrors(t *testing.T) {
	tests := []struct{ name, in string }{
		{"duplicate key", `{"a":1,"a":2}`},
		{"nested duplicate key", `{"x":[{"a":1,"a":1}]}`},
		{"not json", `{"a":`},
		{"data after the value", `{} {}`},
		{"invalid UTF-8", "{\"a\":\"\xff\"}"},
		{"number out of range", `1e999`},
	}
	for _, tt := range tests {
		if got, err := JSON([]byte(tt.in)); err == nil {
			t.Errorf("%s: got %s, want an error", tt.name, got)
		}
	}
}
