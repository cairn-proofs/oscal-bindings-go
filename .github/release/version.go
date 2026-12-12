package main

import (
	"fmt"

	"golang.org/x/mod/semver"
)

// runVersion implements "releasetool version TAG". It expects exactly one
// argument and returns an error when [checkVersion] rejects it.
func runVersion(args []string) error {
	if len(args) != 1 {
		return usagef("usage: releasetool version TAG")
	}
	return checkVersion(args[0])
}

// checkVersion reports whether tag is a version that the Go module proxy
// accepts as a module version. This is a Go module rule, not a version policy:
// a tag that the proxy rejects stays in the repository for good, so the release
// must refuse it before it creates the tag. checkVersion does not check the
// major version.
//
// The rules apply in this order, and the first one that fails gives the error:
//
//  1. tag is a valid semantic version with a leading "v".
//  2. tag has no build metadata, which a Go module version cannot have.
//  3. tag is canonical. This rejects a short form such as "v0.1", which
//     [semver.IsValid] accepts.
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
