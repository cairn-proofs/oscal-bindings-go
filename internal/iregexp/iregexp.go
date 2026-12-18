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

// Package iregexp maps an I-Regexp of RFC 9485 to a regular expression of the Go regexp package.
//
// Compile is a checking implementation in the sense of RFC 9485: it reads the whole syntax of section 5 of the RFC and
// gives an error for a text that does not conform. It then writes a pattern that matches the full string, and it gives
// an error for a conforming text that the regexp package rejects. The rules of the mapping are in docs/regex.md. The
// requirements are in openspec/specs/iregexp-mapping/spec.md.
package iregexp

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Error is the error for a text that is not an I-Regexp, or that the regexp package cannot compile [IRX-005].
type Error struct {
	// Offset is the byte offset of the first fault in the text. It is -1 when the regexp package found the fault, because
	// that package gives no offset.
	Offset int
	// Msg says what is wrong.
	Msg string
	// Err is the error of the regexp package, or nil when the syntax check found the fault.
	Err error
}

func (e *Error) Error() string {
	if e.Offset < 0 {
		return "i-regexp: " + e.Msg
	}
	return fmt.Sprintf("i-regexp: offset %d: %s", e.Offset, e.Msg)
}

// Unwrap returns the error of the regexp package, or nil.
func (e *Error) Unwrap() error { return e.Err }

// Compile maps the I-Regexp to a Go regular expression that matches only a full string [IRX-001]. It gives an *Error for
// a text that does not conform to RFC 9485, and for a conforming text that the regexp package rejects [IRX-005].
func Compile(pattern string) (*regexp.Regexp, error) {
	p := &parser{s: pattern}
	p.out.WriteString(`\A(?:`)
	if err := p.regexp(0); err != nil {
		return nil, err
	}
	p.out.WriteString(`)\z`)
	re, err := regexp.Compile(p.out.String())
	if err != nil {
		return nil, &Error{Offset: -1, Msg: "the Go regexp package rejects the pattern: " + err.Error(), Err: err}
	}
	return re, nil
}

type parser struct {
	s   string
	pos int
	out strings.Builder
}

func (p *parser) fault(msg string) error {
	return &Error{Offset: p.pos, Msg: msg}
}

func (p *parser) faultAt(offset int, msg string) error {
	return &Error{Offset: offset, Msg: msg}
}

// peek returns the rune at the position and its width. At the end of the text it returns -1 and 0. It gives an error
// for invalid UTF-8, because a text that holds a surrogate or a stray byte has no characters to match.
func (p *parser) peek() (rune, int, error) {
	if p.pos >= len(p.s) {
		return -1, 0, nil
	}
	r, w := utf8.DecodeRuneInString(p.s[p.pos:])
	if r == utf8.RuneError && w == 1 {
		return 0, 0, p.fault("not valid UTF-8")
	}
	return r, w, nil
}

// regexp reads: i-regexp = branch *( "|" branch ). It stops before a ")" or at the end of the text.
func (p *parser) regexp(depth int) error {
	for {
		if err := p.branch(depth); err != nil {
			return err
		}
		r, w, err := p.peek()
		if err != nil {
			return err
		}
		if r != '|' {
			return nil
		}
		p.pos += w
		p.out.WriteByte('|')
	}
}

// branch reads: branch = *piece.
func (p *parser) branch(depth int) error {
	for {
		r, _, err := p.peek()
		if err != nil {
			return err
		}
		if r == -1 || r == '|' || (r == ')' && depth > 0) {
			return nil
		}
		if err := p.piece(depth); err != nil {
			return err
		}
	}
}

// piece reads: piece = atom [ quantifier ].
func (p *parser) piece(depth int) error {
	if err := p.atom(depth); err != nil {
		return err
	}
	r, w, err := p.peek()
	if err != nil {
		return err
	}
	switch r {
	case '*', '+', '?':
		p.pos += w
		p.out.WriteRune(r)
	case '{':
		return p.quantity()
	}
	return nil
}

// quantity reads: "{" QuantExact [ "," [ QuantExact ] ] "}". It checks the bounds of a range.
func (p *parser) quantity() error {
	start := p.pos
	p.pos++ // "{"
	min, ok := p.digits()
	if !ok {
		return p.fault("a count needs a digit")
	}
	max, hasMax := min, true
	text := strconv.Itoa(min)
	if p.pos < len(p.s) && p.s[p.pos] == ',' {
		p.pos++
		text += ","
		if max, hasMax = p.digits(); hasMax {
			text += strconv.Itoa(max)
		}
	}
	if p.pos >= len(p.s) || p.s[p.pos] != '}' {
		return p.fault("a count needs a closing }")
	}
	p.pos++
	if hasMax && min > max {
		return p.faultAt(start, "the minimum of a count is above its maximum")
	}
	p.out.WriteString("{" + text + "}")
	return nil
}

// satur is the value that digits reports for a number with more digits than it holds. It is above each limit of Go.
const satur = 1 << 30

// digits reads 1*DIGIT. It reports false when no digit is at the position. A number above satur reads as satur.
func (p *parser) digits() (int, bool) {
	start, n := p.pos, 0
	for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
		n = min(n*10+int(p.s[p.pos]-'0'), satur)
		p.pos++
	}
	return n, p.pos > start
}

// atom reads: atom = NormalChar / charClass / ( "(" i-regexp ")" ).
func (p *parser) atom(depth int) error {
	r, w, err := p.peek()
	if err != nil {
		return err
	}
	switch r {
	case '(':
		p.pos += w
		p.out.WriteString("(?:")
		if err := p.regexp(depth + 1); err != nil {
			return err
		}
		if p.pos >= len(p.s) {
			return p.fault("a group needs a closing )")
		}
		p.pos++ // ")"
		p.out.WriteByte(')')
	case '.':
		p.pos += w
		p.out.WriteString(`[^\n\r]`)
	case '[':
		return p.class()
	case '\\':
		return p.escape()
	case ')', '*', '+', '?', ']', '{', '}':
		return p.fault("this character needs an escape here")
	default:
		p.pos += w
		writeChar(&p.out, r)
	}
	return nil
}

// escape reads an escape outside a class: SingleCharEsc, CatEsc or ComplEsc.
func (p *parser) escape() error {
	r, isCategory, err := p.escapeBody()
	if err != nil {
		return err
	}
	if !isCategory {
		writeChar(&p.out, r)
	}
	return nil
}

// escapeBody reads "\" and what follows it. For a category escape it writes the escape to the output and reports true.
// Otherwise it returns the character that the escape stands for.
func (p *parser) escapeBody() (r rune, isCategory bool, err error) {
	p.pos++ // "\"
	c, w, err := p.peek()
	if err != nil {
		return 0, false, err
	}
	switch c {
	case -1:
		return 0, false, p.fault("a backslash needs a character after it")
	case 'p', 'P':
		p.pos += w
		if err := p.category(c); err != nil {
			return 0, false, err
		}
		return 0, true, nil
	case 'n':
		p.pos += w
		return '\n', false, nil
	case 'r':
		p.pos += w
		return '\r', false, nil
	case 't':
		p.pos += w
		return '\t', false, nil
	case '(', ')', '*', '+', '-', '.', '?', '[', '\\', ']', '^', '{', '|', '}':
		p.pos += w
		return c, false, nil
	}
	return 0, false, p.fault("this escape is not in RFC 9485")
}

// categories are the names that the ABNF of RFC 9485 allows in \p{...} and \P{...}.
var categories = map[string]bool{}

func init() {
	for _, name := range strings.Fields(`L Ll Lm Lo Lt Lu M Mc Me Mn N Nd Nl No P Pc Pd Pe Pf Pi Po Ps ` +
		`Z Zl Zp Zs S Sc Sk Sm So C Cc Cf Cn Co`) {
		categories[name] = true
	}
}

// category reads "{" charProp "}" after \p or \P, and writes the escape. kind is 'p' or 'P'.
func (p *parser) category(kind rune) error {
	if p.pos >= len(p.s) || p.s[p.pos] != '{' {
		return p.fault("a category escape needs {")
	}
	p.pos++
	end := strings.IndexByte(p.s[p.pos:], '}')
	if end < 0 {
		return p.faultAt(len(p.s), "a category escape needs a closing }")
	}
	name := p.s[p.pos : p.pos+end]
	if !categories[name] {
		return p.fault("this is not a general category of RFC 9485")
	}
	p.pos += end + 1
	p.out.WriteString(`\` + string(kind) + `{` + name + `}`)
	return nil
}

// class reads: charClassExpr = "[" [ "^" ] ( "-" / CCE1 ) *CCE1 [ "-" ] "]".
func (p *parser) class() error {
	p.pos++ // "["
	p.out.WriteByte('[')
	if p.pos < len(p.s) && p.s[p.pos] == '^' {
		p.pos++
		p.out.WriteByte('^')
	}
	if p.pos < len(p.s) && p.s[p.pos] == '-' {
		p.pos++
		writeChar(&p.out, '-')
	} else if err := p.classItem(); err != nil {
		return err
	}
	for {
		c, w, err := p.peek()
		if err != nil {
			return err
		}
		switch c {
		case -1:
			return p.fault("a class needs a closing ]")
		case ']':
			p.pos += w
			p.out.WriteByte(']')
			return nil
		case '-':
			// Only a "-" before the closing "]" is allowed here.
			p.pos += w
			if p.pos >= len(p.s) || p.s[p.pos] != ']' {
				return p.faultAt(p.pos-w, "a - in a class needs to be first, last, or in a range")
			}
			writeChar(&p.out, '-')
		default:
			if err := p.classItem(); err != nil {
				return err
			}
		}
	}
}

// classItem reads: CCE1 = ( CCchar [ "-" CCchar ] ) / charClassEsc.
func (p *parser) classItem() error {
	start := p.pos
	lo, isCategory, err := p.classChar()
	if err != nil || isCategory {
		return err
	}
	if p.pos+1 < len(p.s) && p.s[p.pos] == '-' && p.s[p.pos+1] != ']' {
		p.pos++
		hi, isCategory, err := p.classChar()
		if err != nil {
			return err
		}
		if isCategory {
			return p.faultAt(start, "a range cannot end with a category escape")
		}
		if lo > hi {
			return p.faultAt(start, "the start of a range is above its end")
		}
		writeChar(&p.out, lo)
		p.out.WriteByte('-')
		writeChar(&p.out, hi)
		return nil
	}
	writeChar(&p.out, lo)
	return nil
}

// classChar reads CCchar or a category escape inside a class. A category escape is written to the output.
func (p *parser) classChar() (r rune, isCategory bool, err error) {
	c, w, err := p.peek()
	if err != nil {
		return 0, false, err
	}
	switch c {
	case -1:
		return 0, false, p.fault("a class needs a closing ]")
	case '\\':
		return p.escapeBody()
	case '-', '[', ']':
		return 0, false, p.fault("this character needs an escape in a class")
	}
	p.pos += w
	return c, false, nil
}

// writeChar writes the character as \x{H}, so that no character is a metacharacter of Go [IRX-003].
func writeChar(b *strings.Builder, r rune) {
	b.WriteString(`\x{`)
	b.WriteString(strconv.FormatInt(int64(r), 16))
	b.WriteByte('}')
}
