package conformance

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

func loadPinnedCorpus(t testing.TB) *Corpus {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := LoadCorpus(archive, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return corpus
}

func TestLoadCorpus(t *testing.T) {
	corpus := loadPinnedCorpus(t)
	if got := len(corpus.Cases); got != 546 {
		t.Errorf("cases = %d, want 546", got)
	}
	if len(corpus.Categories) == 0 {
		t.Error("the corpus has no categories")
	}
	if !corpus.UUIDPattern.MatchString("51beb3e9-30bb-535f-ba49-e68d4661aaa9") || corpus.UUIDPattern.MatchString("not-a-uuid") {
		t.Errorf("unexpected UUID pattern %s", corpus.UUIDPattern)
	}
	for _, c := range corpus.Cases {
		if c.Input == "" {
			continue
		}
		// The parse-file cases name a path that does not exist, and a directory.
		if c.Operation == "parse-file" || c.Operation == "yaml-parse-file" || c.InputForm == "path" && c.ExpectedCategory != "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(corpus.Dir, filepath.FromSlash(c.Input))); err != nil {
			t.Errorf("case %s: %v", c.ID, err)
		}
	}
}

func TestCaseExpectedFields(t *testing.T) {
	c := mustCase(t, `{"id":"x","operation":"parse","input":"a","expected-category":"parse-error","expected-constraints":[],"expected-future":1}`)
	want := []string{"expected-category", "expected-constraints", "expected-future"}
	if len(c.ExpectedFields) != len(want) {
		t.Fatalf("ExpectedFields = %v, want %v", c.ExpectedFields, want)
	}
	for i := range want {
		if c.ExpectedFields[i] != want[i] {
			t.Fatalf("ExpectedFields = %v, want %v", c.ExpectedFields, want)
		}
	}
	if c.ExpectedConstraints == nil {
		t.Error("an empty expected-constraints list reads as nil")
	}
	if mustCase(t, `{"id":"x","operation":"parse"}`).ExpectedConstraints != nil {
		t.Error("an absent expected-constraints reads as non-nil")
	}
	withPairs := mustCase(t, `{"id":"x","operation":"parse","expected-constraints":[{"id":"a","location":"$['b']"}]}`)
	if want := (ExpectedConstraint{ID: "a", Location: "$['b']"}); len(withPairs.ExpectedConstraints) != 1 || withPairs.ExpectedConstraints[0] != want {
		t.Errorf("ExpectedConstraints = %v, want [%v]", withPairs.ExpectedConstraints, want)
	}
	if mustCase(t, `{"id":"x","operation":"parse","expected-locations":[]}`).ExpectedLocations == nil {
		t.Error("an empty expected-locations list reads as nil")
	}
	if mustCase(t, `{"id":"x","operation":"parse"}`).ExpectedLocations != nil {
		t.Error("an absent expected-locations reads as non-nil")
	}
}

// The expected files of the corpus are the canonical form of their input, so the helper must read each of them, and
// must give them again unchanged.
func TestCanonicalOfTheExpectedFiles(t *testing.T) {
	corpus := loadPinnedCorpus(t)
	checked := 0
	for _, c := range corpus.Cases {
		if c.Expected == "" || c.Operation == "element-types" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(corpus.Dir, filepath.FromSlash(c.Expected)))
		if err != nil {
			t.Fatal(err)
		}
		got, err := canonical.JSON(data)
		if err != nil {
			t.Errorf("case %s: %v", c.ID, err)
			continue
		}
		again, err := canonical.JSON(got)
		if err != nil || string(again) != string(got) {
			t.Errorf("case %s: the canonical form is not stable", c.ID)
		}
		checked++
	}
	if checked == 0 {
		t.Error("no expected file checked")
	}
}
