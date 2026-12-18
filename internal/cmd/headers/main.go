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

// Command headers checks that every owned source file of the repository starts with the license header, or with -fix
// inserts the header into the files that have none.
//
// Run it in the repository or below it. It lists the tracked files with "git ls-files", so that untracked and ignored
// files never count, and it makes no network call. Without -fix it writes nothing. With -fix it writes the header into
// each owned file that has no header marker, and leaves every other file alone.
//
// The command exits with status 1 and prints the failing paths and the expected header when a file fails the check,
// when an owned file has a marker but a different header, when a third-party file contains the owner line, when a
// line of .git-blame-ignore-revs is malformed, or when git or a file cannot be read.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/cairn-proofs/oscal-bindings-go/internal/headers"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run parses args, finds the repository root from the working directory, and runs the check or the fix. It returns the
// exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("headers", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fix := fs.Bool("fix", false, "insert the license header into owned files that have no header marker")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "headers: unexpected arguments")
		return 2
	}
	root, err := headers.RepoRoot(".")
	if err != nil {
		fmt.Fprintf(stderr, "headers: %v\n", err)
		return 1
	}
	return headers.Run(root, *fix, stdout, stderr)
}
