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

// Package specpin holds the one pin of the spec artifact that this binding uses.
package specpin

import (
	"fmt"
	"strings"
)

const (
	// Version is the pinned version of the spec artifact.
	Version = "0.13.0+oscal.1.2.3"

	// SHA256 is the hash of the release archive of the pinned version.
	SHA256 = "753f001dc6403294e017cae1d73bf0544cb7346fcd64e32a94968e688b89dfde"

	// ArchiveURL is the download URL of the release archive.
	ArchiveURL = "https://github.com/cairn-proofs/oscal-bindings-specs/releases/download/v0.13.0%2Boscal.1.2.3/" +
		"oscal-bindings-specs-0.13.0%2Boscal.1.2.3.tar.gz"
)

const buildMetadataPrefix = "+oscal."

// Release returns the OSCAL release of the pinned version.
func Release() string {
	release, err := ReleaseOf(Version)
	if err != nil {
		panic(err)
	}
	return release
}

// ReleaseOf returns the OSCAL release in the build metadata of version.
func ReleaseOf(version string) (string, error) {
	_, release, found := strings.Cut(version, buildMetadataPrefix)
	if !found || release == "" {
		return "", fmt.Errorf("specpin: version %q has no %q build metadata", version, buildMetadataPrefix)
	}
	return release, nil
}
