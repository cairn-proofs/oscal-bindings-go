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

import "github.com/cairn-proofs/oscal-bindings-go/internal/query"

// referenceRow is one row of an import reference or document link table [design decision 5].
type referenceRow struct {
	QueryText      string
	Query          query.Query
	RootKeys       []string
	EarlierImports bool
}

func mustCompile(text string) query.Query {
	q, err := query.Compile(text)
	if err != nil {
		panic("reference: the table query does not compile: " + err.Error())
	}
	return q
}

func row(text string, rootKeys ...string) referenceRow {
	return referenceRow{QueryText: text, Query: mustCompile(text), RootKeys: rootKeys}
}

// importReferences lists the import references of [REF-004].
var importReferences = []referenceRow{
	row("$['profile']['imports'][*]['href']", "catalog", "profile"),
	row("$['system-security-plan']['import-profile']['href']", "catalog", "profile"),
	row("$['assessment-plan']['import-ssp']['href']", "system-security-plan"),
	row("$['plan-of-action-and-milestones']['import-ssp']['href']", "system-security-plan"),
	row("$['assessment-results']['import-ap']['href']", "assessment-plan"),
	{QueryText: "$['component-definition']['import-component-definitions'][*]['href']",
		Query:    mustCompile("$['component-definition']['import-component-definitions'][*]['href']"),
		RootKeys: []string{"component-definition"}, EarlierImports: true},
}

// documentLinks lists the document links of [REF-015].
var documentLinks = []referenceRow{
	row("$['system-security-plan']['system-implementation']['leveraged-authorizations'][*]['links'][?@['rel'] == 'system-security-plan']",
		"system-security-plan"),
}
