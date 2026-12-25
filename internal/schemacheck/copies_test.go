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

package schemacheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/gen"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// pinnedArchive opens the pinned archive.
func pinnedArchive(t *testing.T) fs.FS {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

// compareCopy returns an error that names the copy when the copy has other bytes than its file in the archive.
func compareCopy(archive fs.FS, name, path string, copy []byte) error {
	want, err := fs.ReadFile(archive, path)
	if err != nil {
		return fmt.Errorf("read %s from the archive: %w", path, err)
	}
	if !bytes.Equal(copy, want) {
		return fmt.Errorf("the copy %s differs from %s of the pinned archive", name, path)
	}
	return nil
}

func schemaPath() string { return "schemas/" + specpin.Release() + "/oscal_complete_schema.json" }

func namesPath() string { return "manifest/" + specpin.Release() + "/names.json" }

func requirementsPath() string { return "openspec/requirements.json" }

// TestCopiesHaveTheBytesOfTheArchive tests [SCC-001.01] and [SCC-008.01].
func TestCopiesHaveTheBytesOfTheArchive(t *testing.T) {
	archive := pinnedArchive(t)
	if err := compareCopy(archive, "oscal_complete_schema.json", schemaPath(), schemaJSON); err != nil {
		t.Error(err)
	}
	if err := compareCopy(archive, "names.json", namesPath(), namesJSON); err != nil {
		t.Error(err)
	}
	if err := compareCopy(archive, "requirements.json", requirementsPath(), requirementsJSON); err != nil {
		t.Error(err)
	}
}

// TestCopyThatDiffersNamesTheCopy tests [SCC-001.02] and [SCC-008.02]: one changed byte fails the comparison and names the copy.
func TestCopyThatDiffersNamesTheCopy(t *testing.T) {
	archive := pinnedArchive(t)
	cases := []struct {
		name, path string
		copy       []byte
	}{
		{"oscal_complete_schema.json", schemaPath(), schemaJSON},
		{"names.json", namesPath(), namesJSON},
		{"requirements.json", requirementsPath(), requirementsJSON},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			changed := bytes.Clone(c.copy)
			changed[len(changed)/2] ^= 1
			err := compareCopy(archive, c.name, c.path, changed)
			if err == nil {
				t.Fatal("a copy with one changed byte passed the comparison")
			}
			if !strings.Contains(err.Error(), c.name) {
				t.Errorf("the error does not name the copy %s: %v", c.name, err)
			}
		})
	}
}

// TestCopiesAreTheCheckedInputsOfTheGenerator runs the manifest checks of the generator on the archive and compares
// each copy with the input that the generator checked. The consumer rules of the manifest [NAM-003], [NAM-012],
// [NAM-021], [NAM-022] and the hash of the schema [NAM-002.03] then apply to the copies.
func TestCopiesAreTheCheckedInputsOfTheGenerator(t *testing.T) {
	in, err := gen.ReadInputs(pinnedArchive(t), specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gen.CheckManifest(in, specpin.Release()); err != nil {
		t.Fatalf("the manifest of the pinned archive fails the checks of the generator: %v", err)
	}
	if !bytes.Equal(namesJSON, in.Manifest) {
		t.Error("the copy names.json differs from the manifest that the generator checked")
	}
	if !bytes.Equal(schemaJSON, in.Schema) {
		t.Error("the copy oscal_complete_schema.json differs from the schema that the generator checked")
	}
}

// TestManifestWithAnotherFormatFailsTheChecks checks that a copy of the manifest with format 2 fails the checks that the
// test above runs, so a pin move to a new manifest format fails the test.
func TestManifestWithAnotherFormatFailsTheChecks(t *testing.T) {
	in, err := gen.ReadInputs(pinnedArchive(t), specpin.Release())
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(namesJSON, &m); err != nil {
		t.Fatal(err)
	}
	m["format"] = json.RawMessage("2")
	in.Manifest, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gen.CheckManifest(in, specpin.Release()); err == nil {
		t.Fatal("a manifest with format 2 passed the checks of the generator")
	}
}
