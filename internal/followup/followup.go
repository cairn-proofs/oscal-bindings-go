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

// Package followup lists the corpus documents whose expected result needs a follow-up issue of this repository.
package followup

// Documents maps the path of a corpus document, relative to the corpus directory of the pinned archive, to the issue
// that makes the binding give the expected result. A document leaves the map when its issue merges.
var Documents = map[string]int{
	"documents/valid/leap-day-date.json":                     76,
	"documents/valid/leap-day-date-1904.json":                76,
	"documents/valid/leap-day-date-time.json":                76,
	"documents/valid/leap-day-offset.json":                   76,
	"documents/valid/offset-minus-0230.json":                 76,
	"documents/valid/offset-minus-1400.json":                 76,
	"documents/valid/offset-plus-1345-date.json":             76,
	"documents/valid/xsd-white-space.json":                   76,
	"documents/invalid/date-two-digit-year.json":             76,
	"documents/invalid/party-without-uuid.json":              76,
	"documents/invalid/party-without-type.json":              76,
	"documents/invalid/parameter-without-id.json":            76,
	"documents/invalid/import-without-href.json":             76,
	"documents/invalid/set-parameter-without-param-id.json":  76,
	"documents/invalid/assessment-subject-without-type.json": 76,
	"documents/invalid/base64-without-padding.json":          76,
	"documents/invalid/base64-pad-bits.json":                 76,
}
