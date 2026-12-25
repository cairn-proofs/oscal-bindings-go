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
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/constraint"
)

const componentDefinitionHead = `{"component-definition": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
	`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}`

// componentDefinitionWithComponents writes a component definition that conforms to the schema, with the JSON of the
// member components.
func componentDefinitionWithComponents(components string) string {
	return componentDefinitionHead + `, "components": ` + components + `}}`
}

// TestConstraintFailureCarriesTheDepartureOfItsEntry tests CEV-013.01: a failure of oscal-component-prop-name carries
// the departure of that manifest entry.
func TestConstraintFailureCarriesTheDepartureOfItsEntry(t *testing.T) {
	doc := componentDefinitionWithComponents(
		`[{"uuid":"22222222-2222-4222-8222-222222222222","type":"software","title":"C","description":"D",` +
			`"props":[{"name":"zz-invalid","value":"v"}]}]`)
	perr := parseError(t, doc)
	for _, e := range perr.Entries {
		if e.ConstraintID == "oscal-component-prop-name" {
			if e.Departure != "D-028" {
				t.Errorf("the departure is %q, want D-028", e.Departure)
			}
			return
		}
	}
	t.Fatalf("the entries %+v have no entry for oscal-component-prop-name", perr.Entries)
}

// TestConstraintFailureWithoutDeparture tests CEV-013.02: a failure of an entry that has no departure carries the
// empty string.
//
//spec:proves PRS-029.02
func TestConstraintFailureWithoutDeparture(t *testing.T) {
	perr := parseError(t, catalogWithControls(badProp))
	for _, e := range perr.Entries {
		if e.ConstraintID == "oscal-control-prop-name" {
			if e.Departure != "" {
				t.Errorf("the departure is %q, want the empty string", e.Departure)
			}
			return
		}
	}
	t.Fatalf("the entries %+v have no entry for oscal-control-prop-name", perr.Entries)
}

// TestConstraintDepartureOfAValueThatThePatternRejects compares the departure of a failure of
// oscal-component-release-date-value-datatype with the member departure of that entry in the copy of the manifest.
//
//spec:proves PRS-029.03
func TestConstraintDepartureOfAValueThatThePatternRejects(t *testing.T) {
	doc := componentDefinitionWithComponents(
		`[{"uuid":"22222222-2222-4222-8222-222222222222","type":"software","title":"C","description":"D",` +
			`"props":[{"name":"release-date","value":"zz-invalid"}]}]`)
	perr := parseError(t, doc)
	want := ""
	for _, e := range constraint.Entries() {
		if e.ID == "oscal-component-release-date-value-datatype" {
			want = e.Departure
		}
	}
	if want == "" {
		t.Fatal("the manifest entry oscal-component-release-date-value-datatype has no departure")
	}
	for _, e := range perr.Entries {
		if e.ConstraintID == "oscal-component-release-date-value-datatype" {
			if e.Departure != want {
				t.Errorf("the departure is %q, want %q", e.Departure, want)
			}
			return
		}
	}
	t.Fatalf("the entries %+v have no entry for oscal-component-release-date-value-datatype", perr.Entries)
}

// TestSchemaFailureWithoutDeparture tests ERM-004.01: a schema failure of a member that the schema does not define
// carries no departure.
func TestSchemaFailureWithoutDeparture(t *testing.T) {
	doc := strings.Replace(minimalCatalog, `"catalog": {`, `"catalog": {"unknown": 1, `, 1)
	perr := parseError(t, doc)
	if len(perr.Entries) != 1 {
		t.Fatalf("the entries are %+v, want one", perr.Entries)
	}
	if perr.Entries[0].Departure != "" {
		t.Errorf("the departure is %q, want the empty string", perr.Entries[0].Departure)
	}
}

// TestSchemaFailureWithADeparture tests ERM-004.02: a parse error for a catalog whose last-modified is
// 19-02-29T00:00:00Z carries a departure of D- and three digits.
func TestSchemaFailureWithADeparture(t *testing.T) {
	doc := strings.Replace(minimalCatalog, "2024-01-02T03:04:05Z", "19-02-29T00:00:00Z", 1)
	perr := parseError(t, doc)
	if len(perr.Entries) != 1 {
		t.Fatalf("the entries are %+v, want one", perr.Entries)
	}
	departure := perr.Entries[0].Departure
	if len(departure) != 5 || departure[:2] != "D-" || !isDigits(departure[2:]) {
		t.Errorf("the departure is %q, want D- and three digits", departure)
	}
}

// isDigits reports whether s is three ASCII digits.
func isDigits(s string) bool {
	if len(s) != 3 {
		return false
	}
	for i := range 3 {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// TestElementFailureCarriesNoDeparture tests EOP-006.01: a parameter element with a label and no id has one failure at
// $[0], and its departure is the empty string.
func TestElementFailureCarriesNoDeparture(t *testing.T) {
	result, err := ValidateElement("parameter", []byte(`{"label":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failures) != 1 {
		t.Fatalf("the failures are %+v, want one", result.Failures)
	}
	if result.Failures[0].Location != "$[0]" {
		t.Errorf("the location is %q, want $[0]", result.Failures[0].Location)
	}
	if result.Failures[0].Departure != "" {
		t.Errorf("the departure is %q, want the empty string", result.Failures[0].Departure)
	}
}

// TestElementConstraintFailureCarriesNoDeparture tests EOP-006 for a constraint failure whose manifest entry has a
// departure: the public result of an element is not a parse error, so its Departure is empty.
func TestElementConstraintFailureCarriesNoDeparture(t *testing.T) {
	doc := `{"uuid":"22222222-2222-4222-8222-222222222222","type":"software","title":"C",` +
		`"description":"D","props":[{"name":"zz-invalid","value":"v"}]}`
	result, err := ValidateElement("defined-component", []byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	for _, failure := range result.Failures {
		if failure.ConstraintID == "oscal-component-prop-name" {
			if failure.Departure != "" {
				t.Errorf("the departure is %q, want the empty string", failure.Departure)
			}
			return
		}
	}
	t.Fatalf("the failures %+v have no oscal-component-prop-name", result.Failures)
}

// TestResultEntriesOfClearsDeparture checks that the entries of a result that is not a parse error have no departure
// even when the internal failure carries one. CheckRemoteConstraints and validateElement both use this mapper
// [EOP-006], [ROP-013].
func TestResultEntriesOfClearsDeparture(t *testing.T) {
	failures := []constraint.Failure{{ID: "oscal-component-prop-name", Departure: "D-028"}}
	if got := entriesOf(failures)[0].Departure; got != "D-028" {
		t.Fatalf("entriesOf lost the departure %q", got)
	}
	entries := resultEntriesOf(failures)
	if len(entries) != 1 {
		t.Fatalf("the entries are %+v, want one", entries)
	}
	if entries[0].ConstraintID != "oscal-component-prop-name" {
		t.Errorf("the constraint id is %q", entries[0].ConstraintID)
	}
	if entries[0].Departure != "" {
		t.Errorf("the departure is %q, want the empty string", entries[0].Departure)
	}
}
