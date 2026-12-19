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

// Package yamljson reads one YAML document and gives the JSON text of the same OSCAL value [YML-005].
//
// The package is the only code of the module, besides the conformance runner, that imports go.yaml.in/yaml. It reads
// the node tree of the library and no resolved value: the type of a scalar comes from the OSCAL JSON Schema through
// [schemacheck.Cursor] [YML-004], and a tag, a style or a merge key adds no meaning [YML-009]. The package has no
// reference to oscal/v1. It keeps no state between calls, so any number of goroutines can call [Convert].
//
// The limits of the conversion are yaml-alias-nodes, yaml-alias-bytes and json-depth. docs/limits.md documents them.
package yamljson

import (
	"bytes"
	"errors"
	"fmt"
	"unicode/utf8"

	goyaml "go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

const (
	// AliasNodesLimit is the name that the limit property of the alias node limit carries.
	AliasNodesLimit = "yaml-alias-nodes"
	// AliasBytesLimit is the name that the limit property of the alias byte limit carries.
	AliasBytesLimit = "yaml-alias-bytes"

	// MaxAliasNodes is the number of nodes that the aliases of one input can add. A node is a mapping, a sequence, a
	// scalar or a key. The value is about five times the 184,785 nodes of the NIST SP 800-53 rev5 catalog.
	MaxAliasNodes = 1000000
	// MaxAliasBytes is the sum of the lengths, in bytes, of the scalars and keys that the aliases of one input can
	// write: 64 MiB.
	MaxAliasBytes = 64 << 20
)

// Convert reads data as one YAML 1.2 document in UTF-8 and returns the JSON text of the value that [YML-003] reads
// from it. The text is compact and holds the members of each mapping in the order of the input. A scalar that the
// schema types as a number is written with the text of the scalar, so the number grammar of RFC 8259 decides the text,
// not the value.
//
// Convert returns an *[oscalerr.Error] in the category ErrParse, with no entry, for each fault: input that is not
// UTF-8, input that is not well-formed YAML, a stream with no document or with more than one, a key that is not a
// scalar, two keys with the same text in one mapping, and an alias inside its own anchored node. A fault that has a
// position names the line and the column in its message. The limit property of the error is set for nesting over
// json-depth, and for the limits yaml-alias-nodes and yaml-alias-bytes.
//
// A scalar that matches no type of its location is written as a string. The parse path of oscal/v1 then reports the
// scalar as a failure of the schema at its location [YML-010].
func Convert(data []byte) ([]byte, error) {
	if !utf8.Valid(data) {
		return nil, oscalerr.NewParseError("the YAML input is not valid UTF-8")
	}
	var depthExceeded bool
	limits := loaderlimits.New(
		loaderlimits.DepthFunc(func(depth int, _ *loaderlimits.DepthContext) error {
			if depth > jsontree.MaxDepth {
				depthExceeded = true
				return errors.New("nesting is too deep")
			}
			return nil
		}),
		// The walk counts the nodes that aliases add, and stops at MaxAliasNodes. The ratio check of the library
		// would add a second limit that docs/limits.md does not document [PRS-010].
		loaderlimits.AliasNone(),
	)
	var doc goyaml.Node
	if err := goyaml.Load(data, &doc, goyaml.WithPlugin(limits)); err != nil {
		if depthExceeded {
			return nil, oscalerr.NewParseLimitError(jsontree.DepthLimit, nil)
		}
		return nil, oscalerr.NewParseError("the YAML input is not well-formed: " + err.Error())
	}
	if doc.Kind != goyaml.DocumentNode || len(doc.Content) != 1 {
		return nil, oscalerr.NewParseError("the YAML input holds no document")
	}
	w := &walker{onPath: map[*goyaml.Node]bool{}}
	if err := w.node(doc.Content[0], schemacheck.Root(), 0, false); err != nil {
		return nil, err
	}
	return w.out.Bytes(), nil
}

// walker writes the JSON text of a node tree. It is used for one call of [Convert].
type walker struct {
	// out receives the JSON text.
	out bytes.Buffer
	// onPath holds the anchored nodes that the walk is inside, to find an alias inside its own anchored node.
	onPath map[*goyaml.Node]bool
	// aliasNodes is the number of nodes written inside an alias expansion.
	aliasNodes int
	// aliasBytes is the sum of the lengths of the scalars and keys written inside an alias expansion.
	aliasBytes int
}

// fault makes the parse error of a fault at n. The message names the line and the column of n when n has a position.
func fault(n *goyaml.Node, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	if n != nil && n.Line > 0 {
		msg = fmt.Sprintf("yaml: line %d, column %d: %s", n.Line, n.Column, msg)
	}
	return oscalerr.NewParseError(msg)
}

// count adds one node and size bytes of text to the alias budget when the walk is inside an alias expansion, and
// returns the limit error when a budget is over.
func (w *walker) count(inAlias bool, size int) error {
	if !inAlias {
		return nil
	}
	w.aliasNodes++
	w.aliasBytes += size
	if w.aliasNodes > MaxAliasNodes {
		return oscalerr.NewParseLimitError(AliasNodesLimit, nil)
	}
	if w.aliasBytes > MaxAliasBytes {
		return oscalerr.NewParseLimitError(AliasBytesLimit, nil)
	}
	return nil
}

// node writes n at the location of c. depth is the number of mappings and sequences that hold n, counted at the
// location of n, so an alias is read at its own location. inAlias is true inside an alias expansion.
func (w *walker) node(n *goyaml.Node, c schemacheck.Cursor, depth int, inAlias bool) error {
	if n.Anchor != "" {
		w.onPath[n] = true
		defer delete(w.onPath, n)
	}
	switch n.Kind {
	case goyaml.MappingNode:
		return w.mapping(n, c, depth+1, inAlias)
	case goyaml.SequenceNode:
		return w.sequence(n, c, depth+1, inAlias)
	case goyaml.ScalarNode:
		if err := w.count(inAlias, len(n.Value)); err != nil {
			return err
		}
		w.scalar(n.Value, c.Types())
		return nil
	case goyaml.AliasNode:
		target := n.Alias
		if target == nil {
			return fault(n, "the alias *%s has no anchored node", n.Value)
		}
		if w.onPath[target] {
			return fault(n, "the alias *%s is inside its own anchored node", n.Value)
		}
		return w.node(target, c, depth, true)
	default:
		return fault(n, "the YAML node is not a mapping, a sequence, a scalar or an alias")
	}
}

// mapping writes the mapping n as an object. depth is the depth of n.
func (w *walker) mapping(n *goyaml.Node, c schemacheck.Cursor, depth int, inAlias bool) error {
	if depth > jsontree.MaxDepth {
		return oscalerr.NewParseLimitError(jsontree.DepthLimit, nil)
	}
	if err := w.count(inAlias, 0); err != nil {
		return err
	}
	w.out.WriteByte('{')
	seen := make(map[string]bool, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		keyNode := n.Content[i]
		key := keyNode
		if key.Kind == goyaml.AliasNode && key.Alias != nil {
			key = key.Alias
		}
		if key.Kind != goyaml.ScalarNode {
			return fault(keyNode, "a mapping key is not a scalar")
		}
		if seen[key.Value] {
			return fault(keyNode, "the mapping holds the key %q two times", key.Value)
		}
		seen[key.Value] = true
		if err := w.count(inAlias || keyNode.Kind == goyaml.AliasNode, len(key.Value)); err != nil {
			return err
		}
		if i > 0 {
			w.out.WriteByte(',')
		}
		writeString(&w.out, key.Value)
		w.out.WriteByte(':')
		if err := w.node(n.Content[i+1], c.Member(key.Value), depth, inAlias); err != nil {
			return err
		}
	}
	w.out.WriteByte('}')
	return nil
}

// sequence writes the sequence n as an array. depth is the depth of n.
func (w *walker) sequence(n *goyaml.Node, c schemacheck.Cursor, depth int, inAlias bool) error {
	if depth > jsontree.MaxDepth {
		return oscalerr.NewParseLimitError(jsontree.DepthLimit, nil)
	}
	if err := w.count(inAlias, 0); err != nil {
		return err
	}
	w.out.WriteByte('[')
	item := c.Item()
	for i, child := range n.Content {
		if i > 0 {
			w.out.WriteByte(',')
		}
		if err := w.node(child, item, depth, inAlias); err != nil {
			return err
		}
	}
	w.out.WriteByte(']')
	return nil
}

// scalar writes the text of a scalar as the first type of types that the text matches [YML-004]: a string, then a number,
// then a boolean. A text that matches no named type, or a location with no named type, gives a string.
func (w *walker) scalar(text string, types schemacheck.ScalarTypes) {
	if types&schemacheck.String != 0 {
		writeString(&w.out, text)
		return
	}
	if types&schemacheck.Number != 0 && isJSONNumber(text) {
		w.out.WriteString(text)
		return
	}
	if types&schemacheck.Boolean != 0 && (text == "true" || text == "false") {
		w.out.WriteString(text)
		return
	}
	writeString(&w.out, text)
}

// isJSONNumber reports whether text matches the number grammar of RFC 8259 section 6:
// -?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?
func isJSONNumber(text string) bool {
	i, n := 0, len(text)
	digits := func() int {
		start := i
		for i < n && text[i] >= '0' && text[i] <= '9' {
			i++
		}
		return i - start
	}
	if i < n && text[i] == '-' {
		i++
	}
	switch {
	case i < n && text[i] == '0':
		i++
	case i < n && text[i] >= '1' && text[i] <= '9':
		digits()
	default:
		return false
	}
	if i < n && text[i] == '.' {
		i++
		if digits() == 0 {
			return false
		}
	}
	if i < n && (text[i] == 'e' || text[i] == 'E') {
		i++
		if i < n && (text[i] == '+' || text[i] == '-') {
			i++
		}
		if digits() == 0 {
			return false
		}
	}
	return i == n
}

// writeString writes text as a JSON string. It escapes the quote, the backslash and each character below U+0020, and
// no other character, so the text of the string is the text of the input.
func writeString(b *bytes.Buffer, text string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	start := 0
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if ch >= 0x20 && ch != '"' && ch != '\\' {
			continue
		}
		b.WriteString(text[start:i])
		start = i + 1
		switch ch {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteByte(ch)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteString(`\u00`)
			b.WriteByte(hex[ch>>4])
			b.WriteByte(hex[ch&0xf])
		}
	}
	b.WriteString(text[start:])
	b.WriteByte('"')
}
