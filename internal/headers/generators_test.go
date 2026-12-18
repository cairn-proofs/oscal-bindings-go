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
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

// The generators below are shared by the property tests of this package. Each type implements quick.Generator, so a
// property is a plain function over that type.

// propertyConfig is the testing/quick configuration of every property test: 200 cases each.
var propertyConfig = &quick.Config{MaxCount: 200}

// textAlphabet is the alphabet of generated lines and bodies. It has letters, spaces and the characters "#", "/" and
// "*" that start comments, and no "!" so that a body cannot begin with a "#!" line of its own.
const textAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ #/*"

// genStyle draws a comment style.
func genStyle(r *rand.Rand) Style {
	if r.Intn(2) == 0 {
		return Hash
	}
	return Slash
}

// genShebang draws an empty shebang or "#!/bin/sh\n".
func genShebang(r *rand.Rand) string {
	if r.Intn(2) == 0 {
		return ""
	}
	return "#!/bin/sh\n"
}

// genText draws n characters of the text alphabet, with a line feed added at a rate of about one in eight when
// newlines is true.
func genText(r *rand.Rand, n int, newlines bool) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		if newlines && r.Intn(8) == 0 {
			b.WriteByte('\n')
			continue
		}
		b.WriteByte(textAlphabet[r.Intn(len(textAlphabet))])
	}
	return b.String()
}

// genBody draws a body that is empty or ends in a line feed and that has no header marker. size bounds its length.
func genBody(r *rand.Rand, size int) string {
	for {
		body := genText(r, r.Intn(2*size+1), true)
		if body != "" && !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		if !HasMarker(body) {
			return body
		}
	}
}

// fixCase is the input of Property 1 and Property 2: a style, a shebang and a body.
type fixCase struct {
	Style   Style
	Shebang string
	Body    string
}

// Content returns the file content shebang + body.
func (c fixCase) Content() string { return c.Shebang + c.Body }

// Generate implements quick.Generator.
func (fixCase) Generate(r *rand.Rand, size int) reflect.Value {
	return reflect.ValueOf(fixCase{Style: genStyle(r), Shebang: genShebang(r), Body: genBody(r, size)})
}

// mutateHeader applies one random mutation to the lines of header: it replaces one line with generated text, deletes
// one line, inserts one generated line of 1 to 80 characters at any position, or changes, inserts or deletes one
// character inside a line. It may return header itself or a text without a header marker; genMutation rejects those.
func mutateHeader(r *rand.Rand, header string) string {
	lines := strings.SplitAfter(header, "\n")
	lines = lines[:len(lines)-1] // SplitAfter leaves an empty element after the final line feed.
	genLine := func() string { return genText(r, 1+r.Intn(80), false) + "\n" }
	i := r.Intn(len(lines))
	switch r.Intn(6) {
	case 0: // replace one line
		lines[i] = genLine()
	case 1: // delete one line
		lines = append(lines[:i], lines[i+1:]...)
	case 2: // insert one line, at any position including the end
		at := r.Intn(len(lines) + 1)
		lines = append(lines[:at], append([]string{genLine()}, lines[at:]...)...)
	default: // change, insert or delete one character inside the line, not its line feed
		text := lines[i][:len(lines[i])-1]
		ch := string(textAlphabet[r.Intn(len(textAlphabet))])
		switch r.Intn(3) {
		case 0:
			if text != "" {
				at := r.Intn(len(text))
				text = text[:at] + ch + text[at+1:]
			}
		case 1:
			at := r.Intn(len(text) + 1)
			text = text[:at] + ch + text[at:]
		case 2:
			if text != "" {
				at := r.Intn(len(text))
				text = text[:at] + text[at+1:]
			}
		}
		lines[i] = text + "\n"
	}
	return strings.Join(lines, "")
}

// genMutation draws mutations of Render(style) until one is usable: it differs from the header, it keeps a header
// marker, and Check rejects it when only the body follows after an empty line.
func genMutation(r *rand.Rand, style Style) string {
	header := Render(style)
	for {
		m := mutateHeader(r, header)
		if m != header && HasMarker(m) && !Check(m, style) {
			return m
		}
	}
}

// mutationCase is the input of Property 3: a style, a mutation of its rendered header and a body.
type mutationCase struct {
	Style    Style
	Mutation string
	Body     string
}

// Content returns the file content mutation + "\n" + body.
func (c mutationCase) Content() string { return c.Mutation + "\n" + c.Body }

// Generate implements quick.Generator.
func (mutationCase) Generate(r *rand.Rand, size int) reflect.Value {
	style := genStyle(r)
	return reflect.ValueOf(mutationCase{Style: style, Mutation: genMutation(r, style), Body: genBody(r, size)})
}

// TestGeneratorsHoldTheirContracts checks the guarantees that the properties rely on.
func TestGeneratorsHoldTheirContracts(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 500; i++ {
		c := fixCase{Style: genStyle(r), Shebang: genShebang(r), Body: genBody(r, 50)}
		if c.Body != "" && !strings.HasSuffix(c.Body, "\n") {
			t.Fatalf("body %q is neither empty nor ends in a line feed", c.Body)
		}
		if HasMarker(c.Content()) {
			t.Fatalf("content %q has a header marker", c.Content())
		}
		m := mutationCase{Style: c.Style, Mutation: genMutation(r, c.Style), Body: c.Body}
		if m.Mutation == Render(m.Style) || !HasMarker(m.Mutation) || Check(m.Content(), m.Style) {
			t.Fatalf("unusable mutation %q", m.Mutation)
		}
	}
}
