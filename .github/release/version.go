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
