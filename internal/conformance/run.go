package conformance

import (
	"bufio"
	"fmt"
	"io"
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
func WrapT(t *testing.T) T { return testingT{t} }

// Run runs each case of corpus as a subtest of t, named with the id of the case [CFR-001]. Then it reports each id of
// rec that is not the id of a case. A skipped case, and a listed case that does not pass, are skipped with the reason.
func Run(t T, corpus *Corpus, adapter Adapter, rec *Record) {
	for _, cs := range corpus.Cases {
		t.Run(cs.ID, func(t T) {
			res := corpus.Evaluate(cs, adapter)
			listed := rec.Has(cs.ID)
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
}
