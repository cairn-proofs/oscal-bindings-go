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

// Command releasetool is the helper of the release workflow
// (.github/workflows/release.yml). It checks a release version and builds the
// module zip that the release tests, hashes and publishes.
//
// Usage:
//
//	releasetool version TAG
//	releasetool zip -repo DIR -rev SHA -version TAG -out FILE
//
// Each error goes to stderr with the prefix "releasetool:". The exit status is
// 0 on success, 1 when the command fails, and 2 for a usage error.
//
// This directory is a nested module, so the Go module zip rules leave it out
// of the published module, and "go test ./..." of the root module does not
// run it.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// Exit statuses of the command.
const (
	exitFailure = 1 // The command ran and failed.
	exitUsage   = 2 // The arguments are wrong.
)

// usageError is an error in the arguments of a command. [run] maps it to
// [exitUsage] instead of [exitFailure].
type usageError struct{ msg string }

// Error returns the message of the usage error.
func (e *usageError) Error() string { return e.msg }

// usagef returns a [usageError] with a formatted message.
func usagef(format string, args ...any) error {
	return &usageError{msg: fmt.Sprintf(format, args...)}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command that args name, and returns the exit status. It
// writes the result of the command to stdout, and each error to stderr with the
// prefix "releasetool:". It does not call [os.Exit], so tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	err := dispatch(args, stdout)
	if err == nil {
		return 0
	}
	fmt.Fprintf(stderr, "releasetool: %v\n", err)
	if _, ok := errors.AsType[*usageError](err); ok {
		return exitUsage
	}
	return exitFailure
}

func dispatch(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return usagef("usage: releasetool version TAG | zip -repo DIR -rev SHA -version TAG -out FILE")
	}
	switch args[0] {
	case "version":
		return runVersion(args[1:])
	case "zip":
		return runZip(args[1:], stdout)
	default:
		return usagef("unknown command %q", args[0])
	}
}
