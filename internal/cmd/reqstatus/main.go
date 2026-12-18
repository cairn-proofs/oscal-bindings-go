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

// Command reqstatus writes the derived status of each requirement into the member requirements of
// openspec/traceability.json, and prints each not-implemented requirement with its reason [RST-005].
//
// Run it in the module root or below it, after the refresh of the member corpus. It then needs the binding checker with
// --write to refresh the badge. The command reads the pinned archive, the record and the test sources, and it changes no
// member of the record other than requirements.
//
// The command exits with status 1 and writes nothing when a directive of a test does not follow [RST-001], when the
// pinned archive or the record cannot be read, or when the record has no member corpus.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/reqstatus"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// recordPath is the traceability record, relative to the module root.
const recordPath = "openspec/traceability.json"

func main() {
	if err := run(os.Stdout, os.Stderr); err != nil {
		// The errors of internal/reqstatus already have the prefix.
		fmt.Fprintln(os.Stderr, "reqstatus:", strings.TrimPrefix(err.Error(), "reqstatus: "))
		os.Exit(1)
	}
}

// run opens the pinned archive, finds the module root from the working directory, and calls update.
func run(stdout, stderr io.Writer) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	src, err := specartifact.Pinned()
	if err != nil {
		return err
	}
	archive, err := src.Open()
	if err != nil {
		return err
	}
	return update(archive, root, stdout, stderr)
}

// update derives the statuses from the archive, the record and the test sources below root, and writes them into the
// record. It prints each problem of a directive to stderr and returns an error, with no write, when there is one.
// Otherwise it prints each not-implemented requirement and its reason to stdout. The record keeps its bytes when the
// statuses do not change.
func update(archive fs.FS, root string, stdout, stderr io.Writer) error {
	in, problems, err := reqstatus.Load(archive, root)
	if err != nil {
		return err
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(stderr, p)
		}
		return fmt.Errorf("%d directive problem(s). The record is not changed", len(problems))
	}
	results := reqstatus.Derive(in)

	name := filepath.Join(root, filepath.FromSlash(recordPath))
	text, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	out, err := reqstatus.Rewrite(text, reqstatus.Statuses(results))
	if err != nil {
		return err
	}
	if !bytes.Equal(out, text) {
		// Git holds the earlier version, so a failed write is recoverable.
		if err := os.WriteFile(name, out, 0o644); err != nil {
			return err
		}
	}
	for _, r := range results {
		if r.Status == reqstatus.NotImplemented {
			fmt.Fprintf(stdout, "%s: %s %s\n", r.ID, r.Status, r.Reason)
		}
	}
	return nil
}

// moduleRoot finds the directory with go.mod, from the working directory upward.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod in the working directory or above")
		}
		dir = parent
	}
}
