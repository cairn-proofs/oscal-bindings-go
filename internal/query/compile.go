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

package query

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/cairn-proofs/oscal-bindings-go/internal/iregexp"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// CompileError is the error of Compile for a text that is not a query of [QRY-001] and [QRY-002] [QRY-003].
type CompileError struct {
	// Text is the position of the text in the arguments of Compile. It is 0 for a call with one text.
	Text int
	// Offset is the byte offset of the first fault in the text.
	Offset int
	// Msg says what is wrong.
	Msg string
}

func (e *CompileError) Error() string {
	if e.Text > 0 {
		return fmt.Sprintf("query: text %d: offset %d: %s", e.Text, e.Offset, e.Msg)
	}
	return fmt.Sprintf("query: offset %d: %s", e.Offset, e.Msg)
}

// selKind is the kind of a selector.
type selKind uint8

const (
	selName selKind = iota
	selIndex
	selWildcard
	selFilter
)

// maxIndex is the greatest index that RFC 9535 allows, 2^53 - 1 [QRY-001].
const maxIndex = 9007199254740991

type selector struct {
	kind   selKind
	name   string // for selName
	index  int64  // for selIndex
	filter expr   // for selFilter
}

type segment struct {
	descendant bool
	sel        selector
	at         int // the byte offset of the segment in the text, for the errors of the compiler
}

// parser reads one query text. The tokens of the syntax are ASCII, so it reads bytes. It reads runes in a string.
type parser struct {
	s   string
	pos int
}

func (p *parser) fault(msg string) error { return &CompileError{Offset: p.pos, Msg: msg} }

func (p *parser) faultAt(offset int, msg string) error {
	return &CompileError{Offset: offset, Msg: msg}
}

// peek returns the byte at the position, or -1 at the end of the text.
func (p *parser) peek() int {
	if p.pos >= len(p.s) {
		return -1
	}
	return int(p.s[p.pos])
}

func (p *parser) hasPrefix(prefix string) bool { return strings.HasPrefix(p.s[p.pos:], prefix) }

// skipBlank skips the blank space of RFC 9535: space, tab, line feed and carriage return.
func (p *parser) skipBlank() {
	for p.pos < len(p.s) {
		switch p.s[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func isDigit(c int) bool { return c >= '0' && c <= '9' }

// parseQuery reads a whole text: the root and zero or more segments. Blank space is allowed between tokens, and not
// at the start or the end of the text.
func parseQuery(text string) ([]segment, error) {
	p := &parser{s: text}
	if p.peek() != '$' {
		return nil, p.fault("a query starts with $")
	}
	p.pos++
	segs, err := p.segments(false)
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.s) {
		return nil, p.fault("this text is not a segment, and a query has no blank space at its end")
	}
	return segs, nil
}

// segments reads zero or more segments. At a filter (inFilter is true), a descendant segment is a fault [QRY-003]. It
// stops before the first text that is not a segment, and before the blank space that precedes that text.
func (p *parser) segments(inFilter bool) ([]segment, error) {
	var segs []segment
	for {
		start := p.pos
		p.skipBlank()
		at := p.pos
		switch {
		case p.peek() == '[':
			sel, err := p.bracketed()
			if err != nil {
				return nil, err
			}
			segs = append(segs, segment{sel: sel, at: at})
		case p.hasPrefix(".."):
			if inFilter {
				return nil, p.fault("a descendant segment is not supported in a filter")
			}
			p.pos += 2
			if p.peek() != '[' {
				return nil, p.fault("a descendant segment needs [ after the two dots: the shorthand is not supported")
			}
			sel, err := p.bracketed()
			if err != nil {
				return nil, err
			}
			segs = append(segs, segment{descendant: true, sel: sel, at: at})
		case p.peek() == '.':
			return nil, p.fault("the shorthand of a child segment is not supported")
		default:
			p.pos = start
			return segs, nil
		}
	}
}

// bracketed reads "[" selector "]". A union of selectors is a fault.
func (p *parser) bracketed() (selector, error) {
	p.pos++ // "["
	p.skipBlank()
	sel, err := p.selector()
	if err != nil {
		return selector{}, err
	}
	p.skipBlank()
	switch p.peek() {
	case ']':
		p.pos++
		return sel, nil
	case ',':
		return selector{}, p.fault("a union of selectors is not supported")
	}
	return selector{}, p.fault("a selector needs a closing ]")
}

func (p *parser) selector() (selector, error) {
	switch c := p.peek(); {
	case c == '\'' || c == '"':
		name, err := p.stringLiteral()
		return selector{kind: selName, name: name}, err
	case c == '*':
		p.pos++
		return selector{kind: selWildcard}, nil
	case c == '?':
		p.pos++
		p.skipBlank()
		f, err := p.logicalOr()
		return selector{kind: selFilter, filter: f}, err
	case c == '-':
		return selector{}, p.fault("a negative index is not supported")
	case c == ':':
		return selector{}, p.fault("a slice is not supported")
	case isDigit(c):
		return p.index()
	}
	return selector{}, p.fault("this text is not a selector")
}

// index reads an index: 0, or a number from 1 to maxIndex with no leading zero.
func (p *parser) index() (selector, error) {
	start := p.pos
	for isDigit(p.peek()) {
		p.pos++
	}
	digits := p.s[start:p.pos]
	if len(digits) > 1 && digits[0] == '0' {
		return selector{}, p.faultAt(start, "an index has no leading zero")
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || n > maxIndex {
		return selector{}, p.faultAt(start, "an index is at most 9007199254740991")
	}
	if p.peek() == ':' {
		return selector{}, p.fault("a slice is not supported")
	}
	return selector{kind: selIndex, index: n}, nil
}

// stringLiteral reads a string in single or double quotes, and decodes its escapes as RFC 9535 defines.
func (p *parser) stringLiteral() (string, error) {
	quote := p.s[p.pos]
	p.pos++
	var b strings.Builder
	for {
		if p.pos >= len(p.s) {
			return "", p.fault("a string needs a closing quote")
		}
		r, w := utf8.DecodeRuneInString(p.s[p.pos:])
		switch {
		case r == utf8.RuneError && w == 1:
			return "", p.fault("the text is not valid UTF-8")
		case r == rune(quote):
			p.pos++
			return b.String(), nil
		case r == '\\':
			if err := p.escape(quote, &b); err != nil {
				return "", err
			}
		case r < 0x20:
			return "", p.fault("a control character in a string needs an escape")
		default:
			b.WriteRune(r)
			p.pos += w
		}
	}
}

// escape reads an escape of a string. The escape of a quote is allowed only for the quote of its own string.
func (p *parser) escape(quote byte, b *strings.Builder) error {
	start := p.pos
	p.pos++ // backslash
	c := p.peek()
	p.pos++
	switch c {
	case 'b':
		b.WriteByte('\b')
	case 'f':
		b.WriteByte('\f')
	case 'n':
		b.WriteByte('\n')
	case 'r':
		b.WriteByte('\r')
	case 't':
		b.WriteByte('\t')
	case '/', '\\':
		b.WriteByte(byte(c))
	case 'u':
		r, err := p.unicodeEscape(start)
		if err != nil {
			return err
		}
		b.WriteRune(r)
	default:
		if c == int(quote) {
			b.WriteByte(quote)
			return nil
		}
		return p.faultAt(start, "this escape is not in RFC 9535")
	}
	return nil
}

// unicodeEscape reads the four hex digits after a backslash and "u", and the second escape of a pair of surrogates.
func (p *parser) unicodeEscape(start int) (rune, error) {
	hi, ok := p.hex4()
	if !ok {
		return 0, p.faultAt(start, "a u escape needs four hex digits")
	}
	switch {
	case hi >= 0xDC00 && hi <= 0xDFFF:
		return 0, p.faultAt(start, "a low surrogate needs a high surrogate before it")
	case hi >= 0xD800 && hi <= 0xDBFF:
		if !p.hasPrefix(`\u`) {
			return 0, p.faultAt(start, "a high surrogate needs a low surrogate after it")
		}
		p.pos += 2
		lo, ok := p.hex4()
		if !ok || lo < 0xDC00 || lo > 0xDFFF {
			return 0, p.faultAt(start, "a high surrogate needs a low surrogate after it")
		}
		return 0x10000 + (hi-0xD800)<<10 + (lo - 0xDC00), nil
	}
	return hi, nil
}

func (p *parser) hex4() (rune, bool) {
	if p.pos+4 > len(p.s) {
		return 0, false
	}
	n, err := strconv.ParseUint(p.s[p.pos:p.pos+4], 16, 16)
	if err != nil {
		return 0, false
	}
	p.pos += 4
	return rune(n), true
}

// logicalOr reads E || E ..., where && binds before ||.
func (p *parser) logicalOr() (expr, error) {
	first, err := p.logicalAnd()
	if err != nil {
		return nil, err
	}
	terms := []expr{first}
	for {
		save := p.pos
		p.skipBlank()
		if !p.hasPrefix("||") {
			p.pos = save
			break
		}
		p.pos += 2
		p.skipBlank()
		next, err := p.logicalAnd()
		if err != nil {
			return nil, err
		}
		terms = append(terms, next)
	}
	if len(terms) == 1 {
		return first, nil
	}
	return orExpr(terms), nil
}

func (p *parser) logicalAnd() (expr, error) {
	first, err := p.basic()
	if err != nil {
		return nil, err
	}
	terms := []expr{first}
	for {
		save := p.pos
		p.skipBlank()
		if !p.hasPrefix("&&") {
			p.pos = save
			break
		}
		p.pos += 2
		p.skipBlank()
		next, err := p.basic()
		if err != nil {
			return nil, err
		}
		terms = append(terms, next)
	}
	if len(terms) == 1 {
		return first, nil
	}
	return andExpr(terms), nil
}

// basic reads one of the forms of [QRY-002]: an existence test, a comparison, a call of match(), or an expression in
// parentheses. A "!" before an existence test, a call or parentheses negates it.
func (p *parser) basic() (expr, error) {
	negate := false
	notAt := p.pos
	if p.peek() == '!' {
		negate = true
		p.pos++
		p.skipBlank()
	}
	var e expr
	var err error
	switch c := p.peek(); {
	case c == '(':
		p.pos++
		p.skipBlank()
		if e, err = p.logicalOr(); err != nil {
			return nil, err
		}
		p.skipBlank()
		if p.peek() != ')' {
			return nil, p.fault("a group needs a closing )")
		}
		p.pos++
	case c == '@':
		e, err = p.queryTestOrComparison(negate)
	case c == '\'' || c == '"':
		if negate {
			return nil, p.faultAt(notAt, "a ! cannot come before a comparison")
		}
		e, err = p.comparisonWithLiteralFirst()
	case c >= 'a' && c <= 'z':
		e, err = p.function()
	case isDigit(c) || c == '-':
		return nil, p.fault("a number is not supported in a filter")
	default:
		return nil, p.fault("this text is not a filter expression")
	}
	if err != nil {
		return nil, err
	}
	if negate {
		return notExpr{e}, nil
	}
	return e, nil
}

// operator reads a comparison operator after blank space. It reports "" and keeps the position when there is none.
func (p *parser) operator() (string, error) {
	save := p.pos
	p.skipBlank()
	for _, op := range []string{"==", "!=", "<=", ">=", "<", ">"} {
		if p.hasPrefix(op) {
			if op != "==" {
				return "", p.fault("the operator " + op + " is not supported")
			}
			p.pos += 2
			return op, nil
		}
	}
	if p.peek() == '=' {
		return "", p.fault("a single = is not an operator")
	}
	p.pos = save
	return "", nil
}

// queryTestOrComparison reads "@" and its segments. Then it is an existence test, or the left side of a comparison.
func (p *parser) queryTestOrComparison(negate bool) (expr, error) {
	p.pos++ // "@"
	segs, err := p.segments(true)
	if err != nil {
		return nil, err
	}
	opAt := p.pos
	op, err := p.operator()
	if err != nil {
		return nil, err
	}
	if op == "" {
		return existsExpr(segs), nil
	}
	if negate {
		return nil, p.faultAt(opAt, "a ! cannot come before a comparison")
	}
	steps, err := singular(p, segs)
	if err != nil {
		return nil, err
	}
	p.skipBlank()
	if c := p.peek(); c != '\'' && c != '"' {
		return nil, p.fault("one side of == needs to be a string literal")
	}
	lit, err := p.stringLiteral()
	if err != nil {
		return nil, err
	}
	return equalsExpr{steps: steps, lit: lit}, nil
}

// comparisonWithLiteralFirst reads 'literal' == @ ... .
func (p *parser) comparisonWithLiteralFirst() (expr, error) {
	lit, err := p.stringLiteral()
	if err != nil {
		return nil, err
	}
	p.skipBlank()
	if !p.hasPrefix("==") {
		return nil, p.fault("a string literal in a filter needs == after it")
	}
	p.pos += 2
	p.skipBlank()
	if p.peek() != '@' {
		return nil, p.fault("one side of == needs to be a string literal")
	}
	p.pos++
	segs, err := p.segments(true)
	if err != nil {
		return nil, err
	}
	steps, err := singular(p, segs)
	if err != nil {
		return nil, err
	}
	return equalsExpr{steps: steps, lit: lit}, nil
}

// function reads a call of match(@..., 'P'). The compiler builds the matcher of P now [QRY-003].
func (p *parser) function() (expr, error) {
	start := p.pos
	for c := p.peek(); (c >= 'a' && c <= 'z') || isDigit(c) || c == '_'; c = p.peek() {
		p.pos++
	}
	name := p.s[start:p.pos]
	if p.peek() != '(' {
		return nil, p.faultAt(start, "this text is not a filter expression, and a literal is not supported")
	}
	if name != "match" {
		return nil, p.faultAt(start, "the function "+name+" is not supported")
	}
	p.pos++
	p.skipBlank()
	if p.peek() != '@' {
		return nil, p.fault("the first argument of match needs to be @ with name and index segments")
	}
	p.pos++
	segs, err := p.segments(true)
	if err != nil {
		return nil, err
	}
	steps, err := singular(p, segs)
	if err != nil {
		return nil, err
	}
	p.skipBlank()
	if p.peek() != ',' {
		return nil, p.fault("match needs a comma between its two arguments")
	}
	p.pos++
	p.skipBlank()
	if c := p.peek(); c != '\'' && c != '"' {
		return nil, p.fault("the second argument of match needs to be a string literal")
	}
	patternAt := p.pos
	pattern, err := p.stringLiteral()
	if err != nil {
		return nil, err
	}
	p.skipBlank()
	if p.peek() != ')' {
		return nil, p.fault("a call needs a closing )")
	}
	p.pos++
	re, err := iregexp.Compile(pattern)
	if err != nil {
		return nil, p.faultAt(patternAt, "the pattern is not an I-Regexp: "+err.Error())
	}
	return matchExpr{steps: steps, re: re}, nil
}

// singular checks that each segment is a child segment with a name or an index, and returns the selectors.
func singular(p *parser, segs []segment) ([]selector, error) {
	steps := make([]selector, len(segs))
	for i, s := range segs {
		if s.descendant || (s.sel.kind != selName && s.sel.kind != selIndex) {
			return nil, p.faultAt(s.at, "a comparison and match need a name or an index in each segment")
		}
		steps[i] = s.sel
	}
	return steps, nil
}

// expr is a compiled filter expression.
type expr interface {
	eval(e *evaluator, v jsontree.Value) bool
}

type (
	existsExpr []segment
	notExpr    struct{ x expr }
	andExpr    []expr
	orExpr     []expr
	equalsExpr struct {
		steps []selector
		lit   string
	}
	matchExpr struct {
		steps []selector
		re    *regexp.Regexp
	}
)
