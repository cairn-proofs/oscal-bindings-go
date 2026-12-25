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
	"bytes"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// TestCorrectedDate checks the results of the date patterns for the values of the scenarios of [PRS-028], and for
// 19-02-29Z, which DateDatatype keeps accepted.
func TestCorrectedDate(t *testing.T) {
	datePointer := "#/definitions/DateDatatype"
	dateTimePointer := "#/definitions/DateTimeWithTimezoneDatatype"
	cases := []struct {
		pointer string
		value   string
		want    bool
	}{
		{dateTimePointer, "1996-02-29T00:00:00Z", true},
		{datePointer, "1996-02-29", true},
		{dateTimePointer, "1997-02-29T00:00:00Z", false},
		{datePointer, "19-02-29", false},
		{datePointer, "1904-02-29", true},
		{datePointer, "1997-02-29", false},
		{datePointer, "1900-02-29", false},
		{dateTimePointer, "2100-02-29T00:00:00Z", false},
		{dateTimePointer, "2026-07-01T12:00:00-02:30", true},
		{datePointer, "2026-07-01+13:45", true},
		{dateTimePointer, "2026-07-01T12:00:00-14:00", true},
		{dateTimePointer, "2026-07-01T12:00:00+14:30", false},
		{dateTimePointer, "1996-02-29T00:00:00-02:30", true},
		{datePointer, "19-02-29Z", true},
	}
	for _, c := range cases {
		t.Run(c.value, func(t *testing.T) {
			re := correctedPattern(t, c.pointer)
			if got := re.MatchString(c.value); got != c.want {
				t.Errorf("the pattern of %s matches %q = %v, want %v", c.pointer, c.value, got, c.want)
			}
		})
	}
}

// correctedPattern compiles the pattern of pointer with the engine of [PRS-028].
func correctedPattern(t *testing.T, pointer string) jsonschema.Regexp {
	t.Helper()
	raw := loaded().schema
	datePattern, err := correctionPattern(raw, "#/definitions/DateDatatype")
	if err != nil {
		t.Fatal(err)
	}
	dateTimePattern, err := correctionPattern(raw, "#/definitions/DateTimeWithTimezoneDatatype")
	if err != nil {
		t.Fatal(err)
	}
	pattern, err := correctionPattern(raw, pointer)
	if err != nil {
		t.Fatal(err)
	}
	re, err := patternEngine(datePattern, dateTimePattern)(pattern)
	if err != nil {
		t.Fatal(err)
	}
	return re
}

// TestCheckBase64 checks the format base64 of [PRS-033].
func TestCheckBase64(t *testing.T) {
	for _, c := range []struct {
		value string
		want  bool
	}{
		{"QQ==", true},
		{"QQ", false},
		{"QR==", false},
		{"QQ==\r\n", false},
	} {
		if got := checkBase64(c.value); got != c.want {
			t.Errorf("checkBase64(%q) = %v, want %v", c.value, got, c.want)
		}
	}
}

// TestAddRequiredMembersErrors checks each error of the correction of [PRS-032].
func TestAddRequiredMembersErrors(t *testing.T) {
	branch := func(properties map[string]any) map[string]any {
		return map[string]any{"properties": properties}
	}
	cases := map[string]any{
		"a pointer that does not resolve": map[string]any{},
		"an object with no anyOf": map[string]any{
			"definitions": map[string]any{
				"oscal-complete-oscal-assessment-common:assessment-subject": map[string]any{},
			},
		},
		"a branch that is not an object": map[string]any{
			"definitions": map[string]any{
				"oscal-complete-oscal-assessment-common:assessment-subject": map[string]any{
					"anyOf": []any{"branch"},
				},
			},
		},
		"a branch that does not define the member": map[string]any{
			"definitions": map[string]any{
				"oscal-complete-oscal-assessment-common:assessment-subject": map[string]any{
					"anyOf": []any{branch(map[string]any{})},
				},
			},
		},
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := addRequiredMembers(raw); err == nil {
				t.Error("addRequiredMembers gave no error")
			}
		})
	}
}

// TestAddBase64FormatErrors checks each error of the correction of [PRS-033].
func TestAddBase64FormatErrors(t *testing.T) {
	t.Run("a pointer that does not resolve", func(t *testing.T) {
		if err := addBase64Format(map[string]any{}); err == nil {
			t.Error("addBase64Format gave no error")
		}
	})
	t.Run("a definition that has a format", func(t *testing.T) {
		raw := map[string]any{
			"definitions": map[string]any{
				"Base64Datatype": map[string]any{"type": "string", "format": "uri"},
			},
		}
		if err := addBase64Format(raw); err == nil {
			t.Error("addBase64Format gave no error")
		}
	})
}

// TestCorrectionPatternErrors checks each error of the read of a date pattern of [PRS-028].
func TestCorrectionPatternErrors(t *testing.T) {
	t.Run("a pointer that does not resolve", func(t *testing.T) {
		if _, err := correctionPattern(map[string]any{}, "#/definitions/DateDatatype"); err == nil {
			t.Error("correctionPattern gave no error")
		}
	})
	t.Run("a definition that has no pattern", func(t *testing.T) {
		raw := map[string]any{
			"definitions": map[string]any{
				"DateDatatype": map[string]any{"type": "string"},
			},
		}
		if _, err := correctionPattern(raw, "#/definitions/DateDatatype"); err == nil {
			t.Error("correctionPattern gave no error")
		}
	})
}

// TestCorrectSchema checks the corrections of the pinned schema: 12 added members, the format base64, and the two date
// patterns.
func TestCorrectSchema(t *testing.T) {
	raw, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		t.Fatal(err)
	}
	added, datePattern, dateTimePattern, err := correctSchema(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 12 {
		t.Errorf("the corrections added %d members, want 12", len(added))
	}
	if datePattern == "" || dateTimePattern == "" {
		t.Errorf("the date patterns are %q and %q, want both", datePattern, dateTimePattern)
	}
	definition := lookup(raw, "#/definitions/Base64Datatype").(map[string]any)
	if definition["format"] != "base64" {
		t.Errorf("the format of Base64Datatype is %v, want base64", definition["format"])
	}
}

// TestSchemaCopyKeepsItsBytesAfterLoad checks that the corrections change the decoded tree only, and that the embedded
// copy keeps the bytes of the archive after loaded runs [SCC-001].
func TestSchemaCopyKeepsItsBytesAfterLoad(t *testing.T) {
	loaded()
	if err := compareCopy(pinnedArchive(t), "oscal_complete_schema.json", schemaPath(), schemaJSON); err != nil {
		t.Error(err)
	}
}

// TestAddRequiredMembersIsIdempotent checks that a second application adds no member and makes no duplicate in a
// required array [PRS-032].
func TestAddRequiredMembersIsIdempotent(t *testing.T) {
	raw, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		t.Fatal(err)
	}
	first, err := addRequiredMembers(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 12 {
		t.Fatalf("the first application added %d members, want 12", len(first))
	}
	second, err := addRequiredMembers(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Errorf("the second application added %d members, want none", len(second))
	}
}

// TestElementUsesCorrectedBase64Format checks the format of [PRS-033] through element validation, which compiles from
// the corrected schema.
func TestElementUsesCorrectedBase64Format(t *testing.T) {
	valid := `{"value":"QQ=="}`
	failures, err := CheckElement("back-matter-resource-base64", mustTree(t, valid))
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 0 {
		t.Errorf("the valid base64 value has failures %+v", failures)
	}
	for _, value := range []string{"QQ", "QR==", "QQ==\r\n"} {
		t.Run(value, func(t *testing.T) {
			doc := `{"value":` + quote(t, value) + `}`
			failures, err := CheckElement("back-matter-resource-base64", mustTree(t, doc))
			if err != nil {
				t.Fatal(err)
			}
			if len(failures) != 1 {
				t.Fatalf("the failures are %+v, want one", failures)
			}
			if failures[0].Location != "$[0]['value']" {
				t.Errorf("the location is %q, want $[0]['value']", failures[0].Location)
			}
		})
	}
}
