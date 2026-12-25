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
	"slices"
	"strings"
	"testing"
)

// formatSites returns, for each format name of the schema, the name of the definition that holds the keyword.
func formatSites(schema any) map[string][]string {
	sites := map[string][]string{}
	var walk func(node any, definition string)
	walk = func(node any, definition string) {
		switch n := node.(type) {
		case map[string]any:
			for key, value := range n {
				switch key {
				case "definitions":
					for name, sub := range value.(map[string]any) {
						walk(sub, name)
					}
				case "properties", "patternProperties":
					for _, sub := range value.(map[string]any) {
						walk(sub, definition)
					}
				case "enum", "const", "default", "examples", "pattern", "description", "title":
				case "format":
					name, _ := value.(string)
					sites[name] = append(sites[name], definition)
				default:
					walk(value, definition)
				}
			}
		case []any:
			for _, item := range n {
				walk(item, definition)
			}
		}
	}
	walk(schema, "")
	for name := range sites {
		slices.Sort(sites[name])
	}
	return sites
}

// wantFormatSites are the five format names of the checked schema and the datatype definition that holds each of them
// [design decision 6]. The format base64 is a correction of [PRS-033], so the checked schema has it and the copy does
// not.
var wantFormatSites = map[string][]string{
	"uri":           {"URIDatatype"},
	"uri-reference": {"URIReferenceDatatype"},
	"email":         {"EmailAddressDatatype"},
	"date-time":     {"DateTimeWithTimezoneDatatype"},
	"base64":        {"Base64Datatype"},
}

// checkFormatSites returns an error that describes each difference between the sites of the schema and the wanted
// sites.
func checkFormatSites(schema any) error {
	got := formatSites(schema)
	var problems []string
	for name, sites := range got {
		if !slices.Equal(sites, wantFormatSites[name]) {
			problems = append(problems, fmt.Sprintf("format %q occurs in %q, want %q", name, sites, wantFormatSites[name]))
		}
	}
	for name := range wantFormatSites {
		if _, ok := got[name]; !ok {
			problems = append(problems, fmt.Sprintf("format %q does not occur", name))
		}
	}
	slices.Sort(problems)
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}

// TestEachFormatNameOccursOnceInItsDatatype tests that the schema uses each of the five format names once, in the datatype
// that the rules of the formats belong to. A new use of a format name fails the test.
func TestEachFormatNameOccursOnceInItsDatatype(t *testing.T) {
	if err := checkFormatSites(loaded().schema); err != nil {
		t.Error(err)
	}
}

// TestFifthUseOfAFormatNameIsFound checks that the test above fails for a copy of the schema with a further use of a
// format name.
func TestFifthUseOfAFormatNameIsFound(t *testing.T) {
	var schema map[string]any
	if err := json.NewDecoder(bytes.NewReader(schemaJSON)).Decode(&schema); err != nil {
		t.Fatal(err)
	}
	if err := addBase64Format(schema); err != nil {
		t.Fatal(err)
	}
	definitions := schema["definitions"].(map[string]any)
	definitions["ExtraDatatype"] = map[string]any{"type": "string", "format": "uri"}
	err := checkFormatSites(schema)
	if err == nil {
		t.Fatal("a fifth use of a format name passed")
	}
	if !strings.Contains(err.Error(), `"uri"`) || !strings.Contains(err.Error(), "ExtraDatatype") {
		t.Errorf("the error does not name the format and the definition: %v", err)
	}
}
