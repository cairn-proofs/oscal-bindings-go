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

package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// Case is one case of cases.json.
type Case struct {
	ID           string
	Operation    string
	Input        string
	InputForm    string
	DocumentType string
	ElementType  string
	// YAML is the yaml field of the case: true when only a binding that offers YAML runs the case, and false when only
	// a binding that offers no YAML runs it. It is nil when the case has no yaml field, and every binding runs it.
	YAML *bool
	// Arguments are the arguments of a builder case, as JSON.
	Arguments json.RawMessage
	// Reference is the location of the import reference, document link, or link of a resolve case.
	Reference string
	// Strict is true when a check-remote-constraints case sets strict.
	Strict bool
	// BaseURI is the base URI of the input document. Nil is no base URI.
	BaseURI *string
	// Timestamp is the timestamp of a resolve-profile case.
	Timestamp string
	// Resolver maps a target URI to the input or the error that the resolver gives for it.
	Resolver map[string]ResolverEntry
	// Requirements are the identifiers that the case cites, in the order of cases.json. Each one is a scenario
	// identifier such as PRS-001.01, or a requirement identifier such as PRS-013. It is nil when the case has no
	// requirements field.
	Requirements []string

	// Expected is the path of the expected canonical form, relative to the corpus directory.
	Expected         string
	ExpectedCategory string
	// ExpectedBaseURI is the expected base URI of the target. Nil is no base URI.
	ExpectedBaseURI *string
	// HasExpectedBaseURI is true when the case has expected-base-uri, including when its value is null.
	HasExpectedBaseURI bool
	// ExpectedRequests is nil when the case has no expected-requests field, and an empty slice for [].
	ExpectedRequests []string
	// ExpectedValid is nil when the case has no expected-valid field.
	ExpectedValid *bool
	// ExpectedPeriod is nil when the case has no expected-period field.
	ExpectedPeriod *Period
	ExpectedUUID   string
	// ExpectedElement is the JSON of expected-element, or nil when the case has no such field.
	ExpectedElement json.RawMessage
	// ExpectedConstraints is nil when the case has no expected-constraints field.
	ExpectedConstraints []ExpectedConstraint
	// ExpectedDepartures is nil when the case has no expected-departures field, and empty for [].
	ExpectedDepartures []ExpectedDeparture
	// ExpectedLocations are the locations of the schema failures. It is nil when the case has no expected-locations
	// field.
	ExpectedLocations []string
	// ExpectedMinFailures and ExpectedMaxFailures are nil when the case has no such field.
	ExpectedMinFailures *int
	ExpectedMaxFailures *int
	// ExpectedAbsentKeys are the keys that a serialized YAML document must not hold at any depth, for a yaml-round-trip
	// case. It is nil when the case has no expected-absent-keys field.
	ExpectedAbsentKeys []string
	// VersionProperty is the expected-version-property of a parse case. It is nil when the case has no such field.
	VersionProperty *VersionExpectation

	// ExpectedFields are the names of each field of the case that starts with "expected", sorted. The runner
	// reports a case as not run when it has no check for one of them.
	ExpectedFields []string
}

// VersionExpectation is the expected-version-property of a parse case: the version property that the parse error must
// carry, or the absence of the property.
type VersionExpectation struct {
	// Null is true when the field is null. The parse error must then carry no version property.
	Null bool
	// Declared and Release are the declared version and the active release that the version property must hold. They
	// are empty when Null is true.
	Declared, Release string
}

// readVersionExpectation reads the expected-version-property of the case id from its JSON. An absent field gives nil.
// The value null gives Null. An object with the two strings declared and release gives them. Another value is an error
// that names the case.
func readVersionExpectation(id string, data json.RawMessage) (*VersionExpectation, error) {
	if data == nil {
		return nil, nil
	}
	if string(data) == "null" {
		return &VersionExpectation{Null: true}, nil
	}
	var object struct {
		Declared *string `json:"declared"`
		Release  *string `json:"release"`
	}
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, fmt.Errorf("conformance: case %s: invalid expected-version-property: %w", id, err)
	}
	if object.Declared == nil || object.Release == nil {
		return nil, fmt.Errorf("conformance: case %s: invalid expected-version-property: want null or an object "+
			"with the strings declared and release, got %s", id, data)
	}
	return &VersionExpectation{Declared: *object.Declared, Release: *object.Release}, nil
}

// ResolverEntry is one entry of the resolver table of a case. Input names a corpus file. RetrievalURI is the URI that
// the resolver reports; the key of the entry is the default. Category is "not-found" or "read-error".
type ResolverEntry struct {
	Input        string `json:"input"`
	RetrievalURI string `json:"retrieval-uri"`
	Category     string `json:"category"`
}

// ExpectedConstraint is one item of expected-constraints: a constraint failure with the id of its manifest entry and its
// location, as an RFC 9535 Normalized Path. Departure is the departure of a manifest entry that changes the failure. An
// entry of the binding carries no departure, so only the empty departure can match.
type ExpectedConstraint struct {
	ID        string `json:"id"`
	Location  string `json:"location"`
	Departure string `json:"departure"`
}

// ExpectedDeparture is one item of expected-departures. The binding carries no departure in a structured entry, so a
// non-empty list cannot match.
type ExpectedDeparture struct {
	Location  string `json:"location"`
	Departure string `json:"departure"`
}

// Period is the expected-period of an assessment-period case. A nil bound is an empty bound.
type Period struct {
	Start *string `json:"start"`
	End   *string `json:"end"`
}

// Skipped reports whether this binding skips the case [CFR-001]. This binding offers YAML, so it skips only a case that
// has "yaml": false, which is for a binding without YAML. It runs a case whose operation starts with "yaml-", a case that
// has "yaml": true, and a case with no yaml field. A skipped case is not a passing case.
func (c Case) Skipped() bool {
	return c.YAML != nil && !*c.YAML
}

// UnmarshalJSON reads a case, and records the names of its expected fields.
func (c *Case) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID                  string                   `json:"id"`
		Operation           string                   `json:"operation"`
		Input               string                   `json:"input"`
		InputForm           string                   `json:"input-form"`
		DocumentType        string                   `json:"document-type"`
		ElementType         string                   `json:"element-type"`
		YAML                *bool                    `json:"yaml"`
		Arguments           json.RawMessage          `json:"arguments"`
		Reference           string                   `json:"reference"`
		Strict              bool                     `json:"strict"`
		BaseURI             *string                  `json:"base-uri"`
		Timestamp           string                   `json:"timestamp"`
		Resolver            map[string]ResolverEntry `json:"resolver"`
		Requirements        []string                 `json:"requirements"`
		Expected            string                   `json:"expected"`
		ExpectedCategory    string                   `json:"expected-category"`
		ExpectedBaseURI     *string                  `json:"expected-base-uri"`
		ExpectedRequests    []string                 `json:"expected-requests"`
		ExpectedValid       *bool                    `json:"expected-valid"`
		ExpectedPeriod      *Period                  `json:"expected-period"`
		ExpectedUUID        string                   `json:"expected-uuid"`
		ExpectedElement     json.RawMessage          `json:"expected-element"`
		ExpectedConstraints []ExpectedConstraint     `json:"expected-constraints"`
		ExpectedDepartures  []ExpectedDeparture      `json:"expected-departures"`
		ExpectedLocations   []string                 `json:"expected-locations"`
		ExpectedMinFailures *int                     `json:"expected-min-failures"`
		ExpectedMaxFailures *int                     `json:"expected-max-failures"`
		VersionProperty     json.RawMessage          `json:"expected-version-property"`
		ExpectedAbsentKeys  []string                 `json:"expected-absent-keys"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	*c = Case{
		ID:                  raw.ID,
		Operation:           raw.Operation,
		Input:               raw.Input,
		InputForm:           raw.InputForm,
		DocumentType:        raw.DocumentType,
		ElementType:         raw.ElementType,
		YAML:                raw.YAML,
		Arguments:           raw.Arguments,
		Reference:           raw.Reference,
		Strict:              raw.Strict,
		BaseURI:             raw.BaseURI,
		Timestamp:           raw.Timestamp,
		Resolver:            raw.Resolver,
		Requirements:        raw.Requirements,
		Expected:            raw.Expected,
		ExpectedCategory:    raw.ExpectedCategory,
		ExpectedBaseURI:     raw.ExpectedBaseURI,
		ExpectedRequests:    raw.ExpectedRequests,
		ExpectedValid:       raw.ExpectedValid,
		ExpectedPeriod:      raw.ExpectedPeriod,
		ExpectedUUID:        raw.ExpectedUUID,
		ExpectedElement:     raw.ExpectedElement,
		ExpectedConstraints: raw.ExpectedConstraints,
		ExpectedDepartures:  raw.ExpectedDepartures,
		ExpectedLocations:   raw.ExpectedLocations,
		ExpectedMinFailures: raw.ExpectedMinFailures,
		ExpectedMaxFailures: raw.ExpectedMaxFailures,
		ExpectedAbsentKeys:  raw.ExpectedAbsentKeys,
	}
	if c.ExpectedAbsentKeys == nil && fields["expected-absent-keys"] != nil {
		c.ExpectedAbsentKeys = []string{}
	}
	if c.ExpectedConstraints == nil && fields["expected-constraints"] != nil {
		c.ExpectedConstraints = []ExpectedConstraint{}
	}
	if c.ExpectedDepartures == nil && fields["expected-departures"] != nil {
		c.ExpectedDepartures = []ExpectedDeparture{}
	}
	if c.ExpectedLocations == nil && fields["expected-locations"] != nil {
		c.ExpectedLocations = []string{}
	}
	var err error
	if c.VersionProperty, err = readVersionExpectation(raw.ID, raw.VersionProperty); err != nil {
		return err
	}
	c.HasExpectedBaseURI = fields["expected-base-uri"] != nil
	if c.ExpectedRequests == nil && fields["expected-requests"] != nil {
		c.ExpectedRequests = []string{}
	}
	for name := range fields {
		if strings.HasPrefix(name, "expected") {
			c.ExpectedFields = append(c.ExpectedFields, name)
		}
	}
	slices.Sort(c.ExpectedFields)
	return nil
}

// Corpus is the corpus of the pinned archive, written to a directory.
type Corpus struct {
	// Dir is the directory that holds the files of the corpus. The paths of a case are relative to it.
	Dir string
	// Categories are the names of the categories list of cases.json.
	Categories []string
	// Cases are the cases of cases.json, in order.
	Cases []Case
	// UUIDPattern is the pattern of UUIDDatatype in the JSON Schema of the archive.
	UUIDPattern *regexp.Regexp
}

// LoadCorpus writes each file of the corpus directory of archive to dir, and reads cases.json and the UUID pattern of
// the schema. The root of archive is the top-level directory of the spec artifact, as specartifact gives it. The
// directory dir must exist, and should be empty.
func LoadCorpus(archive fs.FS, dir string) (*Corpus, error) {
	corpusRoot := path.Join("corpus", specpin.Release())
	err := fs.WalkDir(archive, corpusRoot, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(name, corpusRoot), "/")
		target := filepath.Join(dir, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(archive, name)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		return nil, fmt.Errorf("conformance: write the corpus to %s: %w", dir, err)
	}

	file, err := readIndex(archive)
	if err != nil {
		return nil, err
	}

	pattern, err := uuidPattern(archive)
	if err != nil {
		return nil, err
	}
	return &Corpus{Dir: dir, Categories: file.Categories, Cases: file.Cases, UUIDPattern: pattern}, nil
}

// ReadCases returns the cases of cases.json of the corpus of the pinned release in archive, in order. It reads the
// archive only and writes no file. The root of archive is the top-level directory of the spec artifact, as specartifact
// gives it.
func ReadCases(archive fs.FS) ([]Case, error) {
	file, err := readIndex(archive)
	if err != nil {
		return nil, err
	}
	return file.Cases, nil
}

// casesFile is the content of cases.json that the runner uses.
type casesFile struct {
	Categories []string `json:"categories"`
	Cases      []Case   `json:"cases"`
}

// readIndex reads and decodes cases.json of the corpus of the pinned release in archive.
func readIndex(archive fs.FS) (casesFile, error) {
	name := path.Join("corpus", specpin.Release(), "cases.json")
	data, err := fs.ReadFile(archive, name)
	if err != nil {
		return casesFile{}, fmt.Errorf("conformance: read %s: %w", name, err)
	}
	var file casesFile
	if err := json.Unmarshal(data, &file); err != nil {
		return casesFile{}, fmt.Errorf("conformance: read %s: %w", name, err)
	}
	return file, nil
}

// uuidPattern reads the pattern of UUIDDatatype from the JSON Schema of the archive.
func uuidPattern(archive fs.FS) (*regexp.Regexp, error) {
	name := path.Join("schemas", specpin.Release(), "oscal_complete_schema.json")
	data, err := fs.ReadFile(archive, name)
	if err != nil {
		return nil, fmt.Errorf("conformance: read %s: %w", name, err)
	}
	var schema struct {
		Definitions struct {
			UUIDDatatype struct {
				Pattern string `json:"pattern"`
			} `json:"UUIDDatatype"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, fmt.Errorf("conformance: read %s: %w", name, err)
	}
	pattern := schema.Definitions.UUIDDatatype.Pattern
	if pattern == "" {
		return nil, errors.New("conformance: " + name + " has no pattern for UUIDDatatype")
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("conformance: compile the pattern of UUIDDatatype: %w", err)
	}
	return re, nil
}
