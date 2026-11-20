package conformance

import (
	"errors"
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
	corpus := smallCorpus(t)
	corpus.Cases = []Case{
		mustCase(t, `{"id":"good","operation":"parse-typed","input":"documents/doc.json","document-type":"catalog","expected-category":"parse-error"}`),
		mustCase(t, `{"id":"wrong","operation":"parse","input":"documents/doc.json","expected-category":"parse-error"}`),
		mustCase(t, `{"id":"open","operation":"parse-file","input":"documents/dir","expected-category":"read-error"}`),
		mustCase(t, `{"id":"yaml","operation":"yaml-parse","input":"documents/doc.json","expected-category":"parse-error"}`),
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
			Run(ft, smallRunCorpus(t), smallRunAdapter(), tt.record)

			if got, want := ft.root.started, []string{"good", "wrong", "open", "yaml"}; strings.Join(got, ",") != strings.Join(want, ",") {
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
