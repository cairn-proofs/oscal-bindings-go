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
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// writeString returns the output of the writer for one string value.
func writeString(s string) ([]byte, error) {
	return render(false, func(e *encoder) { e.str(s) })
}

func TestWriterEscapesStrings(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain", "abc", `"abc"`},
		{"quote", `a"b`, `"a\"b"`},
		{"backslash", `a\b`, `"a\\b"`},
		{"line separator", string(rune(0x2028)), "\"" + string(rune(0x2028)) + "\""},
		{"e acute", string(rune(0xE9)), "\"" + string(rune(0xE9)) + "\""},
		{"astral", "\U0001F600", "\"\U0001F600\""},
		{"slash", "a/b", `"a/b"`},
		{"del", "\x7f", "\"\x7f\""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := writeString(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWriterEscapesEachControlCharacter(t *testing.T) {
	short := map[rune]string{'\b': `\b`, '\f': `\f`, '\n': `\n`, '\r': `\r`, '\t': `\t`}
	for c := range rune(0x20) {
		want := short[c]
		if want == "" {
			want = fmt.Sprintf(`\u%04x`, c)
		}
		got, err := writeString(string(c))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != `"`+want+`"` {
			t.Errorf("U+%04X: got %q, want %q", c, got, `"`+want+`"`)
		}
	}
}

func TestWriterRejectsInvalidUTF8(t *testing.T) { // JCD-005.04
	for _, in := range []string{"\xff", "a\xffb", "\xc3", "\xed\xa0\x80"} {
		if got, err := writeString(in); err == nil || got != nil {
			t.Errorf("%q: got %q and %v, want an error and no output", in, got, err)
		}
	}
	got, err := render(false, func(e *encoder) {
		e.openObject()
		e.key("\xff")
		e.str("x")
		e.closeObject()
	})
	if err == nil || got != nil {
		t.Errorf("a key that is not valid UTF-8: got %q and %v, want an error and no output", got, err)
	}
}

func TestWriterNumberText(t *testing.T) { // JCD-005.03
	for _, text := range []string{"0", "-0", "1.5e3", "1", "-12.50", "1E+2", "0.50", "123456789012345678901234567890"} {
		got, err := render(false, func(e *encoder) { e.num(text) })
		if err != nil || string(got) != text {
			t.Errorf("%q: got %q and %v, want the same text", text, got, err)
		}
	}
	for _, text := range []string{"01", "+1", ".5", "abc", "", " 1", "1 ", "1.", "1e", "NaN", "Infinity", "0x10", "[1]", "1,2", "\"1\""} {
		if got, err := render(false, func(e *encoder) { e.num(text) }); err == nil || got != nil {
			t.Errorf("%q: got %q and %v, want an error and no output", text, got, err)
		}
	}
}

func TestWriterKeepsTheFirstError(t *testing.T) {
	_, err := render(false, func(e *encoder) {
		e.openObject()
		e.key("a")
		e.num("abc")
		e.key("b")
		e.str("\xff")
		e.closeObject()
	})
	if err == nil || !strings.Contains(err.Error(), "abc") {
		t.Errorf("error = %v, want the error of the first fault", err)
	}
}

func TestWriterSeparators(t *testing.T) {
	got, err := render(false, func(e *encoder) {
		e.openObject()
		e.key("a")
		e.openArray()
		e.num("1")
		e.boolean(true)
		e.str("x")
		e.openObject()
		e.closeObject()
		e.openArray()
		e.closeArray()
		e.closeArray()
		e.key("b")
		e.boolean(false)
		e.closeObject()
	})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"a":[1,true,"x",{},[]],"b":false}`
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// nested writes n open arrays and then n closed arrays.
func nested(n int) ([]byte, error) {
	return render(false, func(e *encoder) {
		for range n {
			e.openArray()
		}
		for range n {
			e.closeArray()
		}
	})
}

func TestWriterDepthLimit(t *testing.T) { // JCD-005.05
	got, err := nested(1000)
	if err != nil {
		t.Fatalf("1000 levels: %v", err)
	}
	if want := strings.Repeat("[", 1000) + strings.Repeat("]", 1000); string(got) != want {
		t.Errorf("1000 levels: wrong output")
	}
	if got, err := nested(1001); err == nil || got != nil || !strings.Contains(err.Error(), "json-depth") {
		t.Errorf("1001 levels: got %d bytes and %v, want an error that names the limit", len(got), err)
	}
	// Objects count in the same way.
	if got, err := render(false, func(e *encoder) {
		for range 1001 {
			e.openObject()
			e.key("a")
		}
	}); err == nil || got != nil {
		t.Errorf("1001 objects: got %d bytes and %v, want an error", len(got), err)
	}
}

func TestRenderPrettyAndCompact(t *testing.T) { // JCD-004.01, JCD-004.02
	write := func(e *encoder) {
		e.openObject()
		e.key("algorithm")
		e.str("SHA-256")
		e.key("value")
		e.str("ab")
		e.closeObject()
	}
	compact, err := render(false, write)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"algorithm":"SHA-256","value":"ab"}`; string(compact) != want {
		t.Errorf("compact = %s, want %s", compact, want)
	}
	pretty, err := render(true, write)
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\n  \"algorithm\": \"SHA-256\",\n  \"value\": \"ab\"\n}"; string(pretty) != want {
		t.Errorf("pretty = %q, want %q", pretty, want)
	}
}

func TestRenderEmptyContainersHaveNoLineBreak(t *testing.T) {
	write := func(e *encoder) {
		e.openObject()
		e.key("a")
		e.openObject()
		e.closeObject()
		e.key("b")
		e.openArray()
		e.closeArray()
		e.key("c")
		e.openArray()
		e.num("1")
		e.openObject()
		e.closeObject()
		e.closeArray()
		e.closeObject()
	}
	pretty, err := render(true, write)
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"a\": {},\n  \"b\": [],\n  \"c\": [\n    1,\n    {}\n  ]\n}"
	if string(pretty) != want {
		t.Errorf("pretty = %q, want %q", pretty, want)
	}
}

func TestRenderFormsHaveOneCanonicalForm(t *testing.T) {
	write := func(e *encoder) {
		e.openObject()
		e.key("s")
		e.str("a \" \\ \n " + string(rune(0x2028)) + " " + string(rune(0xE9)) + " " + string(rune(0x1F600)))
		e.key("n")
		e.num("1.50")
		e.key("l")
		e.openArray()
		e.boolean(true)
		e.openObject()
		e.closeObject()
		e.closeArray()
		e.closeObject()
	}
	compact, err := render(false, write)
	if err != nil {
		t.Fatal(err)
	}
	pretty, err := render(true, write)
	if err != nil {
		t.Fatal(err)
	}
	cc, err := canonical.JSON(compact)
	if err != nil {
		t.Fatal(err)
	}
	cp, err := canonical.JSON(pretty)
	if err != nil {
		t.Fatal(err)
	}
	if string(cc) != string(cp) {
		t.Errorf("canonical forms differ:\n%s\n%s", cc, cp)
	}
}

func TestRenderReturnsNoOutputOnError(t *testing.T) {
	for _, pretty := range []bool{false, true} {
		got, err := render(pretty, func(e *encoder) {
			e.openObject()
			e.key("a")
			e.num("abc")
			e.closeObject()
		})
		if err == nil || got != nil {
			t.Errorf("pretty=%v: got %q and %v, want an error and no output", pretty, got, err)
		}
	}
}

func ptr[T any](v T) *T { return &v }

// compact returns the compact form of the encoder for the value that write encodes.
func compact(t *testing.T, write func(*encoder)) string {
	t.Helper()
	got, err := render(false, write)
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

func TestEncodeOSCALKey(t *testing.T) { // JCD-003.01
	got := compact(t, func(e *encoder) { encodeLink(e, &Link{Href: "#a", MediaType: ptr("text/xml")}) })
	if want := `{"href":"#a","media-type":"text/xml"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if strings.Contains(got, "MediaType") {
		t.Errorf("the output has a Go name: %s", got)
	}
}

func TestEncodeAbsentOptionalField(t *testing.T) { // JCD-003.02
	got := compact(t, func(e *encoder) { encodeControl(e, &Control{Id: "c1", Title: "T"}) })
	if want := `{"id":"c1","title":"T"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if strings.Contains(got, "class") || strings.Contains(got, "null") {
		t.Errorf("the output has class or null: %s", got)
	}
}

func TestEncodeOptionalListWithNoItem(t *testing.T) { // JCD-003.03
	got := compact(t, func(e *encoder) {
		encodeControl(e, &Control{Id: "c1", Title: "T", Props: []Property{}, Params: []Parameter{}})
	})
	if want := `{"id":"c1","title":"T"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEncodeRequiredListWithNoItem(t *testing.T) {
	got := compact(t, func(e *encoder) { encodeMapping(e, &Mapping{}) })
	if !strings.Contains(got, `"maps":[]`) || strings.Contains(got, "null") {
		t.Errorf("a required list with no item must be []: %s", got)
	}
}

func TestEncodeSingleOrMany(t *testing.T) {
	item := Mapping{Uuid: "u"}
	one := compact(t, func(e *encoder) { encodeMapping(e, &item) })

	// JCD-003.04
	single := MappingCollectionMappings{Items: []Mapping{item}, Single: true}
	if got := compact(t, func(e *encoder) { encodeMappingCollectionMappings(e, &single) }); got != one {
		t.Errorf("one item: got %s, want %s", got, one)
	}
	// JCD-003.05
	list := MappingCollectionMappings{Items: []Mapping{item}}
	if got, want := compact(t, func(e *encoder) { encodeMappingCollectionMappings(e, &list) }), "["+one+"]"; got != want {
		t.Errorf("list of one item: got %s, want %s", got, want)
	}
	// A list with no item and the nil list are both [].
	empty := MappingCollectionMappings{}
	if got := compact(t, func(e *encoder) { encodeMappingCollectionMappings(e, &empty) }); got != "[]" {
		t.Errorf("no item: got %s, want []", got)
	}
}

func TestEncodeNilUnionItem(t *testing.T) { // JCD-005.01
	for name, params := range map[string][]Parameter{
		"nil interface": {nil},
		"typed nil":     {(*ParameterWithValues)(nil)},
	} {
		_, err := render(false, func(e *encoder) { encodeControl(e, &Control{Id: "c1", Title: "T", Params: params}) })
		if err == nil || !strings.Contains(err.Error(), "Parameter") {
			t.Errorf("%s: error = %v, want an error that names the union", name, err)
		}
	}
}

func TestEncodeSingleRecordedWithTwoItems(t *testing.T) { // JCD-005.02
	two := MappingCollectionMappings{Items: []Mapping{{}, {}}, Single: true}
	if _, err := render(false, func(e *encoder) { encodeMappingCollectionMappings(e, &two) }); err == nil {
		t.Error("two items recorded as one: want an error")
	}
	none := MappingCollectionMappings{Single: true}
	if _, err := render(false, func(e *encoder) { encodeMappingCollectionMappings(e, &none) }); err == nil {
		t.Error("no item recorded as one: want an error")
	}
}

func TestEncodeNumberText(t *testing.T) { // JCD-005.03
	for _, text := range []string{"abc", "01", ""} {
		_, err := render(false, func(e *encoder) {
			encodeConfidenceScoreWithPercentage(e, &ConfidenceScoreWithPercentage{Percentage: json.Number(text)})
		})
		// The empty text of an optional number is absent, so it is not an error here.
		if text == "" {
			if err != nil {
				t.Errorf("empty optional number: %v", err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%q: want an error", text)
		}
	}
	got := compact(t, func(e *encoder) {
		encodeConfidenceScoreWithPercentage(e, &ConfidenceScoreWithPercentage{Percentage: "0.50"})
	})
	if want := `{"percentage":0.50}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEncodeRequiredNumberWithEmptyText(t *testing.T) {
	_, err := render(false, func(e *encoder) { encodeCoverage(e, &Coverage{}) })
	if err == nil {
		t.Error("a required number with empty text: want an error")
	}
}

func TestEncodeInvalidUTF8InMetadata(t *testing.T) { // JCD-005.04
	_, err := render(false, func(e *encoder) { encodeMetadata(e, &Metadata{Title: "a\xffb"}) })
	if err == nil {
		t.Error("want an error")
	}
}

func TestEncodeModelThatHoldsItself(t *testing.T) { // JCD-005.05
	group := &CatalogGroupWithGroups{Title: "g"}
	group.Groups = []CatalogGroup{group}
	got, err := render(false, func(e *encoder) { encodeCatalogGroupWithGroups(e, group) })
	if err == nil || got != nil || !strings.Contains(err.Error(), "json-depth") {
		t.Errorf("got %d bytes and %v, want an error that names the limit", len(got), err)
	}
}

func TestEncodeDatetimeKeepsText(t *testing.T) { // JCD-003.06
	const text = "2024-01-02T03:04:05.1234567-05:00"
	got := compact(t, func(e *encoder) { encodeMetadata(e, &Metadata{LastModified: text}) })
	if !strings.Contains(got, `"last-modified":"`+text+`"`) {
		t.Errorf("got %s, want the text %s", got, text)
	}
}

func TestMarshalJSONValueAndPointer(t *testing.T) { // JCD-007.01
	h := Hash{Algorithm: HashAlgorithmSha256, Value: "ab"}
	want := compact(t, func(e *encoder) { encodeHash(e, &h) })
	for name, v := range map[string]any{"value": h, "pointer": &h} {
		got, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if string(got) != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	// A value inside a struct that encoding/json does not own is written through the method.
	got, err := json.Marshal(map[string]Hash{"k": h})
	if err != nil || string(got) != `{"k":`+want+`}` {
		t.Errorf("map of values: got %s and %v", got, err)
	}
}

func TestMarshalJSONDocumentInInterface(t *testing.T) { // JCD-007.02
	doc := &CatalogDocument{Catalog: Catalog{Uuid: "u", Metadata: Metadata{Title: "T"}}}
	want := compact(t, func(e *encoder) { encodeCatalogDocument(e, doc) })
	var held OscalDocument = doc
	got, err := json.Marshal(held)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got, err := json.Marshal(*doc); err != nil || string(got) != want {
		t.Errorf("document value: got %s and %v, want %s", got, err, want)
	}
}

func TestMarshalJSONSingleOrManyAlone(t *testing.T) { // JCD-007.03
	item := Mapping{Uuid: "u"}
	v := MappingCollectionMappings{Items: []Mapping{item}, Single: true}
	got, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	want := compact(t, func(e *encoder) { encodeMapping(e, &item) })
	if string(got) != want || strings.Contains(string(got), "Items") {
		t.Errorf("got %s, want %s", got, want)
	}
	if got, err := json.Marshal(&v); err != nil || string(got) != want {
		t.Errorf("pointer: got %s and %v, want %s", got, err, want)
	}
}

func TestMarshalJSONError(t *testing.T) { // JCD-007.04
	got, err := json.Marshal(ConfidenceScoreWithPercentage{Percentage: "abc"})
	if err == nil || got != nil {
		t.Errorf("got %s and %v, want an error and no output", got, err)
	}
}

func TestMarshalJSONEscapesHTMLAndStaysEquivalent(t *testing.T) { // JCD-007
	h := Hash{Algorithm: HashAlgorithmSha256, Value: "<a&b>"}
	want := compact(t, func(e *encoder) { encodeHash(e, &h) })
	got, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	cw, err := canonical.JSON([]byte(want))
	if err != nil {
		t.Fatal(err)
	}
	cg, err := canonical.JSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(cw) != string(cg) {
		t.Errorf("canonical forms differ: %s and %s", cw, cg)
	}
}

// panicMessage runs f and returns the text of its panic, or "" when f does not panic.
func panicMessage(f func()) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()
	f()
	return ""
}

func TestReaders(t *testing.T) {
	values := map[string]jsontree.Value{
		"null":    jsontree.Null{},
		"boolean": jsontree.Bool(true),
		"number":  jsontree.Number("1.50"),
		"string":  jsontree.String("s"),
		"array":   jsontree.Array{jsontree.String("a")},
		"object":  jsontree.Object{{Key: "k", Value: jsontree.String("v")}},
	}
	readers := map[string]func(jsontree.Value){
		"object":  func(v jsontree.Value) { readObject(v) },
		"array":   func(v jsontree.Value) { readArray(v) },
		"string":  func(v jsontree.Value) { readString(v) },
		"number":  func(v jsontree.Value) { readNumber(v) },
		"boolean": func(v jsontree.Value) { readBool(v) },
	}
	for want, read := range readers {
		for found, v := range values {
			msg := panicMessage(func() { read(v) })
			switch {
			case found == want && msg != "":
				t.Errorf("reader of %s panics for %s: %s", want, found, msg)
			case found != want && (!strings.Contains(msg, "wanted "+want) || !strings.Contains(msg, "found "+found)):
				t.Errorf("reader of %s for %s: panic message %q does not name both kinds", want, found, msg)
			}
		}
	}
	if msg := panicMessage(func() { readString(nil) }); !strings.Contains(msg, "found no node") {
		t.Errorf("reader for no node: %q", msg)
	}
}

func TestReaderValues(t *testing.T) {
	if got := readString(jsontree.String("s")); got != "s" {
		t.Errorf("readString = %q", got)
	}
	if got := readNumber(jsontree.Number("0.50")); got != "0.50" {
		t.Errorf("readNumber = %q, want the text of the input", got)
	}
	if !readBool(jsontree.Bool(true)) {
		t.Error("readBool = false")
	}
	obj := readObject(jsontree.Object{{Key: "a"}, {Key: "b"}})
	if len(obj) != 2 || !hasMember(obj, "b") || hasMember(obj, "c") {
		t.Errorf("object = %v", obj)
	}
	got := readSlice(jsontree.Array{jsontree.String("a"), jsontree.String("b")}, readString)
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("readSlice = %v", got)
	}
	if got := readSlice(jsontree.Array{}, readString); got != nil {
		t.Errorf("readSlice of an empty array = %#v, want nil", got)
	}
	if msg := panicMessage(func() { readSlice(jsontree.String("x"), readString) }); !strings.Contains(msg, "wanted array") {
		t.Errorf("readSlice of a string: %q", msg)
	}
}

// tree reads a JSON text that a test wrote by hand into a tree.
func tree(t *testing.T, text string) jsontree.Value {
	t.Helper()
	v, err := jsontree.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDecodeBranchByDistinguishingProperty(t *testing.T) { // JCD-002.01
	got := decodeMerge(tree(t, `{"flat": {}}`))
	if _, ok := got.(*MergeWithFlat); !ok {
		t.Errorf("decoded %T, want *MergeWithFlat", got)
	}
	if _, ok := decodeMerge(tree(t, `{"as-is": true}`)).(*MergeWithAsIs); !ok {
		t.Error("as-is: want *MergeWithAsIs")
	}
	if _, ok := decodeMerge(tree(t, `{"custom": {}}`)).(*MergeWithCustom); !ok {
		t.Error("custom: want *MergeWithCustom")
	}
}

func TestDecodeObjectWithoutDistinguishingProperty(t *testing.T) { // JCD-002.02
	got := decodeCatalogGroup(tree(t, `{"title": "T"}`))
	g, ok := got.(*CatalogGroupWithControls)
	if !ok {
		t.Fatalf("decoded %T, want *CatalogGroupWithControls", got)
	}
	if g.Title != "T" {
		t.Errorf("Title = %q", g.Title)
	}
	if _, ok := decodeCatalogGroup(tree(t, `{"title": "T", "groups": []}`)).(*CatalogGroupWithGroups); !ok {
		t.Error("groups: want *CatalogGroupWithGroups")
	}
}

func TestDecodeSingleOrMany(t *testing.T) {
	const mapping = `{"uuid": "u"}`
	one := decodeMappingCollectionMappings(tree(t, mapping)) // JCD-002.03
	if len(one.Items) != 1 || !one.Single || one.Items[0].Uuid != "u" {
		t.Errorf("one item: %+v", one)
	}
	list := decodeMappingCollectionMappings(tree(t, "["+mapping+"]")) // JCD-002.04
	if len(list.Items) != 1 || list.Single || list.Items[0].Uuid != "u" {
		t.Errorf("list of one item: %+v", list)
	}
	two := decodeMappingCollectionMappings(tree(t, "["+mapping+","+mapping+"]"))
	if len(two.Items) != 2 || two.Single {
		t.Errorf("list of two items: %+v", two)
	}
	none := decodeMappingCollectionMappings(tree(t, "[]"))
	if len(none.Items) != 0 || none.Single {
		t.Errorf("list with no item: %+v", none)
	}
}

func TestDecodeOffListEnumValue(t *testing.T) { // JCD-002.05
	h := decodeHash(tree(t, `{"algorithm": "SHA-999", "value": "ab"}`))
	if h.Algorithm != HashAlgorithm("SHA-999") || h.Value != "ab" {
		t.Errorf("hash = %+v", h)
	}
	if h := decodeHash(tree(t, `{"algorithm": "SHA-256", "value": "ab"}`)); h.Algorithm != HashAlgorithmSha256 {
		t.Errorf("hash = %+v", h)
	}
}

func TestDecodeKeepsTextOfDatetimeAndNumber(t *testing.T) { // JCD-002.06
	const text = "2024-01-02T03:04:05.1234567-05:00"
	m := decodeMetadata(tree(t, `{"title": "T", "last-modified": "`+text+`"}`))
	if m.LastModified != text {
		t.Errorf("LastModified = %q, want %q", m.LastModified, text)
	}
	c := decodeConfidenceScore(tree(t, `{"percentage": 0.50}`))
	p, ok := c.(*ConfidenceScoreWithPercentage)
	if !ok || p.Percentage != "0.50" {
		t.Errorf("confidence score = %#v, want the number text 0.50", c)
	}
}

func TestDecodeOptionalAndRequiredFields(t *testing.T) {
	l := decodeLink(tree(t, `{"href": "#a", "media-type": "text/xml"}`))
	if l.Href != "#a" || l.MediaType == nil || *l.MediaType != "text/xml" || l.Rel != nil || l.Text != nil {
		t.Errorf("link = %+v", l)
	}
	l = decodeLink(tree(t, `{"href": "#a", "rel": "other"}`))
	if l.Rel == nil || *l.Rel != LinkRel("other") {
		t.Errorf("link rel = %v", l.Rel)
	}
	if empty := decodeControl(tree(t, `{"id": "c", "title": "T", "props": []}`)); empty.Props != nil {
		t.Errorf("an empty list must decode to nil, got %#v", empty.Props)
	}
}

func TestDecodeDocumentUnion(t *testing.T) {
	doc := decodeOscalDocument(tree(t, `{"$schema": "s", "catalog": {"uuid": "u", "metadata": {"title": "T"}}}`))
	c, ok := doc.(*CatalogDocument)
	if !ok {
		t.Fatalf("decoded %T, want *CatalogDocument", doc)
	}
	if c.Schema == nil || *c.Schema != "s" || c.Catalog.Uuid != "u" || c.Catalog.Metadata.Title != "T" {
		t.Errorf("document = %+v", c)
	}
	if _, ok := decodeOscalDocument(tree(t, `{"profile": {}}`)).(*ProfileDocument); !ok {
		t.Error("profile: want *ProfileDocument")
	}
	if msg := panicMessage(func() { decodeOscalDocument(tree(t, `{"other": {}}`)) }); !strings.Contains(msg, "OscalDocument") {
		t.Errorf("panic message %q does not name the type", msg)
	}
}

func TestDecoderPanicNamesTypeAndKey(t *testing.T) {
	msg := panicMessage(func() { decodeHash(tree(t, `{"algorithm": "SHA-256", "extra": 1}`)) })
	if !strings.Contains(msg, "Hash") || !strings.Contains(msg, `"extra"`) {
		t.Errorf("panic message = %q, want the type and the key", msg)
	}
	msg = panicMessage(func() { decodeHash(tree(t, `{"algorithm": 1}`)) })
	if !strings.Contains(msg, "wanted string") || !strings.Contains(msg, "found number") {
		t.Errorf("panic message = %q, want the kinds", msg)
	}
}

const minimalCatalog = `{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
	`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}}}`

func TestParseDocumentValidCatalog(t *testing.T) { // JCD-001.01
	doc, err := parseDocument([]byte(minimalCatalog))
	if err != nil {
		t.Fatal(err)
	}
	c, ok := doc.(*CatalogDocument)
	if !ok {
		t.Fatalf("decoded %T, want *CatalogDocument", doc)
	}
	if c.Catalog.Uuid != "11111111-1111-4111-8111-111111111111" || c.Catalog.Metadata.Title != "T" {
		t.Errorf("catalog = %+v", c.Catalog)
	}
}

func TestParseDocumentUnknownField(t *testing.T) { // JCD-001.02
	_, err := parseDocument([]byte(strings.Replace(minimalCatalog, `"catalog": {`, `"catalog": {"unknown": 1, `, 1)))
	var perr *Error
	if !errors.As(err, &perr) || !errors.Is(err, ErrParse) {
		t.Fatalf("error = %v, want a parse error", err)
	}
	if len(perr.Entries) == 0 {
		t.Error("the parse error has no entries of the schema check")
	}
}

func TestCheckDocument(t *testing.T) {
	tree, err := checkDocument([]byte(minimalCatalog))
	if err != nil || tree == nil {
		t.Fatalf("checkDocument = %v and %v, want a tree and no error", tree, err)
	}
	tree, err = checkDocument([]byte(`{"catalog": `))
	var perr *Error
	if tree != nil || !errors.As(err, &perr) || !errors.Is(err, ErrParse) {
		t.Errorf("checkDocument = %v and %v, want no tree and a parse error", tree, err)
	}
}

func TestParseDocumentFaultsAreParseErrors(t *testing.T) {
	tests := map[string]string{
		"invalid UTF-8":     `{"catalog": "` + "\xff" + `"}`,
		"nesting over 1000": strings.Repeat("[", 1001) + strings.Repeat("]", 1001),
		"not JSON":          `{"catalog": `,
		"no document type":  `{}`,
		"empty":             ``,
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			doc, err := parseDocument([]byte(input))
			var perr *Error
			if doc != nil || !errors.As(err, &perr) || !errors.Is(err, ErrParse) {
				t.Errorf("got %v and %T, want a parse error of this package and no document", err, doc)
			}
		})
	}
	_, err := parseDocument([]byte(strings.Repeat("[", 1001) + strings.Repeat("]", 1001)))
	var perr *Error
	if errors.As(err, &perr) && perr.Limit != "json-depth" {
		t.Errorf("Limit = %q, want json-depth", perr.Limit)
	}
}

func TestUnmarshalJSONValidCatalog(t *testing.T) { // JCD-006.01
	var got CatalogDocument
	if err := json.Unmarshal([]byte(minimalCatalog), &got); err != nil {
		t.Fatal(err)
	}
	want, err := parseDocument([]byte(minimalCatalog))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&got, want) {
		t.Errorf("json.Unmarshal gave %+v, parseDocument gave %+v", got, want)
	}
}

const minimalProfile = `{"profile": {"uuid": "22222222-2222-4222-8222-222222222222", "metadata": {` +
	`"title": "T", "last-modified": "2024-01-02T03:04:05Z", "version": "1", "oscal-version": "1.2.3"}, ` +
	`"imports": [{"href": "#a", "include-all": {}}]}}`

func TestUnmarshalJSONDocumentOfAnotherType(t *testing.T) { // JCD-006.02
	var got CatalogDocument
	err := json.Unmarshal([]byte(minimalProfile), &got)
	if !errors.Is(err, ErrDocumentTypeMismatch) {
		t.Fatalf("error = %v, want the category ErrDocumentTypeMismatch", err)
	}
	if !strings.Contains(err.Error(), "catalog") {
		t.Errorf("message = %q, want it to name catalog", err.Error())
	}
	if !reflect.DeepEqual(got, CatalogDocument{}) {
		t.Errorf("the receiver changed after an error: %+v", got)
	}
	var profile ProfileDocument
	err = json.Unmarshal([]byte(minimalCatalog), &profile)
	if !errors.Is(err, ErrDocumentTypeMismatch) || !strings.Contains(err.Error(), "profile") {
		t.Errorf("a catalog read into a ProfileDocument: error = %v, want a mismatch that names profile", err)
	}
	if err := json.Unmarshal([]byte(minimalProfile), &profile); err != nil {
		t.Errorf("a profile read into a ProfileDocument: %v", err)
	}
}

func TestUnmarshalJSONSchemaFailure(t *testing.T) { // JCD-006.03
	var got CatalogDocument
	err := json.Unmarshal([]byte(strings.Replace(minimalCatalog, `"catalog": {`, `"catalog": {"unknown": 1, `, 1)), &got)
	var perr *Error
	if !errors.As(err, &perr) || len(perr.Entries) == 0 {
		t.Fatalf("error = %v, want an *Error with the entries of the schema check", err)
	}
	if !reflect.DeepEqual(got, CatalogDocument{}) {
		t.Errorf("the receiver changed after an error: %+v", got)
	}
}

func TestUnmarshalJSONOtherErrorsAreFromEncodingJSON(t *testing.T) {
	var got CatalogDocument
	var syn *json.SyntaxError
	if err := json.Unmarshal([]byte(`{"catalog": `), &got); !errors.As(err, &syn) {
		t.Errorf("error = %v, want the syntax error of encoding/json", err)
	}
}
