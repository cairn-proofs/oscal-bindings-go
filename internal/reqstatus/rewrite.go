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

package reqstatus

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// Rewrite returns recordText with the value of the top-level member requirements replaced by statuses. It keeps every
// other byte of recordText [RST-005].
//
// The new value is an object with the keys in id order, written as JSON.stringify(record, null, 2) writes a member
// at depth 1, which is how the binding checker writes the record. The error is non-nil when recordText is not a JSON
// object, or when it has no top-level member requirements.
func Rewrite(recordText []byte, statuses map[string]string) ([]byte, error) {
	start, end, err := memberValue(recordText, "requirements")
	if err != nil {
		return nil, err
	}
	var value bytes.Buffer
	if len(statuses) == 0 {
		value.WriteString("{}")
	} else {
		ids := make([]string, 0, len(statuses))
		for id := range statuses {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		value.WriteString("{\n")
		for i, id := range ids {
			key, err := json.Marshal(id)
			if err != nil {
				return nil, err
			}
			status, err := json.Marshal(statuses[id])
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&value, "    %s: %s", key, status)
			if i < len(ids)-1 {
				value.WriteByte(',')
			}
			value.WriteByte('\n')
		}
		value.WriteString("  }")
	}
	out := make([]byte, 0, len(recordText)+value.Len())
	out = append(out, recordText[:start]...)
	out = append(out, value.Bytes()...)
	out = append(out, recordText[end:]...)
	return out, nil
}

// memberValue returns the byte range [start, end) of the value of the top-level member name of the JSON object in text.
// It uses the first member with that name. It returns an error when text is not a JSON object or has no such member.
func memberValue(text []byte, name string) (start, end int, err error) {
	dec := json.NewDecoder(bytes.NewReader(text))
	tok, err := dec.Token()
	if err != nil {
		return 0, 0, fmt.Errorf("reqstatus: read the record: %w", err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return 0, 0, errors.New("reqstatus: the record is not a JSON object")
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return 0, 0, fmt.Errorf("reqstatus: read the record: %w", err)
		}
		key, _ := tok.(string)
		keyEnd := int(dec.InputOffset())
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return 0, 0, fmt.Errorf("reqstatus: read the record: %w", err)
		}
		if key != name {
			continue
		}
		end = int(dec.InputOffset())
		start = end - len(value)
		if start < keyEnd || !bytes.Equal(text[start:end], value) {
			return 0, 0, errors.New("reqstatus: find the value of the member " + name)
		}
		return start, end, nil
	}
	return 0, 0, errors.New("reqstatus: the record has no top-level member " + name)
}
