package specpin

import (
	"encoding/json"
	"os"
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

// The file spec-pin.json at the root of the repository feeds the README sticker [SRF-008]. It must name the pinned
// version.
func TestStickerFileNamesThePin(t *testing.T) {
	data, err := os.ReadFile("../../spec-pin.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.Version != Version {
		t.Errorf("spec-pin.json names %q, the pin is %q. Change the file in the commit that moves the pin", file.Version, Version)
	}
}
