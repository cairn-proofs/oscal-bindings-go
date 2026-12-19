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

package oscal

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/constraint"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

const catalogHead = `{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
	`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}`

// catalogWithControls writes a catalog that conforms to the schema, with the JSON of the member controls.
func catalogWithControls(controls string) string {
	return catalogHead + `, "controls": ` + controls + `}}`
}

// parseError returns the parse error of a document, or fails the test when there is none.
func parseError(t *testing.T, doc string) *Error {
	t.Helper()
	got, err := Parse([]byte(doc))
	var perr *Error
	if !errors.As(err, &perr) || !errors.Is(err, ErrParse) {
		t.Fatalf("Parse gives %v and %T, want a parse error", err, got)
	}
	if got != nil {
		t.Errorf("Parse gives a document with an error")
	}
	return perr
}

// failingEvaluator is an evaluator that returns one failure for each tree [CEV-002.01].
type failingEvaluator struct{}

func (failingEvaluator) Check(_ []constraint.Entry, _ jsontree.Value, _ constraint.Limits) (constraint.Result, error) {
	return constraint.Result{Failures: []constraint.Failure{{ID: "fake", Location: jsontree.Path{{Name: "catalog"}}}}}, nil
}

// replaceEvaluator sets the evaluator of the parse path for one test.
func replaceEvaluator(t *testing.T, ev constraint.Evaluator) {
	t.Helper()
	old := constraintEvaluator
	constraintEvaluator = ev
	t.Cleanup(func() { constraintEvaluator = old })
}

// TestConstraintFakeEvaluator tests [CEV-002.01]: the parse path reports a parse error for each document that passes the
// schema check, when its evaluator returns one failure.
func TestConstraintFakeEvaluator(t *testing.T) {
	replaceEvaluator(t, failingEvaluator{})
	perr := parseError(t, minimalCatalog)
	if len(perr.Entries) != 1 || perr.Entries[0].ConstraintID != "fake" || perr.Entries[0].Location != "$['catalog']" {
		t.Errorf("the entries are %+v, want one entry for the fake failure", perr.Entries)
	}
	if !strings.Contains(perr.Entries[0].Message, "fake") {
		t.Errorf("the message %q does not name the id", perr.Entries[0].Message)
	}
	if Valid([]byte(minimalCatalog)) {
		t.Error("Valid returns true for a document that the evaluator fails")
	}
}

const badProp = `[{"id": "c1", "title": "C", "props": [{"name": "bogus", "value": "v"}]}]`

// TestConstraintFirstProperty tests [CEV-005.01].
func TestConstraintFirstProperty(t *testing.T) {
	perr := parseError(t, catalogWithControls(badProp))
	var found bool
	for _, e := range perr.Entries {
		if e.ConstraintID == "oscal-control-prop-name" {
			found = true
			if e.Location != "$['catalog']['controls'][0]['props'][0]['name']" {
				t.Errorf("the location is %s", e.Location)
			}
			if !strings.Contains(e.Message, "oscal-control-prop-name") {
				t.Errorf("the message %q does not name the id", e.Message)
			}
		}
	}
	if !found {
		t.Errorf("the entries %+v have no entry for oscal-control-prop-name", perr.Entries)
	}
	if perr.Limit != "" || perr.Incomplete {
		t.Errorf("the error has the limit %q and Incomplete %v, want none", perr.Limit, perr.Incomplete)
	}
}

// TestConstraintTwoEntriesAtOneLocation tests [CEV-005.02].
func TestConstraintTwoEntriesAtOneLocation(t *testing.T) {
	perr := parseError(t, catalogWithControls(
		`[{"id": "c1", "title": "C", "controls": [{"id": "c2", "title": "D", "parts": [{"name": "bogus"}]}]}]`))
	loc := "$['catalog']['controls'][0]['controls'][0]['parts'][0]['name']"
	var ids []string
	for _, e := range perr.Entries {
		if e.Location == loc {
			ids = append(ids, e.ConstraintID)
		}
	}
	if len(ids) != 2 || ids[0] != "oscal-control-part-name" || ids[1] != "oscal-control-statement-part-name" {
		t.Errorf("the entries at %s are for %q, want the two entries in the order of the manifest", loc, ids)
	}
}

// TestConstraintSchemaFailureGivesNoConstraintEntry tests [CEV-005.03] and [JCD-001.04].
func TestConstraintSchemaFailureGivesNoConstraintEntry(t *testing.T) {
	doc := strings.Replace(catalogWithControls(badProp), `"catalog": {`, `"catalog": {"unknown": 1, `, 1)
	perr := parseError(t, doc)
	if len(perr.Entries) == 0 {
		t.Fatal("the error has no entry of the schema check")
	}
	for _, e := range perr.Entries {
		if e.ConstraintID != "" {
			t.Errorf("the entry %+v carries a constraint identifier", e)
		}
	}
}

// TestConstraintValidCheck tests [CEV-005.04].
func TestConstraintValidCheck(t *testing.T) {
	if Valid([]byte(catalogWithControls(badProp))) {
		t.Error("Valid returns true for a document that fails a constraint")
	}
	if !Valid([]byte(minimalCatalog)) {
		t.Error("Valid returns false for a document that passes")
	}
}

// TestConstraintPriorityProperty tests [JCD-001.03]: a control property of the OSCAL namespace with the name priority.
func TestConstraintPriorityProperty(t *testing.T) {
	perr := parseError(t, catalogWithControls(
		`[{"id": "c1", "title": "C", "props": [{"name": "priority", "value": "P1", "ns": "http://csrc.nist.gov/ns/oscal"}]}]`))
	if len(perr.Entries) == 0 {
		t.Fatal("the error has no entry")
	}
	for _, e := range perr.Entries {
		if e.ConstraintID == "" {
			t.Errorf("the entry %+v has no constraint identifier", e)
		}
	}
}

// TestConstraintEachOperationGivesTheVerdictOfParse checks that the typed parsers, ParseFile and Valid give the same verdict
// as Parse for a document that fails a constraint.
func TestConstraintEachOperationGivesTheVerdictOfParse(t *testing.T) {
	doc := catalogWithControls(badProp)
	_, want := Parse([]byte(doc))
	if want == nil {
		t.Fatal("Parse accepts the document")
	}
	path := filepath.Join(t.TempDir(), "doc.json")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	_, typed := ParseCatalog([]byte(doc))
	_, fromString := ParseString(doc)
	_, fromFile := ParseFile(path)
	for name, err := range map[string]error{"ParseCatalog": typed, "ParseString": fromString, "ParseFile": fromFile} {
		var perr *Error
		if !errors.As(err, &perr) || !errors.Is(err, ErrParse) || len(perr.Entries) == 0 {
			t.Errorf("%s gives %v, want a parse error with entries", name, err)
			continue
		}
		if err.Error() != want.Error() {
			t.Errorf("%s gives %q, Parse gives %q", name, err, want)
		}
	}
	if Valid([]byte(doc)) {
		t.Error("Valid returns true")
	}
	var catalog CatalogDocument
	if err := catalog.UnmarshalJSON([]byte(doc)); !errors.Is(err, ErrParse) {
		t.Errorf("UnmarshalJSON of the document wrapper gives %v, want a parse error", err)
	}
}

// propsControl writes the member controls with one control that holds n properties that oscal-control-prop-name rejects.
func propsControl(n int) string {
	items := make([]string, n)
	for i := range items {
		items[i] = `{"name": "bogus", "value": "v"}`
	}
	return `[{"id": "c1", "title": "C", "props": [` + strings.Join(items, ",") + `]}]`
}

// TestConstraintMoreFailuresThanTheLimit tests [CEV-008.01].
func TestConstraintMoreFailuresThanTheLimit(t *testing.T) {
	perr := parseError(t, catalogWithControls(propsControl(2000)))
	if perr.Limit != "constraint-failures" || !perr.Incomplete || len(perr.Entries) != 1000 {
		t.Errorf("the error has the limit %q, Incomplete %v and %d entries, want constraint-failures, true and 1000",
			perr.Limit, perr.Incomplete, len(perr.Entries))
	}
	if Valid([]byte(catalogWithControls(propsControl(2000)))) {
		t.Error("Valid returns true for a document that the failure limit stops")
	}
}

// TestConstraintFewerFailuresThanTheLimit tests [CEV-008.02].
func TestConstraintFewerFailuresThanTheLimit(t *testing.T) {
	perr := parseError(t, catalogWithControls(propsControl(3)))
	if perr.Limit != "" || perr.Incomplete {
		t.Errorf("the error has the limit %q and Incomplete %v, want none", perr.Limit, perr.Incomplete)
	}
	n := 0
	for _, e := range perr.Entries {
		if e.ConstraintID == "oscal-control-prop-name" {
			n++
		}
	}
	if n != 3 {
		t.Errorf("the error has %d entries for oscal-control-prop-name, want 3", n)
	}
}

// nestedControls writes the member controls with depth controls, each inside the one before. The innermost control holds
// parts parts that each have a name and a prose member.
func nestedControls(depth, parts int) string {
	var b strings.Builder
	b.WriteString(`[`)
	for i := 0; i < depth; i++ {
		b.WriteString(`{"id": "c` + strconv.Itoa(i) + `", "title": "C"`)
		if i < depth-1 {
			b.WriteString(`, "controls": [`)
		}
	}
	b.WriteString(`, "parts": [`)
	for i := 0; i < parts; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"name": "guidance", "prose": "p"}`)
	}
	b.WriteString(`]`)
	for i := depth - 1; i >= 0; i-- {
		b.WriteString(`}`)
		if i > 0 {
			b.WriteString(`]`)
		}
	}
	b.WriteString(`]`)
	return b.String()
}

// peakHeap runs f and returns the largest HeapInuse that a sampler read every 10 ms while f ran.
func peakHeap(f func()) uint64 {
	runtime.GC()
	var peak atomic.Uint64
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		var ms runtime.MemStats
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				runtime.ReadMemStats(&ms)
				if ms.HeapInuse > peak.Load() {
					peak.Store(ms.HeapInuse)
				}
			}
		}
	}()
	f()
	close(stop)
	<-done
	return peak.Load()
}

// deepestDocument returns the catalog with the most nested controls that the JSON reader accepts, with 2,000 parts in the
// innermost control.
func deepestDocument(t *testing.T) string {
	t.Helper()
	depth := 400
	for {
		if _, err := jsontree.Parse([]byte(catalogWithControls(nestedControls(depth+1, 2000)))); err != nil {
			break
		}
		depth++
	}
	return catalogWithControls(nestedControls(depth, 2000))
}

// TestConstraintDeepControlsGiveTheWorkLimit tests [CEV-007.02] and [CEV-007.03].
func TestConstraintDeepControlsGiveTheWorkLimit(t *testing.T) {
	doc := []byte(deepestDocument(t))
	var err error
	start := time.Now()
	peak := peakHeap(func() { _, err = Parse(doc) })
	elapsed := time.Since(start)
	var perr *Error
	if !errors.As(err, &perr) || perr.Limit != "constraint-work" || len(perr.Entries) != 0 {
		t.Fatalf("Parse gives %v, want a parse error with the limit constraint-work and no entry", err)
	}
	if elapsed > 10*time.Second {
		t.Errorf("Parse took %v, want less than 10 s", elapsed)
	}
	if peak > 200<<20 {
		t.Errorf("the peak heap is %d MB, want less than 200 MB", peak>>20)
	}
	if Valid(doc) {
		t.Error("Valid returns true for the document that the work limit stops [CEV-007.03]")
	}
}

// TestConstraintLimitsGiveNoCorpusCase tests that no parse case of the corpus gives an error with a constraint limit. The
// conformance runner skips the comparison of the entries for an error with a limit.
func TestConstraintLimitsGiveNoCorpusCase(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := conformance.LoadCorpus(archive, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, c := range corpus.Cases {
		if c.Operation != "parse" || c.YAML != nil || c.Input == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(corpus.Dir, filepath.FromSlash(c.Input)))
		if err != nil {
			continue
		}
		checked++
		_, err = Parse(data)
		var perr *Error
		if errors.As(err, &perr) && (perr.Limit == "constraint-work" || perr.Limit == "constraint-failures") {
			t.Errorf("the case %s gives the limit %s", c.ID, perr.Limit)
		}
	}
	if checked < 200 {
		t.Errorf("the test parsed %d cases, want at least 200", checked)
	}
}
