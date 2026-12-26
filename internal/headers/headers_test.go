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

package headers

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fixture is the Config of the temporary repositories below. Its prefixes are not those of this repository.
var fixture = Config{
	Excluded:   []string{".kiro/", "gen-tools/"},
	ThirdParty: []string{"third_party/"},
}

// requireGit skips the test when git is not installed.
func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
}

// git runs git in dir and fails the test on error.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// newRepo creates a temporary git repository that holds files, and stages all of them. Files that start with "#!" are
// executable. It makes no commit, so it needs no git identity, and it changes no git configuration.
func newRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	requireGit(t)
	root := t.TempDir()
	git(t, root, "init", "-q")
	writeFiles(t, root, files)
	git(t, root, "add", "-A")
	return root
}

// writeFiles writes files below root. Files that start with "#!" are executable.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		abs := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		mode := os.FileMode(0o644)
		if strings.HasPrefix(content, "#!") {
			mode = 0o755
		}
		if err := os.WriteFile(abs, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
}

// result is the outcome of one Run.
type result struct {
	code           int
	stdout, stderr string
}

// run calls cfg.Run on root and collects its output.
func run(cfg Config, root string, fix bool) result {
	var stdout, stderr bytes.Buffer
	code := cfg.Run(root, fix, &stdout, &stderr)
	return result{code, stdout.String(), stderr.String()}
}

func readFile(t *testing.T, root, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Requirement 1.4.
func TestNonEmptyLineAfterHeaderFails(t *testing.T) {
	cases := []struct {
		name    string
		content string
		style   Style
		want    bool
	}{
		{"slash, text directly after", Render(Slash) + "package a\n", Slash, false},
		{"slash, empty line after", Render(Slash) + "\npackage a\n", Slash, true},
		{"slash, header ends the file", Render(Slash), Slash, true},
		{"hash, text directly after", Render(Hash) + "x = 1\n", Hash, false},
		{"hash with shebang, text directly after", "#!/bin/sh\n" + Render(Hash) + "echo hi\n", Hash, false},
		{"hash with shebang, empty line after", "#!/bin/sh\n" + Render(Hash) + "\necho hi\n", Hash, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Check(tc.content, tc.style); got != tc.want {
				t.Errorf("Check = %v, want %v", got, tc.want)
			}
		})
	}

	root := newRepo(t, map[string]string{"a.go": Render(Slash) + "package a\n"})
	res := run(Default, root, false)
	if res.code != 1 {
		t.Fatalf("Run exit code = %d, want 1", res.code)
	}
	if !strings.Contains(res.stderr, "a.go") {
		t.Errorf("stderr does not name a.go:\n%s", res.stderr)
	}
	if strings.Contains(res.stderr, "missing license header") {
		t.Errorf("stderr reports a missing header for a file that has one:\n%s", res.stderr)
	}
}

// Requirements 1.2 and 1.5.
func TestFailureOutputNamesFilesAndPrintsHeadersInUse(t *testing.T) {
	ok := Render(Slash) + "\npackage ok\n"
	t.Run("both styles", func(t *testing.T) {
		root := newRepo(t, map[string]string{
			"ok.go":      ok,
			"bad.go":     "package bad\n",
			"sub/bad.py": "x = 1\n",
		})
		res := run(Default, root, false)
		if res.code != 1 {
			t.Fatalf("exit code = %d, want 1", res.code)
		}
		for _, want := range []string{"bad.go", "sub/bad.py", Render(Slash), Render(Hash)} {
			if !strings.Contains(res.stderr, want) {
				t.Errorf("stderr lacks %q:\n%s", want, res.stderr)
			}
		}
		if strings.Contains(res.stderr, "ok.go") {
			t.Errorf("stderr names the passing file ok.go:\n%s", res.stderr)
		}
	})
	t.Run("only slash", func(t *testing.T) {
		root := newRepo(t, map[string]string{"bad.ts": "export {};\n", "ok.py": Render(Hash) + "\nx = 1\n"})
		res := run(Default, root, false)
		if res.code != 1 {
			t.Fatalf("exit code = %d, want 1", res.code)
		}
		if !strings.Contains(res.stderr, Render(Slash)) {
			t.Errorf("stderr lacks the slash header:\n%s", res.stderr)
		}
		if strings.Contains(res.stderr, Render(Hash)) {
			t.Errorf("stderr prints the hash header, which no failing file uses:\n%s", res.stderr)
		}
	})
	t.Run("only hash", func(t *testing.T) {
		root := newRepo(t, map[string]string{"run": "#!/bin/sh\necho hi\n"})
		res := run(Default, root, false)
		if res.code != 1 {
			t.Fatalf("exit code = %d, want 1", res.code)
		}
		if !strings.Contains(res.stderr, "run") || !strings.Contains(res.stderr, Render(Hash)) {
			t.Errorf("stderr lacks the file name or the hash header:\n%s", res.stderr)
		}
		if strings.Contains(res.stderr, Render(Slash)) {
			t.Errorf("stderr prints the slash header, which no failing file uses:\n%s", res.stderr)
		}
	})
	t.Run("pass is silent", func(t *testing.T) {
		root := newRepo(t, map[string]string{"ok.go": ok})
		res := run(Default, root, false)
		if res.code != 0 || res.stderr != "" || res.stdout != "" {
			t.Errorf("got %+v, want exit 0 and no output", res)
		}
	})
}

// Requirements 2.1 and 2.2.
func TestClassify(t *testing.T) {
	const shebang = "#!/bin/sh"
	cases := []struct {
		path, firstLine string
		want            Class
	}{
		{"a.ts", "", Class{Owned, Slash}},
		{"a.js", "", Class{Owned, Slash}},
		{"a.mjs", "", Class{Owned, Slash}},
		{"a.cjs", "", Class{Owned, Slash}},
		{"a.go", "", Class{Owned, Slash}},
		{"a.dfy", "", Class{Owned, Slash}},
		{"a.py", "", Class{Owned, Hash}},
		{"a.sh", "", Class{Owned, Hash}},
		{"deep/dir/a.go", "", Class{Owned, Slash}},
		{"bin/run", shebang, Class{Owned, Hash}},
		{"bin/run", "package main", Class{Kind: OutOfScope}},
		{"bin/run", "", Class{Kind: OutOfScope}},
		{"Makefile", "all:", Class{Kind: OutOfScope}},
		{"notes.md", "# title", Class{Kind: OutOfScope}},
		{"data.json", "{}", Class{Kind: OutOfScope}},
		{".kiro/a.go", "", Class{Kind: Excluded}},
		{"gen-tools/x.py", "", Class{Kind: Excluded}},
		{".kiro/hook", shebang, Class{Kind: Excluded}},
		{"third_party/a.go", "", Class{Kind: ThirdParty}},
		{"third_party/lib/a.js", "", Class{Kind: ThirdParty}},
		{"third_party/LICENSE", "", Class{Kind: ThirdParty}},
		// A prefix matches whole path starts only.
		{"src/third_party/a.go", "", Class{Owned, Slash}},
		{"my.kiro/a.go", "", Class{Owned, Slash}},
	}
	for _, tc := range cases {
		t.Run(tc.path+"|"+tc.firstLine, func(t *testing.T) {
			if got := fixture.Classify(tc.path, tc.firstLine); got != tc.want {
				t.Errorf("Classify(%q, %q) = %+v, want %+v", tc.path, tc.firstLine, got, tc.want)
			}
		})
	}

	t.Run("default config excludes the common tool directories", func(t *testing.T) {
		for _, dir := range []string{".claude/", ".kiro/", ".agents/", ".mise/"} {
			if got := Default.Classify(dir+"a.go", ""); got.Kind != Excluded {
				t.Errorf("Classify(%q) = %+v, want Excluded", dir+"a.go", got)
			}
		}
	})
}

// Requirement 2.3.
func TestThirdPartyFileWithCopyrightLineFails(t *testing.T) {
	root := newRepo(t, map[string]string{
		"third_party/bad.js":  "// " + CopyrightLine + "\nexport {};\n",
		"third_party/good.js": "// Copyright 2020 Someone Else\nexport {};\n",
	})
	res := run(fixture, root, false)
	if res.code != 1 {
		t.Fatalf("exit code = %d, want 1", res.code)
	}
	if !strings.Contains(res.stderr, "third_party/bad.js") {
		t.Errorf("stderr does not name third_party/bad.js:\n%s", res.stderr)
	}
	if strings.Contains(res.stderr, "third_party/good.js") {
		t.Errorf("stderr names third_party/good.js, which has no Copyright_Line:\n%s", res.stderr)
	}

	t.Run("without the line it passes", func(t *testing.T) {
		root := newRepo(t, map[string]string{"third_party/good.js": "export {};\n"})
		if res := run(fixture, root, false); res.code != 0 {
			t.Errorf("exit code = %d, want 0\n%s", res.code, res.stderr)
		}
	})
}

// Requirements 3.1 and 3.6.
func TestFixInsertsIntoOwnedFilesOnly(t *testing.T) {
	untouched := map[string]string{
		".kiro/tool.go":         "package tool\n",
		".kiro/hook":            "#!/bin/sh\necho hook\n",
		"gen-tools/x.py":        "x = 1\n",
		"third_party/lib.js":    "export {};\n",
		"third_party/run.sh":    "#!/bin/sh\necho hi\n",
		"third_party/data.go":   "package data\n",
		"README.md":             "# Readme\n",
		"data.json":             "{}\n",
		"bin/notashebang":       "just text\n",
		"third_party/sub/a.py":  "y = 2\n",
		"third_party/empty.dfy": "",
	}
	owned := map[string]string{
		"main.go":      "package main\n",
		"lib/x.ts":     "export const x = 1;\n",
		"lib/y.mjs":    "export {};\n",
		"tools/t.py":   "x = 1\n",
		"tools/s.sh":   "#!/bin/sh\necho hi\n",
		"bin/run":      "#!/bin/sh\necho run\n",
		"lib/empty.go": "",
		"proof/p.dfy":  "method M() {}\n",
		"lib/z.cjs":    "module.exports = 1;\n",
	}
	files := map[string]string{}
	maps.Copy(files, untouched)
	maps.Copy(files, owned)
	root := newRepo(t, files)

	res := run(fixture, root, true)
	if res.code != 0 {
		t.Fatalf("fix exit code = %d, want 0\n%s", res.code, res.stderr)
	}

	for name, orig := range owned {
		style := Slash
		if strings.HasSuffix(name, ".py") || strings.HasSuffix(name, ".sh") || name == "bin/run" {
			style = Hash
		}
		shebang, rest := SplitShebang(orig)
		want := shebang + Render(style)
		if rest != "" {
			want += "\n" + rest
		}
		if got := readFile(t, root, name); got != want {
			t.Errorf("%s after fix:\n%q\nwant:\n%q", name, got, want)
		}
		if !strings.Contains(res.stdout, "inserted "+name+"\n") {
			t.Errorf("stdout does not report %s:\n%s", name, res.stdout)
		}
	}
	for name, orig := range untouched {
		if got := readFile(t, root, name); got != orig {
			t.Errorf("%s changed:\n%q\nwant:\n%q", name, got, orig)
		}
		if strings.Contains(res.stdout, name) {
			t.Errorf("stdout mentions untouched file %s:\n%s", name, res.stdout)
		}
	}
	for _, name := range []string{"tools/s.sh", "bin/run"} {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o755 {
			t.Errorf("%s mode = %v, want 0755", name, info.Mode().Perm())
		}
	}

	t.Run("check passes after fix", func(t *testing.T) {
		if res := run(fixture, root, false); res.code != 0 {
			t.Errorf("check exit code = %d, want 0\n%s", res.code, res.stderr)
		}
	})
	t.Run("second fix changes nothing", func(t *testing.T) {
		before := map[string]string{}
		for name := range files {
			before[name] = readFile(t, root, name)
		}
		res := run(fixture, root, true)
		if res.code != 0 || res.stdout != "" {
			t.Errorf("second fix = %+v, want exit 0 and no output", res)
		}
		for name, content := range before {
			if got := readFile(t, root, name); got != content {
				t.Errorf("%s changed on the second fix", name)
			}
		}
	})
}

// Requirements 3.5 and 3.6 together: fix mode reports what it cannot fix and still leaves those files alone.
func TestFixLeavesUnfixableFilesAlone(t *testing.T) {
	files := map[string]string{
		"altered.go":          "// Copyright 2025 Someone\npackage a\n",
		"third_party/bad.js":  "// " + CopyrightLine + "\nexport {};\n",
		"third_party/free.js": "export {};\n",
	}
	root := newRepo(t, files)
	res := run(fixture, root, true)
	if res.code != 1 {
		t.Fatalf("exit code = %d, want 1", res.code)
	}
	for _, name := range []string{"altered.go", "third_party/bad.js"} {
		if !strings.Contains(res.stderr, name) {
			t.Errorf("stderr does not name %s:\n%s", name, res.stderr)
		}
	}
	for name, orig := range files {
		if got := readFile(t, root, name); got != orig {
			t.Errorf("%s changed: %q", name, got)
		}
	}
}

// Requirement 2.4.
func TestUntrackedAndIgnoredFilesDoNotChangeTheResult(t *testing.T) {
	good := Render(Slash) + "\npackage good\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		code  int
	}{
		{"tracked files pass", map[string]string{"good.go": good, ".gitignore": "ignored.*\nignored-dir/\n"}, 0},
		{"tracked file fails", map[string]string{"good.go": good, "bad.py": "x = 1\n", ".gitignore": "ignored.*\nignored-dir/\n"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t, tc.files)
			before := run(fixture, root, false)
			if before.code != tc.code {
				t.Fatalf("exit code = %d, want %d\n%s", before.code, tc.code, before.stderr)
			}

			extra := map[string]string{
				"untracked.go":             "package untracked\n",
				"untracked.py":             "x = 1\n",
				"third_party/untracked.js": "// " + CopyrightLine + "\n",
				"ignored.go":               "package ignored\n",
				"ignored.sh":               "#!/bin/sh\necho hi\n",
				"ignored-dir/a.ts":         "export {};\n",
			}
			writeFiles(t, root, extra)
			if got := run(fixture, root, false); got != before {
				t.Errorf("result changed with untracked and ignored files:\nbefore %+v\nafter  %+v", before, got)
			}

			fix := run(fixture, root, true)
			for name, orig := range extra {
				if got := readFile(t, root, name); got != orig {
					t.Errorf("fix mode changed the untracked or ignored file %s", name)
				}
				if strings.Contains(fix.stdout, name) {
					t.Errorf("fix mode reports the untracked or ignored file %s:\n%s", name, fix.stdout)
				}
			}
		})
	}
}

// Requirement 8.3.
func TestIgnoreRevsFile(t *testing.T) {
	const (
		sha1 = "0123456789abcdef0123456789abcdef01234567"
		sha2 = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	)
	cases := []struct {
		name    string
		content string
		badLine string // the expected ":<line>" in the output, or "" when the file passes
	}{
		{"comments, empty lines and full SHAs", "# Insert the license headers (#12)\n" + sha1 + "\n\n# another\n" + sha2 + "\n", ""},
		{"empty file", "", ""},
		{"no final line feed", "# comment\n" + sha1, ""},
		{"short SHA", "# c\n" + sha1[:7] + "\n", ":2"},
		{"39-character SHA", sha1[:39] + "\n", ":1"},
		{"41-character SHA", sha1 + "0\n", ":1"},
		{"uppercase SHA", sha1 + "\n" + strings.ToUpper(sha1) + "\n", ":2"},
		{"mixed case SHA", "0123456789abcdef0123456789abcdef0123456F\n", ":1"},
		{"stray word", "\n\nhello\n" + sha1 + "\n", ":3"},
		{"SHA with trailing text", sha1 + " note\n", ":1"},
		{"indented comment", "  # comment\n", ":1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t, map[string]string{
				"ok.go":        Render(Slash) + "\npackage ok\n",
				IgnoreRevsFile: tc.content,
			})
			res := run(fixture, root, false)
			if tc.badLine == "" {
				if res.code != 0 {
					t.Errorf("exit code = %d, want 0\n%s", res.code, res.stderr)
				}
				return
			}
			if res.code != 1 {
				t.Fatalf("exit code = %d, want 1", res.code)
			}
			if !strings.Contains(res.stderr, IgnoreRevsFile+tc.badLine) {
				t.Errorf("stderr does not name %s%s:\n%s", IgnoreRevsFile, tc.badLine, res.stderr)
			}
		})
	}

	t.Run("a missing file passes", func(t *testing.T) {
		root := newRepo(t, map[string]string{"ok.go": Render(Slash) + "\npackage ok\n"})
		if res := run(fixture, root, false); res.code != 0 {
			t.Errorf("exit code = %d, want 0\n%s", res.code, res.stderr)
		}
	})
}

// Requirement 4.3. The test reads the committed generated files, so it also holds the generator to its contract.
func TestGeneratedFilesAreMarkedGenerated(t *testing.T) {
	for _, name := range []string{"models_gen.go", "accessors_gen.go"} {
		t.Run(name, func(t *testing.T) { checkMarkedGenerated(t, name) })
	}
}

func checkMarkedGenerated(t *testing.T, name string) {
	t.Helper()
	const notice = "// Code generated by internal/cmd/gen. DO NOT EDIT."
	rel := "../../oscal/v1/" + name
	src, err := os.ReadFile(rel)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}

	if !ast.IsGenerated(f) {
		t.Error("go/ast.IsGenerated is false for " + name)
	}

	var found bool
	for _, cg := range f.Comments {
		if cg.Pos() >= f.Package {
			break
		}
		for _, c := range cg.List {
			if c.Text == notice {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("%s has no %q line before the package clause", name, notice)
	}

	if f.Doc != nil {
		if doc := f.Doc.Text(); strings.Contains(doc, "Copyright") || strings.Contains(doc, "SPDX") || strings.Contains(doc, "License") {
			t.Errorf("the package doc comment holds the license header:\n%s", doc)
		}
	}
}
