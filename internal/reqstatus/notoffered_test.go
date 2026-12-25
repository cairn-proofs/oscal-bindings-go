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
	"encoding/json"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// A conditional requirement with no evidence that the record gives not-offered is not-offered, and Compare does not
// fail (RST-006.01).
func TestDeriveNotOffered(t *testing.T) {
	in := Inputs{
		Requirements: []string{"REF-012"},
		Conditional:  map[string]bool{"REF-012": true},
		Recorded:     map[string]string{"REF-012": NotOffered},
	}
	results := Derive(in)
	got := result(t, results, "REF-012")
	if got.Status != NotOffered {
		t.Fatalf("REF-012 = %+v, want not-offered", got)
	}
	want := "The record gives not-offered, and the requirement is conditional and has no evidence."
	if got.Detail() != want {
		t.Errorf("Detail = %q, want %q", got.Detail(), want)
	}
	if err := Compare(in.Recorded, results); err != nil {
		t.Errorf("Compare = %v, want nil", err)
	}
}

// A requirement that is not conditional is not-implemented when the record gives not-offered, and Compare names the
// requirement, both statuses and the reason (RST-006.02).
func TestDeriveNotOfferedForARequirementThatIsNotConditional(t *testing.T) {
	in := Inputs{
		Requirements: []string{"PRS-001"},
		Recorded:     map[string]string{"PRS-001": NotOffered},
	}
	results := Derive(in)
	if got := result(t, results, "PRS-001"); got.Status != NotImplemented {
		t.Fatalf("PRS-001 = %+v, want not-implemented", got)
	}
	err := Compare(in.Recorded, results)
	want := "PRS-001: the record has not-offered, the derived status is not-implemented. " +
		"It is not conditional, so not-offered does not apply."
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Compare = %v, want it to hold %q", err, want)
	}
}

// A conditional requirement with evidence is implemented when the record gives not-offered, and Compare names the
// requirement, both statuses and the test (RST-006.03).
func TestDeriveNotOfferedForARequirementWithEvidence(t *testing.T) {
	in := Inputs{
		Requirements: []string{"REF-012"},
		Conditional:  map[string]bool{"REF-012": true},
		Recorded:     map[string]string{"REF-012": NotOffered},
		Registrations: []Registration{
			{Scenario: "REF-012.01", Test: "TestRefTwelve", File: "x/x_test.go", Line: 7},
		},
	}
	results := Derive(in)
	if got := result(t, results, "REF-012"); got.Status != Implemented {
		t.Fatalf("REF-012 = %+v, want implemented", got)
	}
	err := Compare(in.Recorded, results)
	want := "REF-012: the record has not-offered, the derived status is implemented. " +
		"Evidence: registered tests TestRefTwelve (x/x_test.go:7, REF-012.01)."
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Compare = %v, want it to hold %q", err, want)
	}
}

// The command writes the statuses of Derive, so a not-offered status stays in the record (RST-006.04).
func TestRewriteKeepsNotOffered(t *testing.T) {
	in := Inputs{
		Requirements: []string{"PRS-001", "REF-012"},
		Conditional:  map[string]bool{"REF-012": true},
		Recorded:     map[string]string{"PRS-001": NotImplemented, "REF-012": NotOffered},
	}
	text := []byte("{\n  \"requirements\": {\n    \"PRS-001\": \"not-implemented\",\n    \"REF-012\": \"not-offered\"\n  }\n}\n")
	out, err := Rewrite(text, Statuses(Derive(in)))
	if err != nil {
		t.Fatal(err)
	}
	var record struct {
		Requirements map[string]string `json:"requirements"`
	}
	if err := json.Unmarshal(out, &record); err != nil {
		t.Fatal(err)
	}
	if record.Requirements["REF-012"] != NotOffered || record.Requirements["PRS-001"] != NotImplemented {
		t.Errorf("requirements = %v, want REF-012 not-offered and PRS-001 not-implemented", record.Requirements)
	}
}

// A conditional requirement that the record does not mark stays not-implemented, and no requirement gets not-offered
// that the record does not give it (RST-006.05).
func TestDeriveConditionalRequirementThatTheRecordDoesNotMark(t *testing.T) {
	in := Inputs{
		Requirements: []string{"YML-002", "YML-003"},
		Conditional:  map[string]bool{"YML-002": true, "YML-003": true},
		Recorded:     map[string]string{"YML-002": NotImplemented},
	}
	for _, r := range Derive(in) {
		if r.Status != NotImplemented {
			t.Errorf("%s = %+v, want not-implemented", r.ID, r)
		}
	}
}

// Load reads conditional of each entry of the requirement index.
func TestLoadReadsConditional(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	in, _, err := Load(archive, "../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Conditional) != 22 || !in.Conditional["CLI-001"] || !in.Conditional["YML-012"] || in.Conditional["PRS-001"] {
		t.Errorf("Conditional = %v, want the 22 requirements CLI-001 to CLI-008, REF-012, SRF-020, SRF-023, SRF-024 and YML-002 to YML-010 and YML-012", in.Conditional)
	}
}
