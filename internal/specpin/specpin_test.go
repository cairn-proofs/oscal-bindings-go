package specpin

import (
	"crypto/sha256"
	"encoding/hex"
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

// checkRecord applies the conditions of PIN-003 to the traceability record under root, for the pin of the Go source
// that sha256 and version name.
func checkRecord(root, sha256Hex, version string) error {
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
	archive, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(record.Pin.Archive)))
	if err != nil {
		return fmt.Errorf("pin.archive of the record: %w", err)
	}
	sum := sha256.Sum256(archive)
	if got := hex.EncodeToString(sum[:]); got != sha256Hex {
		return fmt.Errorf("the file %s has the sha256 %s, the pinned sha256 is %s", record.Pin.Archive, got, sha256Hex)
	}
	if !strings.Contains(filepath.Base(record.Pin.Archive), version) {
		return fmt.Errorf("the name of the file %s does not hold the pinned version %s", record.Pin.Archive, version)
	}
	return nil
}

// writeRecord writes a record and an archive copy under a new temporary root, and returns the root.
func writeRecord(t *testing.T, pinSHA256, archiveName string, archive []byte) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "openspec"), 0o755); err != nil {
		t.Fatal(err)
	}
	record, err := json.Marshal(map[string]any{
		"format": 2,
		"pin":    map[string]string{"archive": "spec-archive/" + archiveName, "sha256": pinSHA256},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, recordPath), record, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "spec-archive"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "spec-archive", archiveName), archive, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRecordRepeatsThePin(t *testing.T) { // PIN-003.01
	if err := checkRecord("../..", SHA256, Version); err != nil {
		t.Fatal(err)
	}
}

func TestRecordCheckFailures(t *testing.T) {
	archive := []byte("archive bytes")
	sum := sha256.Sum256(archive)
	good := hex.EncodeToString(sum[:])
	other := strings.Repeat("0", 64)
	const version = "9.9.9+oscal.1.2.3"
	name := "oscal-bindings-specs-" + version + ".tar.gz"

	if err := checkRecord(writeRecord(t, good, name, archive), good, version); err != nil {
		t.Fatalf("a record that agrees with the pin fails: %v", err)
	}

	t.Run("record with another hash", func(t *testing.T) { // PIN-003.02
		err := checkRecord(writeRecord(t, other, name, archive), good, version)
		if err == nil || !strings.Contains(err.Error(), other) || !strings.Contains(err.Error(), good) {
			t.Fatalf("err = %v, want a failure that names both hashes", err)
		}
	})
	t.Run("archive copy with other bytes", func(t *testing.T) { // PIN-003.03
		err := checkRecord(writeRecord(t, good, name, []byte("other bytes")), good, version)
		if err == nil || !strings.Contains(err.Error(), good) {
			t.Fatalf("err = %v, want a failure that names both hashes", err)
		}
		sum := sha256.Sum256([]byte("other bytes"))
		if !strings.Contains(err.Error(), hex.EncodeToString(sum[:])) {
			t.Fatalf("err = %v, want the hash of the file in the failure", err)
		}
	})
	t.Run("archive copy of another version", func(t *testing.T) { // PIN-003.04
		err := checkRecord(writeRecord(t, good, "oscal-bindings-specs-0.0.1+oscal.1.2.3.tar.gz", archive), good, version)
		if err == nil || !strings.Contains(err.Error(), version) {
			t.Fatalf("err = %v, want a failure that names the pinned version", err)
		}
	})
}
