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

package oscal

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/conformance"
	"github.com/cairn-proofs/oscal-bindings-go/internal/followup"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// validCorpusDocuments returns the name and the bytes of each .json file in documents/valid of the conformance corpus
// of the pinned archive.
func validCorpusDocuments(t testing.TB) map[string][]byte {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := conformance.LoadCorpus(archive, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join(corpus.Dir, "documents", "valid", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("the corpus has no valid JSON document")
	}
	docs := map[string][]byte{}
	for _, p := range paths {
		if _, ok := followup.Documents[filepath.Join("documents", "valid", filepath.Base(p))]; ok {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		docs[filepath.Base(p)] = data
	}
	return docs
}

// encodeDocument returns the compact form of the encoder for doc.
func encodeDocument(doc OscalDocument) ([]byte, error) {
	return render(false, func(e *encoder) { encodeOscalDocument(e, doc) })
}

func TestValidCorpusDocuments(t *testing.T) { // JCD-001, JCD-006, JCD-007
	for name, data := range validCorpusDocuments(t) {
		t.Run(name, func(t *testing.T) {
			first, err := parseDocument(data)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}

			// The decoder result, encoded and decoded again, equals the first result.
			compact, err := encodeDocument(first)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			second, err := parseDocument(compact)
			if err != nil {
				t.Fatalf("parse of the encoder output: %v", err)
			}
			if !reflect.DeepEqual(first, second) {
				t.Error("the value decoded from the encoder output differs from the first value")
			}

			// The pretty form holds the same document.
			pretty, err := render(true, func(e *encoder) { encodeOscalDocument(e, first) })
			if err != nil {
				t.Fatalf("encode pretty: %v", err)
			}
			cp, err := canonical.JSON(pretty)
			if err != nil {
				t.Fatal(err)
			}
			cc, err := canonical.JSON(compact)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(cp, cc) {
				t.Error("the pretty form and the compact form have different canonical forms")
			}

			// json.Unmarshal into the typed wrapper equals the result of the parse path.
			wrapper := reflect.New(reflect.TypeOf(first).Elem())
			if err := json.Unmarshal(data, wrapper.Interface()); err != nil {
				t.Fatalf("json.Unmarshal: %v", err)
			}
			if !reflect.DeepEqual(wrapper.Interface(), first) {
				t.Error("json.Unmarshal into the wrapper differs from the result of the parse path")
			}

			// json.Marshal writes a document that has the canonical form of the compact output.
			marshaled, err := json.Marshal(first)
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			cm, err := canonical.JSON(marshaled)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(cm, cc) {
				t.Error("json.Marshal and the compact encoder output have different canonical forms")
			}
		})
	}
}

// FuzzParseDocument checks the parse path and the encoder on arbitrary input. For each input, the parse path and Valid
// must not panic, and Valid must be true exactly when the parse path accepts the input [OPS-004]. For each accepted
// input, the encoder must give no error, and the parse path must accept the encoder output and decode it to an equal
// value [JCD-001, JCD-005].
func FuzzParseDocument(f *testing.F) {
	for _, data := range validCorpusDocuments(f) {
		f.Add(data)
	}
	f.Add([]byte(minimalCatalog))
	f.Add([]byte(minimalProfile))
	f.Add([]byte(`{}`))
	f.Add([]byte(``))
	f.Fuzz(func(t *testing.T, data []byte) {
		first, err := parseDocument(data)
		if Valid(data) != (err == nil) {
			t.Fatalf("Valid = %t, but the parse path gave the error %v", Valid(data), err)
		}
		if err != nil {
			if first != nil {
				t.Fatalf("a document and an error: %v", err)
			}
			return
		}
		compact, err := encodeDocument(first)
		if err != nil {
			t.Fatalf("the encoder failed for an accepted input: %v", err)
		}
		second, err := parseDocument(compact)
		if err != nil {
			t.Fatalf("the parse path rejected the encoder output: %v\noutput: %s", err, compact)
		}
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("the value decoded from the encoder output differs\ninput:  %s\noutput: %s", data, compact)
		}
	})
}
