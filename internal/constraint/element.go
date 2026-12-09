package constraint

import "github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"

// CheckElement gives the failures of an element of the type typeName [CEV-010]. The evaluator runs the element context
// queries of the type, which ElementEntries gives, on the array that holds only the element. A location is a path in
// that array, so it starts with $[0] [CNS-024]. The limits are those of Run [CEV-012]. For a type of the kind
// single-or-many, the caller gives the item type, and CheckList for a list [CEV-011].
func CheckElement(ev Evaluator, typeName string, element jsontree.Value) (Result, error) {
	return Run(ev, ElementEntries(typeName), jsontree.Array{element})
}

// CheckList gives the failures of a list of items of the type itemType, for an element of a single-or-many type
// [CEV-011]. It evaluates each item on its own array, so the work limit applies to each item [CEV-012]. The location of
// a failure in the item i is $[0][i] followed by the part of its location in the array of the item after $[0]. An item
// gets the failure budget that the earlier items left, and the result is incomplete when an item has more failures than
// its budget. The failures are in the order of the items, and in the order of [CEV-004] in an item.
func CheckList(ev Evaluator, itemType string, items jsontree.Array) (Result, error) {
	entries := ElementEntries(itemType)
	var out Result
	for i, item := range items {
		res, err := RunWith(ev, entries, jsontree.Array{item}, FailureLimit-len(out.Failures))
		if err != nil {
			return Result{}, err
		}
		for _, f := range res.Failures {
			path := jsontree.Path{{Index: 0, IsIndex: true}, {Index: i, IsIndex: true}}
			if len(f.Location) > 1 {
				path = append(path, f.Location[1:]...)
			}
			out.Failures = append(out.Failures, Failure{ID: f.ID, Location: path})
		}
		if res.Incomplete {
			out.Incomplete = true
			break
		}
	}
	return out, nil
}
