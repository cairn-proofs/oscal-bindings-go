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

package reference

// yamlToJSON is the conversion of a YAML target to JSON text when the program offers YAML, and nil otherwise. Only
// [SetYAML] writes it, and the package that offers YAML calls [SetYAML] from an init function, before any operation
// runs, so a read needs no lock.
var yamlToJSON func([]byte) ([]byte, error)

// SetYAML records convert as the conversion of a YAML target to the JSON text of the same value, and so turns on the
// YAML targets of the resolve operations [ROP-012]. convert returns an error of the category ErrParse for input that
// is not a YAML document, as [parseTarget] returns it unchanged. oscal/v1/yaml calls SetYAML from its init function, so
// a program that does not import that package offers no YAML. SetYAML is not safe for use while an operation of this
// package runs. A nil convert turns the YAML targets off.
func SetYAML(convert func([]byte) ([]byte, error)) { yamlToJSON = convert }
