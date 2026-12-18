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
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/mod/module"
	"golang.org/x/mod/sumdb/dirhash"
	modzip "golang.org/x/mod/zip"
)

// git runs git in dir with a fixed identity and fails the test on an error. It
// returns the trimmed stdout.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{
		"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false",
	}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestZip runs the command "zip" on a temporary Git repository. The repository
// has go.mod, a tracked file, an untracked file, an ignored file and a nested
// module. The test checks which files the zip holds and its SHA-256, module
// and go.mod hashes.
func TestZip(t *testing.T) {
	const (
		path = "example.com/m"
		tag  = "v0.1.0"
	)
	gomod := "module " + path + "\n\ngo 1.26\n"
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	writeFile(t, repo, "go.mod", gomod)
	writeFile(t, repo, "a.go", "package m\n")
	writeFile(t, repo, "nested/go.mod", "module example.com/nested\n\ngo 1.26\n")
	writeFile(t, repo, "nested/n.go", "package nested\n")
	// The ignore rule is in .git/info/exclude, so .gitignore is not a tracked file.
	writeFile(t, repo, ".git/info/exclude", "ignored.txt\n")
	git(t, repo, "add", "go.mod", "a.go", "nested")
	git(t, repo, "commit", "-q", "-m", "init")
	sha := git(t, repo, "rev-parse", "HEAD")
	writeFile(t, repo, "untracked.txt", "x\n")
	writeFile(t, repo, "ignored.txt", "x\n")

	out := filepath.Join(t.TempDir(), "m.zip")
	var stdout, stderr bytes.Buffer
	args := []string{"zip", "-repo", repo, "-rev", sha, "-version", tag, "-out", out}
	if got := run(args, &stdout, &stderr); got != 0 {
		t.Fatalf("run = %d, stderr %q", got, stderr.String())
	}

	// The zip holds the tracked files of the module only.
	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	zr.Close()
	slices.Sort(names)
	want := []string{path + "@" + tag + "/a.go", path + "@" + tag + "/go.mod"}
	if !slices.Equal(names, want) {
		t.Fatalf("zip entries = %q; want %q", names, want)
	}

	// The output lines are sha256, h1 and gomod_h1, in this order.
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("stdout = %q; want 3 lines", stdout.String())
	}
	got := map[string]string{}
	for i, key := range []string{"sha256=", "h1=", "gomod_h1="} {
		v, ok := strings.CutPrefix(lines[i], key)
		if !ok {
			t.Fatalf("line %d = %q; want prefix %q", i, lines[i], key)
		}
		got[strings.TrimSuffix(key, "=")] = v
	}

	wantSHA, err := fileSHA256(out)
	if err != nil {
		t.Fatal(err)
	}
	if got["sha256"] != wantSHA {
		t.Errorf("sha256 = %s; want %s", got["sha256"], wantSHA)
	}

	mv := module.Version{Path: path, Version: tag}
	dir := t.TempDir()
	if err := modzip.Unzip(dir, mv, out); err != nil {
		t.Fatal(err)
	}
	wantH1, err := dirhash.HashDir(dir, path+"@"+tag, dirhash.Hash1)
	if err != nil {
		t.Fatal(err)
	}
	if got["h1"] != wantH1 {
		t.Errorf("h1 = %s; want %s", got["h1"], wantH1)
	}
	wantGoMod, err := dirhash.Hash1([]string{"go.mod"}, func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(gomod)), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["gomod_h1"] != wantGoMod {
		t.Errorf("gomod_h1 = %s; want %s", got["gomod_h1"], wantGoMod)
	}
}

// TestZipFailureRemovesOutput checks that a failed build leaves no zip file.
func TestZipFailureRemovesOutput(t *testing.T) {
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	writeFile(t, repo, "go.mod", "module example.com/m\n\ngo 1.26\n")
	git(t, repo, "add", "go.mod")
	git(t, repo, "commit", "-q", "-m", "init")

	out := filepath.Join(t.TempDir(), "m.zip")
	var stdout, stderr bytes.Buffer
	args := []string{"zip", "-repo", repo, "-rev", "no-such-revision", "-version", "v0.1.0", "-out", out}
	if got := run(args, &stdout, &stderr); got != exitFailure {
		t.Fatalf("run = %d; want %d", got, exitFailure)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("the zip file exists after a failure: %v", err)
	}
	if !strings.HasPrefix(stderr.String(), "releasetool: ") {
		t.Errorf("stderr = %q; want the prefix %q", stderr.String(), "releasetool: ")
	}
}
