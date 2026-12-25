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

package schemacheck

import (
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// TestReadRequirementIndex checks the reader of the copy for a valid copy and for each fault of the form that the
// reader requires.
func TestReadRequirementIndex(t *testing.T) {
	index, err := readRequirementIndex(requirementsJSON)
	if err != nil {
		t.Fatalf("the copy of requirements.json does not read: %v", err)
	}
	if got := index["PRS-032"]; len(got) != 1 || got[0] != "D-030" {
		t.Errorf("the departures of PRS-032 are %v, want [D-030]", got)
	}
	cases := map[string]string{
		"not JSON":                         `x`,
		"another format":                   `{"format":2,"requirements":[]}`,
		"no requirements member":           `{"format":1}`,
		"requirements is null":             `{"format":1,"requirements":null}`,
		"requirements is not an array":     `{"format":1,"requirements":{}}`,
		"a requirement with no id":         `{"format":1,"requirements":[{}]}`,
		"an id that is not a string":       `{"format":1,"requirements":[{"id":1}]}`,
		"departures is not an array":       `{"format":1,"requirements":[{"id":"PRS-001","departures":"D-001"}]}`,
		"departures has a non-string":      `{"format":1,"requirements":[{"id":"PRS-001","departures":[1]}]}`,
		"a departure with another form":    `{"format":1,"requirements":[{"id":"PRS-001","departures":["X-1"]}]}`,
		"a requirement that is not object": `{"format":1,"requirements":[1]}`,
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := readRequirementIndex([]byte(text)); err == nil {
				t.Error("readRequirementIndex gave no error")
			}
		})
	}
}

// TestDatatypeRows checks each datatype row of the table of [PRS-030] with the departure of the real index.
func TestDatatypeRows(t *testing.T) {
	ck := loaded()
	b := &builder{ck: ck, index: requirementDepartures()}
	cases := []struct {
		name  string
		row   *departureRow
		value string
		want  string
	}{
		{"URI", uriRow, "http://exa mple.org", "D-008"},
		{"URI reference", uriReferenceRow, "a b", "D-008"},
		{"email", emailRow, "a@b\x01.org", "D-013"},
		{"date-time", dateTimeRow, "19-02-29T00:00:00Z", "D-012"},
		{"date", dateRow, "19-02-29", "D-012"},
		{"base64", base64Row, "QQ", "D-031"},
		{"a value that the NIST schema rejects", dateTimeRow, "1997-02-29T00:00:00Z", ""},
		{"an email that the rule of PRS-018 accepts", emailRow, "a b", ""},
		{"a base64 value that the strict decoder accepts", base64Row, "QQ==", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := b.departureOf(c.row, jsontree.String(c.value)); got != c.want {
				t.Errorf("the departure of %q is %q, want %q", c.value, got, c.want)
			}
		})
	}
}

// TestEachRequirementOfTheTableIsInTheIndex tests SCC-009.01: each requirement that a row of the table names has an
// entry in the copy of the index.
func TestEachRequirementOfTheTableIsInTheIndex(t *testing.T) {
	index := requirementDepartures()
	requirements := map[string]bool{"PRS-026": true, "PRS-032": true}
	for _, row := range datatypeRows {
		for _, rule := range row.rules {
			requirements[rule.requirement] = true
		}
	}
	for requirement := range requirements {
		if _, ok := index[requirement]; !ok {
			t.Errorf("the copy of the requirement index has no entry for %s", requirement)
		}
	}
}

// TestMissingMemberWithAnObjectThatTheNistSchemaRejects tests SCC-009.02: a party with a type, no uuid, and an email
// address that the pattern rejects gives a missing-member entry with no departure.
func TestMissingMemberWithAnObjectThatTheNistSchemaRejects(t *testing.T) {
	doc := catalogWith(`,"parties":[{"type":"person","email-addresses":["a b"]}]`, "")
	entries := parseError(t, check(mustTree(t, doc), requirementDepartures())).Entries
	location := "$['catalog']['metadata']['parties'][0]"
	for _, entry := range entries {
		if entry.Location == location && strings.Contains(entry.Message, "uuid") {
			if entry.Departure != "" {
				t.Errorf("the departure is %q, want the empty string", entry.Departure)
			}
			return
		}
	}
	t.Fatalf("the entries %+v have no entry for the missing uuid of the party", entries)
}

// TestMissingMemberWithAnObjectThatTheNistSchemaAccepts tests SCC-009.03: a party with a type and no uuid, and no
// other fault, carries the first departure of PRS-032.
func TestMissingMemberWithAnObjectThatTheNistSchemaAccepts(t *testing.T) {
	doc := catalogWith(`,"parties":[{"type":"person"}]`, "")
	entries := parseError(t, check(mustTree(t, doc), requirementDepartures())).Entries
	if len(entries) != 1 {
		t.Fatalf("the entries are %+v, want one", entries)
	}
	if entries[0].Location != "$['catalog']['metadata']['parties'][0]" || entries[0].Departure != "D-030" {
		t.Errorf("the entry is %+v, want the missing uuid at the party with D-030", entries[0])
	}
}

// TestVersionFaultCarriesItsDeparture checks a conforming catalog with oscal-version 2.0.0: the one entry has D-014.
func TestVersionFaultCarriesItsDeparture(t *testing.T) {
	doc := strings.Replace(catalogWith("", ""), `"oscal-version":"1.2.3"`, `"oscal-version":"2.0.0"`, 1)
	entries := parseError(t, check(mustTree(t, doc), requirementDepartures())).Entries
	if len(entries) != 1 {
		t.Fatalf("the entries are %+v, want one", entries)
	}
	if entries[0].Location != "$['catalog']['metadata']['oscal-version']" || entries[0].Departure != "D-014" {
		t.Errorf("the entry is %+v, want the version fault with D-014", entries[0])
	}
}

// TestRequirementWithoutDepartures tests that a rule whose requirement has no departures gives no departure.
//
//spec:proves PRS-030.03
func TestRequirementWithoutDepartures(t *testing.T) {
	index := requirementIndex{
		"PRS-018": nil,
		"PRS-019": {"D-012"},
		"PRS-028": {"D-012", "D-029"},
	}
	entries := parseError(t, check(mustTree(t, catalogWithEmail(t, "a@b\x01.org")), index)).Entries
	if len(entries) != 1 || entries[0].Departure != "" {
		t.Errorf("the entries are %+v, want one with no departure", entries)
	}
}

// TestTwoRequirementsWithOtherDepartures tests that the departure is the first id in id order of the union of the
// departures of the requirements that reject the value.
//
//spec:proves PRS-030.06
func TestTwoRequirementsWithOtherDepartures(t *testing.T) {
	index := requirementIndex{
		"PRS-019": {"D-902"},
		"PRS-028": {"D-901"},
	}
	entries := parseError(t, check(mustTree(t, catalogWithLastModified(t, "19-02-29T00:00:00Z")), index)).Entries
	if len(entries) != 1 || entries[0].Departure != "D-901" {
		t.Errorf("the entries are %+v, want one with D-901", entries)
	}
}

// TestOneRequirementWithTwoDepartures tests that the first id in id order of one requirement wins over the departure
// of the other requirement.
//
//spec:proves PRS-030.07
func TestOneRequirementWithTwoDepartures(t *testing.T) {
	index := requirementIndex{
		"PRS-019": {"D-903", "D-904"},
		"PRS-028": {"D-905"},
	}
	entries := parseError(t, check(mustTree(t, catalogWithLastModified(t, "19-02-29T00:00:00Z")), index)).Entries
	if len(entries) != 1 || entries[0].Departure != "D-903" {
		t.Errorf("the entries are %+v, want one with D-903", entries)
	}
}

// TestCheckElementComputesNoDeparture checks that element validation gets no departure even for a fault of the table.
func TestCheckElementComputesNoDeparture(t *testing.T) {
	entries, err := CheckElement("parameter", mustTree(t, `{"label":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Departure != "" {
			t.Errorf("the entry %+v carries a departure", entry)
		}
	}
}

// TestVersionFaultOnTheWalkPathCarriesItsDeparture checks the walk path of Check: a schema fault elsewhere does not
// hide the departure of the major-version rule.
func TestVersionFaultOnTheWalkPathCarriesItsDeparture(t *testing.T) {
	doc := catalogOfVersion("2.0.0", `,"unknown":1`)
	entries := parseError(t, check(mustTree(t, doc), requirementDepartures())).Entries
	const location = "$['catalog']['metadata']['oscal-version']"
	for _, entry := range entries {
		if entry.Location == location {
			if entry.Departure != "D-014" {
				t.Errorf("the departure of the version entry is %q, want D-014", entry.Departure)
			}
			return
		}
	}
	t.Fatalf("the entries %+v have no entry at %s", entries, location)
}

// TestSchemaRejectedVersionCarriesNoDeparture is the regression test of the review finding: a schema-rejected
// oscal-version such as "2.0.0 " keeps the schema fault and gets no D-014 by transfer of the version row.
func TestSchemaRejectedVersionCarriesNoDeparture(t *testing.T) {
	entries := parseError(t, check(mustTree(t, catalogOfVersion("2.0.0 ", "")), requirementDepartures())).Entries
	if len(entries) != 1 {
		t.Fatalf("the entries are %+v, want one", entries)
	}
	if entries[0].Location != "$['catalog']['metadata']['oscal-version']" {
		t.Errorf("the location is %q, want the oscal-version", entries[0].Location)
	}
	if entries[0].Departure != "" {
		t.Errorf("the departure is %q, want the empty string", entries[0].Departure)
	}
}
