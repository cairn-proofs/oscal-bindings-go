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
	"os"
	"strings"
	"testing"
)

// recordText has the layout that the binding checker writes, with an escape in another member.
const recordText = `{
  "format": 2,
  "operations": [
    {
      "name": "Parse",
      "requirements": [
        "PRS-001"
      ]
    }
  ],
  "requirements": {
    "PRS-005": "not-implemented",
    "PRS-001": "implemented"
  },
  "badge": "x \u003c 1 \"q\"",
  "corpus": {
    "cases": 1
  }
}
`

// Rewrite replaces only the value of requirements. The other members keep their bytes, and the keys are in id order
// (RST-005.01).
func TestRewriteKeepsTheOtherBytes(t *testing.T) {
	got, err := Rewrite([]byte(recordText), map[string]string{"PRS-005": Implemented, "PRS-001": Implemented, "A-001": NotImplemented})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(recordText, `{
    "PRS-005": "not-implemented",
    "PRS-001": "implemented"
  }`, `{
    "A-001": "not-implemented",
    "PRS-001": "implemented",
    "PRS-005": "implemented"
  }`, 1)
	if string(got) != want {
		t.Errorf("Rewrite =\n%s\nwant\n%s", got, want)
	}
}

// A second rewrite with the same statuses changes nothing (RST-005.02).
func TestRewriteIsIdempotent(t *testing.T) {
	statuses := map[string]string{"PRS-005": Implemented, "PRS-001": Implemented}
	once, err := Rewrite([]byte(recordText), statuses)
	if err != nil {
		t.Fatal(err)
	}
	twice, err := Rewrite(once, statuses)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(once, twice) {
		t.Errorf("a second Rewrite changed the text:\n%s\n%s", once, twice)
	}
}

// An empty status map gives an empty object.
func TestRewriteEmptyStatuses(t *testing.T) {
	got, err := Rewrite([]byte(`{"requirements": {"A-001": "implemented"}, "b": 1}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"requirements": {}, "b": 1}`; string(got) != want {
		t.Errorf("Rewrite = %s, want %s", got, want)
	}
}

// Only the top-level member counts. A member of that name at depth 2 does not.
func TestRewriteIgnoresNestedMembers(t *testing.T) {
	_, err := Rewrite([]byte(`{"a": {"requirements": {}}}`), map[string]string{"A-001": Implemented})
	if err == nil || !strings.Contains(err.Error(), "no top-level member requirements") {
		t.Errorf("error = %v, want one about the missing member", err)
	}
}

func TestRewriteErrors(t *testing.T) {
	for name, text := range map[string]string{
		"no member":        `{"format": 2}`,
		"not an object":    `[1]`,
		"not JSON":         `{`,
		"empty":            ``,
		"truncated member": `{"requirements": {"A": `,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Rewrite([]byte(text), map[string]string{"A-001": Implemented}); err == nil {
				t.Error("Rewrite = nil error, want an error")
			}
		})
	}
}

// The committed record is the output of Rewrite for its own statuses, so the command does not move any other byte.
func TestRewriteOfTheCommittedRecord(t *testing.T) {
	text, err := os.ReadFile("../../openspec/traceability.json")
	if err != nil {
		t.Fatal(err)
	}
	var record struct {
		Requirements map[string]string `json:"requirements"`
	}
	if err := json.Unmarshal(text, &record); err != nil {
		t.Fatal(err)
	}
	got, err := Rewrite(text, record.Requirements)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, text) {
		t.Error("Rewrite of the committed statuses changed the committed record")
	}
}
