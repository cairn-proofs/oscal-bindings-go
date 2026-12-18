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

package iregexp

import (
	"encoding/json"
	"io/fs"
	"strconv"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// TestManifestPatternsMap tests [IRX-005.05]: each pattern of a matches entry of the pinned manifest maps to a matcher.
func TestManifestPatternsMap(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(archive, "manifest/"+specpin.Release()+"/constraints.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Entries []struct {
			ID      string `json:"id"`
			Kind    string `json:"kind"`
			Pattern string `json:"pattern"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	patterns := map[string]bool{}
	for _, e := range manifest.Entries {
		if e.Kind != "matches" {
			continue
		}
		if e.Pattern == "" {
			t.Errorf("the matches entry %s has no pattern", e.ID)
			continue
		}
		patterns[e.Pattern] = true
	}
	if len(patterns) == 0 {
		t.Fatal("the manifest has no matches entry, so the test checks nothing")
	}
	for pattern := range patterns {
		re, err := Compile(pattern)
		if err != nil {
			t.Errorf("the pattern %q does not map: %v", pattern, err)
			continue
		}
		if strings.HasPrefix(pattern, "[0-9a-fA-F]{") && strings.HasSuffix(pattern, "}") {
			checkHashPattern(t, pattern, re.MatchString)
		}
	}
}

// checkHashPattern checks a pattern of the form [0-9a-fA-F]{N}: it accepts N hex digits, and rejects N-1 and N+1.
func checkHashPattern(t *testing.T, pattern string, match func(string) bool) {
	t.Helper()
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(pattern, "[0-9a-fA-F]{"), "}"))
	if err != nil {
		t.Errorf("the hash pattern %q has no count: %v", pattern, err)
		return
	}
	hex := strings.Repeat("aF0", n)[:n]
	if !match(hex) {
		t.Errorf("the pattern %q rejects %d hex digits", pattern, n)
	}
	if match(hex[:n-1]) {
		t.Errorf("the pattern %q accepts %d hex digits", pattern, n-1)
	}
	if match(hex + "a") {
		t.Errorf("the pattern %q accepts %d hex digits", pattern, n+1)
	}
	if match(hex[:n-1] + "g") {
		t.Errorf("the pattern %q accepts a character that is not a hex digit", pattern)
	}
}
