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

package constraint

import (
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// limitsSection returns the entry of docs/limits.md that has the heading "## name", with its lines joined.
func limitsSection(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../docs/limits.md")
	if err != nil {
		t.Fatal(err)
	}
	flat := strings.Join(strings.Fields(string(data)), " ")
	i := strings.Index(flat, "## "+name+" ")
	if i < 0 {
		t.Fatalf("docs/limits.md has no entry %q", name)
	}
	section := flat[i+3:]
	if j := strings.Index(section, " ## "); j >= 0 {
		section = section[:j]
	}
	return section
}

// TestLimitsDocument checks that docs/limits.md names each limit of this package, its value and its measure, so the file
// and the code cannot differ unseen [PRS-010.04].
func TestLimitsDocument(t *testing.T) {
	work := limitsSection(t, WorkLimitName)
	for _, want := range []string{
		"Name: `" + WorkLimitName + "`.",
		"Value: " + strconv.Itoa(WorkPerNode) + " units for each node of the tree.",
		"A child that a query reads counts one unit.",
		"A node that a query selects counts " + strconv.Itoa(selectionWeight) + " more.",
		"A step that a comparison of two locations reads counts one.",
		"Operations: `Parse`",
		"`ParseReport`",
		"the typed report forms",
	} {
		if !strings.Contains(work, want) {
			t.Errorf("the entry %s does not state %q", WorkLimitName, want)
		}
	}
	failures := limitsSection(t, FailureLimitName)
	for _, want := range []string{
		"Name: `" + FailureLimitName + "`.",
		"Value: " + strconv.Itoa(FailureLimit) + ".",
		"The number of entries of a parse error that name a constraint.",
		"Operations: `Parse`",
		"`ParseReport`",
		"the typed report forms",
	} {
		if !strings.Contains(failures, want) {
			t.Errorf("the entry %s does not state %q", FailureLimitName, want)
		}
	}
	input := limitsSection(t, "Input size")
	for _, want := range []string{"sets no limit on the bytes of the input", "#34"} {
		if !strings.Contains(input, want) {
			t.Errorf("the section Input size does not state %q", want)
		}
	}
}

// propsDoc writes a catalog with a control that holds n properties with a name that oscal-control-prop-name rejects.
func propsDoc(n int) string {
	var b strings.Builder
	b.WriteString(`{"catalog":{"uuid":"` + uuid + `","controls":[{"id":"c","props":[`)
	for i := range n {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"name":"bogus"}`)
	}
	b.WriteString(`]}]}}`)
	return b.String()
}

// TestFailureLimitMoreFailures tests [CEV-008.01]: the result holds the first 1,000 failures in the order of [CEV-004].
func TestFailureLimitMoreFailures(t *testing.T) {
	root := tree(t, propsDoc(2000))
	res, err := Run(Default, Entries(), root)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Incomplete || len(res.Failures) != FailureLimit {
		t.Fatalf("the result has %d failures and Incomplete %v, want %d and true", len(res.Failures), res.Incomplete, FailureLimit)
	}
	// Other entries also fail for the document, so the test compares with the first 1,000 of the complete result.
	full, err := Default.Check(Entries(), root, big)
	if err != nil {
		t.Fatal(err)
	}
	if len(full.Failures) < 2000 {
		t.Fatalf("the complete result has %d failures, want at least 2000", len(full.Failures))
	}
	for i, f := range res.Failures {
		w := full.Failures[i]
		if f.ID != w.ID || f.Location.String() != w.Location.String() {
			t.Fatalf("failure %d is %s %s, want %s %s", i, f.ID, f.Location, w.ID, w.Location)
		}
	}
}

// TestFailureLimitFewerFailures tests [CEV-008.02]: three failures are not a limit.
func TestFailureLimitFewerFailures(t *testing.T) {
	root := tree(t, propsDoc(3))
	res, err := Run(Default, Entries(), root)
	if err != nil || res.Incomplete {
		t.Fatalf("Run = %+v and %v, want no limit", res, err)
	}
	full, _ := Default.Check(Entries(), root, big)
	if len(res.Failures) != len(full.Failures) || len(res.Failures) < 3 {
		t.Errorf("the result has %d failures, the complete result has %d", len(res.Failures), len(full.Failures))
	}
}

// TestFailureLimitAtTheLimit checks that exactly 1,000 failures are not incomplete.
func TestFailureLimitAtTheLimit(t *testing.T) {
	entries := build(t, matchesEntry("m", "$", "$[0]['a'][*]", "ok"))
	doc := func(n int) string { return `{"a":[` + strings.TrimSuffix(strings.Repeat(`"x",`, n), ",") + `]}` }
	res, err := Run(Default, entries, tree(t, doc(FailureLimit)))
	if err != nil || res.Incomplete || len(res.Failures) != FailureLimit {
		t.Errorf("1000 failures give %d failures, Incomplete %v and %v", len(res.Failures), res.Incomplete, err)
	}
	res, err = Run(Default, entries, tree(t, doc(FailureLimit+1)))
	if err != nil || !res.Incomplete || len(res.Failures) != FailureLimit {
		t.Errorf("1001 failures give %d failures, Incomplete %v and %v", len(res.Failures), res.Incomplete, err)
	}
	if !slices.IsSortedFunc(res.Failures, func(a, b Failure) int { return strings.Compare(a.ID, b.ID) }) {
		t.Error("the failures are not sorted")
	}
}

// TestFailureLimitDeepDocument tests [CEV-008.03]: many failures in a deep document. The test calls Default.Check with no
// work limit. The document has 2,064 units for each node, so Run would stop it at the work limit of 2,000 [CEV-007]. The
// scenario is about the failure limit and the memory of the failures, not about the work limit.
func TestFailureLimitDeepDocument(t *testing.T) {
	root := tree(t, nestedControlsDoc(60, badNames(200_000)))
	var res Result
	var err error
	start := time.Now()
	peak := peakHeap(func() {
		res, err = Default.Check(Entries(), root, Limits{Work: math.MaxInt64, Failures: FailureLimit})
	})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Incomplete || len(res.Failures) != FailureLimit {
		t.Errorf("the result has %d failures and Incomplete %v, want %d and true", len(res.Failures), res.Incomplete, FailureLimit)
	}
	t.Logf("time %v, peak heap %d MB", elapsed, peak>>20)
	// The race detector slows this test by a factor of 7 to 9, so the time says nothing about the code under -race. The
	// heap check below still applies.
	if elapsed > 30*time.Second && !raceEnabled {
		t.Errorf("the evaluation took %v, want less than 30 s: ask the owner", elapsed)
	}
	if peak > 300<<20 {
		t.Errorf("the peak heap is %d MB, want less than 300 MB: ask the owner", peak>>20)
	}
}
