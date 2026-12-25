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
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// elementFailures runs CheckElement with the default evaluator, and returns each failure as "id location".
func elementFailures(t testing.TB, typeName, text string) []string {
	t.Helper()
	res, err := CheckElement(Default, typeName, tree(t, text))
	if err != nil {
		t.Fatal(err)
	}
	if res.Incomplete {
		t.Fatal("CheckElement: the result is incomplete")
	}
	return texts(res)
}

func texts(res Result) []string {
	out := make([]string, len(res.Failures))
	for i, f := range res.Failures {
		out[i] = f.ID + " " + f.Location.String()
	}
	return out
}

func wantTexts(t *testing.T, got []string, expected ...string) {
	t.Helper()
	if !slices.Equal(got, expected) && (len(got) != 0 || len(expected) != 0) {
		t.Errorf("the failures are %q, want %q", got, expected)
	}
}

// TestElementHashWithTheWrongLength tests [CEV-010.01].
func TestElementHashWithTheWrongLength(t *testing.T) {
	got := elementFailures(t, "hash", `{"algorithm":"SHA-256","value":"`+strings.Repeat("a", 63)+`"}`)
	wantTexts(t, got, "oscal-check-hash-length-SHA2-3-256 $[0]['value']")
	wantTexts(t, elementFailures(t, "hash", `{"algorithm":"SHA-256","value":"`+strings.Repeat("a", 64)+`"}`))
}

// TestElementReferenceThatTheElementCannotDecide tests [CEV-010.02].
func TestElementReferenceThatTheElementCannotDecide(t *testing.T) {
	wantTexts(t, elementFailures(t, "responsible-party",
		`{"role-id":"creator","party-uuids":["11111111-1111-4111-8111-111111111111"]}`))
}

// TestElementEntryWithNoQueryForTheType tests [CEV-010.03]. The entry on property that lists the name marking has no
// element context query for the type property.
func TestElementEntryWithNoQueryForTheType(t *testing.T) {
	wantTexts(t, elementFailures(t, "property", `{"name":"sort-id","value":"x"}`))
}

// TestElementIndexEntries tests [CEV-010.04]: a reference that an index-has-key entry resolves fails for a catalog
// element whose back matter holds no target, and the same reference fails in the document.
func TestElementIndexEntries(t *testing.T) {
	link := `{"rel":"reference","href":"#missing","text":"x"}`
	catalog := `{"uuid":"11111111-1111-4111-8111-111111111111","metadata":{"title":"t","links":[` + link + `]}}`
	const id = "oscal-metadata-link-reference-index-back-matter-resource"
	wantTexts(t, elementFailures(t, "catalog", catalog), id+" $[0]['metadata']['links'][0]")
	document := realFailures(t, `{"catalog":`+catalog+`}`)
	if !slices.ContainsFunc(document, func(f string) bool { return strings.HasPrefix(f, id+" ") }) {
		t.Errorf("the document gives the failures %q, want the failure of %s", document, id)
	}
}

// TestElementTwoComponentsWithOneIdentifier tests [CEV-010.05]: two components of a system-implementation element with
// the same uuid give one failure of the index entry.
func TestElementTwoComponentsWithOneIdentifier(t *testing.T) {
	component := `{"uuid":"22222222-2222-4222-8222-222222222222","type":"software","title":"C",` +
		`"description":"D","status":{"state":"operational"}}`
	element := `{"users":[{"uuid":"11111111-1111-4111-8111-111111111111"}],"components":[` +
		component + `,` + component + `]}`
	wantTexts(t, elementFailures(t, "system-implementation", element),
		"oscal-system-implementation-component-uuid-index $[0]['components'][1]")
}

// TestElementIndexFailuresOverTheLimit checks that the failure limit applies to the failures of the index entries that
// CEV-010 now admits [CEV-012]. A catalog with 1,002 parties that share one uuid gives 1,001 failures of
// oscal-index-metadata-party-uuid, so the result holds the first 1,000 and is incomplete.
func TestElementIndexFailuresOverTheLimit(t *testing.T) {
	members, ok := tree(t, partiesDoc(FailureLimit+2)).(jsontree.Object)
	if !ok || len(members) != 1 || members[0].Key != "catalog" {
		t.Fatal("the catalog document does not hold one member catalog")
	}
	res, err := CheckElement(Default, "catalog", members[0].Value)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Incomplete || len(res.Failures) != FailureLimit {
		t.Fatalf("the result has %d failures and Incomplete %v, want %d and true",
			len(res.Failures), res.Incomplete, FailureLimit)
	}
	for i, f := range res.Failures {
		if f.ID != "oscal-index-metadata-party-uuid" {
			t.Fatalf("failure %d is %s at %s, want only failures of oscal-index-metadata-party-uuid",
				i, f.ID, f.Location)
		}
	}
}

// TestElementEntryWithNoID checks that an entry with no id gives no failure for an element, and that an entry with an
// id does [CEV-003].
func TestElementEntryWithNoID(t *testing.T) {
	manifest := func(id string) string {
		return `{"kind":"allowed-values",` + idMember(id) + `,"allow-other":false,"context":{"document":["$"],` +
			`"elements":{"thing":["$[0]"]}},"target":["$[0]['n']"],"values":["a"]}`
	}
	for id, want := range map[string]int{"": 0, "closed": 1} {
		entries := buildElementEntries(build(t, manifest(id)), "thing")
		res, err := Run(Default, entries, jsontree.Array{tree(t, `{"n":"z"}`)})
		if err != nil || len(res.Failures) != want {
			t.Errorf("the entry with the id %q gives %v and %v, want %d failures", id, res, err, want)
		}
	}
}

// checkList runs CheckList on the manifest entries of the type mapping.
func checkList(t testing.TB, ev Evaluator, text string) Result {
	t.Helper()
	items, ok := tree(t, text).(jsontree.Array)
	if !ok {
		t.Fatal("the list is not an array")
	}
	res, err := CheckList(ev, "mapping", items)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// mappingProps writes a mapping item that has n properties with the name bogus. The entry
// oscal-metadata-prop-name-values rejects the name.
func mappingProps(n int) string {
	return `{"props":[` + strings.TrimSuffix(strings.Repeat(`{"name":"bogus","value":"x"},`, n), ",") + `]}`
}

// TestListFailureInTheSecondItem tests [CEV-011.01].
func TestListFailureInTheSecondItem(t *testing.T) {
	res := checkList(t, Default, `[{},`+mappingProps(1)+`]`)
	wantTexts(t, texts(res), "oscal-metadata-prop-name-values $[0][1]['props'][0]['name']")
	if res.Incomplete {
		t.Error("the result is incomplete")
	}
}

// TestSingleItemIsEvaluatedAtTheElement tests [CEV-011.02].
func TestSingleItemIsEvaluatedAtTheElement(t *testing.T) {
	wantTexts(t, elementFailures(t, "mapping", mappingProps(1)), "oscal-metadata-prop-name-values $[0]['props'][0]['name']")
}

// TestEmptyList tests [CEV-011.03].
func TestEmptyList(t *testing.T) {
	res := checkList(t, Default, `[]`)
	if len(res.Failures) != 0 || res.Incomplete {
		t.Errorf("an empty list gives %+v", res)
	}
}

// TestListFailuresOfTwoItemsOverTheLimit tests [CEV-012.02].
func TestListFailuresOfTwoItemsOverTheLimit(t *testing.T) {
	res := checkList(t, Default, `[`+mappingProps(600)+`,`+mappingProps(600)+`]`)
	if len(res.Failures) != 1000 || !res.Incomplete {
		t.Fatalf("the result has %d failures and Incomplete %v, want 1000 and true", len(res.Failures), res.Incomplete)
	}
	if got := res.Failures[599].Location.String(); got != "$[0][0]['props'][599]['name']" {
		t.Errorf("the failure 599 is at %s, want the last failure of the first item", got)
	}
	if got := res.Failures[600].Location.String(); got != "$[0][1]['props'][0]['name']" {
		t.Errorf("the failure 600 is at %s, want the first failure of the second item", got)
	}
	if got := res.Failures[999].Location.String(); got != "$[0][1]['props'][399]['name']" {
		t.Errorf("the failure 999 is at %s, want the 400th failure of the second item", got)
	}
}

// TestListWithExactlyTheLimit tests [CEV-012.04] and [CEV-012.05].
func TestListWithExactlyTheLimit(t *testing.T) {
	for second, incomplete := range map[int]bool{0: false, 1: true} {
		res := checkList(t, Default, `[`+mappingProps(1000)+`,`+mappingProps(second)+`]`)
		if len(res.Failures) != 1000 || res.Incomplete != incomplete {
			t.Errorf("a second item with %d failures gives %d failures and Incomplete %v, want 1000 and %v",
				second, len(res.Failures), res.Incomplete, incomplete)
		}
		if got := res.Failures[999].Location.String(); got != "$[0][0]['props'][999]['name']" {
			t.Errorf("the failure 999 is at %s, want the last failure of the first item", got)
		}
	}
}

// TestListWorkLimitIsForEachItem tests that the error of the work limit of one item stops the list with no failure.
func TestListWorkLimitIsForEachItem(t *testing.T) {
	items := tree(t, `[`+mappingProps(2)+`,`+mappingProps(2)+`]`).(jsontree.Array)
	res, err := CheckList(workEvaluator{}, "mapping", items)
	if !errors.Is(err, ErrWorkLimit) || len(res.Failures) != 0 {
		t.Errorf("CheckList = %+v and %v, want ErrWorkLimit and no failure", res, err)
	}
	// Each item has its own array: the limits that the evaluator gets are those of an array of one item.
	rec := &fakeEvaluator{}
	if _, err := CheckList(rec, "mapping", items); err != nil {
		t.Fatal(err)
	}
	nodes := int64(1 + 1 + 1 + 2*3) // the array, the item, its props array, and two props, each with a name and a value
	if rec.limits.Work != nodes*WorkPerNode {
		t.Errorf("the work limit of an item is %d, want %d", rec.limits.Work, nodes*WorkPerNode)
	}
}

// workEvaluator is an evaluator whose work is always over the limit.
type workEvaluator struct{}

func (workEvaluator) Check([]Entry, jsontree.Value, Limits) (Result, error) {
	return Result{}, ErrWorkLimit
}

// TestUnknownElementType checks that CheckElement and CheckList reject a name that is not an element type.
func TestUnknownElementType(t *testing.T) {
	if _, err := CheckElement(Default, "hash-algoritm", tree(t, `{}`)); err == nil {
		t.Error("CheckElement accepted an unknown type")
	}
	if _, err := CheckList(Default, "hash-algoritm", jsontree.Array{tree(t, `{}`)}); err == nil {
		t.Error("CheckList accepted an unknown type")
	}
}

// TestListOf2000ItemsIsInProportionToItsNodes checks that a list of 2,000 items takes a time in proportion to its nodes:
// the time is less than six times the time of the same nodes in one document [design decision 6].
func TestListOf2000ItemsIsInProportionToItsNodes(t *testing.T) {
	const n = 2000
	items := make([]string, n)
	for i := range items {
		items[i] = `{"uuid":"11111111-1111-4111-8111-111111111111","props":[{"name":"keywords","value":"x"}],"remarks":"r"}`
	}
	text := "[" + strings.Join(items, ",") + "]"
	list := tree(t, text).(jsontree.Array)
	document := tree(t, `{"mapping-collection":{"mappings":`+text+`}}`)
	best := func(f func()) time.Duration {
		shortest := time.Duration(math.MaxInt64)
		for range 5 {
			start := time.Now()
			f()
			shortest = min(shortest, time.Since(start))
		}
		return shortest
	}
	viaList := best(func() {
		if _, err := CheckList(Default, "mapping", list); err != nil {
			t.Fatal(err)
		}
	})
	viaDocument := best(func() {
		if _, err := Run(Default, Entries(), document); err != nil {
			t.Fatal(err)
		}
	})
	t.Logf("2,000 items: %v as a list, %v as one document", viaList, viaDocument)
	if viaList > 6*viaDocument && !raceEnabled {
		t.Errorf("the list took %v, and the same nodes in one document took %v", viaList, viaDocument)
	}
}

// controlWithProps writes a control element with n properties that oscal-control-prop-name rejects.
func controlWithProps(n int) string {
	var b strings.Builder
	b.WriteString(`{"id":"c","props":[`)
	for i := range n {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"name":"bogus"}`)
	}
	b.WriteString(`]}`)
	return b.String()
}

// TestElementMoreFailuresThanTheLimit tests [CEV-012.01]: the result holds the first 1,000 failures in the order of
// [CEV-004].
func TestElementMoreFailuresThanTheLimit(t *testing.T) {
	element := tree(t, controlWithProps(2000))
	res, err := CheckElement(Default, "control", element)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Incomplete || len(res.Failures) != FailureLimit {
		t.Fatalf("the result has %d failures and Incomplete %v, want %d and true", len(res.Failures), res.Incomplete, FailureLimit)
	}
	full, err := Default.Check(ElementEntries("control"), jsontree.Array{element}, big)
	if err != nil {
		t.Fatal(err)
	}
	if len(full.Failures) < 2000 {
		t.Fatalf("the complete result has %d failures, want at least 2000", len(full.Failures))
	}
	for i, f := range res.Failures {
		if w := full.Failures[i]; f.ID != w.ID || f.Location.String() != w.Location.String() {
			t.Fatalf("failure %d is %s %s, want %s %s", i, f.ID, f.Location, w.ID, w.Location)
		}
	}
}

// TestElementWorkOverTheLimit tests [CEV-012.03]: a control nested as deep as the reader accepts, with 2,000 parts in the
// innermost control.
func TestElementWorkOverTheLimit(t *testing.T) {
	var b strings.Builder
	const levels = 450 // two levels of depth for each control, and two for the parts: under the depth limit of 1,000
	for i := range levels {
		b.WriteString(`{"id":"c` + strconv.Itoa(i) + `"`)
		if i < levels-1 {
			b.WriteString(`,"controls":[`)
		}
	}
	b.WriteString(`,"parts":[`)
	badNames(2000)(&b)
	b.WriteString(`]`)
	for i := levels - 1; i >= 0; i-- {
		b.WriteString(`}`)
		if i > 0 {
			b.WriteString(`]`)
		}
	}
	res, err := CheckElement(Default, "control", tree(t, b.String()))
	if !errors.Is(err, ErrWorkLimit) || len(res.Failures) != 0 {
		t.Errorf("CheckElement = %+v and %v, want ErrWorkLimit and no failure", res, err)
	}
}

// documentWithoutPartialEntries returns the entries of the manifest whose Partial is false. The two partial entries
// have no element context queries, because the remote part of their index is outside any element.
func documentWithoutPartialEntries() []Entry {
	return slices.DeleteFunc(slices.Clone(Entries()), func(e Entry) bool { return e.Partial })
}

// TestElementDifferentialWithTheDocument runs each parse case of the corpus that has expected-constraints twice: as a
// document with the entries that are not partial, and as an element of the type oscal-document. The element gives the
// failures of the document, with the location $[0] in front of the root key. The test reads the element queries of the
// manifest on a large body of input.
func TestElementDifferentialWithTheDocument(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	corpus := "corpus/" + specpin.Release() + "/"
	var index struct {
		Cases []struct {
			ID                  string `json:"id"`
			Operation           string `json:"operation"`
			Input               string `json:"input"`
			ExpectedConstraints []any  `json:"expected-constraints"`
		} `json:"cases"`
	}
	data, err := fs.ReadFile(archive, corpus+"cases.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &index); err != nil {
		t.Fatal(err)
	}
	entries := documentWithoutPartialEntries()
	checked, withFailures := 0, 0
	for _, c := range index.Cases {
		if c.Operation != "parse" || c.ExpectedConstraints == nil || !strings.HasSuffix(c.Input, ".json") {
			continue
		}
		input, err := fs.ReadFile(archive, corpus+c.Input)
		if err != nil {
			t.Fatal(err)
		}
		root, err := jsontree.Parse(input)
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		viaDocument, err := Default.Check(entries, root, big)
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		viaElement, err := Default.Check(ElementEntries("oscal-document"), jsontree.Array{root}, big)
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		var want []string
		for _, f := range viaDocument.Failures {
			want = append(want, f.ID+" $[0]"+strings.TrimPrefix(f.Location.String(), "$"))
		}
		if got := texts(viaElement); !slices.Equal(got, want) && len(got)+len(want) > 0 {
			t.Errorf("%s: the element gives %q, the document gives %q", c.ID, got, want)
		}
		checked++
		if len(want) > 0 {
			withFailures++
		}
	}
	if checked != 240 || withFailures < 100 {
		t.Errorf("the test checked %d cases, and %d have a failure, want 240 cases and many failures", checked, withFailures)
	}
}
