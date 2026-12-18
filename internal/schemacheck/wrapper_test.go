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
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// parseError returns the parse error in err, or fails the test.
func parseError(t *testing.T, err error) *oscalerr.Error {
	t.Helper()
	if err == nil {
		t.Fatal("Check returned nil, want a parse error")
	}
	var oe *oscalerr.Error
	if !errors.As(err, &oe) || !errors.Is(err, oscalerr.ErrParse) {
		t.Fatalf("Check returned %T %v, want a parse error", err, err)
	}
	return oe
}

// TestTwoRootKeys tests [SCC-002.01].
func TestTwoRootKeys(t *testing.T) {
	oe := parseError(t, Check(mustTree(t, `{"catalog":{},"profile":{}}`)))
	if len(oe.Entries) != 1 {
		t.Fatalf("got %d entries, want 1: %+v", len(oe.Entries), oe.Entries)
	}
	if got := oe.Entries[0].Location; got != "$" {
		t.Errorf("location = %q, want $", got)
	}
	if got := oe.Entries[0].Message; !strings.Contains(got, "input names more than one OSCAL document type") {
		t.Errorf("message = %q, want it to state that the input names more than one OSCAL document type", got)
	}
}

// TestInputThatNamesNoDocumentType tests [PRS-013.02]: the parse error states the fact and carries no entry.
func TestInputThatNamesNoDocumentType(t *testing.T) {
	cases := map[string]string{
		"an object with an unknown key": `{"not-an-oscal-document":{}}`,
		"an empty object":               `{}`,
		"only the directive member":     `{"$schema":"x"}`,
		"an array":                      `[{"catalog":{}}]`,
		"a string":                      `"catalog"`,
		"a number":                      `1`,
		"null":                          `null`,
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			oe := parseError(t, Check(mustTree(t, text)))
			if len(oe.Entries) != 0 {
				t.Errorf("got %d entries, want none: %+v", len(oe.Entries), oe.Entries)
			}
			if !strings.Contains(oe.Error(), "input names no OSCAL document type") {
				t.Errorf("message = %q, want it to state that the input names no OSCAL document type", oe.Error())
			}
		})
	}
}

// TestUnknownRootKeyNextToAKnownOne checks that a member that is not a root key does not change the choice of the
// wrapper: the wrapper of the known key reports the unknown member as one entry at the root.
func TestUnknownRootKeyNextToAKnownOne(t *testing.T) {
	oe := parseError(t, Check(mustTree(t, `{"catalog":{"uuid":"2f6e5c2a-6b0e-4b8e-9a3e-1c7d0b5f4a10","metadata":`+
		`{"title":"t","last-modified":"2024-01-02T03:04:05Z","version":"1","oscal-version":"1.2.3"}},"x":1}`)))
	if len(oe.Entries) != 1 || oe.Entries[0].Location != "$" {
		t.Fatalf("entries = %+v, want one entry at $", oe.Entries)
	}
}

// TestConcurrentChecks checks that Check is safe for concurrent use. The test is useful with the race detector.
func TestConcurrentChecks(t *testing.T) {
	valid := mustTree(t, catalogWith("", ""))
	invalid := mustTree(t, catalogWith(`,"links":[{"href":"#a","x":1}]`, ""))
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				if err := Check(valid); err != nil {
					t.Error(err)
				}
				if err := Check(invalid); err == nil {
					t.Error("an invalid document passed")
				}
			}
		}()
	}
	wg.Wait()
}
