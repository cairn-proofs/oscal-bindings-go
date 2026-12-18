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
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// portRangeStart makes a component definition whose only integer site is the start of a port range. The schema gives
// this site the type integer and the minimum 0.
func portRangeStart(t *testing.T, number string) jsontree.Value {
	t.Helper()
	const head = `{"component-definition":{"uuid":"bedec39a-6f8c-4d24-8b12-34458f387800","metadata":{"title":"T",` +
		`"last-modified":"2026-05-12T09:26:10Z","version":"1","oscal-version":"1.2.3"},"components":[{` +
		`"uuid":"b036a6ac-6cff-4066-92bc-74ddfd9ad6fa","type":"service","title":"c","description":"d",` +
		`"protocols":[{"name":"http","port-ranges":[{"start":`
	const tail = `}]}]}]}}`
	return mustTree(t, head+number+tail)
}

// TestPortRangeTemplateConforms checks the template of the tests below with a plain number.
func TestPortRangeTemplateConforms(t *testing.T) {
	if err := Check(portRangeStart(t, "80")); err != nil {
		t.Fatalf("the template does not conform: %v", err)
	}
}

// TestHugeNumbersNeitherPanicNorSlowTheCheck checks the numbers that stop or slow the library when it reads the
// original text [PRS-010.04]. Each check ends in 2 s. The value is an integer that is not below 0 for the first group,
// and the other group is rejected.
func TestHugeNumbersNeitherPanicNorSlowTheCheck(t *testing.T) {
	longInteger := "1" + strings.Repeat("0", 2_999_999)
	cases := []struct {
		name, number string
		accepted     bool
	}{
		{"1e1000001", "1e1000001", true},
		{"1e999999", "1e999999", true},
		{"0e5000", "0e5000", true},
		{"0.0e-5000", "0.0e-5000", true},
		{"integer of 3,000,000 digits", longInteger, true},
		{"1. and 1,000,001 zeros", "1." + strings.Repeat("0", 1_000_001), true},
		{"-1e999999", "-1e999999", false},
		{"1e-2000000", "1e-2000000", false},
		{"0. and 1,000,001 digits with a non-zero digit", "0." + strings.Repeat("0", 1_000_000) + "1", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tree := portRangeStart(t, c.number)
			start := time.Now()
			err := Check(tree)
			if elapsed := time.Since(start); elapsed > 2*time.Second {
				t.Errorf("the check took %v, the limit is 2 s", elapsed)
			}
			if accepted := err == nil; accepted != c.accepted {
				t.Errorf("accepted = %v, want %v (error: %v)", accepted, c.accepted, err)
			}
		})
	}
}

// TestNumberClass gives the class of a table of numbers. Each expected class follows from the grammar and the value of a
// JSON number, and not from the function.
func TestNumberClass(t *testing.T) {
	neg := func(c numberClass) numberClass { c.negative = true; return c }
	var (
		zero       = numberClass{zero: true, integer: true}
		posInteger = numberClass{integer: true}
		posFrac    = numberClass{}
		posBelow   = numberClass{belowOne: true}
	)
	cases := []struct {
		text string
		want numberClass
	}{
		{"0", zero},
		{"-0", neg(zero)},
		{"0.0", zero},
		{"0e5", zero},
		{"0.000e-9999999999999999999999", zero},
		{"1", posInteger},
		{"1.0", posInteger},
		{"1.50", posFrac},
		{"1.5", posFrac},
		{"10", posInteger},
		{"100e-2", posInteger},  // 1
		{"100e-3", posBelow},    // 0.1
		{"1000e-3", posInteger}, // 1
		{"1001e-3", posFrac},    // 1.001
		{"999e-3", posBelow},    // 0.999
		{"0.99", posBelow},
		{"0.05", posBelow},
		{"0.0001e4", posInteger}, // 1
		{"12e1", posInteger},     // 120
		{"1e-1", posBelow},
		{"1E+2", posInteger},
		{"1.5e1", posInteger}, // 15
		{"1.55e1", posFrac},   // 15.5
		{"-1", neg(posInteger)},
		{"-1.5", neg(posFrac)},
		{"-0.5", neg(posBelow)},
		{"-1e999999", neg(posInteger)},
		{"1e1000001", posInteger},
		{"1e-2000000", posBelow},
		{"1e99999999999999999999999999", posInteger},
		{"1e-99999999999999999999999999", posBelow},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			if got := classOf(c.text); got != c.want {
				t.Errorf("classOf(%q) = %+v, want %+v", c.text, got, c.want)
			}
		})
	}
}

// TestStandInHasTheClassOfTheNumber checks that the stand-in of a class has that class.
func TestStandInHasTheClassOfTheNumber(t *testing.T) {
	for _, text := range []string{"0", "1", "-1", "1.5", "-1.5", "0.5", "-0.5", "1e5", "-0.001", "7.25e2"} {
		class := classOf(text)
		if class.zero {
			class.negative = false
		}
		if got := classOf(string(class.standIn())); got != class {
			t.Errorf("the stand-in %s of %s has class %+v, want %+v", class.standIn(), text, got, class)
		}
	}
}

// TestSchemaNumericKeywords checks that type and minimum with the values 0 and 1 are the only keywords of the schema
// that compare with a number. The stand-in of a number then gives the same result as the number [design decision 8].
func TestSchemaNumericKeywords(t *testing.T) {
	dec := json.NewDecoder(bytes.NewReader(schemaJSON))
	dec.UseNumber()
	var schema any
	if err := dec.Decode(&schema); err != nil {
		t.Fatal(err)
	}
	found := map[string][]string{}
	var walk func(node any, where string)
	walkSchemas := func(node any, where string) {
		switch n := node.(type) {
		case map[string]any:
			walk(n, where)
		case []any:
			for i, item := range n {
				walk(item, where+"/"+strconv.Itoa(i))
			}
		}
	}
	walk = func(node any, where string) {
		obj, ok := node.(map[string]any)
		if !ok {
			return
		}
		for key, value := range obj {
			switch key {
			case "properties", "definitions", "patternProperties":
				// The keys are names, not keywords.
				for name, sub := range value.(map[string]any) {
					walk(sub, where+"/"+key+"/"+name)
				}
			case "enum", "const", "default", "examples":
				if containsNumber(value) {
					t.Errorf("%s/%s holds a number", where, key)
				}
			case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf":
				found[key] = append(found[key], value.(json.Number).String())
			default:
				walkSchemas(value, where+"/"+key)
			}
		}
	}
	walk(schema, "#")
	if len(found) != 1 || len(found["minimum"]) != 2 {
		t.Fatalf("numeric keywords = %v, want only minimum, twice", found)
	}
	got := map[string]bool{}
	for _, v := range found["minimum"] {
		got[v] = true
	}
	if !got["0"] || !got["1"] || len(got) != 2 {
		t.Errorf("minimum values = %v, want 0 and 1", found["minimum"])
	}
}

func containsNumber(v any) bool {
	switch v := v.(type) {
	case json.Number:
		return true
	case []any:
		for _, item := range v {
			if containsNumber(item) {
				return true
			}
		}
	case map[string]any:
		for _, item := range v {
			if containsNumber(item) {
				return true
			}
		}
	}
	return false
}
