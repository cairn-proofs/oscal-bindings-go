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

// Package reqstatus derives the status of each requirement of the pinned spec artifact from evidence, and compares the
// derived statuses with the member requirements of the traceability record [RST-003] [RST-004].
//
// Three kinds of evidence count for a requirement [RST-002]: a passing corpus case, an operation entry of the record,
// and a test that registers a scenario of the requirement with the line //spec:proves [RST-001]. One item of evidence
// is sufficient, and a requirement with no evidence is not implemented. The one exception is the status not-offered,
// which a person writes for a conditional requirement with no evidence [RST-006].
//
// The package reads files only: the pinned archive, the record and the Go sources of the module. It does not run a
// test and does not read the result of a test run, so a run of only some tests gives the same result as a run of all
// tests. It has no reference to oscal/v1.
package reqstatus

import (
	"fmt"
	"sort"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
)

// The statuses of a requirement in the traceability record.
const (
	// Implemented is the status of a requirement that has at least one item of evidence.
	Implemented = "implemented"
	// NotImplemented is the status of a requirement that has no evidence.
	NotImplemented = "not-implemented"
	// NotOffered is the status of a conditional requirement of a feature that the binding does not offer [RST-006]. A
	// person writes it into the record. Derive gives it only to a requirement that has no evidence, whose index entry
	// is conditional, and that the record marks with it.
	NotOffered = "not-offered"
)

// maxListed limits the number of items of one kind that a failure text names.
const maxListed = 5

// Entry is one operation entry of the traceability record.
type Entry struct {
	// Name is the name of the public operation.
	Name string
	// Requirements are the identifiers that the entry cites.
	Requirements []string
}

// Registration is one scenario that a test registers with the line //spec:proves.
type Registration struct {
	// Scenario is the scenario identifier, for example PRS-024.01.
	Scenario string
	// Test is the name of the test function.
	Test string
	// File is the path of the _test.go file, relative to the module root, with forward slashes.
	File string
	// Line is the line of the directive in File, counted from 1.
	Line int
}

// Inputs are the facts that Derive reads.
type Inputs struct {
	// Requirements are the identifiers of the requirement index of the pinned archive, in the order of the index.
	Requirements []string
	// Cases are the cases of the pinned corpus.
	Cases []conformance.Case
	// Failed and Expected are the members failed and expected of the member corpus of the record. They are the ids of
	// the cases that did not pass in the run that the record states [CFR-003].
	Failed, Expected []string
	// Entries are the operation entries of the record.
	Entries []Entry
	// Registrations are the scenarios that tests register.
	Registrations []Registration
	// Recorded is the member requirements of the record: the status of each requirement. Derive reads it only for the
	// status NotOffered [RST-006].
	Recorded map[string]string
	// Conditional is the set of the requirements whose index entry has conditional true.
	Conditional map[string]bool
}

// Result is the derived status of one requirement, with the facts behind it.
type Result struct {
	// ID is the requirement identifier.
	ID string
	// Status is Implemented, NotImplemented or NotOffered.
	Status string
	// Cases are the ids of the passing corpus cases that cite the requirement or one of its scenarios.
	Cases []string
	// Operations are the names of the operation entries that cite the requirement.
	Operations []string
	// Tests are the registrations of the scenarios of the requirement.
	Tests []Registration
	// Reason is set when Status is NotImplemented. It names the kinds of evidence that the requirement does not have
	// and the ids of the skipped, failed and expected cases that cite it.
	Reason string
}

// cites reports whether the identifier cited is the requirement id or one of its scenarios, such as id + ".01".
func cites(cited, id string) bool {
	return cited == id || strings.HasPrefix(cited, id+".")
}

// citesAny reports whether one of the identifiers is the requirement id or one of its scenarios.
func citesAny(cited []string, id string) bool {
	for _, s := range cited {
		if cites(s, id) {
			return true
		}
	}
	return false
}

// Derive gives the status of each requirement of in.Requirements, in the order of in.Requirements [RST-003].
//
// A requirement is Implemented when at least one item of evidence cites it or one of its scenarios [RST-002]. A corpus
// case is evidence when it is not skipped [conformance.Case.Skipped] and its id is neither in in.Failed nor in
// in.Expected.
//
// A requirement with no evidence is NotOffered when in.Recorded gives it NotOffered and in.Conditional holds it
// [RST-006]. When the record gives NotOffered and the requirement is not conditional, the status is NotImplemented and
// the reason says that not-offered does not apply. Derive never gives NotOffered to a requirement that the record does
// not mark with it.
func Derive(in Inputs) []Result {
	failed := toSet(in.Failed)
	expected := toSet(in.Expected)
	results := make([]Result, 0, len(in.Requirements))
	for _, id := range in.Requirements {
		r := Result{ID: id}
		var skipped, failedCases, expectedCases []string
		for _, c := range in.Cases {
			if !citesAny(c.Requirements, id) {
				continue
			}
			switch {
			case c.Skipped():
				skipped = append(skipped, c.ID)
			case failed[c.ID]:
				failedCases = append(failedCases, c.ID)
			case expected[c.ID]:
				expectedCases = append(expectedCases, c.ID)
			default:
				r.Cases = append(r.Cases, c.ID)
			}
		}
		for _, e := range in.Entries {
			if citesAny(e.Requirements, id) {
				r.Operations = append(r.Operations, e.Name)
			}
		}
		for _, reg := range in.Registrations {
			if cites(reg.Scenario, id) {
				r.Tests = append(r.Tests, reg)
			}
		}
		recorded := in.Recorded[id]
		switch {
		case len(r.Cases)+len(r.Operations)+len(r.Tests) > 0:
			r.Status = Implemented
		case recorded == NotOffered && in.Conditional[id]:
			r.Status = NotOffered
		default:
			r.Status = NotImplemented
			r.Reason = reason(skipped, failedCases, expectedCases)
			if recorded == NotOffered {
				r.Reason = "It is not conditional, so " + NotOffered + " does not apply. " + r.Reason
			}
		}
		results = append(results, r)
	}
	return results
}

// reason builds the Reason of a requirement with no evidence. The three kinds of evidence are always named. A kind of
// case is named only when a case of that kind cites the requirement. Every case id of a named kind is in the reason.
func reason(skipped, failed, expected []string) string {
	var b strings.Builder
	b.WriteString("It has no passing corpus case, no operation entry and no registered test.")
	for _, k := range []struct {
		label string
		ids   []string
	}{{"skipped", skipped}, {"failed", failed}, {"expected-failure", expected}} {
		if len(k.ids) > 0 {
			fmt.Fprintf(&b, " Cases that cite it and are %s: %s.", k.label, strings.Join(k.ids, ", "))
		}
	}
	return b.String()
}

// Statuses returns the status of each result, by requirement id. It is the value that Rewrite writes.
func Statuses(results []Result) map[string]string {
	statuses := make(map[string]string, len(results))
	for _, r := range results {
		statuses[r.ID] = r.Status
	}
	return statuses
}

// Detail returns the sentence that gives the evidence of an Implemented result, the reason of a NotImplemented result,
// or the ground of a NotOffered result. It names at most five items of each kind.
func (r Result) Detail() string {
	switch r.Status {
	case NotImplemented:
		return r.Reason
	case NotOffered:
		return "The record gives " + NotOffered + ", and the requirement is conditional and has no evidence."
	}
	var parts []string
	if len(r.Cases) > 0 {
		parts = append(parts, "corpus cases "+list(r.Cases))
	}
	if len(r.Operations) > 0 {
		parts = append(parts, "operation entries "+list(r.Operations))
	}
	if len(r.Tests) > 0 {
		refs := make([]string, len(r.Tests))
		for i, t := range r.Tests {
			refs[i] = fmt.Sprintf("%s (%s:%d, %s)", t.Test, t.File, t.Line, t.Scenario)
		}
		parts = append(parts, "registered tests "+list(refs))
	}
	return "Evidence: " + strings.Join(parts, "; ") + "."
}

// list joins items with commas. It names the first maxListed items and the number of the others.
func list(items []string) string {
	if len(items) <= maxListed {
		return strings.Join(items, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(items[:maxListed], ", "), len(items)-maxListed)
}

// hint is the last line of the error of Compare.
const hint = `Run "go run ./internal/cmd/reqstatus", then the binding checker with --write. If corpus is out of date, ` +
	`refresh it first (DEVELOPING.md, section "The corpus result").`

// Compare checks that record, the member requirements of the traceability record, holds the derived status of each
// result and no other requirement [RST-004]. It returns nil when they agree. Otherwise the error has one line for each
// requirement that differs, in the order of results and then in id order for the requirements that only the record
// has, and a last line with the command that repairs the record.
//
// A line names the requirement, the status in the record (or that there is none), the derived status, and the evidence
// or the reason of the result.
func Compare(record map[string]string, results []Result) error {
	var lines []string
	known := make(map[string]bool, len(results))
	for _, r := range results {
		known[r.ID] = true
		got, ok := record[r.ID]
		switch {
		case !ok:
			lines = append(lines, fmt.Sprintf("%s: the record has no status, the derived status is %s. %s",
				r.ID, r.Status, r.Detail()))
		case got != r.Status:
			lines = append(lines, fmt.Sprintf("%s: the record has %s, the derived status is %s. %s",
				r.ID, got, r.Status, r.Detail()))
		}
	}
	var extra []string
	for id := range record {
		if !known[id] {
			extra = append(extra, id)
		}
	}
	sort.Strings(extra)
	for _, id := range extra {
		lines = append(lines, fmt.Sprintf("%s: the record has %s, and the requirement is not in the index of the pinned archive.",
			id, record[id]))
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("the statuses of the record differ from the derived statuses:\n%s\n%s", strings.Join(lines, "\n"), hint)
}

// toSet returns the set of the items of ids.
func toSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}
