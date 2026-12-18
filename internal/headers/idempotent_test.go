package headers

import (
	"testing"
	"testing/quick"
)

// Feature: license-headers, Property 2: Fix is idempotent
//
// For all styles, shebangs and bodies, with x = shebang + body, Fix(Fix(x, style), style) equals Fix(x, style), and the
// second call reports Unchanged. The same holds for the content after Fix, which is the start of every further run.
//
// Validates: Requirements 3.4
func TestProperty2FixIdempotent(t *testing.T) {
	// idempotent reports whether a second Fix of content leaves the result of the first Fix as it was.
	idempotent := func(content string, style Style) bool {
		once, _ := Fix(content, style)
		twice, status := Fix(once, style)
		return twice == once && status == Unchanged
	}
	property := func(c fixCase) bool {
		x := c.Content()
		if !idempotent(x, c.Style) {
			return false
		}
		y, _ := Fix(x, c.Style)
		return idempotent(y, c.Style)
	}
	if err := quick.Check(property, propertyConfig); err != nil {
		t.Error(err)
	}
}
