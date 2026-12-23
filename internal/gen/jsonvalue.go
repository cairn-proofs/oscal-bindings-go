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

// Package gen reads the naming manifest and the complete OSCAL schema, and writes the Go model types.
package gen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Kind is the JSON type of a Value.
type Kind int

// The JSON types.
const (
	KindNull Kind = iota
	KindBool
	KindNumber
	KindString
	KindArray
	KindObject
)

// Member is one member of a JSON object.
type Member struct {
	Key   string
	Value *Value
}

// Value is a JSON value that keeps the order of the members of each object.
type Value struct {
	Kind    Kind
	Bool    bool
	Text    string // the text of a number, or the value of a string
	Elems   []*Value
	Members []Member
}

// Get returns the member of an object with the given key, or nil.
func (v *Value) Get(key string) *Value {
	if v == nil || v.Kind != KindObject {
		return nil
	}
	for _, m := range v.Members {
		if m.Key == key {
			return m.Value
		}
	}
	return nil
}

// String returns the value of a string, or "" for any other kind.
func (v *Value) String() string {
	if v == nil || v.Kind != KindString {
		return ""
	}
	return v.Text
}

// ParseJSON reads one JSON value, and keeps the order of the members of each object. It rejects a duplicate key.
func ParseJSON(data []byte) (*Value, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("json: data after the top-level value")
	}
	return v, nil
}

func parseValue(dec *json.Decoder) (*Value, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("json: %w", err)
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			obj := &Value{Kind: KindObject}
			seen := map[string]bool{}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, fmt.Errorf("json: %w", err)
				}
				key, _ := keyTok.(string)
				if seen[key] {
					return nil, fmt.Errorf("json: duplicate key %s", strconv.Quote(key))
				}
				seen[key] = true
				val, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				obj.Members = append(obj.Members, Member{Key: key, Value: val})
			}
			if _, err := dec.Token(); err != nil { // the closing brace
				return nil, fmt.Errorf("json: %w", err)
			}
			return obj, nil
		case '[':
			arr := &Value{Kind: KindArray}
			for dec.More() {
				val, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				arr.Elems = append(arr.Elems, val)
			}
			if _, err := dec.Token(); err != nil { // the closing bracket
				return nil, fmt.Errorf("json: %w", err)
			}
			return arr, nil
		}
		return nil, fmt.Errorf("json: unexpected delimiter %q", t)
	case string:
		return &Value{Kind: KindString, Text: t}, nil
	case json.Number:
		return &Value{Kind: KindNumber, Text: t.String()}, nil
	case bool:
		return &Value{Kind: KindBool, Bool: t}, nil
	case nil:
		return &Value{Kind: KindNull}, nil
	}
	return nil, fmt.Errorf("json: unexpected token %v", tok)
}

// ResolvePointer resolves a pointer of the form "#" followed by an RFC 6901 JSON pointer in doc.
func ResolvePointer(doc *Value, pointer string) (*Value, bool) {
	rest, ok := strings.CutPrefix(pointer, "#")
	if !ok {
		return nil, false
	}
	node := doc
	if rest == "" {
		return node, true
	}
	if !strings.HasPrefix(rest, "/") {
		return nil, false
	}
	for token := range strings.SplitSeq(rest[1:], "/") {
		token = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		switch node.Kind {
		case KindObject:
			node = node.Get(token)
			if node == nil {
				return nil, false
			}
		case KindArray:
			i, err := strconv.Atoi(token)
			if err != nil || i < 0 || i >= len(node.Elems) || strconv.Itoa(i) != token {
				return nil, false
			}
			node = node.Elems[i]
		default:
			return nil, false
		}
	}
	return node, true
}

// EscapePointerToken escapes one key for use in a JSON pointer.
func EscapePointerToken(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}
