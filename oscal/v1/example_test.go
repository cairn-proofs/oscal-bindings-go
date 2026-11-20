package oscal_test

import (
	"errors"
	"fmt"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
)

// Test the category of an error with errors.Is, also on a wrapped error. Read the failure entries with errors.As.
func ExampleError() {
	// A parse operation reports an error like this one.
	var err error = &oscal.Error{
		Category: oscal.ErrParse,
		Entries: []oscal.Failure{
			{Location: "$['catalog']['metadata']", Message: "missing property title"},
			{Location: "$['catalog']['controls'][0]", Message: "bad value", ConstraintID: "control-id-format"},
		},
	}
	err = fmt.Errorf("load catalog: %w", err)

	fmt.Println(errors.Is(err, oscal.ErrParse))
	fmt.Println(errors.Is(err, oscal.ErrNotFound))

	var oscalErr *oscal.Error
	if errors.As(err, &oscalErr) {
		fmt.Printf("limit %q, incomplete %t\n", oscalErr.Limit, oscalErr.Incomplete)
		for _, f := range oscalErr.Entries {
			fmt.Printf("%s: %s (constraint %q)\n", f.Location, f.Message, f.ConstraintID)
		}
	}
	// Output:
	// true
	// false
	// limit "", incomplete false
	// $['catalog']['metadata']: missing property title (constraint "")
	// $['catalog']['controls'][0]: bad value (constraint "control-id-format")
}
