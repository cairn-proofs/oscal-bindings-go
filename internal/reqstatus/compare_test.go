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
	"strings"
	"testing"
)

// compareResults are the derived results that the Compare tests use.
func compareResults() []Result {
	return []Result{
		{ID: "PRS-024", Status: Implemented, Cases: []string{"parse/x"}},
		{ID: "REF-012", Status: NotImplemented, Reason: "It has no passing corpus case, no operation entry and no registered test."},
	}
}

// A stale not-implemented status fails, and the failure names both statuses and the case (RST-004.01).
func TestCompareStaleNotImplemented(t *testing.T) {
	err := Compare(map[string]string{"PRS-024": NotImplemented, "REF-012": NotImplemented}, compareResults())
	if err == nil {
		t.Fatal("Compare = nil, want an error")
	}
	for _, want := range []string{
		"PRS-024: the record has not-implemented, the derived status is implemented. Evidence: corpus cases parse/x.",
		`Run "go run ./internal/cmd/reqstatus"`,
		`section "The corpus result"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to hold %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "REF-012:") {
		t.Errorf("error = %q names a requirement that agrees", err)
	}
}

// A stale implemented status fails, and the failure names both statuses and the reason (RST-004.02).
func TestCompareStaleImplemented(t *testing.T) {
	err := Compare(map[string]string{"PRS-024": Implemented, "REF-012": Implemented}, compareResults())
	want := "REF-012: the record has implemented, the derived status is not-implemented. It has no passing corpus case"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want it to hold %q", err, want)
	}
}

// A requirement with no status in the record fails, and the failure names its derived status (RST-004.03).
func TestCompareMissingStatus(t *testing.T) {
	err := Compare(map[string]string{"REF-012": NotImplemented}, compareResults())
	want := "PRS-024: the record has no status, the derived status is implemented."
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want it to hold %q", err, want)
	}
}

// A record that agrees with the derivation does not fail (RST-004.04).
func TestCompareAgreement(t *testing.T) {
	if err := Compare(map[string]string{"PRS-024": Implemented, "REF-012": NotImplemented}, compareResults()); err != nil {
		t.Errorf("Compare = %v, want nil", err)
	}
}

// The lines are in the order of the results, and the requirements that only the record has come last in id order.
func TestCompareOrderAndExtraStatuses(t *testing.T) {
	err := Compare(map[string]string{"Z-001": Implemented, "A-001": Implemented}, compareResults())
	if err == nil {
		t.Fatal("Compare = nil, want an error")
	}
	text := err.Error()
	order := []string{"PRS-024:", "REF-012:", "A-001: the record has implemented, and the requirement is not in the index", "Z-001:"}
	last := -1
	for _, s := range order {
		i := strings.Index(text, s)
		if i <= last {
			t.Errorf("error = %q, want %q after the earlier lines", text, s)
		}
		last = i
	}
}
