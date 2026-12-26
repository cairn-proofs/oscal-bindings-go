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

package jsontree

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// MaxDepth is the depth limit of the reader. The depth of an array or an object is 1 plus the number of arrays and
// objects that hold it. The reader rejects an input that has an array or an object with a depth over MaxDepth
// [JTR-009].
const MaxDepth = 1000

// DepthLimit is the name that the limit property of the depth limit carries. docs/limits.md documents the limit under
// this name.
const DepthLimit = "json-depth"

// Parse reads one JSON text of RFC 8259 from data and returns its tree.
//
// Parse reports a parse error for an input that is not valid UTF-8 or not valid JSON, for an object with a duplicate
// key, for a string with an escape of a lone surrogate, and for an input with nesting over MaxDepth. It stops at the
// first fault of the input in input order [JTR-010]. A fault of the depth limit gives a parse error that carries the
// limit property DepthLimit. Each other fault gives a parse error with no limit and no entries.
func Parse(data []byte) (Value, error) {
	p := parser{data: data}
	p.skipSpace()
	v, err := p.value(0)
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos < len(p.data) {
		return nil, p.fault("text after the document")
	}
	return v, nil
}

type parser struct {
	data []byte
	pos  int
	// items and members are stacks of the containers that are open. A container reads its children onto the stack and
	// copies them out at their final length when it closes, so a container allocates one slice of the right size.
	items   []Value
	members []Member
}

// mapKeysAt is the number of members of an object after which the reader finds a duplicate key with a map and not
// with a scan of the members before it. Most objects of a document have fewer members.
const mapKeysAt = 16

func (p *parser) fault(what string) error {
	return oscalerr.NewParseError(fmt.Sprintf("invalid JSON at byte %d: %s", p.pos, what))
}

func (p *parser) faultf(format string, args ...any) error {
	return p.fault(fmt.Sprintf(format, args...))
}

func (p *parser) skipSpace() {
	for p.pos < len(p.data) {
		switch p.data[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

// unexpected describes the byte at the position, or the end of the input.
func (p *parser) unexpected(want string) error {
	if p.pos >= len(p.data) {
		return p.faultf("unexpected end of input, expected %s", want)
	}
	c := p.data[p.pos]
	if c >= 0x80 {
		return p.faultf("unexpected byte 0x%02X outside a string, expected %s", c, want)
	}
	return p.faultf("unexpected character %q, expected %s", c, want)
}

// value reads a value. The depth is the depth of the container that holds the value, 0 for the root.
func (p *parser) value(depth int) (Value, error) {
	if p.pos >= len(p.data) {
		return nil, p.unexpected("a value")
	}
	switch c := p.data[p.pos]; {
	case c == '{':
		return p.object(depth + 1)
	case c == '[':
		return p.array(depth + 1)
	case c == '"':
		s, err := p.str()
		if err != nil {
			return nil, err
		}
		return String(s), nil
	case c == 't':
		return p.literal("true", Bool(true))
	case c == 'f':
		return p.literal("false", Bool(false))
	case c == 'n':
		return p.literal("null", Null{})
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	}
	return nil, p.unexpected("a value")
}

func (p *parser) literal(word string, v Value) (Value, error) {
	if len(p.data)-p.pos < len(word) || string(p.data[p.pos:p.pos+len(word)]) != word {
		return nil, p.faultf("invalid literal, expected %s", word)
	}
	p.pos += len(word)
	return v, nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// number reads a number of the grammar of RFC 8259 section 6. The result holds the text of the number.
func (p *parser) number() (Value, error) {
	start := p.pos
	if p.data[p.pos] == '-' {
		p.pos++
	}
	switch {
	case p.pos >= len(p.data):
		return nil, p.unexpected("a digit")
	case p.data[p.pos] == '0':
		p.pos++
	case p.data[p.pos] >= '1' && p.data[p.pos] <= '9':
		for p.pos < len(p.data) && isDigit(p.data[p.pos]) {
			p.pos++
		}
	default:
		return nil, p.unexpected("a digit")
	}
	if p.pos < len(p.data) && p.data[p.pos] == '.' {
		p.pos++
		if p.pos >= len(p.data) || !isDigit(p.data[p.pos]) {
			return nil, p.unexpected("a digit after the decimal point")
		}
		for p.pos < len(p.data) && isDigit(p.data[p.pos]) {
			p.pos++
		}
	}
	if p.pos < len(p.data) && (p.data[p.pos] == 'e' || p.data[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.data) && (p.data[p.pos] == '+' || p.data[p.pos] == '-') {
			p.pos++
		}
		if p.pos >= len(p.data) || !isDigit(p.data[p.pos]) {
			return nil, p.unexpected("a digit in the exponent")
		}
		for p.pos < len(p.data) && isDigit(p.data[p.pos]) {
			p.pos++
		}
	}
	return Number(p.data[start:p.pos]), nil
}

// enter checks the depth of a container that starts at the current byte [JTR-009]. The check comes before the
// recursive call, so the stack never grows past MaxDepth frames of a container function.
func (p *parser) enter(depth int) error {
	if depth > MaxDepth {
		return oscalerr.NewParseLimitError(DepthLimit, nil)
	}
	return nil
}

func (p *parser) array(depth int) (Value, error) {
	if err := p.enter(depth); err != nil {
		return nil, err
	}
	p.pos++ // [
	p.skipSpace()
	if p.pos < len(p.data) && p.data[p.pos] == ']' {
		p.pos++
		return Array{}, nil
	}
	start := len(p.items)
	for {
		p.skipSpace()
		v, err := p.value(depth)
		if err != nil {
			return nil, err
		}
		p.items = append(p.items, v)
		p.skipSpace()
		if p.pos >= len(p.data) {
			return nil, p.unexpected("',' or ']'")
		}
		switch p.data[p.pos] {
		case ',':
			p.pos++
		case ']':
			p.pos++
			items := slices.Clone(Array(p.items[start:]))
			p.items = p.items[:start] // an error ends the read, so only a closed container pops
			return items, nil
		default:
			return nil, p.unexpected("',' or ']'")
		}
	}
}

func (p *parser) object(depth int) (Value, error) {
	if err := p.enter(depth); err != nil {
		return nil, err
	}
	p.pos++ // {
	p.skipSpace()
	if p.pos < len(p.data) && p.data[p.pos] == '}' {
		p.pos++
		return Object{}, nil
	}
	start := len(p.members)
	var seen map[string]struct{}
	for {
		p.skipSpace()
		if p.pos >= len(p.data) || p.data[p.pos] != '"' {
			return nil, p.unexpected("a member name")
		}
		keyPos := p.pos
		key, err := p.str()
		if err != nil {
			return nil, err
		}
		// The place of a duplicate key is the second of the two keys [JTR-010].
		if p.duplicate(p.members[start:], &seen, key) {
			p.pos = keyPos
			return nil, p.faultf("duplicate key %q", key)
		}
		p.skipSpace()
		if p.pos >= len(p.data) || p.data[p.pos] != ':' {
			return nil, p.unexpected("':'")
		}
		p.pos++
		p.skipSpace()
		v, err := p.value(depth)
		if err != nil {
			return nil, err
		}
		p.members = append(p.members, Member{Key: key, Value: v})
		p.skipSpace()
		if p.pos >= len(p.data) {
			return nil, p.unexpected("',' or '}'")
		}
		switch p.data[p.pos] {
		case ',':
			p.pos++
		case '}':
			p.pos++
			members := slices.Clone(Object(p.members[start:]))
			p.members = p.members[:start]
			return members, nil
		default:
			return nil, p.unexpected("',' or '}'")
		}
	}
}

// duplicate reports whether key is the key of one of the members that the object read before it. It scans the members
// of a small object. From mapKeysAt members on, it keeps the keys in seen, which it makes on first use.
func (p *parser) duplicate(before []Member, seen *map[string]struct{}, key string) bool {
	if len(before) < mapKeysAt {
		for _, m := range before {
			if m.Key == key {
				return true
			}
		}
		return false
	}
	if *seen == nil {
		*seen = make(map[string]struct{}, 2*len(before))
		for _, m := range before {
			(*seen)[m.Key] = struct{}{}
		}
	}
	if _, dup := (*seen)[key]; dup {
		return true
	}
	(*seen)[key] = struct{}{}
	return false
}

// str reads a string. The position is at the opening quote. The result has only Unicode scalar values.
func (p *parser) str() (string, error) {
	p.pos++ // opening quote
	start := p.pos
	var buf []byte // set at the first escape
	seg := start   // start of the bytes not yet copied to buf
	for {
		if p.pos >= len(p.data) {
			return "", p.fault("unterminated string")
		}
		c := p.data[p.pos]
		switch {
		case c == '"':
			var s string
			if buf == nil {
				s = string(p.data[start:p.pos])
			} else {
				s = string(append(buf, p.data[seg:p.pos]...))
			}
			p.pos++
			return s, nil
		case c == '\\':
			buf = append(buf, p.data[seg:p.pos]...)
			var err error
			if buf, err = p.escape(buf); err != nil {
				return "", err
			}
			seg = p.pos
		case c < 0x20:
			return "", p.faultf("raw control character U+%04X in a string", c)
		case c < 0x80:
			p.pos++
		default:
			// A bad byte gives RuneError with size 1. A literal U+FFFD gives RuneError with size 3.
			r, size := utf8.DecodeRune(p.data[p.pos:])
			if r == utf8.RuneError && size == 1 {
				return "", p.faultf("invalid UTF-8 byte 0x%02X in a string", c)
			}
			p.pos += size
		}
	}
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// hex4 reads four hex digits at the position and moves past them.
func (p *parser) hex4() (rune, error) {
	if len(p.data)-p.pos < 4 {
		p.pos = len(p.data)
		return 0, p.fault("unterminated unicode escape")
	}
	var u rune
	for i := range 4 {
		h := hexVal(p.data[p.pos+i])
		if h < 0 {
			p.pos += i
			return 0, p.faultf("invalid hex digit %q in a unicode escape", p.data[p.pos])
		}
		u = u<<4 | rune(h)
	}
	p.pos += 4
	return u, nil
}

// escape reads the escape at the position (the backslash) and appends its characters to buf.
func (p *parser) escape(buf []byte) ([]byte, error) {
	p.pos++ // backslash
	if p.pos >= len(p.data) {
		return nil, p.fault("unterminated string")
	}
	c := p.data[p.pos]
	p.pos++
	switch c {
	case '"', '\\', '/':
		return append(buf, c), nil
	case 'b':
		return append(buf, '\b'), nil
	case 'f':
		return append(buf, '\f'), nil
	case 'n':
		return append(buf, '\n'), nil
	case 'r':
		return append(buf, '\r'), nil
	case 't':
		return append(buf, '\t'), nil
	case 'u':
		escPos := p.pos - 2
		u, err := p.hex4()
		if err != nil {
			return nil, err
		}
		switch {
		case u >= 0xDC00 && u <= 0xDFFF:
			p.pos = escPos
			return nil, p.fault("escape of a lone low surrogate")
		case u >= 0xD800 && u <= 0xDBFF:
			// A low surrogate escape must follow immediately.
			if len(p.data)-p.pos < 6 || p.data[p.pos] != '\\' || p.data[p.pos+1] != 'u' {
				p.pos = escPos
				return nil, p.fault("escape of a lone high surrogate")
			}
			save := p.pos
			p.pos += 2
			lo, err := p.hex4()
			if err != nil {
				return nil, err
			}
			if lo < 0xDC00 || lo > 0xDFFF {
				p.pos = save
				return nil, p.fault("escape of a high surrogate that no low surrogate follows")
			}
			u = 0x10000 + (u-0xD800)<<10 + (lo - 0xDC00)
		}
		return utf8.AppendRune(buf, u), nil
	}
	p.pos--
	return nil, p.faultf("invalid escape character %q", c)
}
