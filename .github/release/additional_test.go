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
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/mod/module"
)

func TestBuildZipRequiresGoMod(t *testing.T) {
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	writeFile(t, repo, "a.go", "package m\n")
	git(t, repo, "add", "a.go")
	git(t, repo, "commit", "-q", "-m", "init")
	sha := git(t, repo, "rev-parse", "HEAD")
	out := filepath.Join(t.TempDir(), "m.zip")
	if err := os.WriteFile(out, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := buildZip(zipArgs{repo: repo, rev: sha, version: "v0.1.0", out: out})
	if err == nil {
		t.Fatal("buildZip succeeded without go.mod")
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatalf("output still exists after failure: %v", statErr)
	}
}

func TestBuildZipRequiresModulePath(t *testing.T) {
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	writeFile(t, repo, "go.mod", "go 1.26\n")
	git(t, repo, "add", "go.mod")
	git(t, repo, "commit", "-q", "-m", "init")
	sha := git(t, repo, "rev-parse", "HEAD")
	out := filepath.Join(t.TempDir(), "m.zip")
	_, err := buildZip(zipArgs{repo: repo, rev: sha, version: "v0.1.0", out: out})
	if err == nil {
		t.Fatal("buildZip succeeded without a module path")
	}
	if !strings.Contains(err.Error(), "go.mod has no module path") {
		t.Fatalf("error = %q; want the module-path message", err)
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatalf("output exists after failure: %v", statErr)
	}
}

func TestBuildZipRejectsInvalidVersion(t *testing.T) {
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	writeFile(t, repo, "go.mod", "module example.com/m\n\ngo 1.26\n")
	git(t, repo, "add", "go.mod")
	git(t, repo, "commit", "-q", "-m", "init")
	sha := git(t, repo, "rev-parse", "HEAD")
	out := filepath.Join(t.TempDir(), "m.zip")
	_, err := buildZip(zipArgs{repo: repo, rev: sha, version: "v0.1", out: out})
	if err == nil {
		t.Fatal("buildZip accepted a non-canonical module version")
	}
	if !strings.Contains(err.Error(), "is not canonical") {
		t.Fatalf("error = %q; want the canonical-version message", err)
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatalf("output exists after failure: %v", statErr)
	}
}

func TestBuildZipUsesRevisionModulePath(t *testing.T) {
	const (
		oldPath = "example.com/old"
		newPath = "example.com/new"
		tag     = "v0.1.0"
	)
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	writeFile(t, repo, "go.mod", "module "+oldPath+"\n\ngo 1.26\n")
	writeFile(t, repo, "a.go", "package old\n")
	git(t, repo, "add", "go.mod", "a.go")
	git(t, repo, "commit", "-q", "-m", "init")
	sha := git(t, repo, "rev-parse", "HEAD")
	writeFile(t, repo, "go.mod", "module "+newPath+"\n\ngo 1.26\n")

	out := filepath.Join(t.TempDir(), "m.zip")
	if _, err := buildZip(zipArgs{repo: repo, rev: sha, version: tag, out: out}); err != nil {
		t.Fatalf("buildZip: %v", err)
	}
	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	want := []string{oldPath + "@" + tag + "/a.go", oldPath + "@" + tag + "/go.mod"}
	if !slices.Equal(names, want) {
		t.Fatalf("zip entries = %q; want entries of revision %s at %q", names, sha, oldPath)
	}
}

func TestZipGoModHashRequiresExpectedEntry(t *testing.T) {
	zipPath := filepath.Join(t.TempDir(), "m.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("example.com/other@v0.1.0/go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("module example.com/other\n")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = zipGoModHash(zipPath, module.Version{Path: "example.com/m", Version: "v0.1.0"})
	if err == nil {
		t.Fatal("zipGoModHash accepted a zip without the requested go.mod")
	}
	want := "the zip has no entry example.com/m@v0.1.0/go.mod"
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %q; want it to contain %q", err, want)
	}
}

func TestFileSHA256MissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.zip")
	sum, err := fileSHA256(path)
	if err == nil {
		t.Fatal("fileSHA256 succeeded for a missing file")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("error = %v; want os.ErrNotExist", err)
	}
	if sum != "" {
		t.Fatalf("sum = %q; want empty", sum)
	}
}
