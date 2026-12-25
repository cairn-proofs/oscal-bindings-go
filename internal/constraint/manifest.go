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

// Package constraint applies the constraint manifest of the pinned spec artifact to a JSON tree that passed the schema
// check [CEV-002]. It reads the entries from a copy of the manifest [CEV-001], runs the document context queries of
// each entry, and gives the failures in the order of their locations [CEV-004].
//
// The code has the steps of the Dafny specification of the contract store [design decision 2]: the context nodes of an
// entry, the target nodes of each context node, one node once, and one function for each group of kinds. The package
// uses the document context queries for a document, and the element context queries of a type for an element
// [CEV-010].
//
// The requirements of this package are in openspec/specs/constraint-evaluation/spec.md.
package constraint

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sync"

	"github.com/cairn-proofs/oscal-bindings-go/internal/iregexp"
	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
)

// manifestJSON is a byte copy of manifest/<release>/constraints.json of the pinned archive [CEV-001]. A test compares it
// with the archive. A pin move copies the file again.
//
//go:embed constraints.json
var manifestJSON []byte

// Kind is the kind of an entry of the manifest.
type Kind string

// The seven kinds of the pinned manifest.
const (
	AllowedValues  Kind = "allowed-values"
	HasCardinality Kind = "has-cardinality"
	IsUnique       Kind = "is-unique"
	Index          Kind = "index"
	IndexHasKey    Kind = "index-has-key"
	Expect         Kind = "expect"
	Matches        Kind = "matches"
)

// KeyField is a key field of an entry [CNS-012].
type KeyField struct {
	// Query runs on an array that holds the target node.
	Query query.Query
	// HasPrefix is true when the key field has a prefix. A value that does not start with it is null.
	HasPrefix bool
	Prefix    string
}

// Remote holds the queries of the member remote of an index entry [CNS-027].
type Remote struct {
	// Link selects the link objects of a document that hold a target of the index. It runs on an array that holds only
	// the context node. The first step $[0] denotes that context node.
	Link query.Query
	// LinkTexts are the query texts of Link. The reference table test compares them with the document link table.
	LinkTexts []string
	// Target selects the nodes that give the remote keys. It runs on an array that holds only the value of the root key
	// of a target. The first step $[0] denotes that value.
	Target query.Query
}

// Entry is an entry of the manifest, with its queries compiled. The fields that a kind does not use are zero.
type Entry struct {
	Kind Kind
	// ID is the id of the entry. It is empty for an entry that has none. Such an entry gives no failure [CEV-003].
	ID string
	// Departure is the id of the departure of the contract from OSCAL [PRS-029], "D-" and three digits. It is empty
	// for an entry that has none.
	Departure string
	// Partial is true for an index entry or an index-has-key entry whose index has a part in another document.
	Partial   bool
	IndexName string
	// Remote holds the queries of the member remote. It is nil for an entry that has no remote member.
	Remote *Remote
	// RemoteKeys holds the keys that the resolved targets give for the index of this entry. Only CheckRemote fills this
	// field. It is nil for an entry of the manifest, and for an entry that is not of the kind index [CNS-029].
	RemoteKeys map[string]struct{}

	AllowOther bool
	Values     []string
	valueSet   map[string]struct{}

	HasMin, HasMax       bool
	MinOccurs, MaxOccurs int

	// Context holds the document context queries. It is nil when the entry has none, and the entry then has no context
	// node [CEV-003].
	Context query.Query
	// ContextTexts are the texts of the queries of Context. Check runs the distinct texts of all entries in one read of
	// the tree [CEV-009]. An entry with no texts runs Context on its own.
	ContextTexts []string
	// ElementTexts maps an element-type name to the element context queries of that type. The queries compile only when
	// ElementEntries builds the entries of the type [CEV-010].
	ElementTexts map[string][]string
	Target       query.Query
	KeyFields    []KeyField
	Test         query.Query
	Pattern      *regexp.Regexp
}

// lists reports whether the entry lists the value.
func (e *Entry) lists(value string) bool {
	_, ok := e.valueSet[value]
	return ok
}

// rawEntry is the JSON form of an entry.
type rawEntry struct {
	ID         string `json:"id"`
	Kind       Kind   `json:"kind"`
	IndexName  string `json:"index-name"`
	Departure  string `json:"departure"`
	Partial    bool   `json:"partial"`
	AllowOther bool   `json:"allow-other"`
	Values     []string
	MinOccurs  *int `json:"min-occurs"`
	MaxOccurs  *int `json:"max-occurs"`
	Context    struct {
		Document []string            `json:"document"`
		Elements map[string][]string `json:"elements"`
	} `json:"context"`
	Target    []string `json:"target"`
	KeyFields []struct {
		Target []string `json:"target"`
		Prefix *string  `json:"prefix"`
	} `json:"key-fields"`
	Test    string `json:"test"`
	Pattern string `json:"pattern"`
	// Remote is the member remote of an index entry. The code accepts it only on an index entry [CNS-027].
	Remote *struct {
		Link   []string `json:"link"`
		Target []string `json:"target"`
	} `json:"remote"`
}

var (
	entriesOnce sync.Once
	entries     []Entry
)

// departurePattern is the form of a departure of the contract from OSCAL [PRS-029].
var departurePattern = regexp.MustCompile(`^D-[0-9]{3}$`)

// Entries returns the entries of the copy of the manifest, in the order of the manifest. It builds them once. The caller
// must not change them. A failure of the build is a bug of the binding or a manifest that this code does not know, so it
// panics [design decision 1].
func Entries() []Entry {
	entriesOnce.Do(func() { entries = buildEntries(manifestJSON) })
	return entries
}

// buildEntries reads the entries of a manifest. It panics when a query or a pattern does not compile, and for a kind or
// a format that it does not know.
func buildEntries(data []byte) []Entry {
	var manifest struct {
		Format  int        `json:"format"`
		Entries []rawEntry `json:"entries"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		panic(fmt.Sprintf("constraint: the manifest is not valid JSON: %v", err))
	}
	if manifest.Format != 1 {
		panic(fmt.Sprintf("constraint: the manifest has format %d, and this code reads format 1", manifest.Format))
	}
	out := make([]Entry, 0, len(manifest.Entries))
	for i, raw := range manifest.Entries {
		out = append(out, buildEntry(i, raw))
	}
	return out
}

func buildEntry(i int, raw rawEntry) Entry {
	e := Entry{
		Kind:      raw.Kind,
		ID:        raw.ID,
		Partial:   raw.Partial,
		IndexName: raw.IndexName,
		Departure: raw.Departure,
	}
	if raw.Departure != "" && !departurePattern.MatchString(raw.Departure) {
		panic(fmt.Sprintf("constraint: entry %d has the departure %q, which is not D- and three digits", i,
			raw.Departure))
	}
	if raw.Remote != nil {
		if raw.Kind != Index {
			panic(fmt.Sprintf("constraint: entry %d has the member remote on the kind %q", i, raw.Kind))
		}
		e.Remote = &Remote{
			Link:      compile(i, "remote.link", raw.Remote.Link),
			LinkTexts: raw.Remote.Link,
			Target:    compile(i, "remote.target", raw.Remote.Target),
		}
	} else if raw.Kind == Index && raw.Partial {
		// A partial index has a part in another document. Without a remote member, no operation can complete it.
		panic(fmt.Sprintf("constraint: entry %d is a partial index and has no member remote", i))
	}
	switch raw.Kind {
	case AllowedValues:
		e.AllowOther, e.Values = raw.AllowOther, raw.Values
		e.valueSet = make(map[string]struct{}, len(raw.Values))
		for _, v := range raw.Values {
			e.valueSet[v] = struct{}{}
		}
	case HasCardinality:
		if raw.MinOccurs != nil {
			e.HasMin, e.MinOccurs = true, *raw.MinOccurs
		}
		if raw.MaxOccurs != nil {
			e.HasMax, e.MaxOccurs = true, *raw.MaxOccurs
		}
	case IsUnique, Index, IndexHasKey, Expect, Matches:
	default:
		panic(fmt.Sprintf("constraint: entry %d has the kind %q, and this code does not know it", i, raw.Kind))
	}
	if len(raw.Context.Document) > 0 {
		e.Context = compile(i, "context.document", raw.Context.Document)
		e.ContextTexts = raw.Context.Document
	}
	e.ElementTexts = raw.Context.Elements
	e.Target = compile(i, "target", raw.Target)
	for _, kf := range raw.KeyFields {
		f := KeyField{Query: compile(i, "key-fields.target", kf.Target)}
		if kf.Prefix != nil {
			f.HasPrefix, f.Prefix = true, *kf.Prefix
		}
		e.KeyFields = append(e.KeyFields, f)
	}
	if raw.Kind == Expect {
		e.Test = compile(i, "test", []string{raw.Test})
	}
	if raw.Kind == Matches {
		re, err := iregexp.Compile(raw.Pattern)
		if err != nil {
			panic(fmt.Sprintf("constraint: entry %d has a pattern that does not compile: %v", i, err))
		}
		e.Pattern = re
	}
	return e
}

func compile(i int, member string, texts []string) query.Query {
	q, err := query.Compile(texts...)
	if err != nil {
		panic(fmt.Sprintf("constraint: entry %d, member %s: %v", i, member, err))
	}
	return q
}

var elementEntries sync.Map // maps an element-type name to its []Entry

// ElementEntries returns the entries that apply to an element of the type typeName [CEV-010]. An entry of each kind
// applies when it has element context queries for the type [CNS-018]. An index holds the keys of the target nodes in
// the element, so an index entry and an index-has-key entry of the type apply as the other entries do. In the result,
// the context queries of an entry are those of the type. The entries are in the order of the manifest. The function builds
// the list of a type on its first use and keeps it, so the queries of a type that no caller uses never compile. The
// caller must not change the entries. It panics when an element query does not compile.
func ElementEntries(typeName string) []Entry {
	if cached, ok := elementEntries.Load(typeName); ok {
		return cached.([]Entry)
	}
	built := buildElementEntries(Entries(), typeName)
	if _, _, known := schemacheck.ElementInfo(typeName); !known {
		return built // a name that is not an element type is not kept, so the cache has a bounded size
	}
	actual, _ := elementEntries.LoadOrStore(typeName, built)
	return actual.([]Entry)
}

// buildElementEntries copies the entries that apply to the type and sets their context to the element queries.
func buildElementEntries(all []Entry, typeName string) []Entry {
	var out []Entry
	for i, e := range all {
		texts := e.ElementTexts[typeName]
		if len(texts) == 0 {
			continue
		}
		e.Context = compile(i, "context.elements."+typeName, texts)
		e.ContextTexts = texts
		out = append(out, e)
	}
	return out
}
