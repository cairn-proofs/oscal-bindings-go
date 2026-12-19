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

package oscalerr

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFileReadsAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.json")
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "{}" {
		t.Errorf("ReadFile = %q, want %q", got, "{}")
	}
}

func TestReadFileMissingPathIsNotFound(t *testing.T) { // ERR-006.01, ERR-006.02
	path := filepath.Join(t.TempDir(), "missing.json")
	_, err := ReadFile(path)
	if err == nil {
		t.Fatal("ReadFile gave no error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = false for %v", err)
	}
	if errors.Is(err, ErrParse) {
		t.Errorf("errors.Is(err, ErrParse) = true for %v", err)
	}
	if errors.Is(err, ErrRead) {
		t.Errorf("errors.Is(err, ErrRead) = true for %v", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("message %q does not name the path %q", err.Error(), path)
	}
}

// requireReadError checks that err is a read error for path, as [ERR-012] says.
func requireReadError(t *testing.T, path string, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("ReadFile gave no error")
	}
	if !errors.Is(err, ErrRead) {
		t.Errorf("errors.Is(err, ErrRead) = false for %v", err)
	}
	if errors.Is(err, ErrParse) {
		t.Errorf("errors.Is(err, ErrParse) = true for %v", err)
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = true for %v", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("message %q does not name the path %q", err.Error(), path)
	}
}

func TestReadFileDirectoryIsAReadError(t *testing.T) { // ERR-012.01, ERR-012.03
	path := t.TempDir()
	_, err := ReadFile(path)
	requireReadError(t, path, err)
}

func TestReadFileWithoutPermissionIsAReadError(t *testing.T) { // ERR-012.02
	if os.Geteuid() == 0 {
		t.Skip("the user id 0 can read each file")
	}
	path := filepath.Join(t.TempDir(), "secret.json")
	if err := os.WriteFile(path, []byte("{}"), 0o000); err != nil {
		t.Fatal(err)
	}
	_, err := ReadFile(path)
	requireReadError(t, path, err)
}

func TestReadFileSymbolicLinkLoopIsAReadError(t *testing.T) { // ERR-012.03
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if err := os.Symlink(b, a); err != nil {
		t.Skipf("the platform cannot make a symbolic link: %v", err)
	}
	if err := os.Symlink(a, b); err != nil {
		t.Fatal(err)
	}
	_, err := ReadFile(a)
	requireReadError(t, a, err)
}
