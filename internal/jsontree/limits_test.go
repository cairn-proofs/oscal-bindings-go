package jsontree

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestLimitsDocument checks that docs/limits.md names the limit, its value and its measure, so the file and the code
// cannot differ unseen [PRS-010.04].
func TestLimitsDocument(t *testing.T) {
	data, err := os.ReadFile("../../docs/limits.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	// Join the lines of each paragraph, so a line break in the file does not split a phrase.
	flat := strings.Join(strings.Fields(text), " ")
	i := strings.Index(flat, "## "+DepthLimit)
	if i < 0 {
		t.Fatalf("docs/limits.md has no entry %q", DepthLimit)
	}
	section := flat[i:]
	if want := "Name: `" + DepthLimit + "`."; !strings.Contains(section, want) {
		t.Errorf("entry does not state %q", want)
	}
	if want := "Value: " + strconv.Itoa(MaxDepth) + "."; !strings.Contains(section, want) {
		t.Errorf("entry does not state %q", want)
	}
	const measure = "The depth of an array or an object that the reader reaches, where the reader stops at the first fault of the input."
	if !strings.Contains(section, measure) {
		t.Errorf("entry does not state the measure %q", measure)
	}
}
