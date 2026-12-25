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

// TestIsDateTimeWithTimezoneUsesTheCorrections checks the leap-day and offset rules of [PRS-028] through the compiled
// DateTimeWithTimezoneDatatype, not only through correctedDate.
func TestIsDateTimeWithTimezoneUsesTheCorrections(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"1996-02-29T00:00:00Z", true},
		{"1904-02-29T00:00:00Z", true},
		{"1997-02-29T00:00:00Z", false},
		{"1900-02-29T00:00:00Z", false},
		{"2026-07-01T12:00:00+13:59", true},
		{"2026-07-01T12:00:00+14:00", true},
		{"2026-07-01T12:00:00-14:00", true},
		{"2026-07-01T12:00:00+14:01", false},
		{"2026-07-01T12:00:00+14:30", false},
	}
	for _, c := range cases {
		if got := IsDateTimeWithTimezone(c.value); got != c.want {
			t.Errorf("IsDateTimeWithTimezone(%q) = %v, want %v", c.value, got, c.want)
		}
	}
}
