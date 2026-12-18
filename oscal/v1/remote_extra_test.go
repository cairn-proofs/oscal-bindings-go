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
	"context"
	"errors"
	"testing"
)

// TestCheckRemoteConstraintsErrorPaths covers the argument, base URI, strict and target error paths of
// CheckRemoteConstraints that the scenarios of ROP-009 to ROP-011 do not name [CNS-028, CNS-030].
func TestCheckRemoteConstraintsErrorPaths(t *testing.T) {
	dir, _ := resolveCorpus(t)
	doc, err := Parse(resolveCorpusFile(t, dir, "documents/resolution/ssp-remote-unsatisfied.json"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	target := resolveCorpusFile(t, dir, "documents/resolution/ssp-leveraged-remote-key.json")
	const uri = "https://example.org/l/ssp.json"

	t.Run("a nil document", func(t *testing.T) {
		resolver := func(context.Context, string) ([]byte, string, error) { return target, uri, nil }
		_, err := CheckRemoteConstraints(context.Background(), nil, "", resolver, false)
		resolveNoCategory(t, err)
	})

	t.Run("the base URI check comes before the resolver", func(t *testing.T) {
		called := false
		resolver := func(context.Context, string) ([]byte, string, error) {
			called = true
			return target, uri, nil
		}
		_, err := CheckRemoteConstraints(context.Background(), doc, "p/ssp.json", resolver, false)
		if !errors.Is(err, ErrReference) || called {
			t.Fatalf("error = %v, called = %v, want a reference error and no call", err, called)
		}
	})

	t.Run("a link that is not found, non-strict", func(t *testing.T) {
		resolver := func(context.Context, string) ([]byte, string, error) { return nil, "", ErrNotFound }
		failures, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, false)
		if err != nil || len(failures) != 0 {
			t.Fatalf("failures = %v, error = %v, want neither", failures, err)
		}
	})

	t.Run("a link that is not found, strict", func(t *testing.T) {
		resolver := func(context.Context, string) ([]byte, string, error) { return nil, "", ErrNotFound }
		failures, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, true)
		if !errors.Is(err, ErrNotFound) || len(failures) != 0 {
			t.Fatalf("failures = %v, error = %v, want ErrNotFound and no failure", failures, err)
		}
	})

	t.Run("a target that is not JSON, strict", func(t *testing.T) {
		resolver := func(context.Context, string) ([]byte, string, error) { return []byte("not json"), uri, nil }
		failures, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, true)
		if !errors.Is(err, ErrParse) || len(failures) != 0 {
			t.Fatalf("failures = %v, error = %v, want a parse error and no failure", failures, err)
		}
	})

	t.Run("a target that is not JSON, non-strict", func(t *testing.T) {
		resolver := func(context.Context, string) ([]byte, string, error) { return []byte("not json"), uri, nil }
		failures, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, false)
		if err != nil || len(failures) != 0 {
			t.Fatalf("failures = %v, error = %v, want neither (the index is incomplete)", failures, err)
		}
	})
}
