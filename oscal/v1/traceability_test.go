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
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

const recordPath = "../../openspec/traceability.json"

type record struct {
	Operations []struct {
		Name         string   `json:"name"`
		Requirements []string `json:"requirements"`
		BindingLocal string   `json:"binding-local"`
	} `json:"operations"`
	Requirements map[string]string `json:"requirements"`
}

// exportedOperations lists the exported identifiers of the package in dir, and of the package yaml in the directory
// yaml of dir, that need a record entry. The name of an identifier of the package yaml has the prefix "yaml.", because
// the record holds each name once, and the package yaml has the names Parse and Serialize too. The list leaves out the
// manifest types and the enum constants that models_gen.go declares ([SRF-001] scenario SRF-001.03).
func exportedOperations(dir string) ([]string, error) {
	names, err := exportedNames(dir, "oscal")
	if err != nil {
		return nil, err
	}
	yamlNames, err := exportedNames(filepath.Join(dir, "yaml"), "yaml")
	if err != nil {
		return nil, err
	}
	for _, name := range yamlNames {
		names = append(names, "yaml."+name)
	}
	sort.Strings(names)
	return names, nil
}

// exportedNames lists the exported identifiers of the package pkg in dir, without the identifiers of the test files.
func exportedNames(dir, pkg string) ([]string, error) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := map[string]*ast.File{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, err
		}
		if file.Name.Name == pkg {
			files[path] = file
		}
	}
	generated := map[string]bool{} // the exported types of models_gen.go
	var names []string
	for path, file := range files {
		if filepath.Base(path) != "models_gen.go" {
			continue
		}
		for _, decl := range file.Decls {
			if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.TYPE {
				for _, spec := range gd.Specs {
					generated[spec.(*ast.TypeSpec).Name.Name] = true
				}
			}
		}
	}
	for path, file := range files {
		isGenerated := filepath.Base(path) == "models_gen.go"
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					names = append(names, d.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() && (!isGenerated || !generated[s.Name.Name]) {
							names = append(names, s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if !n.IsExported() {
								continue
							}
							if id, ok := s.Type.(*ast.Ident); ok && isGenerated && generated[id.Name] {
								continue // a constant of an enum type
							}
							names = append(names, n.Name)
						}
					}
				}
			}
		}
	}
	sort.Strings(names)
	return names, nil
}

// compareRecord checks that the entries of the record and the operations are the same names, and that each name occurs
// in one entry only ([SRF-003]).
func compareRecord(operations []string, rec record) error {
	var problems []string
	entries := map[string]int{}
	for _, op := range rec.Operations {
		entries[op.Name]++
	}
	for name, n := range entries {
		if n > 1 {
			problems = append(problems, fmt.Sprintf("the name %s is in %d entries", name, n))
		}
	}
	have := map[string]bool{}
	for _, op := range operations {
		have[op] = true
		if entries[op] == 0 {
			problems = append(problems, fmt.Sprintf("the exported identifier %s has no entry in the record", op))
		}
	}
	for name := range entries {
		if !have[name] {
			problems = append(problems, fmt.Sprintf("the entry %s is not an exported identifier", name))
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return nil
}

// checkStatuses checks that each requirement that an entry cites has the status implemented in the record [SRF-016].
// CI does not run the binding checker, so this test is the check that a pull request meets.
func checkStatuses(rec record) error {
	var problems []string
	for _, op := range rec.Operations {
		for _, id := range op.Requirements {
			status, ok := rec.Requirements[id]
			switch {
			case !ok:
				problems = append(problems, fmt.Sprintf("entry %s: the requirement %s has no status", op.Name, id))
			case status != "implemented":
				problems = append(problems, fmt.Sprintf("entry %s: the requirement %s has the status %s, not implemented", op.Name, id, status))
			}
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return nil
}

// TestTraceabilityRecord checks the committed record against the JSON Schema and the index of the pinned archive, and
// against the exported identifiers of the package. The generated types and their accessors have no entry, and the
// requirement identifiers of the entries resolve in the index.
//
//spec:proves SRF-001.03
func TestTraceabilityRecord(t *testing.T) {
	data, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		t.Fatal(err)
	}
	if _, ok := top["report"]; ok {
		t.Fatal("the record has a member report, but the schema check removes properties.report.pattern")
	}
	src, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := src.Open()
	if err != nil {
		t.Fatal(err)
	}
	readArchive := func(name string) []byte {
		t.Helper()
		b, err := fs.ReadFile(archive, name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	// 1. The record conforms to the JSON Schema of the archive ([SRF-007]).
	schema := compileRecordSchema(t, readArchive("openspec/traceability.schema.json"))
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(instance); err != nil {
		t.Errorf("the record does not conform to traceability.schema.json: %v", err)
	}

	// 2. Each contract identifier is in the requirement index of the archive ([SRF-004]).
	var index struct {
		Requirements []struct {
			ID string `json:"id"`
		} `json:"requirements"`
	}
	if err := json.Unmarshal(readArchive("openspec/requirements.json"), &index); err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, r := range index.Requirements {
		known[r.ID] = true
	}
	var rec record
	if err := json.Unmarshal(data, &rec); err != nil {
		t.Fatal(err)
	}
	for _, op := range rec.Operations {
		for _, id := range op.Requirements {
			if !known[id] {
				t.Errorf("entry %s: %s is not in the requirement index of the pinned artifact", op.Name, id)
			}
		}
	}

	// 3. Each requirement that an entry cites has the status implemented ([SRF-016]).
	if err := checkStatuses(rec); err != nil {
		t.Errorf("an entry cites a requirement that is not implemented:\n%v", err)
	}

	// 4. The record has one entry for each exported identifier ([SRF-003]).
	operations, err := exportedOperations(".")
	if err != nil {
		t.Fatal(err)
	}
	if err := compareRecord(operations, rec); err != nil {
		t.Errorf("the record and the exported identifiers differ:\n%v", err)
	}
}

// A public operation with no entry in the record is reported, and so is an entry with no operation.
//
//spec:proves SRF-003.04
func TestCompareRecordReportsAnIdentifierWithoutAnEntry(t *testing.T) {
	var rec record
	rec.Operations = append(rec.Operations, struct {
		Name         string   `json:"name"`
		Requirements []string `json:"requirements"`
		BindingLocal string   `json:"binding-local"`
	}{Name: "OSCALRelease", Requirements: []string{"VER-002"}})

	if err := compareRecord([]string{"OSCALRelease"}, rec); err != nil {
		t.Errorf("compareRecord = %v, want nil", err)
	}
	err := compareRecord([]string{"NewFunction", "OSCALRelease"}, rec)
	if err == nil || !strings.Contains(err.Error(), "NewFunction has no entry") {
		t.Errorf("compareRecord = %v, want an error for NewFunction", err)
	}
	err = compareRecord(nil, rec)
	if err == nil || !strings.Contains(err.Error(), "OSCALRelease is not an exported identifier") {
		t.Errorf("compareRecord = %v, want an error for the entry without an identifier", err)
	}
}

func TestCheckStatusesReportsACitedRequirementThatIsNotImplemented(t *testing.T) {
	var rec record
	rec.Operations = append(rec.Operations, struct {
		Name         string   `json:"name"`
		Requirements []string `json:"requirements"`
		BindingLocal string   `json:"binding-local"`
	}{Name: "Parse", Requirements: []string{"PRS-001"}})

	rec.Requirements = map[string]string{"PRS-001": "implemented"}
	if err := checkStatuses(rec); err != nil {
		t.Errorf("checkStatuses = %v, want nil", err)
	}
	rec.Requirements = map[string]string{"PRS-001": "not-implemented"}
	err := checkStatuses(rec)
	if err == nil || !strings.Contains(err.Error(), "entry Parse") || !strings.Contains(err.Error(), "PRS-001") {
		t.Errorf("checkStatuses = %v, want an error that names the entry Parse and PRS-001", err)
	}
	rec.Requirements = map[string]string{}
	err = checkStatuses(rec)
	if err == nil || !strings.Contains(err.Error(), "PRS-001 has no status") {
		t.Errorf("checkStatuses = %v, want an error for the missing status of PRS-001", err)
	}
}

// recordSchema compiles the JSON Schema of the traceability record in the pinned archive.
func recordSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	src, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := src.Open()
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(archive, "openspec/traceability.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	return compileRecordSchema(t, data)
}

// compileRecordSchema compiles the JSON Schema of the traceability record. It removes properties.report.pattern
// because Go regexp has no lookahead. The record must have no member report, which TestTraceabilityRecord checks.
func compileRecordSchema(t *testing.T, data []byte) *jsonschema.Schema {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if properties, ok := doc["properties"].(map[string]any); ok {
		if report, ok := properties["report"].(map[string]any); ok {
			delete(report, "pattern")
		}
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("traceability.schema.json", doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile("traceability.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

// The JSON Schema of the pinned archive rejects a record with no pin, and a record whose pin.archive is a file path.
// It accepts a record whose pin.archive is an https URL.
//
//spec:proves SRF-015.01 SRF-015.03 SRF-015.04
func TestRecordSchemaChecksThePin(t *testing.T) {
	schema := recordSchema(t)
	data, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	check := func(edit func(rec map[string]any)) error {
		t.Helper()
		var rec map[string]any
		if err := json.Unmarshal(data, &rec); err != nil {
			t.Fatal(err)
		}
		edit(rec)
		text, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}
		instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(text))
		if err != nil {
			t.Fatal(err)
		}
		return schema.Validate(instance)
	}
	const releaseURL = "https://github.com/cairn-proofs/oscal-bindings-specs/releases/download/v0.11.0%2Boscal.1.2.3/" +
		"oscal-bindings-specs-0.11.0%2Boscal.1.2.3.tar.gz"
	if err := check(func(rec map[string]any) { rec["pin"].(map[string]any)["archive"] = releaseURL }); err != nil {
		t.Errorf("a record with an https URL in pin.archive does not conform: %v", err)
	}
	if err := check(func(rec map[string]any) { delete(rec, "pin") }); err == nil {
		t.Error("a record with no pin conforms to the JSON Schema")
	}
	if err := check(func(rec map[string]any) { rec["pin"].(map[string]any)["archive"] = "vendor/specs.tar.gz" }); err == nil {
		t.Error("a record with a file path in pin.archive conforms to the JSON Schema")
	}
}
