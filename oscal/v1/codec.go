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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"unicode/utf8"

	"github.com/cairn-proofs/oscal-bindings-go/internal/constraint"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

// This file holds the runtime of the JSON codec: the writer that the generated encoders use, the readers that the
// generated decoders use, and the parse path. The generated code in models_gen.go says which key goes to which field.
// The requirements are in openspec/specs/json-codec/spec.md.

// encoder writes the compact form of an OSCAL JSON document into one buffer. It keeps the first error, and a method
// does nothing after that error. The generated encoders call its methods in document order.
type encoder struct {
	buf   []byte
	err   error
	depth int
}

// fail keeps err when the encoder has no error yet.
func (e *encoder) fail(err error) {
	if e.err == nil {
		e.err = err
	}
}

// failf keeps a formatted error when the encoder has no error yet.
func (e *encoder) failf(format string, args ...any) {
	e.fail(fmt.Errorf("oscal: "+format, args...))
}

// sep writes the comma between two members or two items. A comma is not needed after an opening bracket, and not
// after a colon. Each other byte ends a value.
func (e *encoder) sep() {
	if n := len(e.buf); n > 0 {
		switch e.buf[n-1] {
		case '{', '[', ':':
			return
		}
		e.buf = append(e.buf, ',')
	}
}

func (e *encoder) open(c byte) {
	if e.err != nil {
		return
	}
	e.sep()
	e.depth++
	if e.depth > jsontree.MaxDepth {
		e.failf("the output nests more than %d levels of arrays and objects (limit %s)", jsontree.MaxDepth,
			jsontree.DepthLimit)
		return
	}
	e.buf = append(e.buf, c)
}

func (e *encoder) close(c byte) {
	if e.err != nil {
		return
	}
	e.depth--
	e.buf = append(e.buf, c)
}

// openObject starts an object. Each call needs a call of closeObject.
func (e *encoder) openObject() { e.open('{') }

// closeObject ends an object.
func (e *encoder) closeObject() { e.close('}') }

// openArray starts an array. Each call needs a call of closeArray.
func (e *encoder) openArray() { e.open('[') }

// closeArray ends an array.
func (e *encoder) closeArray() { e.close(']') }

// key writes the key of the next member of an object.
func (e *encoder) key(k string) {
	if e.err != nil {
		return
	}
	e.sep()
	e.quote(k)
	if e.err == nil {
		e.buf = append(e.buf, ':')
	}
}

// str writes a string value.
func (e *encoder) str(s string) {
	if e.err != nil {
		return
	}
	e.sep()
	e.quote(s)
}

// num writes a number value. The text must be a JSON number that jsontree reads back as the same text.
func (e *encoder) num(text string) {
	if e.err != nil {
		return
	}
	if !isNumberText(text) {
		e.failf("the text %q is not a JSON number", text)
		return
	}
	e.sep()
	e.buf = append(e.buf, text...)
}

// boolean writes a boolean value.
func (e *encoder) boolean(b bool) {
	if e.err != nil {
		return
	}
	e.sep()
	e.buf = strconv.AppendBool(e.buf, b)
}

const hexDigits = "0123456789abcdef"

// quote writes s as a JSON string. It escapes the quote, the backslash and each character below U+0020, and it writes
// each other character as UTF-8. A string that is not valid UTF-8 is an error.
func (e *encoder) quote(s string) {
	if !utf8.ValidString(s) {
		e.failf("a string is not valid UTF-8: %q", s)
		return
	}
	e.buf = append(e.buf, '"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\\':
			e.buf = append(e.buf, '\\', c)
		case c == '\b':
			e.buf = append(e.buf, '\\', 'b')
		case c == '\f':
			e.buf = append(e.buf, '\\', 'f')
		case c == '\n':
			e.buf = append(e.buf, '\\', 'n')
		case c == '\r':
			e.buf = append(e.buf, '\\', 'r')
		case c == '\t':
			e.buf = append(e.buf, '\\', 't')
		case c < 0x20:
			e.buf = append(e.buf, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xF])
		default:
			e.buf = append(e.buf, c)
		}
	}
	e.buf = append(e.buf, '"')
}

// isNumberText reports whether text is one JSON number, with no white space around it. The writer and the reader use
// one number grammar, because the check is a read by the reader.
func isNumberText(text string) bool {
	if text == "" {
		return false
	}
	v, err := jsontree.Parse([]byte(text))
	if err != nil {
		return false
	}
	n, ok := v.(jsontree.Number)
	return ok && string(n) == text
}

// badUnion keeps the error for a value that no branch of the union name can write: a nil value, or a value of a type
// that is not a branch [JCD-005].
func (e *encoder) badUnion(name string, v any) {
	if v == nil {
		e.failf("a nil value cannot be written as %s", name)
		return
	}
	e.failf("a value of type %T cannot be written as %s", v, name)
}

// encodeSlice writes the items of s as an array. It stops at the first error of the encoder.
func encodeSlice[T any](e *encoder, s []T, item func(*encoder, *T)) {
	if e.err != nil {
		return
	}
	e.openArray()
	for i := range s {
		if e.err != nil {
			return
		}
		item(e, &s[i])
	}
	e.closeArray()
}

// render runs write on a new encoder and returns the document that it wrote. It returns the first error of the
// encoder and no output. The compact form has no white space outside strings. The pretty form puts each member and
// each item on its own line, with two spaces of indent for each level. json.Indent changes white space only, so both
// forms hold the same document [JCD-004].
func render(pretty bool, write func(*encoder)) ([]byte, error) {
	e := &encoder{}
	write(e)
	if e.err != nil {
		return nil, e.err
	}
	if !pretty {
		return e.buf, nil
	}
	var out bytes.Buffer
	if err := json.Indent(&out, e.buf, "", "  "); err != nil {
		return nil, fmt.Errorf("oscal: indent the output: %w", err)
	}
	return out.Bytes(), nil
}

// The readers below give the Go value of a node of a tree that passed the schema check. A node of another kind than
// the reader wants is a defect of the schema check or of the generated decoder, and not a bad input, so the readers
// panic with a message that names the wanted kind and the found kind. See design decision 2 of the change
// generate-json-codec.

// kindName names the kind of a node.
func kindName(v jsontree.Value) string {
	switch v.(type) {
	case jsontree.Null:
		return "null"
	case jsontree.Bool:
		return "boolean"
	case jsontree.Number:
		return "number"
	case jsontree.String:
		return "string"
	case jsontree.Array:
		return "array"
	case jsontree.Object:
		return "object"
	}
	return "no node"
}

// wrongKind panics for a node that is not of the wanted kind.
func wrongKind(want string, v jsontree.Value) {
	panic(fmt.Sprintf("oscal: the decoder wanted %s and found %s", want, kindName(v)))
}

// unknownKey panics for a member that the decoder of a type does not know.
func unknownKey(typeName, key string) string {
	return fmt.Sprintf("oscal: the decoder of %s found the unknown member %q", typeName, key)
}

func readObject(v jsontree.Value) jsontree.Object {
	o, ok := v.(jsontree.Object)
	if !ok {
		wrongKind("object", v)
	}
	return o
}

func readArray(v jsontree.Value) jsontree.Array {
	a, ok := v.(jsontree.Array)
	if !ok {
		wrongKind("array", v)
	}
	return a
}

func readString(v jsontree.Value) string {
	s, ok := v.(jsontree.String)
	if !ok {
		wrongKind("string", v)
	}
	return string(s)
}

// readNumber returns the text of the number as the input wrote it.
func readNumber(v jsontree.Value) json.Number {
	n, ok := v.(jsontree.Number)
	if !ok {
		wrongKind("number", v)
	}
	return json.Number(n)
}

func readBool(v jsontree.Value) bool {
	b, ok := v.(jsontree.Bool)
	if !ok {
		wrongKind("boolean", v)
	}
	return bool(b)
}

// readSlice decodes each item of an array. An array with no item gives a nil slice, so that a decoded value does not
// differ by the form of an empty list: the encoder writes an optional list with no item as an absent member.
func readSlice[T any](v jsontree.Value, item func(jsontree.Value) T) []T {
	a := readArray(v)
	if len(a) == 0 {
		return nil
	}
	s := make([]T, len(a))
	for i, x := range a {
		s[i] = item(x)
	}
	return s
}

// hasMember reports whether the object has a member with the key.
func hasMember(o jsontree.Object, key string) bool {
	for _, m := range o {
		if m.Key == key {
			return true
		}
	}
	return false
}

// constraintEvaluator is the evaluator of the constraint manifest in the parse path [CEV-002]. A test replaces it.
var constraintEvaluator constraint.Evaluator = constraint.Default

// checkDocument runs the steps of the parse path that can fail [JCD-001]. It reads the bytes into a tree, checks the
// tree against the schema, and checks the tree against the constraint manifest [CEV-005]. It stops at the first step
// that fails, so a document that fails the schema gives no entry with a constraint identifier. The error of a failed step
// is a parse error. The error of a step after the read carries the version property when withVersion states it. Valid
// and parseDocument call it, so both give the same verdict.
func checkDocument(data []byte) (jsontree.Value, error) {
	tree, err := jsontree.Parse(data)
	if err != nil {
		return nil, err
	}
	if err := checkTree(tree); err != nil {
		return nil, withVersion(err, tree)
	}
	return tree, nil
}

// checkTreeEntries runs the schema check and the constraint check on a tree, in that order, and stops at the first
// step that fails. It returns the entries of a complete constraint result, even when the result has failures. The
// parse operation makes those failures an error, and the report forms return them with the document [PRS-031].
//
// A schema fault, an evaluator failure, and a passed limit give no entries and an error. The error for the limit
// constraint-failures is incomplete and carries the first 1000 entries. The caller adds the version property when it
// applies.
func checkTreeEntries(tree jsontree.Value) ([]oscalerr.Failure, error) {
	if err := schemacheck.Check(tree); err != nil {
		return nil, err
	}
	res, err := constraint.Run(constraintEvaluator, constraint.Entries(), tree)
	if errors.Is(err, constraint.ErrWorkLimit) {
		return nil, oscalerr.NewParseLimitError(constraint.WorkLimitName, nil)
	}
	if err != nil {
		return nil, err
	}
	if res.Incomplete {
		return nil, oscalerr.NewParseLimitError(constraint.FailureLimitName, entriesOf(res.Failures))
	}
	return entriesOf(res.Failures), nil
}

// checkTree runs the schema check and the constraint check on a tree, in that order, and stops at the first step that
// fails. A complete constraint result with failures gives a parse error that carries those failures [PRS-015].
func checkTree(tree jsontree.Value) error {
	entries, err := checkTreeEntries(tree)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return oscalerr.NewValidationError(entries)
	}
	return nil
}

// withVersion gives err the version property of [PRS-027], and returns err unchanged when the property does not apply.
// The property applies when err is a parse error that identifies no limit, and tree has a declared version [PRS-025]
// that is not the text of the active release. The tree is the tree that the error comes from, so the input is JSON
// text that the reader accepted. The function copies the error and leaves err as it is.
func withVersion(err error, tree jsontree.Value) error {
	var e *oscalerr.Error
	if !errors.As(err, &e) || !errors.Is(err, oscalerr.ErrParse) || e.Limit != "" {
		return err
	}
	property := schemacheck.VersionProperty(tree)
	if property == nil {
		return err
	}
	withProperty := *e
	withProperty.Version = property
	return &withProperty
}

// entriesOf makes one entry of a parse error for each failure of the constraint check [CEV-005]. The location is the
// Normalized Path, the constraint identifier is the id of the entry, the message names the id, and the departure is
// the departure of the entry [PRS-029].
func entriesOf(failures []constraint.Failure) []oscalerr.Failure {
	entries := make([]oscalerr.Failure, len(failures))
	for i, f := range failures {
		entries[i] = oscalerr.Failure{
			Location:     f.Location.String(),
			Message:      "constraint " + f.ID + " fails",
			ConstraintID: f.ID,
			Departure:    f.Departure,
		}
	}
	return entries
}

// resultEntriesOf makes the entries of a result that is not a parse error, such as an ElementResult or the result of
// CheckRemoteConstraints. It gives the same entries as entriesOf with an empty Departure, because only an entry of a
// parse error carries a departure [ERR-017], [EOP-006], [ROP-013].
func resultEntriesOf(failures []constraint.Failure) []oscalerr.Failure {
	entries := entriesOf(failures)
	for i := range entries {
		entries[i].Departure = ""
	}
	return entries
}

// parseDocument runs the parse path on data [JCD-001]. It calls checkDocument and decodes the tree that passed. The
// decoder does not fail for a tree that passed the check.
func parseDocument(data []byte) (OscalDocument, error) {
	tree, err := checkDocument(data)
	if err != nil {
		return nil, err
	}
	return decodeOscalDocument(tree), nil
}

// reportDocument runs the parse path on data, and returns the document with the entries of a complete constraint
// result [PRS-031]. It shares the reader and the checks with parseDocument, but it does not make a constraint failure
// an error. An error of the read, the schema check, or a limit gives no document and no entries. The error of a check
// after the read carries the version property when withVersion states it.
func reportDocument(data []byte) (OscalDocument, []Failure, error) {
	tree, err := jsontree.Parse(data)
	if err != nil {
		return nil, nil, err
	}
	entries, err := checkTreeEntries(tree)
	if err != nil {
		return nil, nil, withVersion(err, tree)
	}
	if len(entries) == 0 {
		return decodeOscalDocument(tree), nil, nil
	}
	return decodeOscalDocument(tree), entries, nil
}
