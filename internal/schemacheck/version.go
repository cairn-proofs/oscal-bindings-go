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

package schemacheck

import (
	"fmt"
	"math"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// DeclaredVersion gives the declared version of the input [PRS-025]. It reports ok when the root object has exactly
// one member whose key is the body field of a document type, that member is an object with an object member
// metadata, and metadata has a string member oscal-version. The body is that key, and the version is that string.
//
// A revisions entry of the metadata is never read. The function does not check the value against the schema, so the
// version can be a string that the schema rejects.
func DeclaredVersion(root jsontree.Value) (body, version string, ok bool) {
	keys := loaded().documentKeys(root)
	if len(keys) != 1 {
		return "", "", false
	}
	obj, _ := root.(jsontree.Object)
	doc, _ := memberOf(obj, keys[0]).(jsontree.Object)
	metadata, _ := memberOf(doc, "metadata").(jsontree.Object)
	text, ok := memberOf(metadata, "oscal-version").(jsontree.String)
	if !ok {
		return "", "", false
	}
	return keys[0], string(text), true
}

// memberOf gives the value of the first member of obj with the key, or nil when obj has no such member.
func memberOf(obj jsontree.Object, key string) jsontree.Value {
	for _, m := range obj {
		if m.Key == key {
			return m.Value
		}
	}
	return nil
}

// MajorNumber gives the major number of an oscal-version value [PRS-025]: the integer of its leading ASCII digits
// 0 to 9. It reports false when the first byte is not such a digit. A run of digits that does not fit in an int gives
// the largest int. That value is not the major number of any release, so the overflow is not an error.
func MajorNumber(text string) (int, bool) {
	n, digits := 0, 0
	for ; digits < len(text) && text[digits] >= '0' && text[digits] <= '9'; digits++ {
		d := int(text[digits] - '0')
		if n > (math.MaxInt-d)/10 {
			n = math.MaxInt
		} else {
			n = n*10 + d
		}
	}
	return n, digits > 0
}

// VersionProperty gives the version property of [PRS-027] for the tree of an input that the reader accepted: the declared
// version [PRS-025] and the active release. It returns nil when the tree has no declared version, or when the declared
// version is the same text as the active release. The caller decides whether the error is a parse error that identifies
// no limit, because the property applies to such an error only.
func VersionProperty(root jsontree.Value) *oscalerr.VersionProperty {
	_, declared, ok := DeclaredVersion(root)
	if !ok {
		return nil
	}
	release := specpin.Release()
	if declared == release {
		return nil
	}
	return &oscalerr.VersionProperty{Declared: declared, Release: release}
}

// versionFault gives the fault of the major number rule [PRS-026]. It reports ok when the declared version of root has
// a major number that is not the major number of the active release. The fault is at the oscal-version member, as a
// value fault.
func versionFault(root jsontree.Value) (f fault, ok bool) {
	body, version, ok := DeclaredVersion(root)
	if !ok {
		return fault{}, false
	}
	major, ok := MajorNumber(version)
	if !ok {
		return fault{}, false
	}
	release := specpin.Release()
	activeMajor, ok := MajorNumber(release)
	if !ok {
		panic(fmt.Sprintf("schemacheck: the active release %q has no major number", release))
	}
	if major == activeMajor {
		return fault{}, false
	}
	path, position, _, ok := resolve(root, []string{body, "metadata", "oscal-version"})
	if !ok {
		panic("schemacheck: the declared version is not in the tree")
	}
	return fault{
		path:     path,
		position: position,
		rank:     rankValue,
		message: fmt.Sprintf("the oscal-version %s has the major number %d, and the active release %s has the major number %d",
			version, major, release, activeMajor),
	}, true
}
