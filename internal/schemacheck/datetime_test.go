package schemacheck

import "testing"

func TestIsDateTimeWithTimezone(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{"2026-01-02T00:00:00Z", true},
		{"2026-01-02T00:00:00.500+00:00", true},
		{"2026-01-02T00:00:00", false},
		{"2026-01-02", false},
		{"2026-02-30T00:00:00Z", false},
	}
	for _, tt := range tests {
		if got := IsDateTimeWithTimezone(tt.value); got != tt.want {
			t.Errorf("IsDateTimeWithTimezone(%q) = %v, want %v", tt.value, got, tt.want)
		}
	}
}
