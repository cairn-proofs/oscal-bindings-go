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

package reqstatus

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// smallArchive is a minimal spec artifact: two requirements, three scenarios and two corpus cases.
func smallArchive() fstest.MapFS {
	return fstest.MapFS{
		"openspec/requirements.json": {Data: []byte(`{"format":1,"requirements":[{"id":"PRS-024"},{"id":"SRF-021"}]}`)},
		"openspec/specs/a/spec.md": {Data: []byte("### Requirement: PRS-024 A\n\n#### Scenario: PRS-024.01 One\n\n" +
			"#### Scenario: PRS-024.02\n#### Scenario: OTHER-001.01 Not in the index\n#### Scenario:  PRS-024.03 bad\n")},
		"openspec/specs/b/spec.md": {Data: []byte("#### Scenario: SRF-021.01 Two\n")},
		"corpus/" + specpin.Release() + "/cases.json": {Data: []byte(
			`{"categories":[],"cases":[{"id":"a","operation":"parse","requirements":["PRS-024.01"]},{"id":"b","operation":"parse"}]}`)},
	}
}

// writeRecord writes a record with the given text at openspec/traceability.json below a new directory, and returns it.
func writeRecord(t *testing.T, text string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "openspec", "traceability.json"), text)
	return root
}

func TestLoadReadsTheArchiveAndTheRecord(t *testing.T) {
	root := writeRecord(t, `{"operations":[{"name":"Parse","requirements":["PRS-024"]}],"requirements":{"PRS-024":"implemented"},`+
		`"corpus":{"cases":2,"failed":["a"],"expected":["b"]}}`)
	writeFile(t, filepath.Join(root, "x_test.go"), "package x\n\nimport \"testing\"\n\n// TestX proves a scenario.\n//\n//spec:proves PRS-024.02\nfunc TestX(t *testing.T) {}\n")
	in, problems, err := Load(smallArchive(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Errorf("problems = %q, want none", problemTexts(problems))
	}
	if want := []string{"PRS-024", "SRF-021"}; !slices.Equal(in.Requirements, want) {
		t.Errorf("Requirements = %v, want %v", in.Requirements, want)
	}
	if len(in.Cases) != 2 || in.Cases[0].ID != "a" {
		t.Errorf("Cases = %v, want the two cases of the archive", in.Cases)
	}
	if !slices.Equal(in.Failed, []string{"a"}) || !slices.Equal(in.Expected, []string{"b"}) {
		t.Errorf("Failed = %v, Expected = %v", in.Failed, in.Expected)
	}
	if len(in.Entries) != 1 || in.Entries[0].Name != "Parse" || !slices.Equal(in.Entries[0].Requirements, []string{"PRS-024"}) {
		t.Errorf("Entries = %v", in.Entries)
	}
	if len(in.Registrations) != 1 || in.Registrations[0].Scenario != "PRS-024.02" || in.Registrations[0].Test != "TestX" {
		t.Errorf("Registrations = %v", in.Registrations)
	}
	if in.Recorded["PRS-024"] != "implemented" {
		t.Errorf("Recorded = %v", in.Recorded)
	}
}

// The scenario headings of the archive are the identifiers that a directive can name. A heading of a requirement that
// is not in the index, and a heading with extra space, are not.
func TestReadIndexScenarios(t *testing.T) {
	ids, err := readIndex(smallArchive())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"PRS-024.01", "PRS-024.02", "SRF-021.01"} {
		if !ids.scenarios[id] {
			t.Errorf("scenario %s is missing", id)
		}
	}
	for _, id := range []string{"OTHER-001.01", "PRS-024.03"} {
		if ids.scenarios[id] {
			t.Errorf("scenario %s is present", id)
		}
	}
}

func TestLoadRecordWithoutCorpus(t *testing.T) {
	root := writeRecord(t, `{"operations":[],"requirements":{}}`)
	_, _, err := Load(smallArchive(), root)
	if err == nil || !strings.Contains(err.Error(), "member corpus") || !strings.Contains(err.Error(), "traceability.json") {
		t.Errorf("error = %v, want one that names the path and the member corpus", err)
	}
}

// Malformed archive files give an error that names the file, so the command stops with no write.
func TestLoadMalformedArchiveFiles(t *testing.T) {
	record := `{"operations":[],"requirements":{},"corpus":{"failed":[],"expected":[]}}`
	t.Run("index is not JSON", func(t *testing.T) {
		archive := smallArchive()
		archive["openspec/requirements.json"] = &fstest.MapFile{Data: []byte(`{"requirements":`)}
		_, _, err := Load(archive, writeRecord(t, record))
		if err == nil || !strings.Contains(err.Error(), "requirements.json") {
			t.Errorf("error = %v, want one that names requirements.json", err)
		}
	})
	t.Run("corpus cases are not JSON", func(t *testing.T) {
		archive := smallArchive()
		archive["corpus/"+specpin.Release()+"/cases.json"] = &fstest.MapFile{Data: []byte(`{"cases":`)}
		_, _, err := Load(archive, writeRecord(t, record))
		if err == nil || !strings.Contains(err.Error(), "cases.json") {
			t.Errorf("error = %v, want one that names cases.json", err)
		}
	})
}

func TestLoadErrors(t *testing.T) {
	record := `{"operations":[],"requirements":{},"corpus":{"failed":[],"expected":[]}}`
	t.Run("no record", func(t *testing.T) {
		if _, _, err := Load(smallArchive(), t.TempDir()); err == nil || !strings.Contains(err.Error(), "read the record") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("record is not JSON", func(t *testing.T) {
		if _, _, err := Load(smallArchive(), writeRecord(t, "{")); err == nil || !strings.Contains(err.Error(), "traceability.json") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("no index in the archive", func(t *testing.T) {
		archive := smallArchive()
		delete(archive, "openspec/requirements.json")
		if _, _, err := Load(archive, writeRecord(t, record)); err == nil || !strings.Contains(err.Error(), "requirements.json") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("no corpus in the archive", func(t *testing.T) {
		archive := smallArchive()
		delete(archive, "corpus/"+specpin.Release()+"/cases.json")
		if _, _, err := Load(archive, writeRecord(t, record)); err == nil || !strings.Contains(err.Error(), "cases.json") {
			t.Errorf("error = %v", err)
		}
	})
}
