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

package specpin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseOfPin(t *testing.T) { // PIN-001.01
	if got := Release(); got != "1.2.3" {
		t.Fatalf("Release() = %q, want 1.2.3", got)
	}
}

func TestReleaseOfRejectsVersionWithoutMetadata(t *testing.T) { // PIN-001.01
	for _, version := range []string{"0.9.0", "0.9.0+other.1.2.3", "0.9.0+oscal."} {
		if _, err := ReleaseOf(version); err == nil {
			t.Errorf("ReleaseOf(%q) succeeded, want an error", version)
		}
	}
}

const recordPath = "openspec/traceability.json"

// httpsPrefix starts each valid value of pin.archive (SRF-021).
const httpsPrefix = "https://"

// checkRecord applies the conditions of PIN-003 to the traceability record under root, for the pin of the Go source
// that sha256Hex and archiveURL name. It reads only the record, never an archive file. It returns the first failure,
// in this order: the record cannot be read, the record is not JSON, pin.sha256 differs from sha256Hex, pin.archive is
// not an https:// URL, pin.archive differs from archiveURL. Each failure that concerns a value names the value of the
// record and the value of the Go source.
func checkRecord(root, sha256Hex, archiveURL string) error {
	data, err := os.ReadFile(filepath.Join(root, recordPath))
	if err != nil {
		return err
	}
	var record struct {
		Pin struct {
			Archive string `json:"archive"`
			SHA256  string `json:"sha256"`
		} `json:"pin"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return fmt.Errorf("%s: %w", recordPath, err)
	}
	if record.Pin.SHA256 != sha256Hex {
		return fmt.Errorf("pin.sha256 of the record is %s, the sha256 of the Go source is %s", record.Pin.SHA256, sha256Hex)
	}
	if !strings.HasPrefix(record.Pin.Archive, httpsPrefix) {
		return fmt.Errorf("pin.archive of the record is %s, not an %s URL", record.Pin.Archive, httpsPrefix)
	}
	if record.Pin.Archive != archiveURL {
		return fmt.Errorf("pin.archive of the record is %s, the archive URL of the Go source is %s", record.Pin.Archive, archiveURL)
	}
	return nil
}

// writeRecord writes a record with the given pin members under a new temporary root, and returns the root.
func writeRecord(t *testing.T, pinSHA256, pinArchive string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "openspec"), 0o755); err != nil {
		t.Fatal(err)
	}
	record, err := json.Marshal(map[string]any{
		"format": 2,
		"pin":    map[string]string{"archive": pinArchive, "sha256": pinSHA256},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, recordPath), record, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRecordRepeatsThePin(t *testing.T) { // PIN-003.01
	if err := checkRecord("../..", SHA256, ArchiveURL); err != nil {
		t.Fatal(err)
	}
}

// TestRecordCheckFailures checks that checkRecord accepts a record that agrees with the pin, and fails with the
// values of the failing member for each other record.
func TestRecordCheckFailures(t *testing.T) {
	good := strings.Repeat("a", 64)
	other := strings.Repeat("0", 64)
	const url = "https://example.test/releases/download/v9.9.9%2Boscal.1.2.3/oscal-bindings-specs-9.9.9%2Boscal.1.2.3.tar.gz"

	if err := checkRecord(writeRecord(t, good, url), good, url); err != nil {
		t.Fatalf("a record that agrees with the pin fails: %v", err)
	}

	t.Run("record with another hash", func(t *testing.T) { // PIN-003.02
		err := checkRecord(writeRecord(t, other, url), good, url)
		if err == nil || !strings.Contains(err.Error(), other) || !strings.Contains(err.Error(), good) {
			t.Fatalf("err = %v, want a failure that names both hashes", err)
		}
	})
	t.Run("record with another archive URL", func(t *testing.T) { // PIN-003.05
		otherURL := "https://example.test/releases/download/v0.0.1%2Boscal.1.2.3/oscal-bindings-specs-0.0.1%2Boscal.1.2.3.tar.gz"
		err := checkRecord(writeRecord(t, good, otherURL), good, url)
		if err == nil || !strings.Contains(err.Error(), otherURL) || !strings.Contains(err.Error(), url) {
			t.Fatalf("err = %v, want a failure that names both URLs", err)
		}
	})
	t.Run("archive that is not an https URL", func(t *testing.T) { // PIN-003.06
		path := "spec-archive/oscal-bindings-specs-0.12.0+oscal.1.2.3.tar.gz"
		err := checkRecord(writeRecord(t, good, path), good, path)
		if err == nil || !strings.Contains(err.Error(), path) {
			t.Fatalf("err = %v, want a failure that names the value of pin.archive", err)
		}
	})
}

func TestRecordCheckEmptyHash(t *testing.T) { // PIN-003.02
	good := strings.Repeat("a", 64)
	const url = "https://example.test/release.tar.gz"
	err := checkRecord(writeRecord(t, "", url), good, url)
	want := fmt.Sprintf("pin.sha256 of the record is %s, the sha256 of the Go source is %s", "", good)
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func TestRecordCheckWrongHashPrecedesArchiveURLFailure(t *testing.T) { // PIN-003.02
	good := strings.Repeat("a", 64)
	other := strings.Repeat("0", 64)
	path := "spec-archive/oscal-bindings-specs-0.12.0+oscal.1.2.3.tar.gz"
	err := checkRecord(writeRecord(t, other, path), good, "https://example.test/release.tar.gz")
	want := fmt.Sprintf("pin.sha256 of the record is %s, the sha256 of the Go source is %s", other, good)
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want the hash failure %q", err, want)
	}
}

func TestRecordCheckEmptyArchiveURL(t *testing.T) { // PIN-003.06
	good := strings.Repeat("a", 64)
	err := checkRecord(writeRecord(t, good, ""), good, "https://example.test/release.tar.gz")
	const want = "pin.archive of the record is , not an https:// URL"
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func TestRecordCheckReadFailure(t *testing.T) {
	root := t.TempDir()
	err := checkRecord(root, strings.Repeat("a", 64), "https://example.test/release.tar.gz")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want an error that matches fs.ErrNotExist", err)
	}
	if !strings.Contains(err.Error(), filepath.Join(root, recordPath)) {
		t.Fatalf("err = %v, want the path of the missing record", err)
	}
}

func TestRecordCheckDecodeFailures(t *testing.T) {
	writeRecordText := func(t *testing.T, text string) string {
		t.Helper()
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "openspec"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, recordPath), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}

	t.Run("malformed JSON", func(t *testing.T) {
		root := writeRecordText(t, `{"pin":`)
		err := checkRecord(root, strings.Repeat("a", 64), "https://example.test/release.tar.gz")
		if err == nil || !strings.HasPrefix(err.Error(), recordPath+": ") {
			t.Fatalf("err = %v, want a decode failure that names %s", err, recordPath)
		}
		var syntaxErr *json.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Fatalf("err = %v, want a wrapped *json.SyntaxError", err)
		}
	})
	t.Run("non-string pin member", func(t *testing.T) {
		root := writeRecordText(t, `{"format":2,"pin":{"archive":"https://example.test/release.tar.gz","sha256":7}}`)
		err := checkRecord(root, strings.Repeat("a", 64), "https://example.test/release.tar.gz")
		if err == nil || !strings.HasPrefix(err.Error(), recordPath+": ") {
			t.Fatalf("err = %v, want a decode failure that names %s", err, recordPath)
		}
		var typeErr *json.UnmarshalTypeError
		if !errors.As(err, &typeErr) {
			t.Fatalf("err = %v, want a wrapped *json.UnmarshalTypeError", err)
		}
		if typeErr.Field != "pin.sha256" {
			t.Fatalf("error field = %q, want pin.sha256", typeErr.Field)
		}
	})
}
