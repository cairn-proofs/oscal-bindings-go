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
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// Failure is one failure of one entry [CEV-002]. It holds the id of the entry and the location of its node [CNS-017].
type Failure struct {
	ID       string
	Location jsontree.Path
	// Departure is the departure of the manifest entry [PRS-029]. It is empty when the entry has none.
	Departure string
}

// Limits are the limits of one call of Check.
type Limits struct {
	Work     int64 // units of work [CEV-007]
	Failures int   // failures to return [CEV-008]; a negative value is no limit
}

// Result is the result of Check.
type Result struct {
	// Failures holds at most Limits.Failures failures, or all failures when Limits.Failures is negative, in the order
	// of [CEV-004].
	Failures []Failure
	// Incomplete is true when there were more failures than Limits.Failures.
	Incomplete bool
}

// Evaluator evaluates the entries of the manifest on a tree that passed the schema check [CEV-002]. The interface names
// no kind of entry.
type Evaluator interface {
	// Check returns ErrWorkLimit when its work passes Limits.Work. It then returns no failure.
	Check(entries []Entry, root jsontree.Value, limits Limits) (Result, error)
}

// ErrWorkLimit is the error of Check when its work is over the limit [CEV-007].
var ErrWorkLimit = errors.New("constraint: the work of the evaluation is over its limit")

// The names and the values of the two limits that the binding documents. docs/limits.md has an entry for each.
const (
	// WorkLimitName is the name of the limit of the work [CEV-007].
	WorkLimitName = "constraint-work"
	// FailureLimitName is the name of the limit of the failures of a parse error [CEV-008].
	FailureLimitName = "constraint-failures"
	// FailureLimit is the number of failures that a parse error carries at most [CEV-008].
	FailureLimit = 1000
	// WorkPerNode is the limit of the work for each node of the tree [CEV-007]. The owner of the repository chose 2,000
	// units for each node on the basis of the table of design decision 10. TestMeasureTheWork measures the units of
	// [CEV-007] again, on an Intel Core Ultra 7 165H with Go 1.27.4, with no limit:
	//
	//	Document                           Nodes    Units        Units/node  Time     ns/unit
	//	NIST catalog of 10 MB              184,785  11,480,544   62          0.22 s   18.8
	//	3 nested controls, 2,000 parts     6,013    551,952      92          0.00 s   7.9
	//	80 nested controls, 2,000 parts    6,244    5,994,142    960         0.04 s   6.1
	//	400 nested controls, 2,000 parts   7,204    28,801,502   3,998       0.16 s   5.5
	//	400 nested controls, 20,000 parts  61,204   283,861,502  4,638       1.68 s   5.9
	//
	// A normal catalog uses about 60 units for each node, so the limit leaves a factor of more than 30. The documents with
	// 80 nested controls pass, and the documents with 400 nested controls stop. The table is from after the change of
	// [CEV-009]: before it, the NIST catalog took 301 units for each node, and the limit left a factor of six.
	WorkPerNode = 2000
)

// Run counts the nodes of the tree, computes the limits of [CEV-007] and [CEV-008], and calls the evaluator.
func Run(ev Evaluator, entries []Entry, root jsontree.Value) (Result, error) {
	return RunWith(ev, entries, root, FailureLimit)
}

// RunWith is Run with the number of failures that the result holds at most. A budget of 0 gives a result with no failure
// that is incomplete when the entries give a failure [CEV-012].
func RunWith(ev Evaluator, entries []Entry, root jsontree.Value, failures int) (Result, error) {
	nodes := 0
	jsontree.Walk(root, func(jsontree.Path, jsontree.Value) { nodes++ })
	return ev.Check(entries, root, Limits{Work: int64(nodes) * WorkPerNode, Failures: failures})
}

// Default is the evaluator of this package. It calls the six groups [design decision 2].
var Default Evaluator = defaultEvaluator{}

type defaultEvaluator struct{}

// compareBatch is the number of comparisons of the sort after which the evaluator compares its work with the limit.
const compareBatch = 4096

// Check implements Evaluator. A group does not promise an order, so Check joins the records of the groups, removes a
// failure with the same entry, location and key as an earlier failure [CNS-017], sorts the rest by location and by
// entry [CEV-004], and builds the locations of the first Limits.Failures failures [CEV-008].
func (defaultEvaluator) Check(entries []Entry, root jsontree.Value, limits Limits) (Result, error) {
	res, _, err := check(entries, root, limits)
	return res, err
}

// check is Check. It also returns the units of work that the run used, for the tests that measure the work.
func check(entries []Entry, root jsontree.Value, limits Limits) (Result, int64, error) {
	if root == nil {
		return Result{}, 0, nil
	}
	r := newRun(entries, root, limits.Work)
	if r.shareContexts(); r.err != nil {
		return Result{}, r.work(), r.err
	}
	for _, g := range groups {
		g(r)
		if r.err != nil {
			return Result{}, r.work(), r.err
		}
	}
	calls := 0
	slices.SortFunc(r.records, func(a, b record) int {
		if calls++; calls%compareBatch == 0 {
			r.over()
		}
		if r.err != nil {
			return 0
		}
		if c := r.table.Compare(a.loc, b.loc); c != 0 {
			return c
		}
		if c := cmp.Compare(a.entry, b.entry); c != 0 {
			return c
		}
		return strings.Compare(a.key, b.key)
	})
	if r.over() {
		return Result{}, r.work(), r.err
	}
	records := slices.Compact(r.records) // equal records are next to each other
	var res Result
	if limits.Failures >= 0 && len(records) > limits.Failures {
		records, res.Incomplete = records[:limits.Failures], true
	}
	res.Failures = make([]Failure, len(records))
	for i, rec := range records {
		res.Failures[i] = Failure{
			ID:        entries[rec.entry].ID,
			Location:  r.table.Path(rec.loc),
			Departure: entries[rec.entry].Departure,
		}
	}
	return res, r.work(), nil
}
