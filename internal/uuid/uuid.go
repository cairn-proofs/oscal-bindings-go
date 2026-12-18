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

// Package uuid makes UUID versions 4 and 5 of RFC 9562. It has no reference to oscal/v1. It is not the standard
// library package uuid of Go 1.27.
package uuid

import (
	"crypto/rand"
	"crypto/sha1"
)

// UUID is a 128-bit universally unique identifier.
type UUID [16]byte

// ResourceKeyNamespace is the UUID version 5 namespace of a back-matter resource key (BMB-004).
var ResourceKeyNamespace = UUID{
	0x39, 0x42, 0x25, 0x7f, 0xe1, 0xcf, 0x5e, 0x06,
	0x9c, 0x6f, 0xee, 0xb9, 0x7e, 0xca, 0xbe, 0x77,
}

// ResolvedCatalogNamespace is the UUID version 5 namespace of a resolved catalog [PRR-026].
var ResolvedCatalogNamespace = UUID{
	0x97, 0x16, 0x3b, 0x2a, 0xfc, 0x30, 0x54, 0x74,
	0xbe, 0xff, 0x01, 0x06, 0x84, 0x38, 0x97, 0x9c,
}

// String returns the lowercase text form xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
func (u UUID) String() string {
	const digits = "0123456789abcdef"
	var text [36]byte
	j := 0
	for i, b := range u {
		switch i {
		case 4, 6, 8, 10:
			text[j] = '-'
			j++
		}
		text[j] = digits[b>>4]
		text[j+1] = digits[b&0x0f]
		j += 2
	}
	return string(text[:])
}

// V5 returns the UUID version 5 of the namespace and the name (RFC 9562, Section 5.5). It hashes the bytes of the
// namespace and then the bytes of the name with SHA-1.
func V5(namespace UUID, name []byte) UUID {
	h := sha1.New()
	_, _ = h.Write(namespace[:])
	_, _ = h.Write(name)
	var u UUID
	copy(u[:], h.Sum(nil))
	setVersionAndVariant(&u, 5)
	return u
}

// V4 returns a random UUID version 4 (RFC 9562, Section 5.4).
func V4() UUID {
	var u UUID
	_, _ = rand.Read(u[:])
	setVersionAndVariant(&u, 4)
	return u
}

// setVersionAndVariant sets the four version bits and the two variant bits of RFC 9562.
func setVersionAndVariant(u *UUID, version byte) {
	u[6] = u[6]&0x0f | version<<4
	u[8] = u[8]&0x3f | 0x80
}
