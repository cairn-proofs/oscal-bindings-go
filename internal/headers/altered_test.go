package headers

import (
	"testing"
	"testing/quick"
)

// Feature: license-headers, Property 3: An altered header is rejected and left alone
//
// For all styles, bodies and mutations, with z = mutation(Render(style)) + "\n" + body, Check(z, style) is false and
// Fix(z, style) returns z unchanged with status Altered.
//
// Validates: Requirements 1.2, 3.5
func TestProperty3AlteredHeaderRejected(t *testing.T) {
	property := func(c mutationCase) bool {
		z := c.Content()
		if Check(z, c.Style) {
			return false
		}
		got, status := Fix(z, c.Style)
		return got == z && status == Altered
	}
	if err := quick.Check(property, propertyConfig); err != nil {
		t.Error(err)
	}
}
