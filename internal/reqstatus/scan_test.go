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
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// testIdentifiers are the identifiers of a small archive for the scan tests.
var testIdentifiers = identifiers{
	order:        []string{"PRS-024", "SRF-021"},
	requirements: map[string]bool{"PRS-024": true, "SRF-021": true},
	scenarios:    map[string]bool{"PRS-024.01": true, "SRF-021.01": true},
}

// scanFixture scans the module in testdata/scan/<name>.
func scanFixture(t *testing.T, name string) ([]Registration, []Problem) {
	t.Helper()
	regs, problems, err := scanTests(filepath.Join("testdata", "scan", name), testIdentifiers)
	if err != nil {
		t.Fatal(err)
	}
	return regs, problems
}

// problemTexts returns "<line>: <text>" for each problem.
func problemTexts(problems []Problem) []string {
	var out []string
	for _, p := range problems {
		out = append(out, p.String())
	}
	return out
}

// directiveLines returns the line numbers of the lines of testdata/scan/<name>/<file> that start with the directive, in
// order. The tests compute the expected lines from the fixture, so they do not depend on how many lines come before the
// package clause, such as a license header. The test fails unless the fixture has want such lines, so a change to a
// fixture cannot shift the expectations silently.
func directiveLines(t *testing.T, name, file string, want int) []int {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "scan", name, file))
	if err != nil {
		t.Fatal(err)
	}
	var lines []int
	for i, text := range strings.Split(string(body), "\n") {
		if strings.HasPrefix(strings.TrimSpace(text), directive) {
			lines = append(lines, i+1)
		}
	}
	if len(lines) != want {
		t.Fatalf("%s/%s has directive lines %v, want %d of them", name, file, lines, want)
	}
	return lines
}

// wantProblem fails the test unless exactly one problem has file, line and a text that holds fragment.
func wantProblem(t *testing.T, problems []Problem, file string, line int, fragment string) {
	t.Helper()
	var n int
	for _, p := range problems {
		if p.File == file && p.Line == line && strings.Contains(p.Text, fragment) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("want one problem at %s:%d with %q, got %d in %q", file, line, fragment, n, problemTexts(problems))
	}
}

// A directive in the doc comment of a test registers each scenario that it names (RST-001.01).
func TestScanRegisteredScenario(t *testing.T) {
	regs, problems := scanFixture(t, "registered")
	if len(problems) != 0 {
		t.Fatalf("problems = %q, want none", problemTexts(problems))
	}
	lines := directiveLines(t, "registered", "x_test.go", 3)
	want := []Registration{
		{Scenario: "SRF-021.01", Test: "TestRecordRepeatsThePin", File: "x_test.go", Line: lines[0]},
		{Scenario: "PRS-024.01", Test: "TestRecordRepeatsThePin", File: "x_test.go", Line: lines[0]},
		{Scenario: "SRF-021.01", Test: "Test_upper", File: "x_test.go", Line: lines[1]},
		{Scenario: "PRS-024.01", Test: "Test", File: "x_test.go", Line: lines[2]},
	}
	if !slices.Equal(regs, want) {
		t.Errorf("registrations = %v, want %v", regs, want)
	}
}

// A directive in the doc comment of a function that is not a test, or outside a doc comment, is a problem (RST-001.02).
func TestScanDirectiveOutsideATest(t *testing.T) {
	regs, problems := scanFixture(t, "outside")
	if len(regs) != 0 {
		t.Errorf("registrations = %v, want none", regs)
	}
	const fragment = "not in the doc comment of a top-level function TestXxx"
	for _, line := range directiveLines(t, "outside", "x_test.go", 5) {
		wantProblem(t, problems, "x_test.go", line, fragment)
	}
	if len(problems) != 5 {
		t.Errorf("problems = %q, want 5", problemTexts(problems))
	}
}

// An identifier that is not a scenario of the archive is a problem (RST-001.03).
func TestScanIdentifierThatIsNotAScenario(t *testing.T) {
	regs, problems := scanFixture(t, "unknown")
	if len(regs) != 0 {
		t.Errorf("registrations = %v, want none", regs)
	}
	line := directiveLines(t, "unknown", "x_test.go", 1)[0]
	wantProblem(t, problems, "x_test.go", line, "PRS-024.99 is not a scenario of the pinned archive")
}

// A registered function that calls Skip, Skipf or SkipNow, also in a subtest, is a problem (RST-001.04).
func TestScanRegisteredTestThatCanSkip(t *testing.T) {
	regs, problems := scanFixture(t, "skips")
	if len(problems) != 3 {
		t.Fatalf("problems = %q, want 3", problemTexts(problems))
	}
	lines := directiveLines(t, "skips", "x_test.go", 4)
	wantProblem(t, problems, "x_test.go", lines[0], "TestSkips calls Skip")
	wantProblem(t, problems, "x_test.go", lines[1], "TestSkipf calls Skipf")
	wantProblem(t, problems, "x_test.go", lines[2], "TestSkipNow calls SkipNow")
	if len(regs) != 1 || regs[0].Test != "TestNoSkip" {
		t.Errorf("registrations = %v, want only TestNoSkip", regs)
	}
}

// A requirement identifier in a directive is a problem (RST-001.05).
func TestScanRequirementIdentifier(t *testing.T) {
	regs, problems := scanFixture(t, "requirement")
	if len(regs) != 0 {
		t.Errorf("registrations = %v, want none", regs)
	}
	line := directiveLines(t, "requirement", "x_test.go", 1)[0]
	wantProblem(t, problems, "x_test.go", line, "PRS-024 is a requirement identifier")
}

// A file with //go:build race is not built when the tag race is off, so its directive is a problem (RST-001.06).
func TestScanFileThatGoTestDoesNotBuild(t *testing.T) {
	regs, problems := scanFixture(t, "buildtag")
	if len(regs) != 0 {
		t.Errorf("registrations = %v, want none", regs)
	}
	line := directiveLines(t, "buildtag", "x_test.go", 1)[0]
	wantProblem(t, problems, "x_test.go", line, "a file that go test ./... does not build")
}

// A directive with no identifier is a problem (RST-001.07).
func TestScanDirectiveWithNoIdentifier(t *testing.T) {
	regs, problems := scanFixture(t, "empty")
	if len(regs) != 0 {
		t.Errorf("registrations = %v, want none", regs)
	}
	line := directiveLines(t, "empty", "x_test.go", 1)[0]
	wantProblem(t, problems, "x_test.go", line, "names no scenario identifier")
}

// A function TestXxx without the single parameter *testing.T is a problem (RST-001.08).
func TestScanFunctionWithoutTestSignature(t *testing.T) {
	regs, problems := scanFixture(t, "signature")
	if len(regs) != 0 {
		t.Errorf("registrations = %v, want none", regs)
	}
	lines := directiveLines(t, "signature", "x_test.go", 3)
	wantProblem(t, problems, "x_test.go", lines[0], "TestBenchmark does not have the single parameter *testing.T")
	wantProblem(t, problems, "x_test.go", lines[1], "TestNoParameter does not have")
	wantProblem(t, problems, "x_test.go", lines[2], "TestTwo does not have")
}

// A line that only looks like a directive is not a directive.
func TestScanIgnoresLinesThatAreNotDirectives(t *testing.T) {
	regs, problems := scanFixture(t, "notest")
	if len(regs) != 0 || len(problems) != 0 {
		t.Errorf("registrations = %v, problems = %q, want none", regs, problemTexts(problems))
	}
}

// Files of an external test package are scanned, and a file that is not built is reported next to them.
func TestScanExternalTestPackage(t *testing.T) {
	regs, problems := scanFixture(t, "mixed")
	if len(regs) != 2 || regs[0].Test != "TestExternal" || regs[1].Test != "TestSecond" || regs[1].File != "z_test.go" {
		t.Errorf("registrations = %v, want TestExternal and TestSecond", regs)
	}
	line := directiveLines(t, "mixed", "y_test.go", 1)[0]
	wantProblem(t, problems, "y_test.go", line, "does not build")
}

// A directory named testdata, a directory with a dot or an underscore prefix, and a nested module are not scanned.
func TestScanSkipsDirectoriesThatGoLeavesOut(t *testing.T) {
	root := t.TempDir()
	body := "package x\n\nimport \"testing\"\n\n//spec:proves SRF-021.01\nfunc helper(t *testing.T) {}\n"
	for _, dir := range []string{"testdata", ".hidden", "_site", "nested", "nested/deeper"} {
		writeFile(t, filepath.Join(root, dir, "x_test.go"), body)
	}
	writeFile(t, filepath.Join(root, "nested", "go.mod"), "module nested\n")
	writeFile(t, filepath.Join(root, "seen", "x_test.go"), body)
	_, problems, err := scanTests(root, testIdentifiers)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || problems[0].File != "seen/x_test.go" {
		t.Errorf("problems = %q, want one problem in seen/x_test.go", problemTexts(problems))
	}
}

// A directory below the root with no Go file is skipped, as the pattern ./... skips it.
func TestScanSkipsDirectoryWithNoGoFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "readme.md"), "# no Go file\n")
	writeFile(t, filepath.Join(root, "seen", "x_test.go"),
		"package x\n\nimport \"testing\"\n\n//spec:proves SRF-021.01\nfunc TestSeen(t *testing.T) {}\n")
	regs, problems, err := scanTests(root, testIdentifiers)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Errorf("problems = %q, want none", problemTexts(problems))
	}
	if len(regs) != 1 || regs[0].Test != "TestSeen" {
		t.Errorf("registrations = %v, want only TestSeen", regs)
	}
}

// A directive in a file that is not a test file, or in a file that the Go tool drops for its name, is a problem
// (RST-001.02, RST-001.06).
func TestScanDirectiveInAFileThatCannotRegister(t *testing.T) {
	root := t.TempDir()
	body := "package x\n\nimport \"testing\"\n\n//spec:proves SRF-021.01\nfunc TestHidden(t *testing.T) {}\n"
	writeFile(t, filepath.Join(root, "x.go"), body)
	writeFile(t, filepath.Join(root, "_x_test.go"), body)
	writeFile(t, filepath.Join(root, ".x_test.go"), body)
	regs, problems, err := scanTests(root, testIdentifiers)
	if err != nil {
		t.Fatal(err)
	}
	if len(regs) != 0 || len(problems) != 3 {
		t.Fatalf("registrations = %v, problems = %q, want 3 problems", regs, problemTexts(problems))
	}
	wantProblem(t, problems, "x.go", 5, "not in a _test.go file")
	wantProblem(t, problems, "_x_test.go", 5, "does not build")
	wantProblem(t, problems, ".x_test.go", 5, "does not build")
}

// A file that is not built and holds no directive does not have to parse.
func TestScanIgnoresAFileThatIsNotBuiltAndHasNoDirective(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "bad_test.go"), "//go:build ignore\n\npackage x\n\nfunc (\n")
	_, problems, err := scanTests(root, testIdentifiers)
	if err != nil || len(problems) != 0 {
		t.Errorf("problems = %q, error = %v, want none", problemTexts(problems), err)
	}
}

// A module root that is a symbolic link is scanned.
func TestScanRootThatIsASymbolicLink(t *testing.T) {
	target := t.TempDir()
	writeFile(t, filepath.Join(target, "x_test.go"),
		"package x\n\nimport \"testing\"\n\n//spec:proves SRF-021.01\nfunc TestSeen(t *testing.T) {}\n")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("the platform cannot make a symbolic link: %v", err)
	}
	regs, problems, err := scanTests(link, testIdentifiers)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 || len(regs) != 1 || regs[0].File != "x_test.go" {
		t.Errorf("registrations = %v, problems = %q, want TestSeen", regs, problemTexts(problems))
	}
}

// A test file that does not parse is an error that names the file.
func TestScanParseError(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "bad_test.go"), "package x\n\nfunc (\n")
	_, _, err := scanTests(root, testIdentifiers)
	if err == nil || !strings.Contains(err.Error(), "bad_test.go") {
		t.Errorf("error = %v, want one that names bad_test.go", err)
	}
}
