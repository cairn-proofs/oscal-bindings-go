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
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// fuzzSeeds are the inputs of the unit tests, as seeds for FuzzParse.
func fuzzSeeds() []string {
	return []string{
		``, ` `, `null`, `true`, `false`, `0`, `-0`, `1.0`, `1e2`, `-1.5E+10`, `01`, `+1`, `1.`, `.5`, `NaN`, `-`, `1e`,
		`""`, `"a"`, `"\n"`, `"\"\\\/\b\f\n\r\t"`, `[]`, `{}`, `[1,]`, `{"a"}`, `'a'`, `"abc`,
		`[1.0, 1e2, -0]`, `{"b":1,"a":2}`, `{"a":[true]}`, `{} {}`, `[{"a":1},{"a":2}]`,
		`{"a":1,"a":2}`, `{"a":1,"b":2,"c":3,"a":4}`, `{"x":{"a":1,"a":2}}`,
		j(`{"a":1,"@u0061":2}`), j(`"@ud83d@ude00"`), j(`"@ud800"`), j(`"@ude00"`), j(`"@ud800@u0041"`),
		j(`"@ud800x@udc00"`), j(`"@u0000"`), j(`"@u12"`), j(`"@u12G4"`),
		"\xef\xbb\xbf{}", "\"a\xffb\"", "\"\xef\xbf\xbd\"", "\"a\xc3\"", "{\"a\xff\":1}", "[1,\xff2]", "{}\xff",
		"\"a\nb\"", "\n[]\n", "\f[]",
		strings.Repeat("[", MaxDepth) + strings.Repeat("]", MaxDepth),
		strings.Repeat("[", MaxDepth+1) + strings.Repeat("]", MaxDepth+1),
		strings.Repeat(`{"a":`, MaxDepth+1),
		strings.Repeat("[", MaxDepth) + "1[",
		"[01," + strings.Repeat("[", MaxDepth+1),
		strings.Repeat("[", MaxDepth+1) + "\xff",
		`{"a":1,"a":` + strings.Repeat("[", MaxDepth),
	}
}

// FuzzParse runs the reader on arbitrary bytes and checks four things:
//
//  1. The reader does not panic.
//  2. Each error is a parse error of the type *oscalerr.Error.
//  3. An input that the reader accepts is also valid for json.Valid. This finds a reader that accepts invalid JSON.
//  4. An input that the reader accepts is valid for utf8.Valid. This check is needed because json.Valid accepts
//     invalid UTF-8 inside a string.
func FuzzParse(f *testing.F) {
	for _, s := range fuzzSeeds() {
		f.Add([]byte(s))
	}
	archive := archiveFS(f)
	err := fs.WalkDir(archive, corpusDocuments, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".json") {
			return nil
		}
		data, err := fs.ReadFile(archive, path)
		if err != nil {
			return err
		}
		f.Add(data)
		return nil
	})
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		v, err := Parse(data)
		if err != nil {
			var oe *oscalerr.Error
			if !errors.As(err, &oe) || !errors.Is(err, oscalerr.ErrParse) {
				t.Fatalf("error %v (%T) is not a parse error of type *oscalerr.Error", err, err)
			}
			if v != nil {
				t.Fatalf("a value and an error together: %v, %v", v, err)
			}
			return
		}
		if v == nil {
			t.Fatal("no value and no error")
		}
		if !json.Valid(data) {
			t.Fatalf("the reader accepted input that json.Valid rejects: %q", data)
		}
		if !utf8.Valid(data) {
			t.Fatalf("the reader accepted input that is not valid UTF-8: %q", data)
		}
	})
}
