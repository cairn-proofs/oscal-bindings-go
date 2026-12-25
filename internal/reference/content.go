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

import (
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

type candidateKind int

const (
	rlinkCandidate candidateKind = iota
	base64Candidate
)

// hashValue is one hash of an rlink.
type hashValue struct {
	Algorithm string
	Value     string
}

// candidate is one rlink or base64 object of a resource [REF-006].
type candidate struct {
	kind      candidateKind
	href      string
	hashes    []hashValue
	base64    string
	mediaType string
}

// normalizedMediaType removes parameters, trims spaces and ignores case [REF-014].
func normalizedMediaType(mediaType string) string {
	if i := strings.IndexByte(mediaType, ';'); i >= 0 {
		mediaType = mediaType[:i]
	}
	return strings.ToLower(strings.TrimSpace(mediaType))
}

// isJSONMediaType reports whether mediaType is a JSON type [REF-014].
func isJSONMediaType(mediaType string) bool {
	normalized := normalizedMediaType(mediaType)
	return normalized == "application/json" || strings.HasSuffix(normalized, "+json")
}

// isYAMLMediaType reports whether mediaType is a YAML type [REF-014]. A resource has a candidate with a YAML type only
// when the program offers YAML, that is, when [SetYAML] has set the conversion of a YAML target [ROP-012].
func isYAMLMediaType(mediaType string) bool {
	normalized := normalizedMediaType(mediaType)
	return normalized == "application/yaml" || strings.HasSuffix(normalized, "+yaml")
}

// rlinkOf makes the candidate of one rlink object, with its hashes.
func rlinkOf(rlink jsontree.Object, mediaType string) candidate {
	c := candidate{kind: rlinkCandidate, href: stringMember(rlink, "href"), mediaType: mediaType}
	if value, ok := member(rlink, "hashes"); ok {
		if hashes, ok := value.(jsontree.Array); ok {
			for _, item := range hashes {
				if hash, ok := item.(jsontree.Object); ok {
					c.hashes = append(c.hashes, hashValue{
						Algorithm: stringMember(hash, "algorithm"),
						Value:     stringMember(hash, "value"),
					})
				}
			}
		}
	}
	return c
}

// candidates returns the candidates of resource in the order of [REF-006]: the rlink objects with no media type or a
// JSON type in document order, then the rlink objects with a YAML type in document order, then the base64 object with no
// media type, a JSON type or a YAML type. When the program offers no YAML ([ROP-012]), the candidates with a YAML type
// are left out, and the result is the rlink objects with no media type or a JSON type and the base64 object with no
// media type or a JSON type.
func candidates(resource jsontree.Object) []candidate {
	offersYAML := yamlToJSON != nil
	var out, yamlRlinks []candidate
	if value, ok := member(resource, "rlinks"); ok {
		if rlinks, ok := value.(jsontree.Array); ok {
			for _, item := range rlinks {
				rlink, ok := item.(jsontree.Object)
				if !ok {
					continue
				}
				mediaType := stringMember(rlink, "media-type")
				switch {
				case mediaType == "" || isJSONMediaType(mediaType):
					out = append(out, rlinkOf(rlink, mediaType))
				case offersYAML && isYAMLMediaType(mediaType):
					yamlRlinks = append(yamlRlinks, rlinkOf(rlink, mediaType))
				}
			}
		}
	}
	out = append(out, yamlRlinks...)
	if value, ok := member(resource, "base64"); ok {
		if object, ok := value.(jsontree.Object); ok {
			mediaType := stringMember(object, "media-type")
			if mediaType == "" || isJSONMediaType(mediaType) || (offersYAML && isYAMLMediaType(mediaType)) {
				out = append(out, candidate{
					kind:      base64Candidate,
					base64:    stringMember(object, "value"),
					mediaType: mediaType,
				})
			}
		}
	}
	return out
}

// firstCandidate returns the first candidate of resource, or false when it has none [REF-006].
func firstCandidate(resource jsontree.Object) (candidate, bool) {
	candidates := candidates(resource)
	if len(candidates) == 0 {
		return candidate{}, false
	}
	return candidates[0], true
}

// stringMember returns the string value of name in object, or the empty string.
func stringMember(object jsontree.Object, name string) string {
	value, ok := member(object, name)
	if !ok {
		return ""
	}
	s, _ := value.(jsontree.String)
	return string(s)
}

// base64Bytes decodes the base64 value of a resource [REF-007]. A CR or LF is invalid, because StdEncoding would skip
// it, and Strict requires zero pad bits.
func base64Bytes(resourceUUID string, c candidate) ([]byte, error) {
	invalid := func() ([]byte, error) {
		return nil, oscalerr.NewReferenceError(fmt.Sprintf(
			"the base64 value of the resource %q is not valid RFC 4648 base64", resourceUUID))
	}
	if strings.ContainsAny(c.base64, "\r\n") {
		return invalid()
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(c.base64)
	if err != nil {
		return invalid()
	}
	return decoded, nil
}

var hashAlgorithmNames = []string{
	"SHA-224", "SHA-256", "SHA-384", "SHA-512", "SHA3-224", "SHA3-256", "SHA3-384", "SHA3-512",
}

var hashAlgorithms = map[string]func([]byte) string{
	"SHA-224":  digestHex(func(b []byte) []byte { s := sha256.Sum224(b); return s[:] }),
	"SHA-256":  digestHex(func(b []byte) []byte { s := sha256.Sum256(b); return s[:] }),
	"SHA-384":  digestHex(func(b []byte) []byte { s := sha512.Sum384(b); return s[:] }),
	"SHA-512":  digestHex(func(b []byte) []byte { s := sha512.Sum512(b); return s[:] }),
	"SHA3-224": digestHex(func(b []byte) []byte { s := sha3.Sum224(b); return s[:] }),
	"SHA3-256": digestHex(func(b []byte) []byte { s := sha3.Sum256(b); return s[:] }),
	"SHA3-384": digestHex(func(b []byte) []byte { s := sha3.Sum384(b); return s[:] }),
	"SHA3-512": digestHex(func(b []byte) []byte { s := sha3.Sum512(b); return s[:] }),
}

func digestHex(sum func([]byte) []byte) func([]byte) string {
	return func(b []byte) string { return hex.EncodeToString(sum(b)) }
}

// HashAlgorithms returns the names of the eight hash algorithms that the binding checks [ROP-008].
func HashAlgorithms() []string {
	return slices.Clone(hashAlgorithmNames)
}

// checkHashes checks each hash of an rlink in document order [REF-008]. The comparison ignores the case of the
// hexadecimal digits. A hash whose algorithm the binding does not support fails the rlink.
func checkHashes(hashes []hashValue, data []byte, uri string) error {
	for _, hash := range hashes {
		digest, supported := hashAlgorithms[hash.Algorithm]
		if !supported {
			return oscalerr.NewIntegrityError(fmt.Sprintf(
				"the hash algorithm %q of %q is not one that this binding supports", hash.Algorithm, uri))
		}
		actual := digest(data)
		if !strings.EqualFold(actual, hash.Value) {
			return oscalerr.NewIntegrityError(fmt.Sprintf(
				"the %s digest of %q is %s, and the hash states %s", hash.Algorithm, uri, actual, hash.Value))
		}
	}
	return nil
}

// hasJSONFirstByte reports whether the first byte of data after a UTF-8 byte order mark and JSON whitespace is '{'
// [REF-009].
func hasJSONFirstByte(data []byte) bool {
	i := 0
	if len(data) >= 3 && data[0] == 0xef && data[1] == 0xbb && data[2] == 0xbf {
		i = 3
	}
	for i < len(data) {
		switch data[i] {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return data[i] == '{'
		}
	}
	return false
}

// parseTarget parses data as [REF-009] states. When the first byte selects JSON, it calls parse on data. Otherwise, when
// the program offers YAML, it converts data to JSON text with the conversion of [SetYAML], and calls parse on the text.
// An error of the conversion is returned unchanged, so a fault of a YAML target is a parse error [ROP-012]. When the
// program offers no YAML, the first byte that does not select JSON gives a parse error that names the package to
// import. target names the target in the error message.
func parseTarget(data []byte, parse Parse, target string) (jsontree.Value, error) {
	if hasJSONFirstByte(data) {
		return parse(data)
	}
	if yamlToJSON == nil {
		return nil, oscalerr.NewParseError(fmt.Sprintf(
			"the target %q is not JSON, and the program does not import oscal/v1/yaml", target))
	}
	text, err := yamlToJSON(data)
	if err != nil {
		return nil, err
	}
	return parse(text)
}
