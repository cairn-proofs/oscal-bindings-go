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
	"github.com/cairn-proofs/oscal-bindings-go/internal/reference"
	"github.com/cairn-proofs/oscal-bindings-go/internal/yamljson"
)

// init turns on the YAML targets of the resolve operations of oscal/v1: [oscal.ResolveImport], [oscal.ResolveDocumentLink],
// [oscal.CheckRemoteConstraints] and [oscal.ResolveProfile] read a target that is not JSON through [Parse]'s conversion
// of YAML to JSON [ROP-012]. oscal/v1 does not import this package, so a program that imports only oscal/v1 links no
// YAML code.
func init() {
	reference.SetYAML(yamljson.Convert)
}
