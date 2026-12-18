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
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/sumdb/dirhash"
	modzip "golang.org/x/mod/zip"
)

// zipArgs holds the flags of "releasetool zip".
type zipArgs struct {
	repo    string // Directory of the Git repository, which holds go.mod at its root.
	rev     string // Git revision whose tree goes into the zip.
	version string // Module version, with the leading "v", that names the zip entries.
	out     string // Path of the zip file to create.
}

// runZip implements "releasetool zip". It parses args, builds the zip, and
// writes the three result lines of [buildZip] to stdout.
func runZip(args []string, stdout io.Writer) error {
	var a zipArgs
	fs := flag.NewFlagSet("zip", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&a.repo, "repo", "", "directory of the Git repository")
	fs.StringVar(&a.rev, "rev", "", "Git revision to archive")
	fs.StringVar(&a.version, "version", "", "module version, such as v0.1.0")
	fs.StringVar(&a.out, "out", "", "path of the zip file")
	if err := fs.Parse(args); err != nil {
		return usagef("zip: %v", err)
	}
	if fs.NArg() != 0 || a.repo == "" || a.rev == "" || a.version == "" || a.out == "" {
		return usagef("usage: releasetool zip -repo DIR -rev SHA -version TAG -out FILE")
	}
	lines, err := buildZip(a)
	if err != nil {
		return err
	}
	_, err = io.WriteString(stdout, lines)
	return err
}

// buildZip creates the module zip of a.rev in a.out and returns its hashes as
// three lines in the form of $GITHUB_OUTPUT:
//
//	sha256=<hex SHA-256 of the zip file>
//	h1=<h1: hash of the module, as in a go.sum line>
//	gomod_h1=<h1: hash of go.mod, as in a go.sum line with the /go.mod suffix>
//
// The module path comes from go.mod of the Git tree of a.rev. The zip holds the
// files of that tree, filtered by the Go module zip rules, so it holds no
// untracked file, no ignored file and no nested module. This is the tree that
// the Go module proxy reads for the tag. When any step fails, buildZip removes
// a.out, so the caller never finds a partial zip.
func buildZip(a zipArgs) (lines string, err error) {
	defer func() {
		if err != nil {
			os.Remove(a.out)
		}
	}()

	gomod, err := gitShowBlob(a.repo, a.rev, "go.mod")
	if err != nil {
		return "", err
	}
	path := modfile.ModulePath(gomod)
	if path == "" {
		return "", errors.New("go.mod has no module path")
	}
	mv := module.Version{Path: path, Version: a.version}

	f, err := os.Create(a.out)
	if err != nil {
		return "", err
	}
	err = modzip.CreateFromVCS(f, mv, a.repo, a.rev, "")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}

	sum, err := fileSHA256(a.out)
	if err != nil {
		return "", err
	}
	h1, err := dirhash.HashZip(a.out, dirhash.Hash1)
	if err != nil {
		return "", err
	}
	gomodH1, err := zipGoModHash(a.out, mv)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("sha256=%s\nh1=%s\ngomod_h1=%s\n", sum, h1, gomodH1), nil
}

// gitShowBlob reads name from the Git tree of rev in repo. It uses Git, not the
// working tree, so the result belongs to the same revision as the zip.
func gitShowBlob(repo, rev, name string) ([]byte, error) {
	cmd := exec.Command("git", "-C", repo, "show", rev+":"+name)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git show %s:%s: %w: %s", rev, name, err, out)
	}
	return out, nil
}

// fileSHA256 returns the lowercase hex SHA-256 hash of the file at path.
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// zipGoModHash returns the h1: hash that cmd/go writes in go.sum for the
// go.mod file of mv. It reads the go.mod entry of the zip at zipPath, and
// hashes it under the name "go.mod", as cmd/go does for the go.mod file that
// it gets from the proxy. It returns an error when the zip has no such entry.
func zipGoModHash(zipPath string, mv module.Version) (string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	name := mv.Path + "@" + mv.Version + "/go.mod"
	for _, e := range zr.File {
		if e.Name != name {
			continue
		}
		return dirhash.Hash1([]string{"go.mod"}, func(string) (io.ReadCloser, error) {
			return e.Open()
		})
	}
	return "", fmt.Errorf("the zip has no entry %s", name)
}
