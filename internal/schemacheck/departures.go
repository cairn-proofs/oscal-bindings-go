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
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/uri"

	_ "embed"
)

// requirementsJSON is a byte copy of openspec/requirements.json of the pinned archive [SCC-008]. A test compares it
// with the archive. A pin move copies the file again.
//
//go:embed requirements.json
var requirementsJSON []byte

// requirementIndex maps the id of a requirement to its departures. An absent id has no entry. A present id with an
// empty list has an entry with no departure.
type requirementIndex map[string][]string

// requirementDeparture is the form of a departure of the contract from OSCAL.
var requirementDeparture = regexp.MustCompile(`^D-[0-9]{3}$`)

// requirementDepartures reads the copy of the requirement index once. A failure is a bug of the binding or of a pin
// move, so it panics with the name of the copy.
var requirementDepartures = sync.OnceValue(func() requirementIndex {
	index, err := readRequirementIndex(requirementsJSON)
	if err != nil {
		panic("schemacheck: " + err.Error())
	}
	return index
})

// readRequirementIndex reads the copy of openspec/requirements.json. It requires format 1, a requirements array, a
// string id in each item, and a departures array of D- and three digits when an item has the member.
func readRequirementIndex(data []byte) (requirementIndex, error) {
	var raw struct {
		Format       int             `json:"format"`
		Requirements json.RawMessage `json:"requirements"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("requirements.json is not valid JSON: %w", err)
	}
	if raw.Format != 1 {
		return nil, fmt.Errorf("requirements.json has format %d, and this code reads format 1", raw.Format)
	}
	if len(raw.Requirements) == 0 {
		return nil, fmt.Errorf("requirements.json has no requirements array")
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw.Requirements, &items); err != nil || items == nil {
		return nil, fmt.Errorf("requirements.json has no requirements array")
	}
	index := make(requirementIndex, len(items))
	for i, item := range items {
		var entry struct {
			ID         json.RawMessage `json:"id"`
			Departures json.RawMessage `json:"departures"`
		}
		if err := json.Unmarshal(item, &entry); err != nil {
			return nil, fmt.Errorf("requirements.json: requirement %d is not an object: %w", i, err)
		}
		if len(entry.ID) == 0 {
			return nil, fmt.Errorf("requirements.json: requirement %d has no id", i)
		}
		var id string
		if err := json.Unmarshal(entry.ID, &id); err != nil || id == "" {
			return nil, fmt.Errorf("requirements.json: the id of requirement %d is not a string", i)
		}
		index[id] = nil
		if len(entry.Departures) == 0 {
			continue
		}
		if entry.Departures[0] != '[' {
			return nil, fmt.Errorf("requirements.json: the departures of %s are not an array", id)
		}
		var departures []string
		if err := json.Unmarshal(entry.Departures, &departures); err != nil {
			return nil, fmt.Errorf("requirements.json: the departures of %s are not strings: %w", id, err)
		}
		for _, departure := range departures {
			if !requirementDeparture.MatchString(departure) {
				return nil, fmt.Errorf("requirements.json: %s has the departure %q, which is not D- and three digits",
					id, departure)
			}
		}
		index[id] = departures
	}
	return index, nil
}

// departureRule is one requirement whose rule rejects a value. rejects reports that the rule rejects the value.
type departureRule struct {
	requirement string
	rejects     func(ck *checker, value string) bool
}

// departureRow is one row of the table of [PRS-030]. pointer is the schema of the value as NIST writes it. A row is
// for a missing member or for the major version when those fields are set.
type departureRow struct {
	pointer string
	rules   []departureRule
	missing string
	version bool
}

// requirements gives the requirements whose rule rejects the value.
func (r *departureRow) requirements(ck *checker, value jsontree.Value) []string {
	if r.version {
		return []string{"PRS-026"}
	}
	if r.missing != "" {
		return []string{r.missing}
	}
	text, ok := value.(jsontree.String)
	if !ok {
		return nil
	}
	var out []string
	for _, rule := range r.rules {
		if rule.rejects(ck, string(text)) {
			out = append(out, rule.requirement)
		}
	}
	return out
}

var (
	uriRow = &departureRow{
		pointer: "#/definitions/URIDatatype",
		rules: []departureRule{{
			requirement: "PRS-017",
			rejects:     func(_ *checker, value string) bool { return !uri.IsURI(value) },
		}},
	}
	uriReferenceRow = &departureRow{
		pointer: "#/definitions/URIReferenceDatatype",
		rules: []departureRule{{
			requirement: "PRS-017",
			rejects:     func(_ *checker, value string) bool { return !uri.IsReference(value) },
		}},
	}
	emailRow = &departureRow{
		pointer: "#/definitions/EmailAddressDatatype",
		rules: []departureRule{{
			requirement: "PRS-018",
			rejects:     func(_ *checker, value string) bool { return !checkEmail(value) },
		}},
	}
	dateTimeRow = &departureRow{
		pointer: "#/definitions/DateTimeWithTimezoneDatatype",
		rules: []departureRule{
			{
				requirement: "PRS-019",
				rejects:     func(_ *checker, value string) bool { return !checkDateTime(value) },
			},
			{
				requirement: "PRS-028",
				rejects:     func(ck *checker, value string) bool { return !ck.dateTimePattern.MatchString(value) },
			},
		},
	}
	dateRow = &departureRow{
		pointer: "#/definitions/DateDatatype",
		rules: []departureRule{{
			requirement: "PRS-028",
			rejects:     func(ck *checker, value string) bool { return !ck.datePattern.MatchString(value) },
		}},
	}
	base64Row = &departureRow{
		pointer: "#/definitions/Base64Datatype",
		rules: []departureRule{{
			requirement: "PRS-033",
			rejects:     func(_ *checker, value string) bool { return !checkBase64(value) },
		}},
	}
	// versionRow is the fault of the major number rule. Its departure needs no check of the NIST schema.
	versionRow = &departureRow{version: true}
)

// datatypeRows maps the schema pointer of a value fault to its row. The leaf allOf/1 of EmailAddressDatatype is the
// pattern of the email address.
var datatypeRows = map[string]*departureRow{
	"#/definitions/URIDatatype":                  uriRow,
	"#/definitions/URIReferenceDatatype":         uriReferenceRow,
	"#/definitions/EmailAddressDatatype":         emailRow,
	"#/definitions/EmailAddressDatatype/allOf/1": emailRow,
	"#/definitions/DateTimeWithTimezoneDatatype": dateTimeRow,
	"#/definitions/DateDatatype":                 dateRow,
	"#/definitions/Base64Datatype":               base64Row,
}

// unionFirst gives the first id in string order of the union of the departures of the requirements. A requirement
// that the index does not hold, or that has no departures, adds none.
func unionFirst(index requirementIndex, requirements []string) string {
	var all []string
	for _, requirement := range requirements {
		all = append(all, index[requirement]...)
	}
	if len(all) == 0 {
		return ""
	}
	slices.Sort(all)
	return all[0]
}

// withVersionDeparture sets the row and the departure of the fault of the major number rule. The walk path and the
// no-error path of Check call it, so both give D-014.
func withVersionDeparture(f fault, index requirementIndex) fault {
	f.row = versionRow
	f.departure = unionFirst(index, []string{"PRS-026"})
	return f
}

// versionFailure builds the entry of the major number rule on the path where the schema reports no error.
func versionFailure(f fault, index requirementIndex) oscalerr.Failure {
	f = withVersionDeparture(f, index)
	return oscalerr.Failure{Location: f.path.String(), Message: f.message, Departure: f.departure}
}

// nistSchemas holds the compiled schemas of the values as NIST writes them. It compiles on the first departure.
type nistSchemas struct {
	schemas map[string]*jsonschema.Schema
}

// nist compiles the NIST schemas once. A compile failure is a bug of the binding, so it panics.
var nist = sync.OnceValue(func() *nistSchemas {
	compiled, err := compileNistSchemas()
	if err != nil {
		panic("schemacheck: " + err.Error())
	}
	return compiled
})

// nistPointers lists the six datatypes and the five objects of the table.
var nistPointers = func() []string {
	pointers := []string{
		uriRow.pointer,
		uriReferenceRow.pointer,
		emailRow.pointer,
		dateTimeRow.pointer,
		dateRow.pointer,
		base64Row.pointer,
	}
	for _, correction := range requiredCorrections {
		pointers = append(pointers, correction.pointer)
	}
	return pointers
}()

// compileNistSchemas decodes the copy without a correction, registers the four format names as checks that accept
// each value, reads each pattern as XML Schema reads it, and compiles the pointers of the table.
func compileNistSchemas() (*nistSchemas, error) {
	raw, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		return nil, fmt.Errorf("read the NIST schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	for _, name := range []string{"uri", "uri-reference", "email", "date-time"} {
		compiler.RegisterFormat(&jsonschema.Format{Name: name, Validate: acceptFormat})
	}
	compiler.UseRegexpEngine(compilePattern)
	const resource = "nist_oscal_complete_schema.json"
	if err := compiler.AddResource(resource, raw); err != nil {
		return nil, fmt.Errorf("add the NIST schema: %w", err)
	}
	out := &nistSchemas{schemas: make(map[string]*jsonschema.Schema, len(nistPointers))}
	for _, pointer := range nistPointers {
		schema, err := compiler.Compile(resource + pointer)
		if err != nil {
			return nil, fmt.Errorf("compile the NIST schema %s: %w", pointer, err)
		}
		out.schemas[pointer] = schema
	}
	return out, nil
}

// acceptFormat is the format check of the NIST schemas: the schema as NIST writes it has no binding rule for format.
func acceptFormat(any) error { return nil }

// accepts reports whether the NIST schema at pointer accepts the value.
func (n *nistSchemas) accepts(pointer string, value jsontree.Value) bool {
	schema := n.schemas[pointer]
	if schema == nil {
		panic(fmt.Sprintf("schemacheck: the NIST schema %s is not compiled", pointer))
	}
	return schema.Validate(convert(value)) == nil
}

// departureOf gives the departure of a fault with row, when the rule rejects the value and the NIST schema accepts
// it. The major version needs no NIST check.
func (b *builder) departureOf(row *departureRow, value jsontree.Value) string {
	requirements := row.requirements(b.ck, value)
	if len(requirements) == 0 {
		return ""
	}
	if !row.version && !nist().accepts(row.pointer, value) {
		return ""
	}
	return unionFirst(b.index, requirements)
}

// missingRow gives the row of a missing member that the correction of [PRS-032] added to the branch of the fault.
func (b *builder) missingRow(branch, member string) *departureRow {
	if _, ok := b.ck.requiredMembers[requiredMember{branch: branch, member: member}]; !ok {
		return nil
	}
	i := strings.LastIndex(branch, "/anyOf/")
	if i < 0 {
		return nil
	}
	return &departureRow{pointer: branch[:i], missing: "PRS-032"}
}
