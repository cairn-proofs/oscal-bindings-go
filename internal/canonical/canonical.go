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

// Package canonical gives the canonical form of a JSON value. It has no reference to oscal/v1.
package canonical

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// datetimeKeys are the object keys whose string values are datetimes. See "Datetimes" in docs/canonical-json.md.
var datetimeKeys = map[string]bool{
	"collected":     true,
	"date":          true,
	"deadline":      true,
	"end":           true,
	"expires":       true,
	"last-modified": true,
	"published":     true,
	"start":         true,
}

// dateTimePattern is the lexical form of xs:dateTime. The timezone is optional, because OSCAL has a datetime type with
// no timezone.
var dateTimePattern = regexp.MustCompile(`^(-?\d{4,}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d+))?(Z|[+-]\d{2}:\d{2})?$`)

// JSON returns the canonical form of the JSON document in data, as docs/canonical-json.md of the spec artifact
// defines it: the datetime values are normalized, and the result is written as JCS (RFC 8785). It returns an error when
// data is not valid JSON, is not valid UTF-8, or has an object with a duplicate key.
func JSON(data []byte) ([]byte, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("canonical form: input is not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	value, err := readValue(dec, "")
	if err != nil {
		return nil, fmt.Errorf("canonical form: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("canonical form: data after the JSON value")
	}
	var out bytes.Buffer
	if err := writeValue(&out, value); err != nil {
		return nil, fmt.Errorf("canonical form: %w", err)
	}
	return out.Bytes(), nil
}

// Tree returns the canonical form of a JSON tree, with the same datetime normalization and JCS rules as JSON.
func Tree(root jsontree.Value) ([]byte, error) {
	value, err := fromTree(root, "")
	if err != nil {
		return nil, fmt.Errorf("canonical form: %w", err)
	}
	var out bytes.Buffer
	if err := writeValue(&out, value); err != nil {
		return nil, fmt.Errorf("canonical form: %w", err)
	}
	return out.Bytes(), nil
}

// fromTree converts a jsontree value to the value model of the writer. key is the member name of the value.
func fromTree(v jsontree.Value, key string) (any, error) {
	switch v := v.(type) {
	case nil, jsontree.Null:
		return nil, nil
	case jsontree.Bool:
		return bool(v), nil
	case jsontree.Number:
		return json.Number(string(v)), nil
	case jsontree.String:
		s := string(v)
		if !utf8.ValidString(s) {
			return nil, errors.New("a string is not valid UTF-8")
		}
		if datetimeKeys[key] {
			s = NormalizeDateTime(s)
		}
		return s, nil
	case jsontree.Array:
		items := make([]any, len(v))
		for i, item := range v {
			value, err := fromTree(item, "")
			if err != nil {
				return nil, err
			}
			items[i] = value
		}
		return items, nil
	case jsontree.Object:
		obj := &object{values: map[string]any{}}
		for _, member := range v {
			if _, duplicate := obj.values[member.Key]; duplicate {
				return nil, fmt.Errorf("duplicate object key %q", member.Key)
			}
			value, err := fromTree(member.Value, member.Key)
			if err != nil {
				return nil, err
			}
			obj.values[member.Key] = value
			obj.keys = append(obj.keys, member.Key)
		}
		sortKeys(obj.keys)
		return obj, nil
	default:
		return nil, fmt.Errorf("unexpected value of type %T", v)
	}
}

// NormalizeDateTime returns the canonical form of an xs:dateTime value. A string that does not match the lexical form is
// returned as it is.
func NormalizeDateTime(s string) string {
	m := dateTimePattern.FindStringSubmatch(s)
	if m == nil {
		return s
	}
	var b strings.Builder
	b.WriteString(m[1])
	if fraction := strings.TrimRight(m[2], "0"); fraction != "" {
		b.WriteByte('.')
		b.WriteString(fraction)
	}
	switch zone := m[3]; zone {
	case "+00:00", "-00:00":
		b.WriteByte('Z')
	default:
		b.WriteString(zone)
	}
	return b.String()
}

// object is a JSON object with its members in sorted order.
type object struct {
	keys   []string
	values map[string]any
}

// readValue reads one JSON value. key is the object key of the value, or the empty string. A string under a datetime
// key is normalized.
func readValue(dec *json.Decoder, key string) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok := tok.(type) {
	case json.Delim:
		switch tok {
		case '{':
			obj := &object{values: map[string]any{}}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k := keyTok.(string)
				if _, dup := obj.values[k]; dup {
					return nil, fmt.Errorf("duplicate object key %q", k)
				}
				v, err := readValue(dec, k)
				if err != nil {
					return nil, err
				}
				obj.values[k] = v
				obj.keys = append(obj.keys, k)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			sortKeys(obj.keys)
			return obj, nil
		case '[':
			items := []any{}
			for dec.More() {
				v, err := readValue(dec, "")
				if err != nil {
					return nil, err
				}
				items = append(items, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return items, nil
		}
		return nil, fmt.Errorf("unexpected delimiter %q", tok)
	case string:
		if datetimeKeys[key] {
			return NormalizeDateTime(tok), nil
		}
		return tok, nil
	default:
		// json.Number, bool and nil
		return tok, nil
	}
}

// sortKeys sorts keys by the UTF-16 code units of the keys, as JCS requires.
func sortKeys(keys []string) {
	units := make(map[string][]uint16, len(keys))
	for _, k := range keys {
		units[k] = utf16.Encode([]rune(k))
	}
	slices.SortFunc(keys, func(a, b string) int { return slices.Compare(units[a], units[b]) })
}

func writeValue(out *bytes.Buffer, v any) error {
	switch v := v.(type) {
	case nil:
		out.WriteString("null")
	case bool:
		out.WriteString(strconv.FormatBool(v))
	case string:
		writeString(out, v)
	case json.Number:
		f, err := strconv.ParseFloat(v.String(), 64)
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return fmt.Errorf("number %s is not an IEEE 754 double", v)
		}
		out.WriteString(formatNumber(f))
	case []any:
		out.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				out.WriteByte(',')
			}
			if err := writeValue(out, item); err != nil {
				return err
			}
		}
		out.WriteByte(']')
	case *object:
		out.WriteByte('{')
		for i, k := range v.keys {
			if i > 0 {
				out.WriteByte(',')
			}
			writeString(out, k)
			out.WriteByte(':')
			if err := writeValue(out, v.values[k]); err != nil {
				return err
			}
		}
		out.WriteByte('}')
	default:
		return fmt.Errorf("unexpected value of type %T", v)
	}
	return nil
}

// writeString writes s with the JCS escape rules: the short escapes of RFC 8259 for the quotation mark, the backslash
// and five control characters, a \u escape in lower case for each other control character, and the character itself for
// everything else.
func writeString(out *bytes.Buffer, s string) {
	out.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			out.WriteString(`\"`)
		case '\\':
			out.WriteString(`\\`)
		case '\b':
			out.WriteString(`\b`)
		case '\f':
			out.WriteString(`\f`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(out, `\u%04x`, r)
			} else {
				out.WriteRune(r)
			}
		}
	}
	out.WriteByte('"')
}

// formatNumber writes f as the ECMAScript conversion of a number to a string.
func formatNumber(f float64) string {
	if f == 0 {
		return "0"
	}
	format := byte('f')
	if abs := math.Abs(f); abs < 1e-6 || abs >= 1e21 {
		format = 'e'
	}
	b := strconv.AppendFloat(nil, f, format, -1, 64)
	if format == 'e' {
		// ECMAScript writes e-9, where Go writes e-09.
		if n := len(b); n >= 4 && b[n-4] == 'e' && b[n-3] == '-' && b[n-2] == '0' {
			b[n-2] = b[n-1]
			b = b[:n-1]
		}
	}
	return string(b)
}
