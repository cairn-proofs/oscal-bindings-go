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
	"testing"
)

// catalogWithEmail makes a catalog whose only party has the given email address.
func catalogWithEmail(t *testing.T, email string) string {
	t.Helper()
	return catalogWith(`,"parties":[{"uuid":"9d8c7b6a-5e4f-4a3b-8c2d-1e0f9a8b7c65","type":"person",`+
		`"email-addresses":[`+quote(t, email)+`]}]`, "")
}

// catalogWithLastModified makes a catalog whose last-modified is the given value.
func catalogWithLastModified(t *testing.T, value string) string {
	t.Helper()
	return `{"catalog":{` + catalogUUID + `,"metadata":{"title":"t","last-modified":` + quote(t, value) +
		`,"version":"1","oscal-version":"1.2.3"}}}`
}

const (
	emailLocation        = "$['catalog']['metadata']['parties'][0]['email-addresses'][0]"
	lastModifiedLocation = "$['catalog']['metadata']['last-modified']"
)

// TestPatternAcceptsWhatTheFormatRejects tests [PRS-016.01]: the format keyword decides nothing.
func TestPatternAcceptsWhatTheFormatRejects(t *testing.T) {
	if err := Check(mustTree(t, catalogWithEmail(t, "a@b"))); err != nil {
		t.Errorf("a party with the email address a@b fails: %v", err)
	}
}

// TestDateTimeThatThePatternRejects tests [PRS-016.02].
func TestDateTimeThatThePatternRejects(t *testing.T) {
	wantEntries(t, failures(t, catalogWithLastModified(t, "2026-01-01T00:00:00z")), []string{lastModifiedLocation})
}

// TestDatatypeFaultAndConstraintFault tests [PRS-016.03]: each entry is a schema failure with no constraint id.
func TestDatatypeFaultAndConstraintFault(t *testing.T) {
	doc := catalogWith(`,"props":[{"name":"priority","value":"P1"}]`, `,"back-matter":{"resources":[`+
		`{"uuid":"7b1c3d52-8e4f-4a6b-9c0d-2e5f6a7b8c91","rlinks":[{"href":"a b"}]}]}`)
	entries := failures(t, doc)
	wantEntries(t, entries, []string{"$['catalog']['back-matter']['resources'][0]['rlinks'][0]['href']"})
	for _, e := range entries {
		if e.ConstraintID != "" {
			t.Errorf("entry %+v carries a constraint id", e)
		}
	}
}

// TestEmailAddresses tests [PRS-018.01] to [PRS-018.03].
func TestEmailAddresses(t *testing.T) {
	t.Run("PRS-018.01", func(t *testing.T) {
		wantEntries(t, failures(t, catalogWithEmail(t, "a@b\x01.org")), []string{emailLocation})
	})
	t.Run("PRS-018.02", func(t *testing.T) {
		if err := Check(mustTree(t, catalogWithEmail(t, "用户@例子.广告"))); err != nil {
			t.Errorf("an address with international characters fails: %v", err)
		}
	})
	t.Run("PRS-018.03", func(t *testing.T) {
		wantEntries(t, failures(t, catalogWithEmail(t, "a@b\x7f.org")), []string{emailLocation})
	})
}

// TestDateTimeScenarios tests [PRS-019.01] and [PRS-008.01].
func TestDateTimeScenarios(t *testing.T) {
	t.Run("PRS-019.01 a two-digit year", func(t *testing.T) {
		wantEntries(t, failures(t, catalogWithLastModified(t, "19-02-29T00:00:00Z")), []string{lastModifiedLocation})
	})
	t.Run("PRS-008.01 no time zone", func(t *testing.T) {
		wantEntries(t, failures(t, catalogWithLastModified(t, "2024-01-02T03:04:05")), []string{lastModifiedLocation})
	})
}

// TestDateTimeGrammar tests the production date-time of RFC 3339 with a table.
func TestDateTimeGrammar(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"2024-01-02T03:04:05Z", true},
		{"2024-01-02t03:04:05z", true},
		{"2024-01-02T03:04:05.123456789Z", true},
		{"2024-01-02T03:04:05+05:30", true},
		{"2024-01-02T03:04:05-12:00", true},
		{"2024-01-02T23:59:60Z", true},
		{"2024-02-29T00:00:00Z", true},
		{"2000-02-29T00:00:00Z", true},
		{"2023-02-29T00:00:00Z", false},
		{"1900-02-29T00:00:00Z", false},
		{"2024-04-31T00:00:00Z", false},
		{"2024-13-01T00:00:00Z", false},
		{"2024-00-01T00:00:00Z", false},
		{"2024-01-00T00:00:00Z", false},
		{"19-02-29T00:00:00Z", false},
		{"20240-01-02T03:04:05Z", false},
		{"2024-01-02T24:00:00Z", false},
		{"2024-01-02T03:60:00Z", false},
		{"2024-01-02T03:04:61Z", false},
		{"2024-01-02T03:04:05", false},
		{"2024-01-02T03:04:05.Z", false},
		{"2024-01-02T03:04:05+0530", false},
		{"2024-01-02T03:04:05+24:00", false},
		{"2024-01-02T03:04:05+05:60", false},
		{"2024-01-02 03:04:05Z", false},
		{"2024-01-02T03:04Z", false},
		{"2024-01-02T03:04:05Z ", false},
		{"2024-01-02T03:04:05Z\n", false},
		{" 2024-01-02T03:04:05Z", false},
		{"2024-1-02T03:04:05Z", false},
		{"", false},
	}
	for _, c := range cases {
		if got := checkDateTime(c.in); got != c.want {
			t.Errorf("checkDateTime(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestEmailControlCharacters checks each ASCII control character, the boundary values, and the characters near them.
func TestEmailControlCharacters(t *testing.T) {
	for c := rune(0); c < 0x20; c++ {
		if checkEmail("a@b" + string(c)) {
			t.Errorf("checkEmail accepts U+%04X", c)
		}
	}
	if checkEmail("a@b\x7f") {
		t.Error("checkEmail accepts U+007F")
	}
	for _, ok := range []string{"a@b", " ", "\u0080", "\u00a0", "a b@c", "@"} {
		if !checkEmail(ok) {
			t.Errorf("checkEmail rejects %q", ok)
		}
	}
}
