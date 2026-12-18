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
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
)

// recordPath is the traceability record, relative to the module root.
const recordPath = "openspec/traceability.json"

// directive is the start of a registration line in the doc comment of a test [RST-001].
const directive = "//spec:proves"

// scenarioHeading matches the heading of a scenario in a spec of the archive and captures the scenario identifier.
var scenarioHeading = regexp.MustCompile(`^#### Scenario: ([A-Z]+-[0-9]+\.[0-9]+)(?: |$)`)

// Problem is one violation of [RST-001]: a directive that does not register a scenario in the fixed form.
type Problem struct {
	// File is the path of the _test.go file, relative to the module root, with forward slashes.
	File string
	// Line is the line of the directive in File, counted from 1.
	Line int
	// Text says what is wrong, and names the function or the identifier that the violation is about.
	Text string
}

// String returns the problem as <file>:<line>: <text>.
func (p Problem) String() string {
	return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Text)
}

// Load reads the facts that Derive needs.
//
// The archive is the checked archive of the pinned spec artifact, with the top-level directory of the artifact as its
// root. root is the module root: Load reads the traceability record at openspec/traceability.json below it, and scans
// the test sources below it.
//
// The returned problems are the violations of [RST-001] in the test sources, in the order of file and line. Load
// registers no scenario for a directive that has a problem. The error is non-nil when the archive or the record cannot
// be read, when the record has no member corpus, or when a test file does not parse. In that case the other results are
// not valid.
func Load(archive fs.FS, root string) (Inputs, []Problem, error) {
	var in Inputs
	ids, err := readIndex(archive)
	if err != nil {
		return in, nil, err
	}
	in.Requirements = ids.order
	in.Conditional = ids.conditional
	in.Cases, err = conformance.ReadCases(archive)
	if err != nil {
		return in, nil, err
	}
	if err := readRecord(filepath.Join(root, filepath.FromSlash(recordPath)), &in); err != nil {
		return in, nil, err
	}
	regs, problems, err := scanTests(root, ids)
	if err != nil {
		return in, nil, err
	}
	in.Registrations = regs
	return in, problems, nil
}

// identifiers are the identifiers of the pinned archive that a directive can name.
type identifiers struct {
	// order are the requirement identifiers in the order of the index.
	order []string
	// requirements is the set of order.
	requirements map[string]bool
	// scenarios is the set of the scenarios of the requirements of the index.
	scenarios map[string]bool
	// conditional is the set of the requirements whose index entry has conditional true.
	conditional map[string]bool
}

// readIndex reads the requirement index and the scenario headings of the specs in the archive.
func readIndex(archive fs.FS) (identifiers, error) {
	ids := identifiers{requirements: map[string]bool{}, scenarios: map[string]bool{}, conditional: map[string]bool{}}
	const indexName = "openspec/requirements.json"
	data, err := fs.ReadFile(archive, indexName)
	if err != nil {
		return ids, fmt.Errorf("reqstatus: read %s of the archive: %w", indexName, err)
	}
	var index struct {
		Requirements []struct {
			ID          string `json:"id"`
			Conditional bool   `json:"conditional"`
		} `json:"requirements"`
	}
	if err := json.Unmarshal(data, &index); err != nil {
		return ids, fmt.Errorf("reqstatus: read %s of the archive: %w", indexName, err)
	}
	for _, r := range index.Requirements {
		ids.order = append(ids.order, r.ID)
		ids.requirements[r.ID] = true
		if r.Conditional {
			ids.conditional[r.ID] = true
		}
	}
	specs, err := fs.Glob(archive, "openspec/specs/*/spec.md")
	if err != nil {
		return ids, fmt.Errorf("reqstatus: find the specs of the archive: %w", err)
	}
	for _, name := range specs {
		text, err := fs.ReadFile(archive, name)
		if err != nil {
			return ids, fmt.Errorf("reqstatus: read %s of the archive: %w", name, err)
		}
		for _, line := range strings.Split(string(text), "\n") {
			if m := scenarioHeading.FindStringSubmatch(line); m != nil {
				if req, _, _ := strings.Cut(m[1], "."); ids.requirements[req] {
					ids.scenarios[m[1]] = true
				}
			}
		}
	}
	return ids, nil
}

// readRecord reads the operation entries, the statuses and the member corpus of the record at name into in. The member
// corpus is required, because the corpus evidence depends on it [RST-002].
func readRecord(name string, in *Inputs) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return fmt.Errorf("reqstatus: read the record: %w", err)
	}
	var record struct {
		Operations []struct {
			Name         string   `json:"name"`
			Requirements []string `json:"requirements"`
		} `json:"operations"`
		Requirements map[string]string `json:"requirements"`
		Corpus       *struct {
			Failed   []string `json:"failed"`
			Expected []string `json:"expected"`
		} `json:"corpus"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return fmt.Errorf("reqstatus: read %s: %w", name, err)
	}
	if record.Corpus == nil {
		return fmt.Errorf("reqstatus: %s has no member corpus. The derivation needs it to find the corpus cases that pass", name)
	}
	for _, op := range record.Operations {
		in.Entries = append(in.Entries, Entry{Name: op.Name, Requirements: op.Requirements})
	}
	in.Recorded = record.Requirements
	in.Failed = record.Corpus.Failed
	in.Expected = record.Corpus.Expected
	return nil
}

// scanTests reads the directives of the Go files below root, and returns the registrations and the violations of
// [RST-001].
//
// It walks the directories that the pattern ./... reaches: it skips a directory whose name starts with "." or "_", a
// directory named testdata, and a directory below root that holds a go.mod. For each directory it asks go/build for the
// files of the package of the running Go tool, with no build tag. Only a _test.go file of that package can register a
// scenario. Each directive in another .go file of the directory is a problem.
func scanTests(root string, ids identifiers) ([]Registration, []Problem, error) {
	// WalkDir does not follow a root that is a symbolic link, and would then scan no file.
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, nil, fmt.Errorf("reqstatus: resolve the module root: %w", err)
	}
	var regs []Registration
	var problems []Problem
	err = filepath.WalkDir(root, func(dir string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if dir != root {
			name := d.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				return filepath.SkipDir
			}
		}
		pkg, err := build.Default.ImportDir(dir, 0)
		var noGo *build.NoGoError
		if err != nil && !errors.As(err, &noGo) {
			return fmt.Errorf("reqstatus: find the Go files in %s: %w", dir, err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		// The test files of the package come first, and then each other .go file. go/build does not list a file whose
		// name starts with "." or "_", so the names come from the directory.
		names := slices.Concat(pkg.TestGoFiles, pkg.XTestGoFiles)
		tests := len(names)
		for _, e := range entries {
			if name := e.Name(); !e.IsDir() && strings.HasSuffix(name, ".go") && !slices.Contains(names[:tests], name) {
				names = append(names, name)
			}
		}
		for i, name := range names {
			path := filepath.Join(dir, name)
			var reject string
			if i >= tests {
				reject = "the directive is not in a _test.go file"
				if strings.HasSuffix(name, "_test.go") {
					reject = "the directive is in a file that go test ./... does not build"
				}
				// Such a file matters only when it holds a directive, so another one does not have to parse.
				text, err := os.ReadFile(path)
				if errors.Is(err, fs.ErrNotExist) {
					continue // a symbolic link with no target, such as the lock file of an editor
				}
				if err != nil {
					return err
				}
				if !bytes.Contains(text, []byte(directive)) {
					continue
				}
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			r, p, err := scanFile(path, filepath.ToSlash(rel), reject, ids)
			if err != nil {
				return err
			}
			regs = append(regs, r...)
			problems = append(problems, p...)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	sort.SliceStable(problems, func(i, j int) bool {
		if problems[i].File != problems[j].File {
			return problems[i].File < problems[j].File
		}
		return problems[i].Line < problems[j].Line
	})
	return regs, problems, nil
}

// scanFile reads the directives of one .go file. name is the path to read, and rel is the path to report. reject is set
// for a file that cannot register a scenario, and then each directive is a problem with that text.
func scanFile(name, rel, reject string, ids identifiers) ([]Registration, []Problem, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
	if err != nil {
		return nil, nil, fmt.Errorf("reqstatus: parse %s: %w", rel, err)
	}
	docs := map[*ast.CommentGroup]*ast.FuncDecl{}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Doc != nil {
			docs[fn.Doc] = fn
		}
	}
	var regs []Registration
	var problems []Problem
	for _, group := range file.Comments {
		for _, c := range group.List {
			rest, ok := directiveArguments(c.Text)
			if !ok {
				continue
			}
			line := fset.Position(c.Slash).Line
			problem := func(format string, args ...any) {
				problems = append(problems, Problem{File: rel, Line: line, Text: fmt.Sprintf(format, args...)})
			}
			if reject != "" {
				problem("%s", reject)
				continue
			}
			fn := docs[group]
			if fn == nil || !isTestName(fn) {
				problem("the directive is not in the doc comment of a top-level function TestXxx")
				continue
			}
			if !hasTestSignature(fn) {
				problem("the function %s does not have the single parameter *testing.T", fn.Name.Name)
				continue
			}
			if call := skipCall(fn); call != "" {
				problem("the function %s calls %s, so it can pass with no proof", fn.Name.Name, call)
				continue
			}
			scenarios := strings.Fields(rest)
			if len(scenarios) == 0 {
				problem("the directive names no scenario identifier")
				continue
			}
			valid := true
			for _, id := range scenarios {
				switch {
				case ids.scenarios[id]:
				case ids.requirements[id]:
					problem("%s is a requirement identifier, and the directive needs a scenario identifier", id)
					valid = false
				default:
					problem("%s is not a scenario of the pinned archive", id)
					valid = false
				}
			}
			if !valid {
				continue
			}
			for _, id := range scenarios {
				regs = append(regs, Registration{Scenario: id, Test: fn.Name.Name, File: rel, Line: line})
			}
		}
	}
	return regs, problems, nil
}

// directiveArguments returns the text after the directive in the comment line text. ok is false when the line is not a
// directive: text must be a line comment that starts with the directive, followed by a space, a tab or the end.
func directiveArguments(text string) (rest string, ok bool) {
	rest, found := strings.CutPrefix(text, directive)
	if !found || (rest != "" && rest[0] != ' ' && rest[0] != '\t') {
		return "", false
	}
	return rest, true
}

// isTestName reports whether fn is a function that `go test` runs as a test by its name: no receiver, and the name Test
// or Test followed by a character that is not a lowercase letter.
func isTestName(fn *ast.FuncDecl) bool {
	if fn.Recv != nil {
		return false
	}
	after, found := strings.CutPrefix(fn.Name.Name, "Test")
	if !found {
		return false
	}
	if after == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(after)
	return !unicode.IsLower(r)
}

// hasTestSignature reports whether fn has no type parameters, no result and the single parameter *testing.T, where
// testing is a selector of a package name.
func hasTestSignature(fn *ast.FuncDecl) bool {
	t := fn.Type
	if t.TypeParams != nil || t.Results != nil || t.Params == nil || len(t.Params.List) != 1 {
		return false
	}
	p := t.Params.List[0]
	if len(p.Names) > 1 {
		return false
	}
	star, ok := p.Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "T" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "testing"
}

// skipCall returns the name of the first Skip, Skipf or SkipNow method call in the body of fn, including calls in
// function literals such as subtests. It returns "" when there is none. The check is syntactic: a call in another
// function is not found.
func skipCall(fn *ast.FuncDecl) string {
	if fn.Body == nil {
		return ""
	}
	var found string
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if found != "" {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			switch sel.Sel.Name {
			case "Skip", "Skipf", "SkipNow":
				found = sel.Sel.Name
			}
		}
		return found == ""
	})
	return found
}
