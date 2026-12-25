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

package oscal_test

import (
	"testing"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
)

// versionText is a defined string type. An untyped string constant is assignable to it, but a constant of the named
// type string is not. The two assignments below therefore check that both version values are untyped constants.
type versionText string

const (
	_ versionText = oscal.OSCALRelease
	_ versionText = oscal.SpecArtifactVersion
)

// TestSpecArtifactVersionIsNextToOSCALRelease reads both version values through the one import of oscal/v1, as a
// consumer does, and checks that neither value is empty [VER-009.02]. The compile-time assignments above check the
// same form: each value is an untyped string constant.
func TestSpecArtifactVersionIsNextToOSCALRelease(t *testing.T) {
	if oscal.OSCALRelease == "" {
		t.Error("OSCALRelease is empty")
	}
	if oscal.SpecArtifactVersion == "" {
		t.Error("SpecArtifactVersion is empty")
	}
}
