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

package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestVersion checks each rule of the command "version" through [run], so the
// test also covers the exit status and the stderr prefix.
func TestVersion(t *testing.T) {
	tests := []struct {
		tag  string
		want string // Empty means the tag passes; else a substring of stderr.
	}{
		{"v0.1.0", ""},
		{"v1.2.3", ""},
		{"v0.1.0-rc.1", ""},
		{"0.1.0", "0.1.0 is not a semantic version"},
		{"vv0.1.0", "vv0.1.0 is not a semantic version"},
		{"v0.1", "v0.1 is not canonical, use v0.1.0"},
		{"v0.1.0+x", "v0.1.0+x has build metadata, which a Go module version cannot have"},
	}
	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := run([]string{"version", tc.tag}, &stdout, &stderr)
			if tc.want == "" {
				if got != 0 || stderr.Len() != 0 {
					t.Fatalf("run = %d, stderr %q; want pass", got, stderr.String())
				}
				return
			}
			if got != exitFailure {
				t.Fatalf("run = %d; want %d", got, exitFailure)
			}
			if want := "releasetool: " + tc.want; !strings.Contains(stderr.String(), want) {
				t.Fatalf("stderr = %q; want it to contain %q", stderr.String(), want)
			}
		})
	}
}

// TestUsage checks that a wrong argument list gives the usage status.
func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}, {"version"}, {"version", "a", "b"}, {"zip"}} {
		var stdout, stderr bytes.Buffer
		if got := run(args, &stdout, &stderr); got != exitUsage {
			t.Errorf("run(%q) = %d; want %d", args, got, exitUsage)
		}
	}
}
