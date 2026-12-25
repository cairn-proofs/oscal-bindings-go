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
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// fakeT records the calls of Run.
type fakeT struct {
	name   string
	root   *fakeRoot
	failed bool
}

type fakeRoot struct {
	errors  []string
	skips   map[string]string
	started []string
}

type skipSignal struct{}

func newFakeT() *fakeT {
	return &fakeT{root: &fakeRoot{skips: map[string]string{}}}
}

func (f *fakeT) Run(name string, fn func(T)) bool {
	f.root.started = append(f.root.started, name)
	sub := &fakeT{name: name, root: f.root}
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(skipSignal); !ok {
					panic(r)
				}
			}
		}()
		fn(sub)
	}()
	return !sub.failed
}

func (f *fakeT) Error(args ...any) {
	f.failed = true
	f.root.errors = append(f.root.errors, f.name+"|"+strings.TrimSpace(sprint(args...)))
}

// Skip stops the subtest, as *testing.T does.
func (f *fakeT) Skip(args ...any) {
	f.root.skips[f.name] = strings.TrimSpace(sprint(args...))
	panic(skipSignal{})
}

func sprint(args ...any) string {
	var b strings.Builder
	for _, a := range args {
		b.WriteString(a.(string))
	}
	return b.String()
}

func smallRunCorpus(t *testing.T) *Corpus {
	t.Helper()
	corpus := smallCorpus(t)
	corpus.Cases = []Case{
		mustCase(t, `{"id":"good","operation":"parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"parse-error"}`),
		mustCase(t, `{"id":"wrong","operation":"parse","input":"documents/doc.json","expected-category":"parse-error"}`),
		mustCase(t, `{"id":"open","operation":"parse-file","input":"documents/dir","expected-category":"read-error"}`),
		mustCase(t, `{"id":"yaml","operation":"parse","yaml":false,"input":"documents/doc.json","expected-category":"parse-error"}`),
	}
	return corpus
}

// smallRunAdapter passes "good", fails "wrong", and does not run "open".
func smallRunAdapter() Adapter {
	return fakeAdapter{
		parseTyped: func(string, string) error { return oscalerr.NewParseError("x") },
		parse:      func(Input) (bool, error) { return false, errors.New("not an oscal error") },
	}
}

func TestRunScenarios(t *testing.T) {
	tests := []struct {
		name string
		// scenario is the scenario of CFR-002 that the test shows.
		scenario   string
		record     *Record
		wantErrors []string
		wantSkips  map[string]string
	}{
		{
			name:     "record lists the failed and the not run case",
			scenario: "CFR-002.04",
			record:   NewRecord("wrong", "open"),
			wantSkips: map[string]string{
				"wrong": "expected failure, failed",
				"open":  "expected failure, not run",
				"yaml":  "skipped: ",
			},
		},
		{
			name:       "listed case that passes",
			scenario:   "CFR-002.01",
			record:     NewRecord("good", "wrong", "open"),
			wantErrors: []string{`good|good: the case passed`},
		},
		{
			name:       "stale id",
			scenario:   "CFR-002.02",
			record:     NewRecord("wrong", "open", "gone"),
			wantErrors: []string{`|the record of expected failures lists "gone"`},
		},
		{
			name:     "failed and not run case that are not listed",
			scenario: "CFR-002.03",
			record:   NewRecord(),
			wantErrors: []string{
				`wrong|wrong: the case is failed and is not listed`,
				`open|open: the case is not run and is not listed`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.scenario+" "+tt.name, func(t *testing.T) {
			ft := newFakeT()
			if _, ok := Run(ft, smallRunCorpus(t), smallRunAdapter(), tt.record); !ok {
				t.Error("Run reported a partial run, but each case ran")
			}

			if got, want := ft.root.started, []string{"good", "wrong", "open", "yaml"}; !reflect.DeepEqual(got, want) {
				t.Errorf("subtests = %v, want %v", got, want)
			}
			if len(ft.root.errors) != len(tt.wantErrors) {
				t.Fatalf("errors = %q, want %d errors that start with %q", ft.root.errors, len(tt.wantErrors), tt.wantErrors)
			}
			for i, want := range tt.wantErrors {
				if !strings.HasPrefix(ft.root.errors[i], want) {
					t.Errorf("error %d = %q, want prefix %q", i, ft.root.errors[i], want)
				}
			}
			for name, want := range tt.wantSkips {
				if got, ok := ft.root.skips[name]; !ok || !strings.HasPrefix(got, want) {
					t.Errorf("skip of %s = %q (%t), want prefix %q", name, got, ok, want)
				}
			}
		})
	}
}

func TestReadRecord(t *testing.T) {
	rec, err := ReadRecord(strings.NewReader("# a comment\n\nparse/a\n  parse/b  \n# another\nparse/a\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !rec.Has("parse/a") || !rec.Has("parse/b") || rec.Has("# a comment") || rec.Has("") || rec.Has("parse/c") {
		t.Errorf("unexpected record %+v", rec)
	}
	stale := Stale(rec, []Case{{ID: "parse/b"}})
	if len(stale) != 1 || stale[0] != "parse/a" {
		t.Errorf("Stale = %v, want [parse/a]", stale)
	}
}

func TestVerdict(t *testing.T) {
	tests := []struct {
		status Status
		listed bool
		fails  bool
	}{
		{Passed, false, false},
		{Passed, true, true},
		{Failed, false, true},
		{Failed, true, false},
		{NotRun, false, true},
		{NotRun, true, false},
		{Skipped, false, false},
		{Skipped, true, false},
	}
	for _, tt := range tests {
		err := Verdict(Result{Status: tt.status, Reason: "r"}, tt.listed)
		if (err != nil) != tt.fails {
			t.Errorf("Verdict(%v, listed %t) = %v, fails = %t", tt.status, tt.listed, err, tt.fails)
		}
	}
}

// skippingT is a fakeT whose Run does not call the function for the subtest named skip, as a -run pattern does.
type skippingT struct {
	*fakeT
	skip string
}

func (s skippingT) Run(name string, fn func(T)) bool {
	if name == s.skip {
		return true
	}
	return s.fakeT.Run(name, fn)
}

func TestRunResult(t *testing.T) {
	t.Run("an empty record", func(t *testing.T) {
		got, ok := Run(newFakeT(), smallRunCorpus(t), smallRunAdapter(), NewRecord())
		want := CorpusResult{Cases: 4, Failed: []string{"wrong", "open"}, Expected: []string{}}
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("Run = %+v, %t, want %+v, true (the skipped case yaml is not failed)", got, ok, want)
		}
	})
	t.Run("a record that lists the failed cases", func(t *testing.T) {
		got, ok := Run(newFakeT(), smallRunCorpus(t), smallRunAdapter(), NewRecord("wrong"))
		want := CorpusResult{Cases: 4, Failed: []string{"open"}, Expected: []string{"wrong"}}
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("Run = %+v, %t, want %+v, true", got, ok, want)
		}
	})
	t.Run("a subtest that does not run", func(t *testing.T) {
		ft := skippingT{fakeT: newFakeT(), skip: "open"}
		if _, ok := Run(ft, smallRunCorpus(t), smallRunAdapter(), NewRecord()); ok {
			t.Error("Run reported a result for each case, but one subtest did not run")
		}
	})
	t.Run("an empty result encodes with empty arrays", func(t *testing.T) {
		got, ok := Run(newFakeT(), &Corpus{}, smallRunAdapter(), NewRecord())
		out, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		if want := `{"cases":0,"failed":[],"expected":[]}`; !ok || string(out) != want {
			t.Errorf("Run = %s, %t, want %s, true", out, ok, want)
		}
	})
}

// CompareCorpus reports each difference between the member corpus of the record and the run, among them an id in
// corpus.failed that is not a failed or not run case of the pinned corpus.
//
//spec:proves SRF-018.01 SRF-019.02
func TestCompareCorpus(t *testing.T) {
	run := CorpusResult{Cases: 546, Failed: []string{"c", "d"}, Expected: []string{"a", "b"}}
	tests := []struct {
		name string
		// scenario is the scenario of CFR-003 that the test shows.
		scenario string
		recorded *CorpusResult
		// want holds the lines of the error, in order. It is empty when the members agree.
		want []string
	}{
		{
			name:     "the members agree, in another order",
			scenario: "CFR-003.01",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"d", "c"}, Expected: []string{"b", "a"}},
		},
		{
			name:     "no member corpus",
			scenario: "CFR-003.05",
			recorded: nil,
			want:     []string{"the traceability record has no member corpus"},
		},
		{
			name:     "a count of another corpus",
			scenario: "CFR-003.02",
			recorded: &CorpusResult{Cases: 500, Failed: []string{"c", "d"}, Expected: []string{"a", "b"}},
			want:     []string{"corpus.cases is 500, and the pinned corpus has 546 cases"},
		},
		{
			name:     "an expected failure that the record does not state",
			scenario: "CFR-003.03",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"c", "d"}, Expected: []string{"a"}},
			want:     []string{`corpus.expected does not hold "b", which the expected-failure record lists`},
		},
		{
			name:     "an expected id that the expected-failure record does not list",
			scenario: "CFR-003.03",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"c", "d"}, Expected: []string{"a", "b", "x"}},
			want:     []string{`corpus.expected holds "x", which the expected-failure record does not list`},
		},
		{
			name:     "a failed case that the record does not state",
			scenario: "CFR-003.04",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"c"}, Expected: []string{"a", "b"}},
			want:     []string{`corpus.failed does not hold "d", which the run failed or did not run`},
		},
		{
			name:     "an id that the run does not give",
			scenario: "CFR-003.04",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"c", "d", "y"}, Expected: []string{"a", "b"}},
			want:     []string{`corpus.failed holds "y", which is not a failed or not run case of the run`},
		},
		{
			name:     "an expected id twice",
			scenario: "CFR-003.03",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"c", "d"}, Expected: []string{"a", "b", "a"}},
			want:     []string{`corpus.expected holds "a" more than once`},
		},
		{
			name:     "a failed id twice",
			scenario: "CFR-003.04",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"c", "d", "c"}, Expected: []string{"a", "b"}},
			want:     []string{`corpus.failed holds "c" more than once`},
		},
		{
			name:     "an id in both arrays",
			scenario: "CFR-003.04",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"c", "d", "a"}, Expected: []string{"a", "b"}},
			want: []string{
				`corpus holds "a" in expected and in failed`,
				`corpus.failed holds "a", which is not a failed or not run case of the run`,
			},
		},
		{
			name:     "a repeated id in both arrays gives one line for the common id",
			scenario: "CFR-003.04",
			recorded: &CorpusResult{Cases: 546, Failed: []string{"c", "d", "a"}, Expected: []string{"a", "b", "a"}},
			want: []string{
				`corpus holds "a" in expected and in failed`,
				`corpus.expected holds "a" more than once`,
				`corpus.failed holds "a", which is not a failed or not run case of the run`,
			},
		},
		{
			name:     "two differences give two sorted lines",
			scenario: "CFR-003.02",
			recorded: &CorpusResult{Cases: 1, Failed: []string{"c", "d"}, Expected: []string{"a"}},
			want: []string{
				`corpus.cases is 1, and the pinned corpus has 546 cases`,
				`corpus.expected does not hold "b", which the expected-failure record lists`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.scenario+" "+tt.name, func(t *testing.T) {
			err := CompareCorpus(tt.recorded, run)
			if len(tt.want) == 0 {
				if err != nil {
					t.Errorf("CompareCorpus = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("CompareCorpus = nil, want %q", tt.want)
			}
			if got, want := err.Error(), strings.Join(tt.want, "\n"); got != want {
				t.Errorf("CompareCorpus = %q, want %q", got, want)
			}
		})
	}
}
