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

package yaml_test

import (
	"fmt"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
	"github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
)

// Read an OSCAL document from YAML. A plain scalar that looks like a number is a string where the schema says string.
func ExampleParse() {
	doc, err := yaml.Parse([]byte(`catalog:
  uuid: 11111111-1111-4111-8111-111111111111
  metadata:
    title: Example catalog
    last-modified: 2024-01-02T03:04:05Z
    version: 1.0
    oscal-version: 1.2.3
`))
	if err != nil {
		fmt.Println(err)
		return
	}
	if catalog, ok := doc.(*oscal.CatalogDocument); ok {
		fmt.Printf("%s, version %q\n", catalog.Catalog.Metadata.Title, catalog.Catalog.Metadata.Version)
	}
	// Output: Example catalog, version "1.0"
}

// Write an OSCAL document as YAML. Each string is double-quoted, so the output reads back to the same document.
func ExampleSerialize() {
	doc, err := oscal.ParseString(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "metadata": {` +
		`"title": "Example catalog", "last-modified": "2024-01-02T03:04:05Z", "version": "1.0", "oscal-version": "1.2.3"}}}`)
	if err != nil {
		fmt.Println(err)
		return
	}
	out, err := yaml.Serialize(doc)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print(string(out))
	// Output:
	// "catalog":
	//   "uuid": "11111111-1111-4111-8111-111111111111"
	//   "metadata":
	//     "title": "Example catalog"
	//     "last-modified": "2024-01-02T03:04:05Z"
	//     "version": "1.0"
	//     "oscal-version": "1.2.3"
}
