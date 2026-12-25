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
	"errors"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/nistcatalog"
)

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

const uuid = "51beb3e9-30bb-535f-ba49-e68d4661aaa9"

// partiesDoc writes a catalog with n parties that have one uuid.
func partiesDoc(n int) string {
	var b strings.Builder
	b.WriteString(`{"catalog":{"uuid":"` + uuid + `","metadata":{"parties":[`)
	for i := range n {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"uuid":"` + uuid + `"}`)
	}
	b.WriteString(`]}}}`)
	return b.String()
}

// nestedControlsDoc writes a catalog with depth controls, each inside the one before. The innermost control holds the
// parts that the callback writes.
func nestedControlsDoc(depth int, parts func(b *strings.Builder)) string {
	var b strings.Builder
	b.WriteString(`{"catalog":{"uuid":"` + uuid + `","controls":[`)
	for i := range depth {
		b.WriteString(`{"id":"c` + strconv.Itoa(i) + `"`)
		if i < depth-1 {
			b.WriteString(`,"controls":[`)
		}
	}
	b.WriteString(`,"parts":[`)
	parts(&b)
	b.WriteString(`]`)
	for i := depth - 1; i >= 0; i-- {
		b.WriteString(`}`)
		if i > 0 {
			b.WriteString(`]`)
		}
	}
	b.WriteString(`]}}`)
	return b.String()
}

// nameAndProse writes n parts with a name member and a prose member. The name is one that the manifest allows.
func nameAndProse(n int) func(b *strings.Builder) {
	return func(b *strings.Builder) {
		for i := range n {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(`{"name":"guidance","prose":"p"}`)
		}
	}
}

// badNames writes n parts with a name that two entries reject.
func badNames(n int) func(b *strings.Builder) {
	return func(b *strings.Builder) {
		for i := range n {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(`{"name":"bogus"}`)
		}
	}
}

// nestedGroupsDoc writes a catalog with depth groups, each inside the one before. The innermost group holds props.
func nestedGroupsDoc(depth, props int) string {
	var b strings.Builder
	b.WriteString(`{"catalog":{"uuid":"` + uuid + `","groups":[`)
	for i := range depth {
		b.WriteString(`{"id":"g` + strconv.Itoa(i) + `"`)
		if i < depth-1 {
			b.WriteString(`,"groups":[`)
		}
	}
	b.WriteString(`,"props":[`)
	for i := range props {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"name":"label","value":"x"}`)
	}
	b.WriteString(`]`)
	for i := depth - 1; i >= 0; i-- {
		b.WriteString(`}`)
		if i > 0 {
			b.WriteString(`]`)
		}
	}
	b.WriteString(`]}}`)
	return b.String()
}

// deepestControls returns the largest number of nested controls that the JSON reader accepts, for the document that
// nestedControlsDoc writes with the parts.
func deepestControls(t *testing.T, parts func(b *strings.Builder)) int {
	t.Helper()
	depth := 400
	for {
		if _, err := jsontree.Parse([]byte(nestedControlsDoc(depth+1, parts))); err != nil {
			return depth
		}
		depth++
	}
}

// timeLimit is the time that the tests of [CEV-006] and [CEV-007] allow.
const timeLimit = 10 * time.Second

const heapLimit = 200 << 20

// TestManyPartiesWithOneKey tests [CEV-006.01].
func TestManyPartiesWithOneKey(t *testing.T) {
	root := tree(t, partiesDoc(100_000))
	var res Result
	var err error
	start := time.Now()
	res, err = Default.Check(Entries(), root, Limits{Work: math.MaxInt64, Failures: 200_000})
	if elapsed := time.Since(start); elapsed > timeLimit {
		t.Errorf("the evaluation took %v, want less than %v", elapsed, timeLimit)
	}
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range res.Failures {
		if f.ID == "oscal-index-metadata-party-uuid" {
			n++
		}
	}
	if n != 99_999 {
		t.Errorf("the evaluation gives %d failures with the id oscal-index-metadata-party-uuid, want 99999", n)
	}
}

// TestNestedControlsWithManyParts tests [CEV-006.02].
func TestNestedControlsWithManyParts(t *testing.T) {
	root := tree(t, nestedControlsDoc(80, nameAndProse(2000)))
	var err error
	start := time.Now()
	peak := peakHeap(func() { _, err = Default.Check(Entries(), root, Limits{Work: math.MaxInt64, Failures: FailureLimit}) })
	if elapsed := time.Since(start); elapsed > timeLimit {
		t.Errorf("the evaluation took %v, want less than %v", elapsed, timeLimit)
	}
	if err != nil {
		t.Fatal(err)
	}
	if peak > heapLimit {
		t.Errorf("the peak heap is %d MB, want less than 200 MB", peak>>20)
	}
}

// TestNestedGroupsWithManyProperties tests [CEV-006.03].
func TestNestedGroupsWithManyProperties(t *testing.T) {
	root := tree(t, nestedGroupsDoc(490, 50_000))
	var err error
	start := time.Now()
	peak := peakHeap(func() { _, err = Default.Check(Entries(), root, Limits{Work: math.MaxInt64, Failures: FailureLimit}) })
	if elapsed := time.Since(start); elapsed > timeLimit {
		t.Errorf("the evaluation took %v, want less than %v", elapsed, timeLimit)
	}
	if err != nil {
		t.Fatal(err)
	}
	if peak > heapLimit {
		t.Errorf("the peak heap is %d MB, want less than 200 MB", peak>>20)
	}
}

// TestWorkLimitCatalog tests [CEV-007.01]: the NIST SP 800-53 rev5 catalog of 10 MB is within the limit, and it meets the
// manifest.
func TestWorkLimitCatalog(t *testing.T) {
	data, err := nistcatalog.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	root := tree(t, string(data))
	start := time.Now()
	res, err := Run(Default, Entries(), root)
	if elapsed := time.Since(start); elapsed > timeLimit {
		t.Errorf("Run took %v, want less than %v", elapsed, timeLimit)
	}
	if err != nil {
		t.Fatalf("Run gives the error %v, want none", err)
	}
	if len(res.Failures) != 0 {
		t.Errorf("the catalog gives %d failures, first %v, want none", len(res.Failures), res.Failures[0])
	}
}

// TestWorkLimitCatalogElement tests [CEV-007.01] for an element: the NIST SP 800-53 rev5 catalog as a catalog element
// is within the limit, and it meets the manifest.
func TestWorkLimitCatalogElement(t *testing.T) {
	data, err := nistcatalog.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	root := tree(t, string(data))
	members, ok := root.(jsontree.Object)
	if !ok || len(members) != 1 || members[0].Key != "catalog" {
		t.Fatal("the catalog document does not hold one member catalog")
	}
	start := time.Now()
	res, err := CheckElement(Default, "catalog", members[0].Value)
	if elapsed := time.Since(start); elapsed > timeLimit {
		t.Errorf("CheckElement took %v, want less than %v", elapsed, timeLimit)
	}
	if err != nil {
		t.Fatalf("CheckElement gives the error %v, want none", err)
	}
	if len(res.Failures) != 0 {
		t.Errorf("the catalog element gives %d failures, first %v, want none", len(res.Failures), res.Failures[0])
	}
}

// TestWorkLimitCatalogElementOverTheLimit checks the work-limit error for a catalog element, whose index entries now
// apply [CEV-007, CEV-012].
func TestWorkLimitCatalogElementOverTheLimit(t *testing.T) {
	indexEntries := 0
	for _, e := range ElementEntries("catalog") {
		if e.Kind == Index || e.Kind == IndexHasKey {
			indexEntries++
		}
	}
	if indexEntries == 0 {
		t.Fatal("the catalog element has no index entry, so this test does not exercise the new path")
	}
	depth := deepestControls(t, nameAndProse(2000))
	root := tree(t, nestedControlsDoc(depth, nameAndProse(2000)))
	members, ok := root.(jsontree.Object)
	if !ok || len(members) != 1 || members[0].Key != "catalog" {
		t.Fatal("the catalog document does not hold one member catalog")
	}
	var res Result
	var err error
	start := time.Now()
	peak := peakHeap(func() { res, err = CheckElement(Default, "catalog", members[0].Value) })
	if elapsed := time.Since(start); elapsed > timeLimit {
		t.Errorf("CheckElement took %v, want less than %v", elapsed, timeLimit)
	}
	if !errors.Is(err, ErrWorkLimit) || len(res.Failures) != 0 {
		t.Errorf("CheckElement = %+v and %v, want ErrWorkLimit and no failure (depth %d)", res, err, depth)
	}
	if peak > heapLimit {
		t.Errorf("the peak heap is %d MB, want less than 200 MB", peak>>20)
	}
}

// TestWorkLimitNestedControls tests [CEV-007.02] at the level of Run: controls nested as deep as the reader accepts give
// the work limit.
func TestWorkLimitNestedControls(t *testing.T) {
	depth := deepestControls(t, nameAndProse(2000))
	root := tree(t, nestedControlsDoc(depth, nameAndProse(2000)))
	var err error
	start := time.Now()
	peak := peakHeap(func() { _, err = Run(Default, Entries(), root) })
	if elapsed := time.Since(start); elapsed > timeLimit {
		t.Errorf("Run took %v, want less than %v", elapsed, timeLimit)
	}
	if !errors.Is(err, ErrWorkLimit) {
		t.Errorf("Run gives the error %v, want ErrWorkLimit (depth %d)", err, depth)
	}
	if peak > heapLimit {
		t.Errorf("the peak heap is %d MB, want less than 200 MB", peak>>20)
	}
}

// TestWorkLimitStopsTheRun checks that a small limit stops the run and that no failure is returned.
func TestWorkLimitStopsTheRun(t *testing.T) {
	root := tree(t, nestedControlsDoc(30, badNames(100)))
	res, err := Default.Check(Entries(), root, Limits{Work: 1000, Failures: FailureLimit})
	if !errors.Is(err, ErrWorkLimit) || len(res.Failures) != 0 {
		t.Errorf("Check = %v and %v, want ErrWorkLimit and no failure", res, err)
	}
	res, err = Default.Check(Entries(), root, big)
	if err != nil || len(res.Failures) == 0 {
		t.Errorf("Check with no limit = %d failures and %v", len(res.Failures), err)
	}
}

// TestWorkCountsTheSortOfTheFailures checks that the work limit also stops the sort of the failures.
func TestWorkCountsTheSortOfTheFailures(t *testing.T) {
	entries := build(t, matchesEntry("m", "$", "$[0]['a'][*]", "ok"))
	var b strings.Builder
	b.WriteString(`{"a":[`)
	for i := range 50_000 {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`"x"`)
	}
	b.WriteString(`]}`)
	root := tree(t, b.String())
	// The work of the groups alone is w. The sort of the 50,000 records adds more, so a limit just over w stops the sort.
	r := newRun(entries, root, math.MaxInt64)
	for _, g := range groups {
		g(r)
	}
	w := r.work()
	if _, err := Default.Check(entries, root, Limits{Work: w + 1000, Failures: FailureLimit}); !errors.Is(err, ErrWorkLimit) {
		t.Fatalf("Check with the limit %d gives the error %v, want ErrWorkLimit from the sort", w+1000, err)
	}
	_, err := Default.Check(entries, root, Limits{Work: w + 100_000_000, Failures: FailureLimit})
	if err != nil {
		t.Errorf("Check with a high limit gives the error %v", err)
	}
}
