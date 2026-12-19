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
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// pinnedArchive opens the pinned archive.
func pinnedArchive(t *testing.T) fs.FS {
	t.Helper()
	src, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := src.Open()
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

// copyRecord makes a module root with a copy of the committed record, in which PRS-005 is stale.
func copyRecord(t *testing.T) (root string, record string) {
	t.Helper()
	text, err := os.ReadFile("../../../openspec/traceability.json")
	if err != nil {
		t.Fatal(err)
	}
	root = t.TempDir()
	record = filepath.Join(root, "openspec", "traceability.json")
	if err := os.MkdirAll(filepath.Dir(record), 0o755); err != nil {
		t.Fatal(err)
	}
	stale := strings.Replace(string(text), `"PRS-005": "implemented"`, `"PRS-005": "not-implemented"`, 1)
	if err := os.WriteFile(record, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, record
}

// The command writes the derived statuses, and a second run does not change the record (RST-005.01, RST-005.02).
func TestUpdateIsIdempotent(t *testing.T) {
	root, record := copyRecord(t)
	archive := pinnedArchive(t)
	var out, errOut bytes.Buffer
	if err := update(archive, root, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(first), `"PRS-005": "implemented"`) {
		t.Errorf("PRS-005 is not implemented after the run")
	}
	if !strings.Contains(out.String(), "PRR-053: not-implemented It has no passing corpus case") {
		t.Errorf("stdout = %q, want a line with the reason of PRR-053", out.String())
	}
	if err := update(archive, root, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Error("a second run changed the record")
	}
}

// A record without the member requirements gives an error, and the command writes nothing.
func TestUpdateWritesNothingWhenTheRecordCannotBeRewritten(t *testing.T) {
	root := t.TempDir()
	record := filepath.Join(root, "openspec", "traceability.json")
	text := []byte("{\n  \"corpus\": {\"failed\": [], \"expected\": []}\n}\n")
	if err := os.MkdirAll(filepath.Dir(record), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(record, text, 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	err := update(pinnedArchive(t), root, &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "no top-level member requirements") {
		t.Fatalf("update error = %v, want one about the missing member", err)
	}
	after, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(text, after) {
		t.Error("the record changed")
	}
}

// A directive problem gives an error, prints the problem, and writes nothing.
func TestUpdateWritesNothingForADirectiveProblem(t *testing.T) {
	root, record := copyRecord(t)
	before, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	bad := "package x\n\nimport \"testing\"\n\n// TestBad names a scenario that does not exist.\n//\n//spec:proves PRS-024.99\nfunc TestBad(t *testing.T) {}\n"
	if err := os.WriteFile(filepath.Join(root, "bad_test.go"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := update(pinnedArchive(t), root, &out, &errOut); err == nil {
		t.Fatal("update = nil, want an error")
	}
	if !strings.Contains(errOut.String(), "bad_test.go:7: PRS-024.99 is not a scenario") {
		t.Errorf("stderr = %q, want the problem", errOut.String())
	}
	after, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("the record changed")
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
}

// TestUpdateKeepsNotOfferedStatuses checks the command boundary of RST-006.04: update derives the statuses from the
// pinned archive and writes them, and each conditional requirement of a feature that this binding does not offer
// keeps the not-offered status of the record.
func TestUpdateKeepsNotOfferedStatuses(t *testing.T) {
	root, record := copyRecord(t)
	var out, errOut bytes.Buffer
	if err := update(pinnedArchive(t), root, &out, &errOut); err != nil {
		t.Fatalf("update: %v\nstderr = %s", err, errOut.String())
	}
	text, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Requirements map[string]string `json:"requirements"`
	}
	if err := json.Unmarshal(text, &got); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"REF-012", "SRF-020"} {
		if got.Requirements[id] != "not-offered" {
			t.Errorf("%s = %q, want not-offered", id, got.Requirements[id])
		}
	}
	// The binding offers YAML, so the YAML requirements have evidence and derive implemented.
	for _, id := range []string{"YML-001", "YML-002", "YML-003", "YML-004", "YML-005",
		"YML-006", "YML-007", "YML-008", "YML-009", "YML-010"} {
		if got.Requirements[id] != "implemented" {
			t.Errorf("%s = %q, want implemented", id, got.Requirements[id])
		}
	}
}
