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

// Package schemacheck checks a tree of internal/jsontree against the complete OSCAL JSON Schema of the pinned spec
// artifact and gives the failure entries of the contract.
//
// The package holds a copy of oscal_complete_schema.json and a copy of names.json. Each copy has the bytes of its
// file in the pinned archive [SCC-001]. A pin move copies the two files again. See DEVELOPING.md. The check applies the
// corrections of [PRS-028], [PRS-032] and [PRS-033] to the decoded schema in memory, and the bytes of the copy do not
// change.
//
// The requirements of this package are in openspec/specs/schema-conformance/spec.md.
package schemacheck

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"

	_ "embed"
)

// schemaJSON is the copy of oscal_complete_schema.json of the pinned archive [SCC-001].
//
//go:embed oscal_complete_schema.json
var schemaJSON []byte

// namesJSON is the copy of names.json of the pinned archive [SCC-001].
//
//go:embed names.json
var namesJSON []byte

// schemaResource is the name of the schema in the compiler of the library.
const schemaResource = "oscal_complete_schema.json"

// checker holds the compiled schemas. Its methods are safe for concurrent use.
type checker struct {
	model *model
	// wrappers maps the index N of #/oneOf/N to the compiled schema of that wrapper.
	wrappers map[int]*jsonschema.Schema
	// schema is the raw schema, for the pointers of the keywords.
	schema any
	// elements maps an element-type name to the compiled schema of the type [SCC-006].
	elements map[string]*elementSchema
	// requiredMembers holds the members that the corrections of [PRS-032] added to an anyOf branch.
	requiredMembers map[requiredMember]struct{}
	// dateTime is the compiled DateTimeWithTimezoneDatatype definition.
	dateTime *jsonschema.Schema
	// datePattern and dateTimePattern are the compiled date patterns of [PRS-028].
	datePattern     jsonschema.Regexp
	dateTimePattern jsonschema.Regexp
}

// loaded compiles the schema on first use and keeps the result. A failure is a bug of the binding, because the
// copies are the pinned files, so it panics.
var loaded = sync.OnceValue(func() *checker {
	ck, err := load(schemaJSON, namesJSON)
	if err != nil {
		panic("schemacheck: " + err.Error())
	}
	return ck
})

func load(schemaBytes, namesBytes []byte) (*checker, error) {
	m, err := readModel(namesBytes)
	if err != nil {
		return nil, err
	}
	raw, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaBytes))
	if err != nil {
		return nil, fmt.Errorf("read the schema: %w", err)
	}
	if err := resolveListBranches(raw, m); err != nil {
		return nil, err
	}
	added, datePattern, dateTimePattern, err := correctSchema(raw)
	if err != nil {
		return nil, err
	}
	compiler := jsonschema.NewCompiler()
	registerFormats(compiler)
	engine := patternEngine(datePattern, dateTimePattern)
	compiler.UseRegexpEngine(engine)
	if err := compiler.AddResource(schemaResource, raw); err != nil {
		return nil, fmt.Errorf("add the schema: %w", err)
	}
	dateRegexp, err := engine(datePattern)
	if err != nil {
		return nil, fmt.Errorf("compile DateDatatype: %w", err)
	}
	dateTimeRegexp, err := engine(dateTimePattern)
	if err != nil {
		return nil, fmt.Errorf("compile DateTimeWithTimezoneDatatype: %w", err)
	}
	ck := &checker{
		model:           m,
		wrappers:        map[int]*jsonschema.Schema{},
		schema:          raw,
		requiredMembers: added,
		datePattern:     dateRegexp,
		dateTimePattern: dateTimeRegexp,
	}
	dateTime, err := compiler.Compile(schemaResource + "#/definitions/DateTimeWithTimezoneDatatype")
	if err != nil {
		return nil, fmt.Errorf("compile DateTimeWithTimezoneDatatype: %w", err)
	}
	ck.dateTime = dateTime
	for _, n := range m.wrappers {
		compiled, err := compiler.Compile(schemaResource + "#/oneOf/" + strconv.Itoa(n))
		if err != nil {
			return nil, fmt.Errorf("compile the wrapper %d: %w", n, err)
		}
		ck.wrappers[n] = compiled
	}
	if err := ck.compileElements(compiler); err != nil {
		return nil, err
	}
	return ck, nil
}

// IsDateTimeWithTimezone reports whether s conforms to DateTimeWithTimezoneDatatype of the vendored schema.
func IsDateTimeWithTimezone(s string) bool {
	return loaded().dateTime.Validate(s) == nil
}

// Check checks root against the schema and applies the major number rule [PRS-026]. It returns nil for a tree that
// conforms to the schema and whose declared version has no other major number than the active release. For another
// tree it returns an error of internal/oscalerr: a parse error that carries the failure entries, or a parse error with
// no entries when the input names no document type.
//
// The entry of the major number rule is at the oscal-version of the metadata. It joins the entries of the schema in the
// order of their locations. When the schema has a fault at the same location, that entry stays and the entry of the
// rule is not added.
func Check(root jsontree.Value) error {
	return check(root, requirementDepartures())
}

// check is Check with the requirement index that gives the departures of [PRS-030]. A test gives a map of its own.
func check(root jsontree.Value, index requirementIndex) error {
	ck := loaded()
	n, err := ck.selectWrapper(root)
	if err != nil {
		return err
	}
	rule, ruleFound := versionFault(root)
	verr := ck.wrappers[n].Validate(convert(root))
	if verr == nil {
		if !ruleFound {
			return nil
		}
		return oscalerr.NewValidationError([]oscalerr.Failure{versionFailure(rule, index)})
	}
	var ve *jsonschema.ValidationError
	if !errors.As(verr, &ve) {
		panic(fmt.Sprintf("schemacheck: the library gave an error that is not a validation error: %v", verr))
	}
	b := &builder{
		ck:        ck,
		root:      root,
		index:     index,
		seenValue: map[string]bool{},
		seenName:  map[string]bool{},
	}
	b.walk(ve)
	if ruleFound {
		b.addFault(withVersionDeparture(rule, index), "")
	}
	return oscalerr.NewValidationError(b.failures())
}

// selectWrapper finds the index N of the wrapper #/oneOf/N that the root key of the input names [PRS-013].
func (ck *checker) selectWrapper(root jsontree.Value) (int, error) {
	found := ck.documentKeys(root)
	switch len(found) {
	case 0:
		return 0, oscalerr.NewParseError("input names no OSCAL document type")
	case 1:
		return ck.model.wrappers[found[0]], nil
	}
	return 0, oscalerr.NewValidationError([]oscalerr.Failure{{
		Location: jsontree.Path(nil).String(),
		Message:  "input names more than one OSCAL document type: " + strings.Join(found, ", "),
	}})
}

// documentKeys lists the members of root whose key is the body field of a document type.
func (ck *checker) documentKeys(root jsontree.Value) []string {
	obj, _ := root.(jsontree.Object)
	var found []string
	for _, m := range obj {
		if _, ok := ck.model.wrappers[m.Key]; ok {
			found = append(found, m.Key)
		}
	}
	return found
}

// entries builds the failure entries of a failed validation. The locations of the library are in the value that it
// validated. The steps of prefix lead from root to that value.
func (ck *checker) entries(root jsontree.Value, prefix []string, ve *jsonschema.ValidationError) []oscalerr.Failure {
	b := &builder{ck: ck, root: root, prefix: prefix, seenValue: map[string]bool{}, seenName: map[string]bool{}}
	b.walk(ve)
	return b.failures()
}

// resolveListBranches finds the branch of each single-or-many property whose type is array.
func resolveListBranches(raw any, m *model) error {
	for pointer, h := range m.holders {
		if h.kind != kindSingleOrMany {
			continue
		}
		found := -1
		for i := range 2 {
			branch, _ := lookup(raw, pointer+"/anyOf/"+strconv.Itoa(i)).(map[string]any)
			if branch["type"] == "array" {
				found = i
			}
		}
		if found < 0 {
			return fmt.Errorf("the single-or-many property %s has no branch of type array", pointer)
		}
		h.listBranch = found
		m.holders[pointer] = h
	}
	return nil
}

// lookup resolves a pointer that starts with "#" in the raw schema. It returns nil when the pointer does not resolve.
func lookup(raw any, pointer string) any {
	cur := raw
	for tok := range strings.SplitSeq(strings.TrimPrefix(strings.TrimPrefix(pointer, "#"), "/"), "/") {
		if tok == "" {
			continue
		}
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		switch c := cur.(type) {
		case map[string]any:
			cur = c[tok]
		case []any:
			i, err := strconv.Atoi(tok)
			if err != nil || i < 0 || i >= len(c) {
				return nil
			}
			cur = c[i]
		default:
			return nil
		}
	}
	return cur
}
