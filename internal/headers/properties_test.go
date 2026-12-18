package headers

import (
	"strings"
	"testing"
	"testing/quick"
)

// Feature: license-headers, Property 1: Fix round trip
//
// For all styles, shebangs and bodies, with x = shebang + body and y = Fix(x, style), Check(y, style) is true, and
// removing the rendered header plus the single empty line after it from y returns x byte for byte, with the shebang
// still first. When the body is empty, y has no empty line after the header.
//
// Validates: Requirements 1.1, 1.3, 3.2, 3.3
func TestProperty1FixRoundTrip(t *testing.T) {
	property := func(c fixCase) bool {
		x := c.Content()
		y, status := Fix(x, c.Style)
		if status != Inserted || !Check(y, c.Style) {
			return false
		}
		// The shebang is still first, and the rendered header follows it directly.
		if !strings.HasPrefix(y, c.Shebang) {
			return false
		}
		rest := y[len(c.Shebang):]
		header := Render(c.Style)
		if !strings.HasPrefix(rest, header) {
			return false
		}
		rest = rest[len(header):]
		if c.Body == "" {
			return rest == ""
		}
		if !strings.HasPrefix(rest, "\n") {
			return false
		}
		return c.Shebang+rest[1:] == x
	}
	if err := quick.Check(property, propertyConfig); err != nil {
		t.Error(err)
	}
}
