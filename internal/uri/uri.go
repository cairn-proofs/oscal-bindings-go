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

// Package uri reads the URI grammar of RFC 3986 and resolves a URI reference against a base URI. It has no reference
// to oscal/v1.
package uri

import "strings"

// The check of a URI is a direct reading of the ABNF of RFC 3986. The productions are named as the RFC names them.
// Go net/url is no option: it accepts values that the grammar rejects.

// IsURI reports whether s matches the production URI of RFC 3986.
func IsURI(s string) bool { return hasURIForm(s) }

// IsReference reports whether s matches the production URI-reference of RFC 3986: a URI or a relative-ref.
func IsReference(s string) bool { return hasURIForm(s) || hasRelativeForm(s) }

func isAlpha(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isHex(c byte) bool   { return isDigit(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

// isUnreserved is the production unreserved.
func isUnreserved(c byte) bool {
	return isAlpha(c) || isDigit(c) || c == '-' || c == '.' || c == '_' || c == '~'
}

// isSubDelim is the production sub-delims.
func isSubDelim(c byte) bool { return strings.IndexByte("!$&'()*+,;=", c) >= 0 }

// isPChar is the production pchar, without pct-encoded.
func isPChar(c byte) bool { return isUnreserved(c) || isSubDelim(c) || c == ':' || c == '@' }

// onlyChars reports whether s is a sequence of characters that ok accepts and of pct-encoded values.
func onlyChars(s string, ok func(byte) bool) bool {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '%':
			if i+2 >= len(s) || !isHex(s[i+1]) || !isHex(s[i+2]) {
				return false
			}
			i += 2
		case !ok(c):
			return false
		}
	}
	return true
}

// hasURIForm is the production URI: scheme ":" hier-part [ "?" query ] [ "#" fragment ].
func hasURIForm(s string) bool {
	colon := strings.IndexByte(s, ':')
	if colon < 1 || !isScheme(s[:colon]) {
		return false
	}
	return hasHierPartAndTail(s[colon+1:], false)
}

// hasRelativeForm is the production relative-ref: relative-part [ "?" query ] [ "#" fragment ].
func hasRelativeForm(s string) bool { return hasHierPartAndTail(s, true) }

// isScheme is the production scheme.
func isScheme(s string) bool {
	if s == "" || !isAlpha(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if c := s[i]; !isAlpha(c) && !isDigit(c) && c != '+' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}

// hasHierPartAndTail checks hier-part (or relative-part when relative is true) and the optional query and fragment.
func hasHierPartAndTail(s string, relative bool) bool {
	end := strings.IndexAny(s, "?#")
	if end < 0 {
		end = len(s)
	}
	if !hasHierPart(s[:end], relative) {
		return false
	}
	tail := s[end:]
	if strings.HasPrefix(tail, "?") {
		hash := strings.IndexByte(tail, '#')
		if hash < 0 {
			hash = len(tail)
		}
		if !onlyChars(tail[1:hash], isQueryChar) {
			return false
		}
		tail = tail[hash:]
	}
	if strings.HasPrefix(tail, "#") {
		return onlyChars(tail[1:], isQueryChar) // the production fragment has the characters of query
	}
	return tail == ""
}

// isQueryChar is pchar / "/" / "?", the characters of the productions query and fragment.
func isQueryChar(c byte) bool { return isPChar(c) || c == '/' || c == '?' }

// hasHierPart is hier-part: "//" authority path-abempty / path-absolute / path-rootless / path-empty. With relative
// true it is relative-part, which has path-noscheme in place of path-rootless.
func hasHierPart(s string, relative bool) bool {
	switch {
	case strings.HasPrefix(s, "//"):
		rest := s[2:]
		slash := strings.IndexByte(rest, '/')
		if slash < 0 {
			slash = len(rest)
		}
		return hasAuthority(rest[:slash]) && hasSegments(rest[slash:])
	case strings.HasPrefix(s, "/"):
		// path-absolute: "/" [ segment-nz *( "/" segment ) ]. The "//" case is above, so no segment-nz is empty.
		return hasSegments(s)
	case s == "":
		return true // path-empty
	}
	if relative {
		// path-noscheme: the first segment holds no colon.
		first, _, _ := strings.Cut(s, "/")
		if !onlyChars(first, func(c byte) bool { return isPChar(c) && c != ':' }) {
			return false
		}
	}
	// path-rootless and path-noscheme: segment-nz *( "/" segment ). The first segment is not empty here.
	return hasSegments("/" + s)
}

// hasSegments is path-abempty: *( "/" segment ). The text is empty or starts with a slash.
func hasSegments(s string) bool {
	if s == "" {
		return true
	}
	if s[0] != '/' {
		return false
	}
	return onlyChars(s[1:], func(c byte) bool { return isPChar(c) || c == '/' })
}

// hasAuthority is the production authority: [ userinfo "@" ] host [ ":" port ].
func hasAuthority(s string) bool {
	if at := strings.IndexByte(s, '@'); at >= 0 {
		if !onlyChars(s[:at], func(c byte) bool { return isUnreserved(c) || isSubDelim(c) || c == ':' }) {
			return false
		}
		s = s[at+1:]
	}
	var host, port string
	if strings.HasPrefix(s, "[") {
		closing := strings.IndexByte(s, ']')
		if closing < 0 || !isIPLiteral(s[1:closing]) {
			return false
		}
		rest := s[closing+1:]
		if rest != "" {
			if rest[0] != ':' {
				return false
			}
			port = rest[1:]
		}
	} else {
		host, port, _ = strings.Cut(s, ":")
		// reg-name. An IPv4address is a reg-name, so one check covers both.
		if !onlyChars(host, func(c byte) bool { return isUnreserved(c) || isSubDelim(c) }) {
			return false
		}
	}
	for i := 0; i < len(port); i++ {
		if !isDigit(port[i]) {
			return false
		}
	}
	return true
}

// isIPLiteral checks the text between the brackets of IP-literal: IPv6address / IPvFuture.
func isIPLiteral(s string) bool {
	if strings.HasPrefix(s, "v") {
		return isIPvFuture(s)
	}
	return isIPv6(s)
}

// isIPvFuture is the production IPvFuture: "v" 1*HEXDIG "." 1*( unreserved / sub-delims / ":" ).
func isIPvFuture(s string) bool {
	i := 1
	for i < len(s) && isHex(s[i]) {
		i++
	}
	if i == 1 || i >= len(s) || s[i] != '.' || i+1 == len(s) {
		return false
	}
	for _, c := range []byte(s[i+1:]) {
		if !isUnreserved(c) && !isSubDelim(c) && c != ':' {
			return false
		}
	}
	return true
}

// isIPv6 is the production IPv6address. A "::" stands for one group of zeros or more.
func isIPv6(s string) bool {
	head, tail, compressed := strings.Cut(s, "::")
	if strings.Contains(tail, "::") {
		return false
	}
	groups := 0
	count := func(part string, last bool) bool {
		if part == "" {
			return true
		}
		elements := strings.Split(part, ":")
		for i, e := range elements {
			if last && i == len(elements)-1 && strings.Contains(e, ".") {
				if !isIPv4(e) {
					return false
				}
				groups += 2 // ls32 as an IPv4address
				continue
			}
			if !isH16(e) {
				return false
			}
			groups++
		}
		return true
	}
	if !compressed {
		return count(head, true) && groups == 8
	}
	// An IPv4address ends the address, so only the tail can hold one, or the head when the tail is empty and then
	// the address is not valid: "::" must follow the groups.
	if !count(head, false) || !count(tail, true) {
		return false
	}
	return groups <= 7
}

// isH16 is the production h16: 1*4HEXDIG.
func isH16(s string) bool {
	if len(s) < 1 || len(s) > 4 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isHex(s[i]) {
			return false
		}
	}
	return true
}

// isIPv4 is the production IPv4address.
func isIPv4(s string) bool {
	octets := strings.Split(s, ".")
	if len(octets) != 4 {
		return false
	}
	for _, o := range octets {
		if !isDecOctet(o) {
			return false
		}
	}
	return true
}

// isDecOctet is the production dec-octet: 0 to 255 with no leading zero.
func isDecOctet(s string) bool {
	if len(s) < 1 || len(s) > 3 || (len(s) > 1 && s[0] == '0') {
		return false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
		n = n*10 + int(s[i]-'0')
	}
	return n <= 255
}
