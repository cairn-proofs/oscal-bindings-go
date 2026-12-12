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
