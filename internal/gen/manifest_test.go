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

package gen

import (
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

func TestPinnedManifestPasses(t *testing.T) {
	m, err := CheckManifest(pinnedInputs(t), specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	if got := len(m.Entries); got != 244 {
		t.Errorf("entries = %d, want 244", got)
	}
}

// Each case edits the pinned manifest and expects the failure of one check of [MGN-007]. The case for an unsupported
// format shows that a consumer rejects the manifest, and that it reports the format and no other failure.
//
//spec:proves GEN-001.01 GEN-003.02
func TestManifestChecks(t *testing.T) {
	release := specpin.Release()
	other := strings.Repeat("0", 64)
	cases := []struct {
		name     string // scenario
		edit     func(m map[string]any)
		contains []string
		excludes []string
	}{
		{
			name: "MGN-007.01 unsupported format stops the other checks",
			edit: func(m map[string]any) {
				m["format"] = 2
				m["unknown-member"] = true
			},
			contains: []string{"format 2 is not supported"},
			excludes: []string{"unknown-member", "additional", "names.json at"},
		},
		{
			name: "MGN-007.02 unknown member and schema file name with a slash",
			edit: func(m map[string]any) {
				m["unknown-member"] = true
				m["schema"].(map[string]any)["file"] = "dir/schema.json"
			},
			contains: []string{"unknown-member", "/schema/file"},
		},
		{
			name: "MGN-007.03 manifest of another release",
			edit: func(m map[string]any) {
				m["oscal-release"] = "9.9.9"
			},
			contains: []string{"9.9.9", release},
		},
		{
			name: "MGN-012.01 wrong schema hash",
			edit: func(m map[string]any) {
				m["schema"].(map[string]any)["sha256"] = other
			},
			contains: []string{other},
		},
		{
			name: "NAM-003 duplicate name and missing reference",
			edit: func(m map[string]any) {
				es := entries(m)
				es[1]["name"] = es[0]["name"]
				entryNamed(t, m, "MappingCollectionMappings")["item"] = "NoSuchType"
			},
			contains: []string{"more than one entry", "NoSuchType"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := editManifest(t, pinnedInputs(t), tc.edit)
			m, err := CheckManifest(in, release)
			if err == nil || m != nil {
				t.Fatalf("CheckManifest = %v, %v, want an error and no manifest", m, err)
			}
			for _, want := range tc.contains {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error does not contain %q:\n%v", want, err)
				}
			}
			for _, bad := range tc.excludes {
				if strings.Contains(err.Error(), bad) {
					t.Errorf("error contains %q:\n%v", bad, err)
				}
			}
		})
	}
}

func TestManifestWrongHashNamesBothHashes(t *testing.T) { // MGN-012.01
	in := pinnedInputs(t)
	in.Schema = append(append([]byte{}, in.Schema...), '\n')
	_, err := CheckManifest(in, specpin.Release())
	if err == nil {
		t.Fatal("CheckManifest succeeded, want an error")
	}
	if !strings.Contains(err.Error(), "384324105c7a817af0f65b120a963146caa0e0d55d969cf0daf60e063b87a206") {
		t.Errorf("error does not name the recorded hash:\n%v", err)
	}
}

// A manifest entry with a name that is not a Go identifier makes the manifest invalid, and the generator gets no
// manifest from it.
//
//spec:proves GEN-004.01
func TestManifestNameWithNonIdentifierCharacterIsInvalid(t *testing.T) {
	for _, name := range []string{"Bad-Name", "Bad Name", `Bad"Name`} {
		t.Run(name, func(t *testing.T) {
			in := editManifest(t, pinnedInputs(t), func(m map[string]any) {
				entryNamed(t, m, "Action")["name"] = name
			})
			m, err := CheckManifest(in, specpin.Release())
			if err == nil || m != nil {
				t.Fatalf("CheckManifest = %v, %v, want an error and no manifest", m, err)
			}
			if !strings.Contains(err.Error(), "/types/") {
				t.Errorf("the error does not name the entry that is invalid:\n%v", err)
			}
		})
	}
}
