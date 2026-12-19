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

package yaml

import (
	"fmt"

	goyaml "go.yaml.in/yaml/v4"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// Serialize writes doc as one YAML document [YML-008]. The output is the JSON value that [oscal.Serialize] gives for
// doc in the compact form, in this YAML form:
//
//  1. Block style, with two spaces of indent for each level. An empty array is [].
//  2. Each string is double-quoted on one line, so a string that looks like a number, a boolean or a null reads back
//     as the same string.
//  3. Each number is its JSON text, and each boolean is true or false, with no quotes.
//  4. The members have the order of the JSON value.
//
// A nil document and a value that has no JSON text give the error of [oscal.Serialize], with no output. The output
// holds no null, because the JSON value holds none. [Parse] of the output gives a value that is equal to doc.
func Serialize(doc oscal.OscalDocument) ([]byte, error) {
	data, err := oscal.Serialize(doc, oscal.Compact())
	if err != nil {
		return nil, err
	}
	tree, err := jsontree.Parse(data)
	if err != nil {
		panic("oscal/v1/yaml: the output of oscal.Serialize does not parse: " + err.Error())
	}
	out, err := goyaml.Dump(toNode(tree), goyaml.WithIndent(2), goyaml.WithLineWidth(-1))
	if err != nil {
		return nil, fmt.Errorf("oscal/v1/yaml: %w", err)
	}
	return out, nil
}

// toNode makes the node of the YAML library for a JSON value. It panics for a value that the encoder of oscal/v1 never
// writes, such as null, because that value is a defect of the binding.
func toNode(v jsontree.Value) *goyaml.Node {
	switch v := v.(type) {
	case jsontree.Object:
		n := &goyaml.Node{Kind: goyaml.MappingNode, Tag: "!!map"}
		for _, m := range v {
			n.Content = append(n.Content, quoted(m.Key), toNode(m.Value))
		}
		return n
	case jsontree.Array:
		n := &goyaml.Node{Kind: goyaml.SequenceNode, Tag: "!!seq"}
		for _, item := range v {
			n.Content = append(n.Content, toNode(item))
		}
		return n
	case jsontree.String:
		return quoted(string(v))
	case jsontree.Number:
		return &goyaml.Node{Kind: goyaml.ScalarNode, Value: string(v)}
	case jsontree.Bool:
		return &goyaml.Node{Kind: goyaml.ScalarNode, Value: fmt.Sprint(bool(v))}
	}
	panic(fmt.Sprintf("oscal/v1/yaml: the JSON value %T is not part of an OSCAL document", v))
}

// quoted makes a scalar node that the library writes as a double-quoted string.
func quoted(text string) *goyaml.Node {
	return &goyaml.Node{Kind: goyaml.ScalarNode, Tag: "!!str", Style: goyaml.DoubleQuotedStyle, Value: text}
}
