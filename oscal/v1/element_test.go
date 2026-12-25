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
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/constraint"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// validElement checks that ValidateElement accepts the text as an element of the type.
func validElement(t *testing.T, elementType, text string) ElementResult {
	t.Helper()
	res, err := ValidateElement(elementType, []byte(text))
	if err != nil {
		t.Fatalf("ValidateElement(%q): %v", elementType, err)
	}
	return res
}

// locationsOf lists the locations of the failures of a result.
func locationsOf(res ElementResult) []string {
	out := make([]string, len(res.Failures))
	for i, f := range res.Failures {
		out[i] = f.Location
	}
	return out
}

// elementError checks that ValidateElement gives an error in the category, and no result.
func elementError(t *testing.T, elementType string, data []byte, category Category) *Error {
	t.Helper()
	res, err := ValidateElement(elementType, data)
	var oerr *Error
	if !errors.As(err, &oerr) || !errors.Is(err, category) {
		t.Fatalf("ValidateElement(%q) gives %v, want an error in the category %v", elementType, err, category)
	}
	if res.Valid || len(res.Failures) != 0 || res.Incomplete || res.Limit != "" {
		t.Errorf("ValidateElement(%q) gives the result %+v with an error", elementType, res)
	}
	return oerr
}

const (
	// hashShort is a SHA-256 hash with 63 hexadecimal digits.
	hashShort   = `{"algorithm":"SHA-256","value":"` + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcde" + `"}`
	observation = `{"uuid":"8807eb6e-0c05-43bc-8438-799739615e34","title":"t","description":"d","methods":["TEST"],` +
		`"collected":"2023-06-02T08:31:20-04:00"}`
	mapping = `{"uuid":"UUID","source-resource":{"type":"catalog","href":"https://example.com/a.json"},` +
		`"target-resource":{"type":"catalog","href":"https://example.com/b.json"},"maps":[{"uuid":"77777777-7777-4777-8777-777777777777",` +
		`"relationship":"equivalent-to","sources":[{"type":"control","id-ref":"ac-1"}],"targets":[{"type":"control","id-ref":"pr.aa-01"}]}]}`
)

func mappingWith(uuid string) string { return strings.Replace(mapping, "UUID", uuid, 1) }

// TestElementTypesList tests [EOP-001.01].
func TestElementTypesList(t *testing.T) {
	got := ElementTypes()
	if len(got) != 244 || got[0] != "action" || got[len(got)-1] != "threat-id-system" {
		t.Fatalf("ElementTypes has %d names from %q to %q, want 244 from action to threat-id-system", len(got), got[0], got[len(got)-1])
	}
	for _, name := range []string{"back-matter", "hash-algorithm", "parameter"} {
		if !slices.Contains(got, name) {
			t.Errorf("ElementTypes does not hold %q", name)
		}
	}
	if !slices.IsSorted(got) {
		t.Error("ElementTypes is not in code-point order")
	}
}

// TestElementTypesNewSlice tests [EOP-001.02].
func TestElementTypesNewSlice(t *testing.T) {
	first := ElementTypes()
	first[0] = "changed"
	if got := ElementTypes()[0]; got != "action" {
		t.Errorf("the first name of the second result is %q, want action", got)
	}
}

// TestElementResultSchemaFailure tests [EOP-002.01].
func TestElementResultSchemaFailure(t *testing.T) {
	res := validElement(t, "parameter-selection", `{"how-many":"seven"}`)
	if res.Valid || res.Incomplete || len(res.Failures) != 1 {
		t.Fatalf("the result is %+v, want one failure and valid false", res)
	}
	if f := res.Failures[0]; f.Location != "$[0]['how-many']" || f.ConstraintID != "" {
		t.Errorf("the failure is %+v, want the location $[0]['how-many'] and no constraint id", f)
	}
}

// TestElementResultConstraintFailure tests [EOP-002.02].
func TestElementResultConstraintFailure(t *testing.T) {
	res := validElement(t, "hash", hashShort)
	if len(res.Failures) != 1 {
		t.Fatalf("the result is %+v, want one failure", res)
	}
	if f := res.Failures[0]; f.ConstraintID != "oscal-check-hash-length-SHA2-3-256" || f.Location != "$[0]['value']" {
		t.Errorf("the failure is %+v, want oscal-check-hash-length-SHA2-3-256 at $[0]['value']", f)
	}
}

// TestElementResultValid tests [EOP-002.02] and [EOP-003.01]: a valid element.
func TestElementResultValid(t *testing.T) {
	res := validElement(t, "observation", observation)
	if !res.Valid || len(res.Failures) != 0 || res.Incomplete || res.Limit != "" {
		t.Errorf("the result is %+v, want a valid result", res)
	}
}

// TestElementInvalidIsNotAnError tests [EOP-003.02].
func TestElementInvalidIsNotAnError(t *testing.T) {
	if res := validElement(t, "hash", hashShort); res.Valid {
		t.Error("the result for a hash with 63 digits is valid")
	}
}

// TestElementIndexConstraintFailure tests [CEV-010.04] through ValidateElement. A catalog whose metadata link names a
// missing back-matter resource is invalid, and the same link resolves when the catalog holds that resource.
func TestElementIndexConstraintFailure(t *testing.T) {
	const (
		id       = "oscal-metadata-link-reference-index-back-matter-resource"
		location = "$[0]['metadata']['links'][0]"
		resource = "33333333-3333-4333-8333-333333333333"
	)
	catalog := func(href, backMatter string) string {
		return `{"uuid":"11111111-1111-4111-8111-111111111111","metadata":{"title":"t",` +
			`"last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"1.2.3",` +
			`"links":[{"rel":"reference","href":"` + href + `"}]}` + backMatter + `}`
	}

	t.Run("a link to a missing resource", func(t *testing.T) {
		res := validElement(t, "catalog", catalog("#missing", ""))
		if res.Valid || res.Incomplete || res.Limit != "" || len(res.Failures) != 1 {
			t.Fatalf("the result is %+v, want one constraint failure and valid false", res)
		}
		if f := res.Failures[0]; f.ConstraintID != id || f.Location != location {
			t.Errorf("the failure is %+v, want %s at %s", f, id, location)
		}
	})

	t.Run("a link to a resource of the catalog", func(t *testing.T) {
		backMatter := `,"back-matter":{"resources":[{"uuid":"` + resource + `"}]}`
		res := validElement(t, "catalog", catalog("#"+resource, backMatter))
		if !res.Valid || res.Incomplete || res.Limit != "" || len(res.Failures) != 0 {
			t.Errorf("the result is %+v, want a valid result", res)
		}
	})
}

// TestElementList tests [EOP-003.03], and the location of a failure in the second item.
func TestElementList(t *testing.T) {
	list := `[` + mappingWith("55555555-5555-4555-8555-555555555555") + `,` + mappingWith("66666666-6666-4666-8666-666666666666") + `]`
	if res := validElement(t, "mapping-collection-mappings", list); !res.Valid {
		t.Errorf("the result for a list of two valid mappings is %+v", res)
	}
	if res := validElement(t, "mapping-collection-mappings", mappingWith("55555555-5555-4555-8555-555555555555")); !res.Valid {
		t.Errorf("the result for one valid mapping is %+v", res)
	}
	bad := strings.Replace(mappingWith("66666666-6666-4666-8666-666666666666"), `"maps"`, `"props":[{"name":"bogus","value":"x"}],"maps"`, 1)
	res := validElement(t, "mapping-collection-mappings", `[`+mappingWith("55555555-5555-4555-8555-555555555555")+`,`+bad+`]`)
	if got := locationsOf(res); !slices.Equal(got, []string{"$[0][1]['props'][0]['name']"}) || res.Failures[0].ConstraintID == "" {
		t.Errorf("the failures are %+v, want one constraint failure at $[0][1]['props'][0]['name']", res.Failures)
	}
}

// TestElementUnknownType tests [EOP-004.01] and [EOP-004.02]: the type is checked before the bytes are read.
func TestElementUnknownType(t *testing.T) {
	_ = elementError(t, "no-such-element", []byte(`{"name":"a","value":"b"}`), ErrUnknownElementType)
	_ = elementError(t, "no-such-element", []byte(`{`), ErrUnknownElementType)
	_ = elementError(t, "Hash", []byte(`{}`), ErrUnknownElementType)
}

// TestElementBytesThatAreNotJSON tests [EOP-004.03].
func TestElementBytesThatAreNotJSON(t *testing.T) {
	for _, data := range [][]byte{[]byte(`{`), []byte("\xff"), []byte(`{} {}`), nil} {
		oerr := elementError(t, "property", data, ErrParse)
		if len(oerr.Entries) != 0 {
			t.Errorf("the error for %q has %d entries, want none", data, len(oerr.Entries))
		}
	}
}

// TestElementOverTheDepthLimit tests [EOP-005.01] and [ELV-004.02].
func TestElementOverTheDepthLimit(t *testing.T) {
	data := []byte(strings.Repeat("[", 1001) + strings.Repeat("]", 1001))
	oerr := elementError(t, "property", data, ErrLimitExceeded)
	if oerr.Limit != "json-depth" {
		t.Errorf("the limit is %q, want json-depth", oerr.Limit)
	}
	if errors.Is(oerr, ErrParse) {
		t.Error("the error for an element over the depth limit is a parse error")
	}
}

// workLimitEvaluator is an evaluator whose work is over its limit.
type workLimitEvaluator struct{}

func (workLimitEvaluator) Check([]constraint.Entry, jsontree.Value, constraint.Limits) (constraint.Result, error) {
	return constraint.Result{}, constraint.ErrWorkLimit
}

// TestElementOverTheWorkLimit tests [EOP-005.02].
func TestElementOverTheWorkLimit(t *testing.T) {
	replaceEvaluator(t, workLimitEvaluator{})
	for _, c := range [][2]string{{"hash", hashShort}, {"mapping-collection-mappings", `[` + mappingWith("55555555-5555-4555-8555-555555555555") + `]`}} {
		oerr := elementError(t, c[0], []byte(c[1]), ErrLimitExceeded)
		if oerr.Limit != "constraint-work" {
			t.Errorf("the limit for %s is %q, want constraint-work", c[0], oerr.Limit)
		}
	}
}

// controlProps writes a control that has n properties. The text member is added to each property.
func controlProps(n int, member string) string {
	prop := `{"name":"bogus","value":"v"` + member + `},`
	return `{"id":"c","title":"t","props":[` + strings.TrimSuffix(strings.Repeat(prop, n), ",") + `]}`
}

// TestElementMoreFailuresThanTheLimit tests [EOP-005.03] and [ELV-004.01].
func TestElementMoreFailuresThanTheLimit(t *testing.T) {
	res := validElement(t, "control", controlProps(2000, ""))
	if res.Valid || !res.Incomplete || res.Limit != "constraint-failures" || len(res.Failures) != 1000 {
		t.Fatalf("the result has Valid %v, Incomplete %v, Limit %q and %d failures", res.Valid, res.Incomplete, res.Limit, len(res.Failures))
	}
	// Other entries also fail for the control, so the test compares with the first 1,000 failures of the complete result.
	element, err := jsontree.Parse([]byte(controlProps(2000, "")))
	if err != nil {
		t.Fatal(err)
	}
	full, err := constraint.Default.Check(constraint.ElementEntries("control"), jsontree.Array{element},
		constraint.Limits{Work: 1 << 60, Failures: 1 << 30})
	if err != nil || len(full.Failures) < 2000 {
		t.Fatalf("the complete result has %d failures and the error %v", len(full.Failures), err)
	}
	for i, f := range res.Failures {
		if w := full.Failures[i]; f.ConstraintID != w.ID || f.Location != w.Location.String() {
			t.Fatalf("the failure %d is %s at %s, want %s at %s", i, f.ConstraintID, f.Location, w.ID, w.Location)
		}
	}
}

// TestElementManySchemaFailures tests [EOP-005.04] and [ELV-004.03]: the schema check has no limit on its failures.
func TestElementManySchemaFailures(t *testing.T) {
	res := validElement(t, "control", controlProps(10000, `,"unknown":1`))
	if res.Valid || res.Incomplete || res.Limit != "" || len(res.Failures) != 10000 {
		t.Errorf("the result has Valid %v, Incomplete %v, Limit %q and %d failures, want 10000 and no limit",
			res.Valid, res.Incomplete, res.Limit, len(res.Failures))
	}
	for _, f := range res.Failures {
		if f.ConstraintID != "" {
			t.Fatalf("a schema failure has the constraint id %q", f.ConstraintID)
		}
	}
}

// TestElementClosedEnumValue tests [PRS-009.03].
func TestElementClosedEnumValue(t *testing.T) {
	if res := validElement(t, "parameter-selection", `{"how-many":"seven"}`); res.Valid {
		t.Error("the result for how-many seven is valid")
	}
	if res := validElement(t, "parameter-selection", `{"how-many":"one"}`); !res.Valid {
		t.Errorf("the result for how-many one is %+v", res)
	}
}

// TestElementReferenceWithASpace tests [PRS-017.08].
func TestElementReferenceWithASpace(t *testing.T) {
	text := func(href string) string {
		return `{"resources":[{"uuid":"7b1c3d52-8e4f-4a6b-9c0d-2e5f6a7b8c91","rlinks":[{"href":"` + href + `"}]}]}`
	}
	res := validElement(t, "back-matter", text("a b"))
	if res.Valid || !slices.Equal(locationsOf(res), []string{"$[0]['resources'][0]['rlinks'][0]['href']"}) {
		t.Errorf("the result for the href a b is %+v", res)
	}
	if res := validElement(t, "back-matter", text("a-b")); !res.Valid {
		t.Errorf("the result for the href a-b is %+v", res)
	}
}

// TestElementSchemaFailureGivesNoConstraintFailure tests [ELV-005]: an element that fails the schema lists no constraint
// failure, even when the evaluator would give one.
func TestElementSchemaFailureGivesNoConstraintFailure(t *testing.T) {
	replaceEvaluator(t, failingEvaluator{})
	res := validElement(t, "parameter-selection", `{"how-many":"seven"}`)
	if len(res.Failures) != 1 || res.Failures[0].ConstraintID != "" {
		t.Errorf("the failures are %+v, want the one failure of the schema", res.Failures)
	}
	res = validElement(t, "parameter-selection", `{"how-many":"one"}`)
	if len(res.Failures) != 1 || res.Failures[0].ConstraintID != "fake" {
		t.Errorf("the failures are %+v, want the failure of the evaluator", res.Failures)
	}
}
