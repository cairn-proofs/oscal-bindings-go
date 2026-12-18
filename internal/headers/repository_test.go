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

package headers

import (
	"bytes"
	"testing"
)

// TestRepositoryHeaders runs the check over this repository, so that go test ./... fails when a tracked owned file
// lacks the header, when a third-party file claims the company line, or when the ignore-revs file has a bad line.
func TestRepositoryHeaders(t *testing.T) {
	root, err := RepoRoot(".")
	if err != nil {
		t.Fatalf("cannot find the repository root: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run(root, false, &stdout, &stderr); code != 0 {
		t.Fatalf("header check exited with %d\n%s%s", code, stdout.String(), stderr.String())
	}
}
