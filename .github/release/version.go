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
	"fmt"

	"golang.org/x/mod/semver"
)

func runVersion(args []string) error {
	if len(args) != 1 {
		return usagef("usage: releasetool version TAG")
	}
	return checkVersion(args[0])
}

// checkVersion reports whether tag follows the version rules of a Go module:
// a valid semantic version with a leading "v", no build metadata, and a
// canonical form. For example, it rejects the short form "v0.1", which
// [semver.IsValid] accepts. It does not set a version policy. The proxy keeps a
// module that it has served for good, so the release must refuse a bad tag
// before it creates it.
func checkVersion(tag string) error {
	if !semver.IsValid(tag) {
		return fmt.Errorf("%s is not a semantic version", tag)
	}
	if semver.Build(tag) != "" {
		return fmt.Errorf("%s has build metadata, which a Go module version cannot have", tag)
	}
	if canonical := semver.Canonical(tag); canonical != tag {
		return fmt.Errorf("%s is not canonical, use %s", tag, canonical)
	}
	return nil
}
