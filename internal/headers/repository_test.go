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
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// hasCheckout reports whether dir lies inside a directory that holds a .git entry. The module zip that the release
// tests has none, because the zip holds only the files of the module.
func hasCheckout(dir string) bool {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	for {
		if _, err := os.Lstat(filepath.Join(abs, ".git")); err == nil {
			return true
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return false
		}
		abs = parent
	}
}

// TestRepositoryHeaders runs the check over this repository, so that go test ./... fails when a tracked owned file
// lacks the header, when a third-party file claims the company line, or when the ignore-revs file has a bad line.
//
// The check reads the files that git tracks, so it skips when the tree has no git checkout, as in the module zip that
// the release workflow extracts and tests.
func TestRepositoryHeaders(t *testing.T) {
	if !hasCheckout(".") {
		t.Skip("no git checkout above this directory, as in the extracted module zip")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatalf("git is not on the path: %v", err)
	}
	root, err := RepoRoot(".")
	if err != nil {
		t.Fatalf("cannot find the repository root: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run(root, false, &stdout, &stderr); code != 0 {
		t.Fatalf("header check exited with %d\n%s%s", code, stdout.String(), stderr.String())
	}
}
