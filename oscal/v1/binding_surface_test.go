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
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// The tests of this file check the rules of the capability binding-surface that no corpus case and no operation
// entry shows: the identifiers of binding-local requirements ([SRF-010]), the operations that a binding declares
// binding-local ([SRF-002], [SRF-005]) and the text of the badge ([SRF-017]). Each rule has a function that the test
// runs on the scenarios of the rule and on the files of this module.

const localLedgerPath = "../../openspec/spec-ids.yaml"

// pinnedArchive opens the pinned spec archive.
func pinnedArchive(t *testing.T) fs.FS {
	t.Helper()
	src, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := src.Open()
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

var (
	ledgerPrefixLine = regexp.MustCompile(`^  ([A-Z][A-Z0-9]*):\s*$`)
)

// ledgerPrefixes returns the prefixes in the member prefixes of an identifier ledger. The ledger lists one prefix at
// the indent of two spaces, and the member ends at the next line with no indent.
func ledgerPrefixes(ledger []byte) map[string]bool {
	prefixes := map[string]bool{}
	in := false
	for line := range strings.SplitSeq(string(ledger), "\n") {
		switch {
		case strings.HasPrefix(line, "prefixes:"):
			in = true
		case in && line != "" && line[0] != ' ' && line[0] != '#':
			in = false
		case in:
			if m := ledgerPrefixLine.FindStringSubmatch(line); m != nil {
				prefixes[m[1]] = true
			}
		}
	}
	return prefixes
}

// checkPrefixes returns an error that names each identifier of a binding-local requirement whose prefix the identifier
// ledger of the contract store holds [SRF-010].
func checkPrefixes(ids []string, store map[string]bool) error {
	var lines []string
	for _, id := range ids {
		prefix, _, _ := strings.Cut(id, "-")
		if store[prefix] {
			lines = append(lines, fmt.Sprintf("%s: the prefix %s is in the identifier ledger of the contract store", id, prefix))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(lines, "\n"))
}

// localRequirementIDs returns the identifier of each requirement that the main specs of this module define.
func localRequirementIDs(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("../../openspec/specs/*/spec.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no main spec found: %v", err)
	}
	var ids []string
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`(?m)^### Requirement: ([A-Z][A-Z0-9]*-[0-9]+) `).FindAllStringSubmatch(string(data), -1) {
			ids = append(ids, m[1])
		}
	}
	sort.Strings(ids)
	return ids
}

// storePrefixes returns the prefixes of the identifier ledger in the pinned archive.
func storePrefixes(t *testing.T, archive fs.FS) map[string]bool {
	t.Helper()
	data, err := fs.ReadFile(archive, "openspec/spec-ids.yaml")
	if err != nil {
		t.Fatal(err)
	}
	prefixes := ledgerPrefixes(data)
	if len(prefixes) == 0 {
		t.Fatal("the identifier ledger of the pinned archive has no prefix")
	}
	return prefixes
}

// A binding-local requirement with a prefix of the contract store fails, and one with the prefix of the binding passes
// [SRF-010]. The test also applies the rule to this module: the ledger and the requirements of its main specs.
//
//spec:proves SRF-010.01 SRF-010.02
func TestBindingLocalRequirementsDoNotUseAContractStorePrefix(t *testing.T) {
	store := map[string]bool{"PRS": true, "SRF": true}
	if err := checkPrefixes([]string{"PRS-101"}, store); err == nil || !strings.Contains(err.Error(), "PRS-101") {
		t.Errorf("checkPrefixes(PRS-101) = %v, want an error that names PRS-101", err)
	}
	if err := checkPrefixes([]string{"PYB-001"}, store); err != nil {
		t.Errorf("checkPrefixes(PYB-001) = %v, want nil", err)
	}

	archive := pinnedArchive(t)
	store = storePrefixes(t, archive)
	ledger, err := os.ReadFile(localLedgerPath)
	if err != nil {
		t.Fatal(err)
	}
	local := ledgerPrefixes(ledger)
	if len(local) == 0 {
		t.Fatal("the identifier ledger of this module has no prefix")
	}
	var prefixes []string
	for p := range local {
		prefixes = append(prefixes, p+"-0")
	}
	sort.Strings(prefixes)
	if err := checkPrefixes(prefixes, store); err != nil {
		t.Errorf("the identifier ledger of this module uses a prefix of the contract store:\n%v", err)
	}
	if err := checkPrefixes(localRequirementIDs(t), store); err != nil {
		t.Errorf("a requirement of this module uses a prefix of the contract store:\n%v", err)
	}
}

// operationEntry is an entry of the member operations of the record, with the members that the rules below read.
type operationEntry struct {
	Name         string   `json:"name"`
	Requirements []string `json:"requirements"`
	BindingLocal string   `json:"binding-local"`
}

// recordFile is the part of the traceability record that the rules of this file read.
type recordFile struct {
	Operations   []operationEntry  `json:"operations"`
	Requirements map[string]string `json:"requirements"`
	Corpus       *struct {
		Cases    int      `json:"cases"`
		Failed   []string `json:"failed"`
		Expected []string `json:"expected"`
	} `json:"corpus"`
	Badge string `json:"badge"`
}

func readRecordFile(t *testing.T) recordFile {
	t.Helper()
	data, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	var rec recordFile
	if err := json.Unmarshal(data, &rec); err != nil {
		t.Fatal(err)
	}
	return rec
}

// checkBindingLocalDefinitions returns an error for each binding-local operation whose requirement is not one of the
// defined requirements of the binding, or has a prefix of the contract store [SRF-002].
func checkBindingLocalDefinitions(ops []operationEntry, defined []string, store map[string]bool) error {
	known := map[string]bool{}
	for _, id := range defined {
		known[id] = true
	}
	var lines []string
	for _, op := range ops {
		if op.BindingLocal == "" {
			continue
		}
		if !known[op.BindingLocal] {
			lines = append(lines, fmt.Sprintf("%s: %s is not a requirement of the main specs of this module", op.Name, op.BindingLocal))
		}
		if err := checkPrefixes([]string{op.BindingLocal}, store); err != nil {
			lines = append(lines, fmt.Sprintf("%s: %v", op.Name, err))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(lines, "\n"))
}

// A binding-local operation has a binding-local requirement that defines it [SRF-002], and the option Compact, the
// binding-local operation of this module, gives no alternative behavior for the contract operation Serialize: the
// output has the canonical form of the default output, and the errors of the two calls are the same [SER-004].
//
//spec:proves SRF-002.03
func TestBindingLocalOperationsAddNoContractBehavior(t *testing.T) {
	rec := readRecordFile(t)
	defined := localRequirementIDs(t)
	store := storePrefixes(t, pinnedArchive(t))
	if err := checkBindingLocalDefinitions(rec.Operations, defined, store); err != nil {
		t.Errorf("a binding-local operation has no binding-local requirement:\n%v", err)
	}
	bad := []operationEntry{{Name: "Fast", BindingLocal: "PRS-101"}, {Name: "Slow", BindingLocal: "XXX-001"}}
	err := checkBindingLocalDefinitions(bad, defined, store)
	if err == nil || !strings.Contains(err.Error(), "Fast") || !strings.Contains(err.Error(), "Slow") {
		t.Errorf("checkBindingLocalDefinitions = %v, want an error for each of Fast and Slow", err)
	}

	doc := parsedMinimalCatalog(t)
	pretty, err := Serialize(doc)
	if err != nil {
		t.Fatal(err)
	}
	compact, err := Serialize(doc, Compact())
	if err != nil {
		t.Fatal(err)
	}
	cp, err := canonical.JSON(pretty)
	if err != nil {
		t.Fatal(err)
	}
	cc, err := canonical.JSON(compact)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(cp, cc) {
		t.Error("Compact changes the canonical form of the output of Serialize")
	}
	_, defaultErr := Serialize(nil)
	_, compactErr := Serialize(nil, Compact())
	if defaultErr == nil || compactErr == nil || defaultErr.Error() != compactErr.Error() {
		t.Errorf("errors for a nil document: default %v, compact %v, want the same error", defaultErr, compactErr)
	}
}

// deprecatedNames returns the exported identifiers of the package in dir whose doc comment has a paragraph that
// starts with "Deprecated:".
func deprecatedNames(dir string) (map[string]bool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	mark := func(name string, doc *ast.CommentGroup) {
		if doc == nil {
			return
		}
		for para := range strings.SplitSeq(doc.Text(), "\n\n") {
			if strings.HasPrefix(para, "Deprecated:") {
				names[name] = true
			}
		}
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					mark(d.Name.Name, d.Doc)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if ts, ok := spec.(*ast.TypeSpec); ok {
						doc := ts.Doc
						if doc == nil {
							doc = d.Doc
						}
						mark(ts.Name.Name, doc)
					}
				}
			}
		}
	}
	return names, nil
}

// checkPromoted returns an error for each binding-local operation that a requirement of the contract defines, when the
// operation neither cites a contract requirement in its entry nor has a deprecation [SRF-005]. A contract requirement
// defines an operation when its text holds the name of the operation as a word. contractText is the text of the
// requirements of the contract.
func checkPromoted(ops []operationEntry, contractText string, deprecated map[string]bool) error {
	var lines []string
	for _, op := range ops {
		if op.BindingLocal == "" {
			continue
		}
		if !regexp.MustCompile(`\b` + regexp.QuoteMeta(op.Name) + `\b`).MatchString(contractText) {
			continue
		}
		if len(op.Requirements) == 0 && !deprecated[op.Name] {
			lines = append(lines, fmt.Sprintf("%s: the contract defines it, and the entry cites no contract requirement and the operation is not deprecated", op.Name))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(lines, "\n"))
}

// A binding-local operation that the pinned contract defines cites the contract requirement or is deprecated
// [SRF-005]. The test runs the rule on the scenarios, and on the binding-local operations of this module and the
// requirements of the pinned archive.
//
//spec:proves SRF-005.01 SRF-005.02
func TestPromotedOperationConformsOrIsDeprecated(t *testing.T) {
	const contract = "Each binding SHALL offer `Pretty` and `Plain`."
	conforming := []operationEntry{{Name: "Pretty", BindingLocal: "OPS-001", Requirements: []string{"SER-005"}}}
	if err := checkPromoted(conforming, contract, nil); err != nil {
		t.Errorf("checkPromoted for a conforming operation = %v, want nil", err)
	}
	stale := []operationEntry{{Name: "Plain", BindingLocal: "OPS-002"}}
	if err := checkPromoted(stale, contract, nil); err == nil || !strings.Contains(err.Error(), "Plain") {
		t.Errorf("checkPromoted for an operation that does not conform = %v, want an error that names Plain", err)
	}
	if err := checkPromoted(stale, contract, map[string]bool{"Plain": true}); err != nil {
		t.Errorf("checkPromoted for a deprecated operation = %v, want nil", err)
	}
	if err := checkPromoted(stale, "No operation of this name.", nil); err != nil {
		t.Errorf("checkPromoted for an operation that the contract does not define = %v, want nil", err)
	}

	archive := pinnedArchive(t)
	files, err := fs.Glob(archive, "openspec/specs/*/spec.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no spec in the pinned archive: %v", err)
	}
	var text strings.Builder
	for _, name := range files {
		data, err := fs.ReadFile(archive, name)
		if err != nil {
			t.Fatal(err)
		}
		text.Write(data)
	}
	deprecated, err := deprecatedNames(".")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkPromoted(readRecordFile(t).Operations, text.String(), deprecated); err != nil {
		t.Errorf("a binding-local operation is defined by the contract:\n%v", err)
	}
}

// badgeText returns the text of badge for a record [SRF-017]. Each share rounds down to a whole percent.
func badgeText(version string, statuses map[string]string, corpus *struct {
	Cases    int      `json:"cases"`
	Failed   []string `json:"failed"`
	Expected []string `json:"expected"`
}) string {
	implemented, counted := 0, 0
	for _, s := range statuses {
		if s == "not-offered" {
			continue
		}
		counted++
		if s == "implemented" {
			implemented++
		}
	}
	share := 0
	if counted > 0 {
		share = implemented * 100 / counted
	}
	text := fmt.Sprintf("%s | %d%% implemented", version, share)
	if corpus == nil {
		return text
	}
	pass := 100
	if denominator := corpus.Cases - len(corpus.Expected); denominator > 0 {
		pass = (denominator - len(corpus.Failed)) * 100 / denominator
	}
	text += fmt.Sprintf(" | %d%% pass", pass)
	if n := len(corpus.Expected); n > 0 {
		text += fmt.Sprintf(" (%d expected failures)", n)
	}
	return text
}

// statusesOf returns a map of identifiers with the status, for n requirements of each status in order.
func statusesOf(implemented, notOffered, notImplemented int) map[string]string {
	m := map[string]string{}
	add := func(n int, status string) {
		for range n {
			m[fmt.Sprintf("REQ-%03d", len(m))] = status
		}
	}
	add(implemented, "implemented")
	add(notOffered, "not-offered")
	add(notImplemented, "not-implemented")
	return m
}

func ids(prefix string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%s%d", prefix, i)
	}
	return out
}

type corpusMember = struct {
	Cases    int      `json:"cases"`
	Failed   []string `json:"failed"`
	Expected []string `json:"expected"`
}

// The badge text follows the scenarios of SRF-017, and the badge of the record of this module is the badge that the
// rule gives for its statuses and its corpus result.
//
//spec:proves SRF-017.01 SRF-017.02 SRF-017.03 SRF-017.04 SRF-017.05 SRF-017.06 SRF-017.07
func TestBadgeText(t *testing.T) {
	const v = "0.8.0+oscal.1.2.3"
	tests := []struct {
		name     string
		statuses map[string]string
		corpus   *corpusMember
		want     string
	}{
		{"both shares", statusesOf(90, 0, 10), &corpusMember{Cases: 200, Failed: ids("f", 2)}, v + " | 90% implemented | 99% pass"},
		{"no corpus result", statusesOf(90, 0, 10), nil, v + " | 90% implemented"},
		{"expected failures", statusesOf(100, 0, 0), &corpusMember{Cases: 200, Expected: ids("e", 4)}, v + " | 100% implemented | 100% pass (4 expected failures)"},
		{"rounding down", statusesOf(99, 0, 1), nil, v + " | 99% implemented"},
		{"no status", map[string]string{}, nil, v + " | 0% implemented"},
		{"not-offered leaves the share", statusesOf(95, 3, 2), nil, v + " | 97% implemented"},
		{"no optional feature offered", statusesOf(97, 3, 0), nil, v + " | 100% implemented"},
		{"every case expected", statusesOf(1, 0, 0), &corpusMember{Cases: 2, Expected: ids("e", 2)}, v + " | 100% implemented | 100% pass (2 expected failures)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := badgeText(v, tt.statuses, tt.corpus); got != tt.want {
				t.Errorf("badgeText = %q, want %q", got, tt.want)
			}
		})
	}

	version, err := fs.ReadFile(pinnedArchive(t), "VERSION")
	if err != nil {
		t.Fatal(err)
	}
	rec := readRecordFile(t)
	if want := badgeText(strings.TrimSpace(string(version)), rec.Requirements, rec.Corpus); rec.Badge != want {
		t.Errorf("badge of the record = %q, want %q", rec.Badge, want)
	}
}
