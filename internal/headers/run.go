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
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// IgnoreRevsFile is the blame-ignore file at the repository root. Run checks its lines when the file exists.
const IgnoreRevsFile = ".git-blame-ignore-revs"

// CommonExcludedPaths are the prefixes that every covered repository excludes, because tools outside the repository
// write the files under them.
var CommonExcludedPaths = []string{".claude/", ".kiro/", ".agents/", ".mise/"}

// slashExt and hashExt map the extensions of owned source files to their comment style.
var (
	slashExt = map[string]bool{".ts": true, ".js": true, ".mjs": true, ".cjs": true, ".go": true, ".dfy": true}
	hashExt  = map[string]bool{".py": true, ".sh": true}
)

// Kind is the class that Classify gives a path.
type Kind int

const (
	// OutOfScope paths have a file type that carries no header.
	OutOfScope Kind = iota
	// Excluded paths lie under an excluded prefix, and are ignored.
	Excluded
	// ThirdParty paths lie under a third-party prefix. They must not contain CopyrightLine.
	ThirdParty
	// Owned paths are owned source files. They must carry the header in Class.Style.
	Owned
)

// Class is the result of Classify. Style is set only when Kind is Owned.
type Class struct {
	Kind  Kind
	Style Style
}

// Config holds the path prefixes that a repository sets apart. Prefixes are slash-separated and relative to the
// repository root, as "git ls-files" prints paths.
type Config struct {
	// Excluded lists the prefixes whose files are ignored.
	Excluded []string
	// ThirdParty lists the prefixes of content that Always August does not own.
	ThirdParty []string
}

// Default is the Config of this repository: the common excluded paths, and no third-party path.
var Default = Config{Excluded: CommonExcludedPaths}

// Classify decides how the file at path is treated. firstLine is the first line of the file, or any prefix of it, and
// is read only for a path with no extension. The rules apply in this order: a third-party prefix, an excluded prefix,
// an extension that names a comment style, a "#!" first line on an extension-less path, and otherwise OutOfScope.
func (c Config) Classify(p, firstLine string) Class {
	if hasAnyPrefix(p, c.ThirdParty) {
		return Class{Kind: ThirdParty}
	}
	if hasAnyPrefix(p, c.Excluded) {
		return Class{Kind: Excluded}
	}
	switch ext := path.Ext(p); {
	case slashExt[ext]:
		return Class{Kind: Owned, Style: Slash}
	case hashExt[ext]:
		return Class{Kind: Owned, Style: Hash}
	case ext == "" && strings.HasPrefix(firstLine, "#!"):
		return Class{Kind: Owned, Style: Hash}
	}
	return Class{Kind: OutOfScope}
}

// hasAnyPrefix reports whether p starts with one of the prefixes.
func hasAnyPrefix(p string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

// revLine matches a line of the ignore-revs file that is a full lowercase SHA.
var revLine = regexp.MustCompile(`^[0-9a-f]{40}$`)

// problem is one failure of a run: a path, or a path and line, and the reason.
type problem struct {
	where, reason string
	// style is set for an owned file whose header is wrong, so that the output can print the expected header.
	style    Style
	hasStyle bool
}

// Run checks the tracked files of the repository at root, or in fix mode inserts the missing headers. It lists the files
// with "git ls-files -z", so that untracked and ignored files never count. It returns 0 on success and 1 otherwise.
//
// In check mode, it fails for each owned file that does not start with the header, for each third-party file that
// contains CopyrightLine, for each bad line of the ignore-revs file, and for each file it cannot read. In fix mode, it
// writes the header into each owned file that has no header marker, and prints "inserted <path>" to stdout. It never
// writes any other file. It still fails for the problems that it cannot fix, among them each owned file that has a
// marker but a different header. On failure it prints each problem to stderr and then the header of each comment style
// that a failing owned file uses.
func (c Config) Run(root string, fix bool, stdout, stderr io.Writer) int {
	paths, err := trackedFiles(root)
	if err != nil {
		fmt.Fprintf(stderr, "headers: %v\n", err)
		return 1
	}
	var problems []problem
	for _, p := range paths {
		problems = append(problems, c.checkFile(root, p, fix, stdout)...)
	}
	problems = append(problems, checkIgnoreRevs(root)...)
	if len(problems) == 0 {
		return 0
	}
	report(stderr, problems)
	return 1
}

// Run is Default.Run.
func Run(root string, fix bool, stdout, stderr io.Writer) int {
	return Default.Run(root, fix, stdout, stderr)
}

// checkFile applies the check, or the fix, to one tracked path and returns its problems.
func (c Config) checkFile(root, p string, fix bool, stdout io.Writer) []problem {
	abs := filepath.Join(root, filepath.FromSlash(p))
	class := c.Classify(p, "")
	if class.Kind == OutOfScope && path.Ext(p) == "" {
		first, skip, err := readFirstLine(abs)
		if err != nil {
			return []problem{{where: p, reason: fmt.Sprintf("cannot read: %v", err)}}
		}
		if skip {
			return nil
		}
		class = c.Classify(p, first)
	}
	if class.Kind != Owned && class.Kind != ThirdParty {
		return nil
	}
	data, skip, err := readRegular(abs)
	if err != nil {
		return []problem{{where: p, reason: fmt.Sprintf("cannot read: %v", err)}}
	}
	if skip {
		return nil
	}
	if class.Kind == ThirdParty {
		if bytes.Contains(data, []byte(CopyrightLine)) {
			return []problem{{where: p, reason: "third-party file contains \"" + CopyrightLine + "\""}}
		}
		return nil
	}
	content := string(data)
	if !fix {
		if Check(content, class.Style) {
			return nil
		}
		return []problem{wrongHeader(p, content, class.Style)}
	}
	out, status := Fix(content, class.Style)
	switch status {
	case Inserted:
		info, err := os.Stat(abs)
		if err == nil {
			err = os.WriteFile(abs, []byte(out), info.Mode().Perm())
		}
		if err != nil {
			return []problem{{where: p, reason: fmt.Sprintf("cannot write: %v", err)}}
		}
		fmt.Fprintf(stdout, "inserted %s\n", p)
	case Altered:
		return []problem{wrongHeader(p, content, class.Style)}
	case Unchanged:
	}
	return nil
}

// wrongHeader builds the problem of an owned file that fails Check.
func wrongHeader(p, content string, style Style) problem {
	reason := "missing license header"
	switch {
	case hasHeaderWithoutBlankLine(content, style):
		reason = "the line after the license header must be empty"
	case HasMarker(content):
		reason = "license header differs from the expected header, or is not at the top of the file"
	}
	return problem{where: p, reason: reason, style: style, hasStyle: true}
}

// hasHeaderWithoutBlankLine reports whether content starts with the header followed by a non-empty line.
func hasHeaderWithoutBlankLine(content string, style Style) bool {
	_, rest := SplitShebang(content)
	return strings.HasPrefix(rest, Render(style)) && !Check(content, style)
}

// report prints each problem, then the expected header of each style that a failing owned file uses.
func report(w io.Writer, problems []problem) {
	var used [2]bool
	for _, pr := range problems {
		fmt.Fprintf(w, "%s: %s\n", pr.where, pr.reason)
		if pr.hasStyle {
			used[pr.style] = true
		}
	}
	for _, style := range []Style{Slash, Hash} {
		if used[style] {
			fmt.Fprintf(w, "\nExpected header for %s comments, followed by an empty line:\n\n%s", style, Render(style))
		}
	}
}

// checkIgnoreRevs checks each line of the ignore-revs file: it must be empty, a "#" comment, or a 40-character
// lowercase hexadecimal SHA. A missing file has no problem.
func checkIgnoreRevs(root string) []problem {
	data, err := os.ReadFile(filepath.Join(root, IgnoreRevsFile))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return []problem{{where: IgnoreRevsFile, reason: fmt.Sprintf("cannot read: %v", err)}}
	}
	var problems []problem
	for i, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") || revLine.MatchString(line) {
			continue
		}
		problems = append(problems, problem{
			where:  fmt.Sprintf("%s:%d", IgnoreRevsFile, i+1),
			reason: fmt.Sprintf("line %q is not empty, a # comment or a 40-character lowercase hexadecimal SHA", line),
		})
	}
	return problems
}

// trackedFiles lists the files that git tracks below root, as slash-separated paths relative to root.
func trackedFiles(root string) ([]string, error) {
	cmd := exec.Command("git", "-C", root, "ls-files", "-z")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var paths []string
	for p := range bytes.SplitSeq(out, []byte{0}) {
		if len(p) > 0 {
			paths = append(paths, string(p))
		}
	}
	return paths, nil
}

// RepoRoot returns the top-level directory of the git checkout that contains dir.
func RepoRoot(dir string) (string, error) {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse --show-toplevel: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}

// readRegular reads the file at abs. skip is true for anything but a regular file, such as a symbolic link or a
// submodule directory, which carry no header of their own.
func readRegular(abs string) (data []byte, skip bool, err error) {
	info, err := os.Lstat(abs)
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() {
		return nil, true, nil
	}
	data, err = os.ReadFile(abs)
	return data, false, err
}

// firstLineWindow is the number of leading bytes that readFirstLine reads.
const firstLineWindow = 512

// readFirstLine returns the first line of the file at abs, cut at firstLineWindow bytes. skip is true for anything but
// a regular file.
func readFirstLine(abs string) (line string, skip bool, err error) {
	info, err := os.Lstat(abs)
	if err != nil {
		return "", false, err
	}
	if !info.Mode().IsRegular() {
		return "", true, nil
	}
	f, err := os.Open(abs)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	buf := make([]byte, firstLineWindow)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", false, err
	}
	line = string(buf[:n])
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	return line, false, nil
}
