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
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// catalogOfVersion makes the minimal catalog with the given oscal-version.
func catalogOfVersion(version string) string {
	return strings.Replace(minimalCatalog, `"oscal-version": "1.2.3"`, `"oscal-version": "`+version+`"`, 1)
}

// versionOf returns the version property of the error that err holds, and fails the test when err is not an *Error.
func versionOf(t *testing.T, err error) *VersionProperty {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want an *Error", err)
	}
	return e.Version
}

func TestParseErrorOfAnotherMajorVersionHasTheVersionProperty(t *testing.T) { // ERM-002.02
	_, err := ParseString(catalogOfVersion("2.0.0"))
	if !errors.Is(err, ErrParse) {
		t.Fatalf("err = %v, want a parse error", err)
	}
	if got := versionOf(t, err); got == nil || *got != (VersionProperty{Declared: "2.0.0", Release: "1.2.3"}) {
		t.Errorf("Version = %+v, want declared 2.0.0 and release 1.2.3", got)
	}
}

func TestParseErrorOfInputThatIsNotJSONHasNoVersionProperty(t *testing.T) { // ERM-002.03
	_, err := ParseString("not json")
	if !errors.Is(err, ErrParse) {
		t.Fatalf("err = %v, want a parse error", err)
	}
	if got := versionOf(t, err); got != nil {
		t.Errorf("Version = %+v, want nil", got)
	}
}

func TestParseErrorVersionPropertyByDeclaredVersion(t *testing.T) { // PRS-027.02, PRS-027.03, PRS-027.05
	withUnknown := func(doc string) string {
		return strings.Replace(doc, `"catalog": {`, `"catalog": {"unknown": 1, `, 1)
	}
	cases := []struct {
		name  string
		input string
		want  *VersionProperty
	}{
		{"an earlier release that fails the schema", withUnknown(catalogOfVersion("1.2.2")),
			&VersionProperty{Declared: "1.2.2", Release: "1.2.3"}},
		{"the active release that fails the schema", withUnknown(catalogOfVersion("1.2.3")), nil},
		{"a value with no major number that fails the schema", withUnknown(catalogOfVersion("abc")),
			&VersionProperty{Declared: "abc", Release: "1.2.3"}},
		{"no oscal-version", strings.Replace(minimalCatalog, `, "oscal-version": "1.2.3"`, ``, 1), nil},
		{"an oscal-version that is not a string", strings.Replace(minimalCatalog, `"oscal-version": "1.2.3"`,
			`"oscal-version": 2`, 1), nil},
		{"a duplicate key", strings.Replace(catalogOfVersion("2.0.0"), `"title": "T",`, `"title": "T", "title": "U",`, 1), nil},
		{"a declared version in a revision only", strings.Replace(minimalCatalog, `"oscal-version": "1.2.3"}`,
			`"oscal-version": "1.2.3", "revisions": [{"version": "0.9", "oscal-version": "2.0.0", "x": 1}]}`, 1),
			nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseString(c.input)
			if !errors.Is(err, ErrParse) {
				t.Fatalf("err = %v, want a parse error", err)
			}
			got := versionOf(t, err)
			if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
				t.Errorf("Version = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestValidIsFalseForAnotherMajorVersion(t *testing.T) { // PRS-026.05
	if Valid([]byte(catalogOfVersion("2.0.0"))) {
		t.Error("Valid = true, want false")
	}
}

func TestWithVersion(t *testing.T) { // PRS-027.06
	tree, err := jsontree.Parse([]byte(catalogOfVersion("2.0.0")))
	if err != nil {
		t.Fatal(err)
	}
	same, err := jsontree.Parse([]byte(minimalCatalog))
	if err != nil {
		t.Fatal(err)
	}
	noVersion, err := jsontree.Parse([]byte(`{"catalog": {}}`))
	if err != nil {
		t.Fatal(err)
	}
	entries := []oscalerr.Failure{{Location: "$['catalog']", Message: "m"}}
	t.Run("a parse error of a tree with another version", func(t *testing.T) {
		in := oscalerr.NewValidationError(entries)
		got := withVersion(in, tree)
		if v := versionOf(t, got); v == nil || *v != (VersionProperty{Declared: "2.0.0", Release: "1.2.3"}) {
			t.Errorf("Version = %+v, want declared 2.0.0 and release 1.2.3", v)
		}
		if in.Version != nil {
			t.Error("withVersion changed the error that it received")
		}
	})
	t.Run("a document-type mismatch", func(t *testing.T) {
		got := withVersion(oscalerr.NewDocumentTypeMismatch("profile"), tree)
		if versionOf(t, got) == nil || !errors.Is(got, ErrDocumentTypeMismatch) {
			t.Errorf("got %v, want a mismatch with the version property", got)
		}
	})
	t.Run("a wrapped parse error", func(t *testing.T) {
		wrapped := &wrapper{oscalerr.NewValidationError(entries)}
		if got := withVersion(wrapped, tree); versionOf(t, got) == nil {
			t.Error("Version = nil, want the property")
		}
	})
	unchanged := map[string]struct {
		err  error
		tree jsontree.Value
	}{
		"a parse error that identifies a limit": {oscalerr.NewParseLimitError("constraint-work", nil), tree},
		"the active release":                    {oscalerr.NewValidationError(entries), same},
		"no declared version":                   {oscalerr.NewValidationError(entries), noVersion},
		"an error of another category":          {oscalerr.NewResolutionError("m"), tree},
		"an error that is not an *Error":        {errors.New("plain"), tree},
	}
	for name, c := range unchanged {
		t.Run(name, func(t *testing.T) {
			if got := withVersion(c.err, c.tree); got != c.err { //nolint:errorlint // identity, not the error chain
				t.Errorf("withVersion changed the error: %v", got)
			}
		})
	}
}

// wrapper is an error that wraps another error, for the test of errors.As in withVersion.
type wrapper struct{ error }

func (w *wrapper) Unwrap() error { return w.error }

func TestDocumentTypeMismatchHasTheVersionPropertyOfAnotherRelease(t *testing.T) { // ERM-002.02
	parsers := map[string]func([]byte) error{
		"ParseProfile": func(data []byte) error { _, err := ParseProfile(data); return err },
		"UnmarshalJSON": func(data []byte) error {
			var doc ProfileDocument
			return json.Unmarshal(data, &doc)
		},
	}
	for name, parse := range parsers {
		t.Run(name, func(t *testing.T) {
			err := parse([]byte(catalogOfVersion("1.2.0")))
			if !errors.Is(err, ErrDocumentTypeMismatch) {
				t.Fatalf("err = %v, want a document-type mismatch", err)
			}
			if got := versionOf(t, err); got == nil || *got != (VersionProperty{Declared: "1.2.0", Release: "1.2.3"}) {
				t.Errorf("Version = %+v, want declared 1.2.0 and release 1.2.3", got)
			}
			err = parse([]byte(minimalCatalog))
			if !errors.Is(err, ErrDocumentTypeMismatch) {
				t.Fatalf("err = %v, want a document-type mismatch", err)
			}
			if got := versionOf(t, err); got != nil {
				t.Errorf("Version = %+v, want nil for the active release", got)
			}
		})
	}
}

func TestDocumentTypeMismatchOfNoDocumentHasNoVersionProperty(t *testing.T) {
	var nilCatalog *CatalogDocument
	for name, doc := range map[string]OscalDocument{"nil": nil, "a nil pointer": nilCatalog} {
		t.Run(name, func(t *testing.T) {
			err := documentTypeMismatch(doc, "profile")
			if !errors.Is(err, ErrDocumentTypeMismatch) || versionOf(t, err) != nil {
				t.Errorf("err = %v, want a mismatch with no version property", err)
			}
		})
	}
}

// TestParseErrorOfAnotherMajorVersionAtDepthLimitHasNoVersionProperty checks that the JSON depth limit stops the
// parse before the major-version rule can read a tree, so the parse error has the limit and no version property
// [PRS-027.06].
//
//spec:proves PRS-027.06
func TestParseErrorOfAnotherMajorVersionAtDepthLimitHasNoVersionProperty(t *testing.T) {
	nested := strings.Repeat("[", jsontree.MaxDepth+1) + "0" + strings.Repeat("]", jsontree.MaxDepth+1)
	input := strings.Replace(catalogOfVersion("2.0.0"), `}}}`, `},"deep":`+nested+`}}`, 1)
	_, err := ParseString(input)
	var e *Error
	if !errors.As(err, &e) || !errors.Is(err, ErrParse) {
		t.Fatalf("err = %v, want an *Error in the category ErrParse", err)
	}
	if e.Limit != "json-depth" || e.Version != nil || e.Incomplete || len(e.Entries) != 0 {
		t.Errorf("Limit = %q, Version = %+v, Incomplete = %v, Entries = %d, want json-depth, nil, false, 0",
			e.Limit, e.Version, e.Incomplete, len(e.Entries))
	}
}

// TestParseConstraintFailureOfAnotherReleaseHasTheVersionProperty checks that a constraint-manifest failure is a
// parse error too, so it carries the version property when the declared version differs from the active release
// [PRS-027]. The catalog passes the schema and fails the manifest for a control with no statement part.
func TestParseConstraintFailureOfAnotherReleaseHasTheVersionProperty(t *testing.T) {
	input := strings.Replace(catalogOfVersion("1.2.2"), `}}}`,
		`},"controls":[{"id":"ac-1","title":"AC-1"}]}}`, 1)
	_, err := ParseString(input)
	var e *Error
	if !errors.As(err, &e) || !errors.Is(err, ErrParse) {
		t.Fatalf("err = %v, want an *Error in the category ErrParse", err)
	}
	hasConstraint := false
	for _, entry := range e.Entries {
		hasConstraint = hasConstraint || entry.ConstraintID != ""
	}
	if !hasConstraint {
		t.Fatalf("entries = %+v, want a failure of the constraint manifest", e.Entries)
	}
	if e.Version == nil || *e.Version != (VersionProperty{Declared: "1.2.2", Release: "1.2.3"}) {
		t.Errorf("Version = %+v, want declared 1.2.2 and release 1.2.3", e.Version)
	}
}

// TestSpecArtifactVersionIsTheArchiveVersion checks that SpecArtifactVersion holds the text of the file VERSION of the
// pinned spec artifact archive, with no "v" prefix and no archive hash, and that the record has an operation entry
// for the constant that cites VER-009 [VER-009].
//
//spec:proves VER-009.01 VER-009.03 VER-009.04
func TestSpecArtifactVersionIsTheArchiveVersion(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	version, err := fs.ReadFile(archive, "VERSION")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimSuffix(string(version), "\n")
	if SpecArtifactVersion != want {
		t.Errorf("SpecArtifactVersion = %q, want the VERSION of the pinned archive %q", SpecArtifactVersion, want)
	}
	if strings.HasPrefix(SpecArtifactVersion, "v") {
		t.Errorf("SpecArtifactVersion = %q, want no v prefix", SpecArtifactVersion)
	}
	if strings.Contains(SpecArtifactVersion, specpin.SHA256) {
		t.Errorf("SpecArtifactVersion = %q, want no archive hash", SpecArtifactVersion)
	}
	data, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	var rec record
	if err := json.Unmarshal(data, &rec); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, op := range rec.Operations {
		if op.Name != "SpecArtifactVersion" {
			continue
		}
		for _, id := range op.Requirements {
			found = found || id == "VER-009"
		}
	}
	if !found {
		t.Errorf("the record has no operation entry SpecArtifactVersion that cites VER-009")
	}
}
