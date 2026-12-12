package specpin

import (
	"encoding/json"
	"fmt"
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

// writeRecord writes a record with the given pin members under a new temporary root, and returns the root. It writes
// no archive file.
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

// TestRecordRepeatsThePin checks the record of this repository against the constants of the Go source.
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
		// The Go source names the same path, so only the https:// condition can fail.
		err := checkRecord(writeRecord(t, good, path), good, path)
		if err == nil || !strings.Contains(err.Error(), path) {
			t.Fatalf("err = %v, want a failure that names the value of pin.archive", err)
		}
	})
}
