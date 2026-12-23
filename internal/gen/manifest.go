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

package gen

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// supportedFormat is the only format version of the naming manifest that the generator reads.
const supportedFormat = "1"

// manifestSchemaID is the resource name of names.schema.json in the JSON Schema compiler.
const manifestSchemaID = "names.schema.json"

// Inputs are the bytes of the three files that the generator reads.
type Inputs struct {
	Manifest       []byte // manifest/<release>/names.json
	ManifestSchema []byte // manifest/names.schema.json
	Schema         []byte // schemas/<release>/oscal_complete_schema.json
}

// Variant is one branch of a union entry.
type Variant struct {
	Type     string
	Property string
}

// Entry is one entry of the naming manifest.
type Entry struct {
	Name      string
	Kind      string
	Sites     []string
	BodyField string    // kind document
	Members   []string  // kind document-union
	Variants  []Variant // kind union
	Closed    bool      // kind enum
	Item      string    // kind single-or-many
}

// Manifest is the checked naming manifest.
type Manifest struct {
	Release      string
	SchemaSHA256 string
	Entries      []*Entry
}

// CheckManifest runs the manifest checks of [MGN-007] in order. It reports all failures of the first check that fails.
// The release is the OSCAL release of the pin.
func CheckManifest(in Inputs, release string) (*Manifest, error) {
	root, err := ParseJSON(in.Manifest)
	if err != nil {
		return nil, fmt.Errorf("names.json: %w", err)
	}

	// 1. The format version, before any other check (NAM-021, NAM-022).
	if root.Kind != KindObject || root.Get("format") == nil {
		return nil, errors.New("names.json: the manifest is not a JSON object with a format member")
	}
	if format := root.Get("format"); format.Kind != KindNumber || format.Text != supportedFormat {
		return nil, fmt.Errorf("names.json: format %s is not supported, the generator supports format %s",
			jsonText(format), supportedFormat)
	}

	// 2. The JSON Schemas of the manifest (NAM-004, NAM-013).
	if err := checkAgainstSchema(in); err != nil {
		return nil, err
	}

	m := decodeManifest(root)

	// 3. Names, references and the OSCAL release (NAM-003, NAM-012).
	if err := checkNamesAndRelease(m, release); err != nil {
		return nil, err
	}

	// 4. The hash of the schema.
	sum := sha256.Sum256(in.Schema)
	if actual := hex.EncodeToString(sum[:]); actual != m.SchemaSHA256 {
		return nil, fmt.Errorf("the schema has the wrong sha256: the manifest records %s, the schema file has %s",
			m.SchemaSHA256, actual)
	}
	return m, nil
}

func jsonText(v *Value) string {
	switch v.Kind {
	case KindString:
		return fmt.Sprintf("%q", v.Text)
	case KindNumber:
		return v.Text
	case KindBool:
		return fmt.Sprint(v.Bool)
	case KindNull:
		return "null"
	default:
		return "(structured value)"
	}
}

func checkAgainstSchema(in Inputs) error {
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(in.ManifestSchema))
	if err != nil {
		return fmt.Errorf("names.schema.json: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(manifestSchemaID, schemaDoc); err != nil {
		return fmt.Errorf("names.schema.json: %w", err)
	}
	compiled, err := compiler.Compile(manifestSchemaID)
	if err != nil {
		return fmt.Errorf("names.schema.json: %w", err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(in.Manifest))
	if err != nil {
		return fmt.Errorf("names.json: %w", err)
	}
	err = compiled.Validate(instance)
	if err == nil {
		return nil
	}
	var verr *jsonschema.ValidationError
	if !errors.As(err, &verr) {
		return fmt.Errorf("names.json: %w", err)
	}
	printer := message.NewPrinter(language.English)
	var problems []error
	var collect func(*jsonschema.ValidationError)
	collect = func(e *jsonschema.ValidationError) {
		if len(e.Causes) == 0 {
			problems = append(problems, fmt.Errorf("names.json at /%s: %s",
				strings.Join(e.InstanceLocation, "/"), e.ErrorKind.LocalizedString(printer)))
			return
		}
		for _, c := range e.Causes {
			collect(c)
		}
	}
	collect(verr)
	return errors.Join(problems...)
}

// decodeManifest reads a manifest that passed its JSON Schema.
func decodeManifest(root *Value) *Manifest {
	m := &Manifest{
		Release:      root.Get("oscal-release").String(),
		SchemaSHA256: root.Get("schema").Get("sha256").String(),
	}
	for _, ev := range root.Get("types").Elems {
		e := &Entry{
			Name:      ev.Get("name").String(),
			Kind:      ev.Get("kind").String(),
			BodyField: ev.Get("body-field").String(),
			Item:      ev.Get("item").String(),
		}
		for _, s := range ev.Get("sites").Elems {
			e.Sites = append(e.Sites, s.Text)
		}
		if members := ev.Get("members"); members != nil {
			for _, s := range members.Elems {
				e.Members = append(e.Members, s.Text)
			}
		}
		if variants := ev.Get("variants"); variants != nil {
			for _, vv := range variants.Elems {
				e.Variants = append(e.Variants, Variant{Type: vv.Get("type").String(), Property: vv.Get("property").String()})
			}
		}
		if closed := ev.Get("closed"); closed != nil {
			e.Closed = closed.Bool
		}
		m.Entries = append(m.Entries, e)
	}
	return m
}

func checkNamesAndRelease(m *Manifest, release string) error {
	var problems []error
	byName := map[string]*Entry{}
	for _, e := range m.Entries {
		if prev, dup := byName[e.Name]; dup {
			problems = append(problems, fmt.Errorf("the name %s is the name of more than one entry (kinds %s and %s)",
				e.Name, prev.Kind, e.Kind))
			continue
		}
		byName[e.Name] = e
	}
	ref := func(owner *Entry, what, name string) {
		if byName[name] == nil {
			problems = append(problems, fmt.Errorf("entry %s: %s %s is not the name of an entry", owner.Name, what, name))
		}
	}
	for _, e := range m.Entries {
		for _, v := range e.Variants {
			ref(e, "the branch type", v.Type)
		}
		for _, name := range e.Members {
			ref(e, "the document member", name)
		}
		if e.Item != "" {
			ref(e, "the item type", e.Item)
		}
	}
	if m.Release != release {
		problems = append(problems, fmt.Errorf("the manifest describes OSCAL release %s, the pin has release %s",
			m.Release, release))
	}
	return errors.Join(problems...)
}

// ReadInputs reads the three input files of release from the checked archive files.
func ReadInputs(fsys fs.FS, release string) (Inputs, error) {
	read := func(name string) ([]byte, error) {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("read %s from the archive: %w", name, err)
		}
		return data, nil
	}
	var in Inputs
	var err error
	if in.Manifest, err = read("manifest/" + release + "/names.json"); err != nil {
		return Inputs{}, err
	}
	if in.ManifestSchema, err = read("manifest/names.schema.json"); err != nil {
		return Inputs{}, err
	}
	if in.Schema, err = read("schemas/" + release + "/oscal_complete_schema.json"); err != nil {
		return Inputs{}, err
	}
	return in, nil
}
