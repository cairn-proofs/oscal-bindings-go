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
	"encoding/base64"
	"strings"

	"github.com/cairn-proofs/oscal-bindings-go/internal/uri"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// registerFormats replaces the check of each of the five format names of the schema. The library then does not use its
// built-in checks, so the keyword format decides only through the checks below [PRS-016].
func registerFormats(c *jsonschema.Compiler) {
	for _, f := range []struct {
		name  string
		check func(string) bool
	}{
		{"uri", uri.IsURI},
		{"uri-reference", uri.IsReference},
		{"email", checkEmail},
		{"date-time", checkDateTime},
		{"base64", checkBase64},
	} {
		c.RegisterFormat(&jsonschema.Format{Name: f.name, Validate: stringFormat(f.name, f.check)})
	}
}

// stringFormat makes the function of the library from a check of a string. A value that is not a string is not the
// concern of a format.
func stringFormat(name string, check func(string) bool) func(any) error {
	return func(v any) error {
		s, ok := v.(string)
		if !ok || check(s) {
			return nil
		}
		return &formatError{name: name}
	}
}

type formatError struct{ name string }

func (e *formatError) Error() string { return "is not a valid " + e.name }

// checkEmail reports whether s holds no ASCII control character: a character from U+0000 to U+001F, or U+007F. It applies
// no other rule [PRS-018].
func checkEmail(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c == 0x7f {
			return false
		}
	}
	return true
}

// checkBase64 reports whether s is a valid encoding of RFC 4648 section 4, with padding and pad bits of zero
// [PRS-033]. The strict decoder skips CR and LF, so the check rejects them first.
func checkBase64(s string) bool {
	if strings.ContainsAny(s, "\r\n") {
		return false
	}
	_, err := base64.StdEncoding.Strict().DecodeString(s)
	return err == nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// checkDateTime reports whether s matches the production date-time of RFC 3339 [PRS-019]. The production is
// full-date "T" full-time. The letters T and Z may be lower case in the production. The pattern of the schema allows only
// upper case.
func checkDateTime(s string) bool {
	date, clock, found := cutAny(s, "Tt")
	if !found || !isFullDate(date) {
		return false
	}
	// full-time = partial-time time-offset
	if len(clock) < 8 || !isPartialTimeStart(clock[:8]) {
		return false
	}
	rest := clock[8:]
	if strings.HasPrefix(rest, ".") {
		i := 1
		for i < len(rest) && isDigit(rest[i]) {
			i++
		}
		if i == 1 { // time-secfrac needs 1*DIGIT
			return false
		}
		rest = rest[i:]
	}
	return isTimeOffset(rest)
}

// cutAny cuts s at the first character of chars.
func cutAny(s, chars string) (before, after string, found bool) {
	i := strings.IndexAny(s, chars)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+1:], true
}

// digits reads the number that the first n characters of s hold. It reports false when they are not all digits.
func digits(s string, n int) (int, bool) {
	if len(s) < n {
		return 0, false
	}
	v := 0
	for i := range n {
		if !isDigit(s[i]) {
			return 0, false
		}
		v = v*10 + int(s[i]-'0')
	}
	return v, true
}

// isFullDate is the production full-date: date-fullyear "-" date-month "-" date-mday. The year has 4 digits, the month is
// 01 to 12, and the day is in the month of the year.
func isFullDate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	year, ok1 := digits(s[0:], 4)
	month, ok2 := digits(s[5:], 2)
	day, ok3 := digits(s[8:], 2)
	if !ok1 || !ok2 || !ok3 || month < 1 || month > 12 {
		return false
	}
	days := [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[month-1]
	if month == 2 && (year%4 == 0 && year%100 != 0 || year%400 == 0) {
		days = 29
	}
	return day >= 1 && day <= days
}

// isPartialTimeStart is time-hour ":" time-minute ":" time-second. The second is 00 to 60, where 60 is a leap second.
func isPartialTimeStart(s string) bool {
	if len(s) != 8 || s[2] != ':' || s[5] != ':' {
		return false
	}
	hour, ok1 := digits(s[0:], 2)
	minute, ok2 := digits(s[3:], 2)
	second, ok3 := digits(s[6:], 2)
	return ok1 && ok2 && ok3 && hour <= 23 && minute <= 59 && second <= 60
}

// isTimeOffset is the production time-offset: "Z" / time-numoffset.
func isTimeOffset(s string) bool {
	if s == "Z" || s == "z" {
		return true
	}
	if len(s) != 6 || (s[0] != '+' && s[0] != '-') || s[3] != ':' {
		return false
	}
	hour, ok1 := digits(s[1:], 2)
	minute, ok2 := digits(s[4:], 2)
	return ok1 && ok2 && hour <= 23 && minute <= 59
}
