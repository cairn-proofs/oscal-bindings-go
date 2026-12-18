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

package uri

import (
	"bytes"
	"strings"
)

// uriParts holds the components of a URI reference. The flags keep an empty authority, query or fragment distinct
// from an absent one.
type uriParts struct {
	scheme       string
	authority    string
	path         string
	query        string
	hasAuthority bool
	hasQuery     bool
}

// Resolve resolves ref against base as RFC 3986, Section 5.2.2, states with the strict parser. It removes the
// fragment, changes no case, decodes no percent-encoding and adds no escape. Its preconditions are IsReference(ref),
// and either IsURI(base) or an empty base with IsURI(ref). It panics when a precondition does not hold.
func Resolve(base, ref string) string {
	if !IsReference(ref) {
		panic("uri: ref is not a URI reference")
	}
	if base == "" {
		if !IsURI(ref) {
			panic("uri: an empty base needs an absolute ref")
		}
	} else if !IsURI(base) {
		panic("uri: base is not a URI")
	}

	b := split(base)
	r := split(ref)
	var target uriParts
	switch {
	case r.scheme != "":
		target = r
		target.path = removeDotSegments(r.path)
	default:
		target.scheme = b.scheme
		if r.hasAuthority {
			target.authority = r.authority
			target.hasAuthority = true
			target.path = removeDotSegments(r.path)
			target.query = r.query
			target.hasQuery = r.hasQuery
			break
		}
		target.authority = b.authority
		target.hasAuthority = b.hasAuthority
		if r.path == "" {
			target.path = b.path
			target.query = b.query
			target.hasQuery = b.hasQuery
			if r.hasQuery {
				target.query = r.query
				target.hasQuery = true
			}
			break
		}
		if strings.HasPrefix(r.path, "/") {
			target.path = removeDotSegments(r.path)
		} else {
			target.path = removeDotSegments(merge(b, r.path))
		}
		target.query = r.query
		target.hasQuery = r.hasQuery
	}
	return join(target)
}

// split divides a URI reference into its components, as the expression of RFC 3986, Appendix B, does.
func split(s string) uriParts {
	var p uriParts
	rest := s
	// A fragment starts at the first '#', and a query at the first '?' before it.
	if i := strings.IndexByte(rest, '#'); i >= 0 {
		rest = rest[:i]
	}
	if i := strings.IndexByte(rest, '?'); i >= 0 {
		p.query = rest[i+1:]
		p.hasQuery = true
		rest = rest[:i]
	}
	// A scheme ends at the first colon before a '/', '?' or '#'.
	if i := strings.IndexByte(rest, ':'); i >= 0 {
		if j := strings.IndexAny(rest, "/?"); j < 0 || i < j {
			p.scheme = rest[:i]
			rest = rest[i+1:]
		}
	}
	if strings.HasPrefix(rest, "//") {
		rest = rest[2:]
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			p.authority = rest[:i]
			rest = rest[i:]
		} else {
			p.authority = rest
			rest = ""
		}
		p.hasAuthority = true
	}
	p.path = rest
	return p
}

// merge applies Section 5.2.3.
func merge(base uriParts, refPath string) string {
	if base.hasAuthority && base.path == "" {
		return "/" + refPath
	}
	if i := strings.LastIndexByte(base.path, '/'); i >= 0 {
		return base.path[:i+1] + refPath
	}
	return refPath
}

// removeDotSegments applies Section 5.2.4. It preserves empty segments and trailing slashes. The time is linear in the
// length of path: path is only re-sliced, never rebuilt, and each byte of output is removed at most once.
func removeDotSegments(path string) string {
	output := make([]byte, 0, len(path))
	for path != "" {
		switch {
		case strings.HasPrefix(path, "../"):
			path = path[3:]
		case strings.HasPrefix(path, "./"):
			path = path[2:]
		case strings.HasPrefix(path, "/../"):
			path = path[3:] // "/../x" becomes "/x"
			output = removeLastSegment(output)
		case path == "/..":
			path = path[:1]
			output = removeLastSegment(output)
		case strings.HasPrefix(path, "/./"):
			path = path[2:] // "/./x" becomes "/x"
		case path == "/.":
			path = path[:1]
		case path == "." || path == "..":
			path = ""
		default:
			end := len(path)
			if path[0] == '/' {
				if i := strings.IndexByte(path[1:], '/'); i >= 0 {
					end = i + 1
				}
			} else if i := strings.IndexByte(path, '/'); i >= 0 {
				end = i
			}
			output = append(output, path[:end]...)
			path = path[end:]
		}
	}
	return string(output)
}

// removeLastSegment removes the last segment and its preceding slash, if any, from output. It scans only the removed
// segment.
func removeLastSegment(output []byte) []byte {
	if i := bytes.LastIndexByte(output, '/'); i >= 0 {
		return output[:i]
	}
	return output[:0]
}

// join writes the components with no fragment, as Section 5.3 states.
func join(p uriParts) string {
	var b strings.Builder
	if p.scheme != "" {
		b.WriteString(p.scheme)
		b.WriteByte(':')
	}
	if p.hasAuthority {
		b.WriteString("//")
		b.WriteString(p.authority)
	}
	b.WriteString(p.path)
	if p.hasQuery {
		b.WriteByte('?')
		b.WriteString(p.query)
	}
	return b.String()
}
