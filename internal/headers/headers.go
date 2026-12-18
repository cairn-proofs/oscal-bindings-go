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

// Package headers renders, checks and inserts the license header of the owned source files of this repository.
//
// The header is the Public_Header_Text of the license-headers spec: the Apache-2.0 header with an SPDX line, written as
// line comments. Render gives it for one comment style. Check tests that a file starts with it, directly after an
// optional "#!" line, and that an empty line follows it. Fix inserts it into a file that has no header
// marker. Config.Classify decides which files carry it, and Config.Run applies all of this to the files that
// "git ls-files" lists.
//
// The package reads only git output and file contents. It makes no network call.
package headers

import "strings"

// Style is the line-comment style of a file type.
type Style int

const (
	// Slash is the "//" style of Go, TypeScript, JavaScript and Dafny files.
	Slash Style = iota
	// Hash is the "#" style of Python and shell files and of extension-less scripts.
	Hash
)

// marker returns the line-comment marker of the style.
func (s Style) marker() string {
	switch s {
	case Slash:
		return "//"
	case Hash:
		return "#"
	}
	panic("headers: unknown comment style")
}

// String returns the comment marker of the style.
func (s Style) String() string { return s.marker() }

// CopyrightLine is the owner line of the header. No file under a third-party path may contain it.
const CopyrightLine = "Copyright 2026 Always August, LLC"

// headerText is the Public_Header_Text. The empty strings are the empty lines of the header.
var headerText = [...]string{
	CopyrightLine,
	"SPDX-License-Identifier: Apache-2.0",
	"",
	`Licensed under the Apache License, Version 2.0 (the "License");`,
	"you may not use this file except in compliance with the License.",
	"You may obtain a copy of the License at",
	"",
	"    http://www.apache.org/licenses/LICENSE-2.0",
	"",
	"Unless required by applicable law or agreed to in writing, software",
	`distributed under the License is distributed on an "AS IS" BASIS,`,
	"WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.",
	"See the License for the specific language governing permissions and",
	"limitations under the License.",
}

// markerWindow is the number of leading bytes in which HasMarker looks for a header marker.
const markerWindow = 1000

// Render returns the header as line comments of the style. A non-empty line becomes the marker, one space and the line.
// An empty line becomes the marker alone. Every line ends with a line feed.
func Render(style Style) string {
	m := style.marker()
	var b strings.Builder
	for _, line := range headerText {
		b.WriteString(m)
		if line != "" {
			b.WriteByte(' ')
			b.WriteString(line)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// SplitShebang splits a leading "#!" line from content. The shebang keeps its line feed, and gets one when the content
// is only that line without a line feed. It is empty when content does not start with "#!". shebang + rest equals
// content except for the line feed that SplitShebang may add.
func SplitShebang(content string) (shebang, rest string) {
	if !strings.HasPrefix(content, "#!") {
		return "", content
	}
	i := strings.IndexByte(content, '\n')
	if i < 0 {
		return content + "\n", ""
	}
	return content[:i+1], content[i+1:]
}

// HasMarker reports whether the first 1000 bytes of content contain "copyright" or "spdx-license-identifier", matched
// without regard to the case of ASCII letters.
func HasMarker(content string) bool {
	if len(content) > markerWindow {
		content = content[:markerWindow]
	}
	lower := asciiLower(content)
	return strings.Contains(lower, "copyright") || strings.Contains(lower, "spdx-license-identifier")
}

// asciiLower lowercases the ASCII letters of s and leaves every other byte alone, so that a cut inside a multi-byte
// character cannot change the result.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// Check reports whether content starts with the rendered header of the style, directly after an optional "#!" line,
// and whether the header is followed by the end of the file or by an empty line.
func Check(content string, style Style) bool {
	_, rest := SplitShebang(content)
	h := Render(style)
	if !strings.HasPrefix(rest, h) {
		return false
	}
	tail := rest[len(h):]
	return tail == "" || tail[0] == '\n'
}

// Status is the outcome of Fix for one file.
type Status int

const (
	// Unchanged means the file already passes Check, and Fix returned it as it was.
	Unchanged Status = iota
	// Inserted means the file had no header marker, and Fix put the header at its top.
	Inserted
	// Altered means the file has a header marker but fails Check. Fix returned it as it was, so that a person can
	// reconcile it. Fix never writes a second header.
	Altered
)

// Fix inserts the header into content when content has no header marker. It keeps a leading "#!" line first, puts the
// header after it, adds one empty line, and keeps the rest of the content byte for byte. It returns the content as it
// was, with Unchanged or Altered, when Check passes or when the content has a header marker.
func Fix(content string, style Style) (string, Status) {
	if Check(content, style) {
		return content, Unchanged
	}
	if HasMarker(content) {
		return content, Altered
	}
	shebang, rest := SplitShebang(content)
	out := shebang + Render(style)
	if rest != "" {
		out += "\n" + rest
	}
	return out, Inserted
}
