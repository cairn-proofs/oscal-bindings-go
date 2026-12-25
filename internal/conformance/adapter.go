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

package conformance

import (
	"encoding/json"
	"errors"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// ErrNotImplemented is the error that an adapter method returns for an operation that the binding does not implement.
// A case whose adapter method returns it is not run.
var ErrNotImplemented = errors.New("conformance: operation not implemented")

// Input is the input of a case. The runner fills each field, so that the adapter never reads or decodes a file.
type Input struct {
	// Form is the input-form of the case: the empty string, "bytes" or "path". It tells the adapter which of the
	// other fields to give to the binding.
	Form string
	// Text is the content of the input file as text.
	Text string
	// Bytes is the content of the input file. It is not decoded.
	Bytes []byte
	// Path is the path of the input file.
	Path string
}

// Resolve reads the target of one URI for the resolver that the runner builds from the resolver table of a case.
type Resolve func(uri string) (data []byte, retrievalURI string, err error)

// FacadeResult is what a facade gives for a case.
type FacadeResult struct {
	// Wrapper, Body and Metadata are the JSON of the wrapper, of the body and of the metadata.
	Wrapper, Body, Metadata json.RawMessage
	// OSCALVersion is the OSCAL version, as a string.
	OSCALVersion string
	// BodyID is the identifier of the body, as a string.
	BodyID string
}

// Adapter translates between the corpus and the binding. There is one method for each operation of the corpus README.
// The four methods whose names start with YAML are for the operations whose names start with "yaml-". A method returns
// ErrNotImplemented when the binding does not implement the operation. For an error situation, a method returns an error that carries a category, as the contract defines.
type Adapter interface {
	// RoundTrip parses the input with the generic parser, and with the typed parser of documentType. It returns the
	// JSON that the serialization of the generic parse gives, the result of the non-raising validity check, and the
	// error of either parse.
	RoundTrip(in Input, documentType string) (serialized []byte, valid bool, err error)
	// Parse parses the input with the generic parser. It returns the result of the non-raising validity check, and
	// the error of the parse.
	Parse(in Input) (valid bool, err error)
	// ParseTyped parses text with the typed parser of documentType.
	ParseTyped(text, documentType string) error
	// ParseFile parses the file at path.
	ParseFile(path string) error
	// ParseReport parses the input with the generic parse-report operation of its form: the bytes for the form
	// "bytes", and the text otherwise. It returns the JSON of the report, the structured entries of the report, and
	// the error of the parse.
	ParseReport(in Input) (document []byte, failures []oscalerr.Failure, err error)
	// ParseReportFile parses the file at path with the parse-report operation, and returns its report.
	ParseReportFile(path string) (document []byte, failures []oscalerr.Failure, err error)
	// ParseReportTyped parses text with the parse-report operation of documentType, and returns its report.
	ParseReportTyped(text, documentType string) (document []byte, failures []oscalerr.Failure, err error)
	// YAMLRoundTrip parses the input with the YAML parse operation of its form: the bytes for the form "bytes", the file
	// at the path for the form "path", and the text otherwise. It returns the JSON that the JSON serialization of the
	// result gives, the YAML that the YAML serialization of the result gives, and the error of the parse.
	YAMLRoundTrip(in Input) (serializedJSON, serializedYAML []byte, err error)
	// YAMLParse parses the input with the YAML parse operation of its form: the bytes for the form "bytes", and the
	// text otherwise. It returns the error of the parse.
	YAMLParse(in Input) error
	// YAMLParseFile parses the file at path with the YAML parse-from-file operation.
	YAMLParseFile(path string) error
	// YAMLParseTyped parses text with the typed YAML parser of documentType.
	YAMLParseTyped(text, documentType string) error
	// YAMLParseReport parses the input with the YAML parse-report operation of its form: the bytes for the form
	// "bytes", and the text otherwise. It returns the JSON of the report, the structured entries of the report, and
	// the error of the parse.
	YAMLParseReport(in Input) (document []byte, failures []oscalerr.Failure, err error)
	// YAMLParseReportFile parses the file at path with the YAML parse-report operation, and returns its report.
	YAMLParseReportFile(path string) (document []byte, failures []oscalerr.Failure, err error)
	// YAMLParseReportTyped parses text with the YAML parse-report operation of documentType, and returns its report.
	YAMLParseReportTyped(text, documentType string) (document []byte, failures []oscalerr.Failure, err error)
	// AssessmentPeriod parses text, wraps the result in the document facade and requests the assessment period.
	// A bound is nil when the facade returns no datetime for it.
	AssessmentPeriod(text string) (start, end *string, err error)
	// ValidateElement validates text against elementType. An invalid element is a result, not an error. The limit is
	// the name of the limit that the result identifies, or the empty string.
	ValidateElement(text, elementType string) (valid bool, failures []oscalerr.Failure, limit string, err error)
	// ElementTypes returns the supported element types.
	ElementTypes() ([]string, error)
	// BuildResource builds a resource from arguments, and returns its JSON.
	BuildResource(arguments json.RawMessage) ([]byte, error)
	// BuildHash builds a hash from arguments, and returns its JSON.
	BuildHash(arguments json.RawMessage) ([]byte, error)
	// BuildRlink builds an rlink from arguments, and returns its JSON.
	BuildRlink(arguments json.RawMessage) ([]byte, error)
	// Facade builds the document facade from the input, as the input form states, and returns what the README
	// reads through it.
	Facade(in Input) (FacadeResult, error)
	// ResolveImport resolves the import reference at reference. A nil baseURI is no base URI. It returns the JSON of
	// the target and its base URI, where nil is no base URI.
	ResolveImport(text, reference string, baseURI *string, resolve Resolve) (target []byte, targetBaseURI *string, err error)
	// ResolveDocumentLink resolves the document link at reference, with the form of ResolveImport.
	ResolveDocumentLink(text, reference string, baseURI *string, resolve Resolve) (target []byte, targetBaseURI *string, err error)
	// ResolveProfile resolves the profile at text to a catalog. A nil baseURI is no base URI. The timestamp is the
	// last-modified text of the result. The method returns the JSON of the catalog.
	ResolveProfile(text string, baseURI *string, resolve Resolve, timestamp string) (catalog []byte, err error)
	// ResolveLink returns the JSON of the back-matter resource that the link at reference names.
	ResolveLink(text, reference string) (resource []byte, err error)
	// CheckRemoteConstraints checks the constraints that read another document. A nil baseURI is no base URI. strict
	// selects the error of the first unresolved link. It returns the failures of the remote index entries.
	CheckRemoteConstraints(text string, baseURI *string, resolve Resolve, strict bool) (failures []oscalerr.Failure, err error)
}
