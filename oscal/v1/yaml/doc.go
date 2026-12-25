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

// Package yaml reads an OSCAL document from YAML and writes an OSCAL document to YAML [YML-001].
//
// The package is a separate import path, so a program that imports only oscal/v1 does not link the YAML library
// [ROP-012]. It has the same operations as oscal/v1 for YAML text: [Parse], [ParseString] and [ParseFile] read a
// document, [ParseReport], [ParseReportString] and [ParseReportFile] read a document and return its constraint
// failures, the eight typed parsers such as [ParseCatalog] read a document of one type, the eight typed report forms
// such as [ParseCatalogReport] do the same and return the constraint failures, and [Serialize] writes a
// document. Each operation uses the types of oscal/v1, so a caller reads and checks the result as it does for JSON.
//
// # Reading
//
// A parse operation reads one YAML 1.2 document in UTF-8, and gives the JSON text of the value that the document
// holds to the parse operation of oscal/v1 with the same name. So the result and each error after the YAML read are
// the result and the errors of the JSON operation for that text [YML-005]. The schema decides the type of each
// scalar: a plain 1.0 at a string location is the string "1.0", and a quoted "443" at a number location is the number
// 443 [YML-004]. A tag, an alias or the key << adds no meaning [YML-009]. An alias is read at its own location.
//
// A fault of the YAML read gives an error in the category [oscal.ErrParse] with no entry, and a message with the line
// and the column of the fault when it has a position. The faults are input that is not UTF-8 or not well-formed YAML
// 1.2, a stream with no document or with more than one, a mapping key that is not a scalar, two keys with the same
// text in one mapping, and an alias inside its own anchored node. A scalar that matches no type of its location gives
// the entry of the schema check at that location [YML-010].
//
// # Valid YAML 1.2 that the package rejects
//
// The YAML library does not read all of YAML 1.2. Each of these inputs is valid YAML 1.2, and each gives an error in the
// category [oscal.ErrParse] with no entry: a directive, such as %YAML 1.2 or %FOO bar, and an anchor or alias name that
// holds a character that the library does not scan, such as a colon, or that holds a non-ASCII character. The library
// also reads a few inputs that are not well-formed YAML 1.2, such as a tab as indentation. The package does not work
// around these gaps. docs/yaml.md lists the test cases.
//
// # Writing
//
// [Serialize] writes the JSON value that [oscal.Serialize] gives for the document as one YAML document in block
// style, with two spaces for each level and the members in the order of the JSON value. Each string is
// double-quoted on one line, and each number and boolean is plain. The output reads back to an equal document.
//
// # Limits
//
// The read applies the limit json-depth to the mappings and the sequences, and the limits yaml-alias-nodes and
// yaml-alias-bytes to the content that aliases repeat. An input over a limit gives an error in the category
// [oscal.ErrParse] with the limit property. docs/limits.md documents each limit. The binding sets no limit on the bytes
// of the input.
//
// # Targets of the resolve operations
//
// Importing this package, also with the blank identifier, makes [oscal.ResolveImport], [oscal.ResolveDocumentLink],
// [oscal.CheckRemoteConstraints] and [oscal.ResolveProfile] read a target whose first byte selects YAML, and use an
// rlink or a base64 object with a YAML media type as a candidate [ROP-012]. A program that does not import this
// package gets no YAML target: the resolve operations act as an implementation that offers no YAML.
package yaml
