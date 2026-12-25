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
	"regexp"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// requiredCorrection names a member that [PRS-032] adds to the required array of each branch of the anyOf at
// pointer.
type requiredCorrection struct {
	pointer string
	members []string
}

// requiredMember identifies one added member of one branch. The branch is the pointer of the anyOf branch, without
// the trailing index of a member.
type requiredMember struct {
	branch string
	member string
}

// requiredCorrections are the five objects of [PRS-032] and the members that the metaschema requires in each.
var requiredCorrections = []requiredCorrection{
	{
		pointer: "#/definitions/oscal-complete-oscal-assessment-common:assessment-subject",
		members: []string{"type"},
	},
	{
		pointer: "#/definitions/oscal-complete-oscal-control-common:parameter",
		members: []string{"id"},
	},
	{
		pointer: "#/definitions/oscal-complete-oscal-metadata:metadata/properties/parties/items",
		members: []string{"uuid", "type"},
	},
	{
		pointer: "#/definitions/oscal-complete-oscal-profile:import",
		members: []string{"href"},
	},
	{
		pointer: "#/definitions/oscal-complete-oscal-profile:modify/properties/set-parameters/items",
		members: []string{"param-id"},
	},
}

// correctSchema applies the corrections of [PRS-028], [PRS-032] and [PRS-033] to the decoded schema raw, before the
// compiler adds it. It returns the members that it added and the two date patterns that the pattern engine needs.
// The embedded bytes of the schema do not change.
func correctSchema(raw any) (map[requiredMember]struct{}, string, string, error) {
	added, err := addRequiredMembers(raw)
	if err != nil {
		return nil, "", "", err
	}
	if err := addBase64Format(raw); err != nil {
		return nil, "", "", err
	}
	datePattern, err := correctionPattern(raw, "#/definitions/DateDatatype")
	if err != nil {
		return nil, "", "", err
	}
	dateTimePattern, err := correctionPattern(raw, "#/definitions/DateTimeWithTimezoneDatatype")
	if err != nil {
		return nil, "", "", err
	}
	return added, datePattern, dateTimePattern, nil
}

// addRequiredMembers adds each member of [PRS-032] to the required array of each anyOf branch of its object. It makes
// the array when the branch has none, and it skips a member that the array holds already. It records each added pair,
// so the departure of a missing member applies only to a member that the correction added. It returns an error when a
// pointer does not resolve, when the object has no anyOf, or when a branch does not define the member in properties.
func addRequiredMembers(raw any) (map[requiredMember]struct{}, error) {
	added := map[requiredMember]struct{}{}
	for _, correction := range requiredCorrections {
		object, ok := lookup(raw, correction.pointer).(map[string]any)
		if !ok {
			return nil, fmt.Errorf("the correction of %s: the pointer does not resolve", correction.pointer)
		}
		branches, ok := object["anyOf"].([]any)
		if !ok {
			return nil, fmt.Errorf("the correction of %s: the object has no anyOf", correction.pointer)
		}
		for i, item := range branches {
			branch, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("the correction of %s: the branch %d is not an object", correction.pointer, i)
			}
			properties, _ := branch["properties"].(map[string]any)
			for _, member := range correction.members {
				if _, ok := properties[member]; !ok {
					return nil, fmt.Errorf("the correction of %s: the branch %d does not define %q in properties",
						correction.pointer, i, member)
				}
				required, _ := branch["required"].([]any)
				if containsString(required, member) {
					continue
				}
				branch["required"] = append(required, member)
				added[requiredMember{
					branch: fmt.Sprintf("%s/anyOf/%d", correction.pointer, i),
					member: member,
				}] = struct{}{}
			}
		}
	}
	return added, nil
}

// containsString reports whether items holds s.
func containsString(items []any, s string) bool {
	for _, item := range items {
		if text, ok := item.(string); ok && text == s {
			return true
		}
	}
	return false
}

// addBase64Format sets the format base64 on Base64Datatype of [PRS-033]. It returns an error when the definition has
// a format already, because the correction would replace it.
func addBase64Format(raw any) error {
	const pointer = "#/definitions/Base64Datatype"
	definition, ok := lookup(raw, pointer).(map[string]any)
	if !ok {
		return fmt.Errorf("the correction of %s: the pointer does not resolve", pointer)
	}
	if format, ok := definition["format"]; ok {
		return fmt.Errorf("the correction of %s: the definition has the format %v", pointer, format)
	}
	definition["format"] = "base64"
	return nil
}

// correctionPattern reads the pattern of the definition at pointer for [PRS-028]. It returns an error when the
// pointer does not resolve or the definition has no pattern.
func correctionPattern(raw any, pointer string) (string, error) {
	definition, ok := lookup(raw, pointer).(map[string]any)
	if !ok {
		return "", fmt.Errorf("the correction of %s: the pointer does not resolve", pointer)
	}
	pattern, ok := definition["pattern"].(string)
	if !ok {
		return "", fmt.Errorf("the correction of %s: the definition has no pattern", pointer)
	}
	return pattern, nil
}

// correctedDate is a date pattern of [PRS-028], compiled as XML Schema reads it. In addition to the pattern, it
// accepts a leap day from 1904 to 1996 and each offset up to 14:00, through the replacement of correctedDateValue.
type correctedDate struct {
	source string
	*regexp.Regexp
}

// String gives the pattern as the schema writes it.
func (r correctedDate) String() string { return r.source }

// MatchString reports whether s matches the pattern, or matches it after the replacements of [PRS-028]. The two
// values of the pattern with a two-digit year stay rejected, because the replacement applies to a four-digit year
// only.
func (r correctedDate) MatchString(s string) bool {
	if s == "19-02-29" || s == "19-02-29T00:00:00Z" {
		return false
	}
	if r.Regexp.MatchString(s) {
		return true
	}
	return r.Regexp.MatchString(correctedDateValue(s))
}

// correctedDateValue applies the two replacements of [PRS-028]: a leading YYYY-02-29 with a year from 1904 to 1996
// that 4 divides becomes YYYY-02-28, and a trailing offset from 00:00 to 13:59, or 14:00, becomes Z. A value that
// needs no replacement stays as it is.
func correctedDateValue(s string) string {
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' && s[5:7] == "02" && s[8:10] == "29" {
		if year, ok := digits(s[0:4], 4); ok && year >= 1904 && year <= 1996 && year%4 == 0 {
			s = s[0:8] + "28" + s[10:]
		}
	}
	if len(s) >= 6 {
		offset := s[len(s)-6:]
		if (offset[0] == '+' || offset[0] == '-') && offset[3] == ':' {
			hour, okHour := digits(offset[1:3], 2)
			minute, okMinute := digits(offset[4:6], 2)
			if okHour && okMinute && minute <= 59 && (hour < 14 || hour == 14 && minute == 0) {
				s = s[:len(s)-6] + "Z"
			}
		}
	}
	return s
}

// patternEngine returns the engine of the keyword pattern for [PRS-028]. The patterns of DateDatatype and
// DateTimeWithTimezoneDatatype give a correctedDate. Each other pattern gives the schemaRegexp of decision 4.
func patternEngine(datePattern, dateTimePattern string) func(string) (jsonschema.Regexp, error) {
	return func(pattern string) (jsonschema.Regexp, error) {
		translated, err := translate(pattern)
		if err != nil {
			return nil, err
		}
		re, err := regexp.Compile(translated)
		if err != nil {
			return nil, err
		}
		if pattern == datePattern || pattern == dateTimePattern {
			return correctedDate{source: pattern, Regexp: re}, nil
		}
		return schemaRegexp{source: pattern, Regexp: re}, nil
	}
}
