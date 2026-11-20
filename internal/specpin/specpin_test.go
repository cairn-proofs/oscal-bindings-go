package specpin

import "testing"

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
