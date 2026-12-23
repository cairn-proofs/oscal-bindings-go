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

package conformance

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"testing"
)

// Record is the record of the expected conformance failures of the binding [CFR-002]: a list of case ids.
type Record struct {
	ids   []string
	index map[string]bool
}

// ReadRecord reads a record. Each line holds one case id. A blank line, and a line that starts with "#", is ignored.
func ReadRecord(r io.Reader) (*Record, error) {
	rec := &Record{index: map[string]bool{}}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !rec.index[line] {
			rec.ids = append(rec.ids, line)
			rec.index[line] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("conformance: read the record of expected failures: %w", err)
	}
	return rec, nil
}

// NewRecord makes a record from case ids.
func NewRecord(ids ...string) *Record {
	rec := &Record{index: map[string]bool{}}
	for _, id := range ids {
		if !rec.index[id] {
			rec.ids = append(rec.ids, id)
			rec.index[id] = true
		}
	}
	return rec
}

// Has reports whether the record lists the case id.
func (r *Record) Has(id string) bool { return r.index[id] }

// Stale returns each id of the record that is not the id of a case, in the order of the record.
func Stale(rec *Record, cases []Case) []string {
	known := make(map[string]bool, len(cases))
	for _, c := range cases {
		known[c.ID] = true
	}
	var stale []string
	for _, id := range rec.ids {
		if !known[id] {
			stale = append(stale, id)
		}
	}
	return stale
}

// Verdict gives the failure of the run that a result causes [CFR-002], or nil. A passed case fails the run when it is
// listed. A failed or not run case fails the run when it is not listed. A skipped case never fails the run.
func Verdict(res Result, listed bool) error {
	switch {
	case res.Status == Passed && listed:
		return fmt.Errorf("the case passed, but the record lists it as an expected failure: remove it from the record")
	case (res.Status == Failed || res.Status == NotRun) && !listed:
		return fmt.Errorf("the case is %s and is not listed as an expected failure: %s", res.Status, res.Reason)
	}
	return nil
}

// T is the part of *testing.T that Run uses. Use WrapT to get it from a *testing.T.
type T interface {
	// Run runs f as a subtest named name.
	Run(name string, f func(T)) bool
	// Error reports a failure and goes on.
	Error(args ...any)
	// Skip marks the test as skipped. A *testing.T does not return from it. A caller returns after it.
	Skip(args ...any)
}

type testingT struct{ *testing.T }

func (t testingT) Run(name string, f func(T)) bool {
	return t.T.Run(name, func(sub *testing.T) { f(testingT{sub}) })
}

// WrapT gives t as a T.
func WrapT(t *testing.T) T { return testingT{t} } //nolint:thelper // WrapT only wraps t and reports nothing

// CorpusResult is the member corpus of the traceability record: the result of a run of the pinned corpus [CFR-003].
type CorpusResult struct {
	// Cases is the number of cases of the pinned corpus. A skipped case counts.
	Cases int `json:"cases"`
	// Failed holds the ids of the cases that failed or did not run and that the record of expected failures does not
	// list. A skipped case is not in it. It is never nil, so that it encodes as [].
	Failed []string `json:"failed"`
	// Expected holds the ids of the record of expected failures, in the order of the record. It is never nil, so that
	// it encodes as [].
	Expected []string `json:"expected"`
}

// Run runs each case of corpus as a subtest of t, named with the id of the case [CFR-001]. Then it reports each id of
// rec that is not the id of a case. A skipped case, and a listed case that does not pass, are skipped with the reason.
//
// The result states the run for the member corpus of the traceability record. The boolean is true only when each case
// of the corpus got a result in this run. It is false when the test runner did not call the function of a subtest, as
// a -run pattern that selects some subtests does. The result is then partial, and a caller must not compare it with a
// recorded corpus result.
func Run(t T, corpus *Corpus, adapter Adapter, rec *Record) (CorpusResult, bool) {
	result := CorpusResult{
		Cases:    len(corpus.Cases),
		Failed:   []string{},
		Expected: append([]string{}, rec.ids...),
	}
	evaluated := 0
	for _, cs := range corpus.Cases {
		t.Run(cs.ID, func(t T) {
			evaluated++
			res := corpus.Evaluate(cs, adapter)
			listed := rec.Has(cs.ID)
			if (res.Status == Failed || res.Status == NotRun) && !listed {
				result.Failed = append(result.Failed, cs.ID)
			}
			if err := Verdict(res, listed); err != nil {
				t.Error(cs.ID + ": " + err.Error())
				return
			}
			switch {
			case res.Status == Skipped:
				t.Skip("skipped: " + res.Reason)
			case listed:
				t.Skip("expected failure, " + res.Status.String() + ": " + res.Reason)
			}
		})
	}
	for _, id := range Stale(rec, corpus.Cases) {
		t.Error(fmt.Sprintf("the record of expected failures lists %q, which is not the id of a case", id))
	}
	return result, evaluated == len(corpus.Cases)
}

// CompareCorpus compares the member corpus of the traceability record with the result of a run [CFR-003]. The order
// of the ids does not matter. It first checks each array of recorded for an id that occurs twice, and the two arrays
// for a common id, because the pinned contract rejects both.
//
// It returns nil when the members agree. Otherwise it returns one error with one line for each difference, in sorted
// order. Each line names the member and the id. A nil recorded stands for a record with no member corpus. The caller
// must pass a run that has a result for each case, as the boolean result of Run states.
func CompareCorpus(recorded *CorpusResult, run CorpusResult) error {
	if recorded == nil {
		return errors.New("the traceability record has no member corpus")
	}
	var lines []string
	if recorded.Cases != run.Cases {
		lines = append(lines, fmt.Sprintf("corpus.cases is %d, and the pinned corpus has %d cases", recorded.Cases, run.Cases))
	}
	lines = append(lines, repeated("expected", recorded.Expected)...)
	lines = append(lines, repeated("failed", recorded.Failed)...)
	recordedExpected, runExpected := idSet(recorded.Expected), idSet(run.Expected)
	recordedFailed, runFailed := idSet(recorded.Failed), idSet(run.Failed)
	for id := range recordedExpected {
		if recordedFailed[id] {
			lines = append(lines, fmt.Sprintf("corpus holds %q in expected and in failed", id))
		}
	}
	lines = append(lines, missing(recordedExpected, runExpected,
		"corpus.expected does not hold %q, which the expected-failure record lists")...)
	lines = append(lines, missing(runExpected, recordedExpected,
		"corpus.expected holds %q, which the expected-failure record does not list")...)
	lines = append(lines, missing(recordedFailed, runFailed,
		"corpus.failed does not hold %q, which the run failed or did not run")...)
	lines = append(lines, missing(runFailed, recordedFailed,
		"corpus.failed holds %q, which is not a failed or not run case of the run")...)
	if len(lines) == 0 {
		return nil
	}
	sort.Strings(lines)
	return errors.New(strings.Join(lines, "\n"))
}

// idSet returns the ids as a set.
func idSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

// missing returns one formatted line for each id that is in want but not in have.
func missing(have, want map[string]bool, format string) []string {
	var lines []string
	for id := range want {
		if !have[id] {
			lines = append(lines, fmt.Sprintf(format, id))
		}
	}
	return lines
}

// repeated returns one line for each id that occurs more than once in the array member of the corpus result.
func repeated(member string, ids []string) []string {
	var lines []string
	seen := make(map[string]int, len(ids))
	for _, id := range ids {
		seen[id]++
		if seen[id] == 2 {
			lines = append(lines, fmt.Sprintf("corpus.%s holds %q more than once", member, id))
		}
	}
	return lines
}
