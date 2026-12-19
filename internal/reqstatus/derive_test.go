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
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
)

// result returns the result for id, and fails the test when there is none.
func result(t *testing.T, results []Result, id string) Result {
	t.Helper()
	for _, r := range results {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("no result for %s", id)
	return Result{}
}

// testCase returns a case with the given id and operation, citing requirements.
func testCase(id, operation string, requirements ...string) conformance.Case {
	return conformance.Case{ID: id, Operation: operation, Requirements: requirements}
}

// noYAMLCase makes a case that has "yaml": false, so this binding skips it [CFR-001].
func noYAMLCase(id, operation string, requirements ...string) conformance.Case {
	no := false
	c := testCase(id, operation, requirements...)
	c.YAML = &no
	return c
}

// A passing case is evidence for the requirement of the scenario that it cites (RST-002.01).
func TestDerivePassingCase(t *testing.T) {
	results := Derive(Inputs{
		Requirements: []string{"PRS-005", "PRS-024"},
		Cases: []conformance.Case{
			testCase("parse/name-keyed-field", "parse", "PRS-005.01", "PRS-0050.01"),
			testCase("parse/b", "parse", "PRS-024"),
		},
	})
	got := result(t, results, "PRS-005")
	if got.Status != Implemented || !slices.Equal(got.Cases, []string{"parse/name-keyed-field"}) {
		t.Errorf("PRS-005 = %+v, want implemented by parse/name-keyed-field", got)
	}
	// A case that cites the requirement, and not a scenario, is evidence too. PRS-0050 is another requirement.
	if got := result(t, results, "PRS-024"); got.Status != Implemented || !slices.Equal(got.Cases, []string{"parse/b"}) {
		t.Errorf("PRS-024 = %+v, want implemented by parse/b", got)
	}
}

// A skipped case, a failed case and an expected case are not evidence (RST-002.02, RST-002.03, RST-003.03).
func TestDeriveCasesThatAreNotEvidence(t *testing.T) {
	results := Derive(Inputs{
		Requirements: []string{"YML-002"},
		Cases: []conformance.Case{
			noYAMLCase("yaml/a", "resolve-import", "YML-002.01"),
			noYAMLCase("yaml/flag", "parse", "YML-002.02"),
			testCase("fail/a", "parse", "YML-002.03"),
			testCase("expect/a", "parse", "YML-002.04"),
			testCase("other/a", "parse", "YML-003.01"),
		},
		Failed:   []string{"fail/a"},
		Expected: []string{"expect/a"},
	})
	got := result(t, results, "YML-002")
	if got.Status != NotImplemented || len(got.Cases) != 0 {
		t.Fatalf("YML-002 = %+v, want not-implemented with no case", got)
	}
	for _, want := range []string{"skipped: yaml/a, yaml/flag", "failed: fail/a", "expected-failure: expect/a"} {
		if !strings.Contains(got.Reason, want) {
			t.Errorf("Reason = %q, want it to hold %q", got.Reason, want)
		}
	}
	if strings.Contains(got.Reason, "other/a") {
		t.Errorf("Reason = %q names a case of another requirement", got.Reason)
	}
}

// An operation entry is evidence (RST-002.04).
func TestDeriveOperationEntry(t *testing.T) {
	results := Derive(Inputs{
		Requirements: []string{"PRS-002", "PRS-003"},
		Entries:      []Entry{{Name: "ParseFile", Requirements: []string{"PRS-002"}}},
	})
	if got := result(t, results, "PRS-002"); got.Status != Implemented || !slices.Equal(got.Operations, []string{"ParseFile"}) {
		t.Errorf("PRS-002 = %+v, want implemented by ParseFile", got)
	}
	if got := result(t, results, "PRS-003"); got.Status != NotImplemented {
		t.Errorf("PRS-003 = %+v, want not-implemented", got)
	}
}

// A registered scenario is evidence for its requirement.
func TestDeriveRegistration(t *testing.T) {
	reg := Registration{Scenario: "GEN-001.01", Test: "TestManifestChecks", File: "internal/gen/gen_test.go", Line: 10}
	results := Derive(Inputs{Requirements: []string{"GEN-001", "GEN-002"}, Registrations: []Registration{reg}})
	if got := result(t, results, "GEN-001"); got.Status != Implemented || len(got.Tests) != 1 || got.Tests[0] != reg {
		t.Errorf("GEN-001 = %+v, want implemented by %v", got, reg)
	}
	if got := result(t, results, "GEN-002"); got.Status != NotImplemented {
		t.Errorf("GEN-002 = %+v, want not-implemented", got)
	}
}

// One item of evidence for one of several scenarios is sufficient (RST-003.01).
func TestDeriveOneItemOfEvidenceIsSufficient(t *testing.T) {
	results := Derive(Inputs{
		Requirements: []string{"PRS-010"},
		Cases:        []conformance.Case{testCase("a", "parse", "PRS-010.02")},
	})
	if got := result(t, results, "PRS-010"); got.Status != Implemented {
		t.Errorf("PRS-010 = %+v, want implemented", got)
	}
}

// A requirement with no evidence is not implemented, and the reason names the three kinds (RST-003.02).
func TestDeriveRequirementWithNoEvidence(t *testing.T) {
	results := Derive(Inputs{Requirements: []string{"REF-012"}})
	got := result(t, results, "REF-012")
	if got.Status != NotImplemented {
		t.Fatalf("REF-012 = %+v, want not-implemented", got)
	}
	for _, want := range []string{"no passing corpus case", "no operation entry", "no registered test"} {
		if !strings.Contains(got.Reason, want) {
			t.Errorf("Reason = %q, want it to hold %q", got.Reason, want)
		}
	}
}

// The results keep the order of the index, and Statuses maps each id to its status.
func TestDeriveOrderAndStatuses(t *testing.T) {
	results := Derive(Inputs{
		Requirements: []string{"B-001", "A-001"},
		Entries:      []Entry{{Name: "X", Requirements: []string{"A-001"}}},
	})
	if len(results) != 2 || results[0].ID != "B-001" || results[1].ID != "A-001" {
		t.Fatalf("results = %+v", results)
	}
	want := map[string]string{"B-001": NotImplemented, "A-001": Implemented}
	got := Statuses(results)
	if len(got) != 2 || got["B-001"] != want["B-001"] || got["A-001"] != want["A-001"] {
		t.Errorf("Statuses = %v, want %v", got, want)
	}
}

// A reason names every case of each kind, also when more than five cases of that kind cite the requirement
// (RST-003.03). The failure of Compare names them too.
func TestDeriveReasonNamesEveryCaseID(t *testing.T) {
	const count = 7
	var cases []conformance.Case
	var failed, expected []string
	for i := range count {
		suffix := string(rune('a' + i))
		cases = append(cases,
			noYAMLCase("skip/"+suffix, "parse", "YML-004.01"),
			testCase("fail/"+suffix, "parse", "YML-004.02"),
			testCase("expect/"+suffix, "parse", "YML-004.03"))
		failed = append(failed, "fail/"+suffix)
		expected = append(expected, "expect/"+suffix)
	}
	results := Derive(Inputs{
		Requirements: []string{"YML-004"},
		Cases:        cases,
		Failed:       failed,
		Expected:     expected,
	})
	got := result(t, results, "YML-004")
	if got.Status != NotImplemented {
		t.Fatalf("YML-004 = %+v, want not-implemented", got)
	}
	err := Compare(map[string]string{"YML-004": Implemented}, results)
	if err == nil {
		t.Fatal("Compare = nil, want a stale implemented status to fail")
	}
	for i := range count {
		suffix := string(rune('a' + i))
		for _, id := range []string{"skip/" + suffix, "fail/" + suffix, "expect/" + suffix} {
			if !strings.Contains(got.Reason, id) {
				t.Errorf("Reason = %q, want it to name %s", got.Reason, id)
			}
			if !strings.Contains(err.Error(), id) {
				t.Errorf("Compare error = %q, want it to name %s", err, id)
			}
		}
	}
	if strings.Contains(got.Reason, "more") || strings.Contains(err.Error(), "more") {
		t.Errorf("the reason is truncated: %q", got.Reason)
	}
}

// A long list of evidence is cut after five items.
func TestDetailLimitsALongList(t *testing.T) {
	r := Result{ID: "X-001", Status: Implemented, Cases: []string{"a", "b", "c", "d", "e", "f", "g"}}
	if got, want := r.Detail(), "Evidence: corpus cases a, b, c, d, e and 2 more."; got != want {
		t.Errorf("Detail = %q, want %q", got, want)
	}
}
