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
	"strings"
	"testing"
)

// TestCheckRemoteConstraints tests the scenarios of ROP-009 to ROP-011.
func TestCheckRemoteConstraints(t *testing.T) {
	dir, _ := resolveCorpus(t)
	read := func(t *testing.T, name string) []byte {
		t.Helper()
		return resolveCorpusFile(t, dir, "documents/resolution/"+name)
	}
	parse := func(t *testing.T, name string) OscalDocument {
		t.Helper()
		doc, err := Parse(read(t, name))
		if err != nil {
			t.Fatalf("Parse(%s): %v", name, err)
		}
		return doc
	}
	target := read(t, "ssp-leveraged-remote-key.json")
	unsupportedHashDocument := func(t *testing.T) *SystemSecurityPlanDocument {
		t.Helper()
		doc := parse(t, "ssp-remote-satisfied.json").(*SystemSecurityPlanDocument)
		doc.SystemSecurityPlan.SystemImplementation.LeveragedAuthorizations[0].Links[0].Href =
			"#00000000-0000-4000-8000-0000000000aa"
		doc.SystemSecurityPlan.BackMatter = &BackMatter{Resources: []BackMatterResource{{
			Uuid: "00000000-0000-4000-8000-0000000000aa",
			Rlinks: []BackMatterResourceRlink{{
				Href: "https://example.org/l/ssp.json",
				Hashes: []Hash{{
					Algorithm: HashAlgorithm("SHA-999"),
					Value:     strings.Repeat("0", 64),
				}},
			}},
		}}}
		return doc
	}

	t.Run("ROP-009.01 a nil resolver", func(t *testing.T) {
		doc := parse(t, "ssp-remote-satisfied.json")
		_, err := CheckRemoteConstraints(context.Background(), doc, "p/ssp.json", nil, false)
		resolveNoCategory(t, err)
	})

	t.Run("ROP-009.02 a reference that no document satisfies", func(t *testing.T) {
		doc := parse(t, "ssp-remote-unsatisfied.json")
		resolver := func(context.Context, string) ([]byte, string, error) {
			return target, "https://example.org/l/ssp.json", nil
		}
		failures, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, false)
		if err != nil {
			t.Fatalf("CheckRemoteConstraints: %v", err)
		}
		if len(failures) != 1 {
			t.Fatalf("failures = %v, want one", failures)
		}
		failure := failures[0]
		const location = "$['system-security-plan']['control-implementation']['implemented-requirements'][0]" +
			"['by-components'][0]['links'][0]"
		if failure.ConstraintID != "oscal-by-component-uuid-index" || failure.Location != location {
			t.Errorf("failure = %+v, want the constraint at %s", failure, location)
		}
		// ROP-013.01: no failure of CheckRemoteConstraints carries a departure.
		if failure.Departure != "" {
			t.Errorf("the departure is %q, want the empty string", failure.Departure)
		}
		if !strings.Contains(failure.Message, failure.ConstraintID) {
			t.Errorf("the message %q does not name %q", failure.Message, failure.ConstraintID)
		}
	})

	t.Run("ROP-009.03 a reference that the leveraged plan satisfies", func(t *testing.T) {
		doc := parse(t, "ssp-remote-satisfied.json")
		resolver := func(context.Context, string) ([]byte, string, error) {
			return target, "https://example.org/l/ssp.json", nil
		}
		failures, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, false)
		if err != nil {
			t.Fatalf("CheckRemoteConstraints: %v", err)
		}
		if len(failures) != 0 {
			t.Errorf("failures = %v, want none", failures)
		}
	})

	t.Run("ROP-010.01 a document with a bad uuid", func(t *testing.T) {
		doc := parse(t, "ssp-remote-satisfied.json").(*SystemSecurityPlanDocument)
		doc.SystemSecurityPlan.Uuid = "x"
		called := false
		resolver := func(context.Context, string) ([]byte, string, error) {
			called = true
			return target, "https://example.org/l/ssp.json", nil
		}
		_, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, false)
		var oscalErr *Error
		if !errors.As(err, &oscalErr) || !errors.Is(err, ErrParse) {
			t.Fatalf("error = %v, want a parse error", err)
		}
		if len(oscalErr.Entries) != 1 || oscalErr.Entries[0].Location != "$['system-security-plan']['uuid']" {
			t.Errorf("entries = %v, want one at the uuid", oscalErr.Entries)
		}
		if called {
			t.Error("the resolver was called for a document that does not conform")
		}
		if oscalErr.Version != nil {
			t.Errorf("Version = %+v, want nil for a document of the active release", oscalErr.Version)
		}
	})

	t.Run("ROP-010.01 a document of another release with a bad uuid", func(t *testing.T) {
		doc := parse(t, "ssp-remote-satisfied.json").(*SystemSecurityPlanDocument)
		doc.SystemSecurityPlan.Uuid = "x"
		doc.SystemSecurityPlan.Metadata.OscalVersion = "1.2.2"
		resolver := func(context.Context, string) ([]byte, string, error) {
			return target, "https://example.org/l/ssp.json", nil
		}
		_, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, false)
		var oscalErr *Error
		if !errors.As(err, &oscalErr) || !errors.Is(err, ErrParse) {
			t.Fatalf("error = %v, want a parse error", err)
		}
		if oscalErr.Version == nil || *oscalErr.Version != (VersionProperty{Declared: "1.2.2", Release: "1.2.3"}) {
			t.Errorf("Version = %+v, want declared 1.2.2 and release 1.2.3", oscalErr.Version)
		}
	})

	t.Run("ROP-011.01 a cancelled context in non-strict mode", func(t *testing.T) {
		doc := parse(t, "ssp-remote-satisfied.json")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		called := false
		resolver := func(context.Context, string) ([]byte, string, error) {
			called = true
			return target, "https://example.org/l/ssp.json", nil
		}
		_, err := CheckRemoteConstraints(ctx, doc, "", resolver, false)
		if !errors.Is(err, ErrRead) || !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want a read error that wraps context.Canceled", err)
		}
		if called {
			t.Error("the resolver was called with a cancelled context")
		}
	})

	t.Run("ROP-011.02 work over the limit", func(t *testing.T) {
		doc := parse(t, "ssp-remote-no-link.json")
		replaceEvaluator(t, workLimitEvaluator{})
		resolver := func(context.Context, string) ([]byte, string, error) {
			return target, "https://example.org/l/ssp.json", nil
		}
		_, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, false)
		var oscalErr *Error
		if !errors.As(err, &oscalErr) || !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("error = %v, want a limit-exceeded error", err)
		}
		if oscalErr.Limit != "constraint-work" {
			t.Errorf("limit = %q, want constraint-work", oscalErr.Limit)
		}
		if errors.Is(err, ErrParse) {
			t.Errorf("error = %v, must not be a parse error", err)
		}
	})

	t.Run("ROP-011.03 a context that ends during the resolver call", func(t *testing.T) {
		doc := parse(t, "ssp-remote-satisfied.json")
		ctx, cancel := context.WithCancel(context.Background())
		resolver := func(context.Context, string) ([]byte, string, error) {
			cancel()
			return nil, "", context.Canceled
		}
		_, err := CheckRemoteConstraints(ctx, doc, "", resolver, false)
		if !errors.Is(err, ErrRead) || !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want a read error that wraps context.Canceled", err)
		}
	})

	t.Run("ROP-011 a context that ends during a resolver call that gives data", func(t *testing.T) {
		doc := parse(t, "ssp-remote-unsatisfied.json")
		ctx, cancel := context.WithCancel(context.Background())
		resolver := func(context.Context, string) ([]byte, string, error) {
			cancel()
			return target, "https://example.org/l/ssp.json", nil
		}
		failures, err := CheckRemoteConstraints(ctx, doc, "", resolver, false)
		if !errors.Is(err, ErrRead) || !errors.Is(err, context.Canceled) || len(failures) != 0 {
			t.Errorf("failures = %v, error = %v, want no failure and a read error that wraps context.Canceled",
				failures, err)
		}
	})

	t.Run("ROP-008.02 strict mode reports an unsupported hash algorithm", func(t *testing.T) {
		doc := unsupportedHashDocument(t)
		calls := 0
		resolver := func(context.Context, string) ([]byte, string, error) {
			calls++
			return target, "https://example.org/l/ssp.json", nil
		}
		failures, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, true)
		if !errors.Is(err, ErrIntegrity) {
			t.Fatalf("error = %v, want ErrIntegrity", err)
		}
		if !strings.Contains(err.Error(), "SHA-999") {
			t.Errorf("error = %q, want the algorithm", err)
		}
		if failures != nil {
			t.Errorf("failures = %v, want nil", failures)
		}
		if calls != 1 {
			t.Errorf("resolver calls = %d, want 1", calls)
		}
	})

	t.Run("ROP-008.02 non-strict mode leaves the index incomplete", func(t *testing.T) {
		doc := unsupportedHashDocument(t)
		calls := 0
		resolver := func(context.Context, string) ([]byte, string, error) {
			calls++
			return target, "https://example.org/l/ssp.json", nil
		}
		failures, err := CheckRemoteConstraints(context.Background(), doc, "", resolver, false)
		if err != nil {
			t.Fatalf("CheckRemoteConstraints: %v", err)
		}
		if len(failures) != 0 {
			t.Errorf("failures = %v, want none", failures)
		}
		if calls != 1 {
			t.Errorf("resolver calls = %d, want 1", calls)
		}
	})
}
