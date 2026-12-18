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

// SerializeOption changes the output of [Serialize]. Make an option with [Compact].
type SerializeOption func(*serializeOptions)

// serializeOptions holds the settings that the options of [Serialize] change.
type serializeOptions struct {
	compact bool
}

// Compact returns the option that makes [Serialize] write the compact form [SER-003]. The compact form has no white
// space outside strings.
func Compact() SerializeOption {
	return func(o *serializeOptions) { o.compact = true }
}

// Serialize writes doc as OSCAL JSON [SER-003]. The default output is the pretty form: each member and each item is on
// its own line, with two spaces of indent for each level. The option [Compact] selects the compact form. Both forms hold
// the same document. A document that [Parse] read has, in its canonical form, the canonical form of the input [SER-004].
//
// A nil option is ignored. A nil document, and a value that no OSCAL JSON text can represent, give an error and no output. The error has no
// category. The limit json-depth applies to the output.
func Serialize(doc OscalDocument, opts ...SerializeOption) ([]byte, error) {
	var options serializeOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	return render(!options.compact, func(e *encoder) { encodeOscalDocument(e, doc) })
}
