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

package conformance

import (
	"fmt"
	"os"
	"slices"

	goyaml "go.yaml.in/yaml/v4"
)

// yamlRoundTrip runs a yaml-round-trip case. It parses the input with the YAML parse operation of the input form, and
// compares the canonical form of the JSON serialization with expected. Then it parses the YAML serialization of the
// result with the same form, and compares the JSON serialization of that second parse with expected. With
// expected-absent-keys, it also reads the YAML serialization as generic YAML, and no mapping at any depth may have a key
// of the list.
func (c *Corpus) yamlRoundTrip(cs Case, a Adapter, in Input) error {
	serializedJSON, serializedYAML, err := a.YAMLRoundTrip(in)
	if err := noError(err); err != nil {
		return err
	}
	want, err := c.readExpected(cs)
	if err != nil {
		return err
	}
	if err := sameCanonical("serialized document", serializedJSON, want); err != nil {
		return err
	}
	second, cleanup, err := secondYAMLInput(cs, serializedYAML)
	if err != nil {
		return err
	}
	defer cleanup()
	serializedJSON, _, err = a.YAMLRoundTrip(second)
	if err := noError(err); err != nil {
		return fmt.Errorf("the parse of the serialized YAML: %w", err)
	}
	if err := sameCanonical("serialized document of the second parse", serializedJSON, want); err != nil {
		return err
	}
	if cs.ExpectedAbsentKeys != nil {
		return checkAbsentKeys(serializedYAML, cs.ExpectedAbsentKeys)
	}
	return nil
}

// secondYAMLInput makes the input of the second parse of a yaml-round-trip case from the serialized YAML, with the form
// of the case: the bytes, a file that this function writes, or the text. The cleanup function removes the file, and it
// is safe to call when there is no file.
func secondYAMLInput(cs Case, serializedYAML []byte) (Input, func(), error) {
	in := Input{Form: cs.InputForm, Bytes: serializedYAML, Text: string(serializedYAML)}
	if cs.InputForm != "path" {
		return in, func() {}, nil
	}
	f, err := os.CreateTemp("", "yaml-round-trip-*.yaml")
	if err != nil {
		return Input{}, nil, fmt.Errorf("write the serialized YAML: %w", err)
	}
	cleanup := func() { _ = os.Remove(f.Name()) }
	if _, err := f.Write(serializedYAML); err != nil {
		_ = f.Close()
		cleanup()
		return Input{}, nil, fmt.Errorf("write the serialized YAML: %w", err)
	}
	if err := f.Close(); err != nil {
		cleanup()
		return Input{}, nil, fmt.Errorf("write the serialized YAML: %w", err)
	}
	in.Path = f.Name()
	return in, cleanup, nil
}

// checkAbsentKeys reads data as generic YAML, with no schema, and returns an error that names the first key of absent
// that a mapping at any depth holds. It does not follow an alias, because the anchored node is part of the tree.
func checkAbsentKeys(data []byte, absent []string) error {
	var doc goyaml.Node
	if err := goyaml.Load(data, &doc); err != nil {
		return fmt.Errorf("read the serialized YAML: %w", err)
	}
	var walk func(n *goyaml.Node) error
	walk = func(n *goyaml.Node) error {
		if n.Kind == goyaml.MappingNode {
			for i := 0; i+1 < len(n.Content); i += 2 {
				if key := n.Content[i]; key.Kind == goyaml.ScalarNode && slices.Contains(absent, key.Value) {
					return fmt.Errorf("the serialized YAML holds the key %q at line %d, which must be absent",
						key.Value, key.Line)
				}
			}
		}
		for _, child := range n.Content {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(&doc)
}
