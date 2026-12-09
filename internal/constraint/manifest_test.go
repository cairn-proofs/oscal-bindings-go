package constraint

import (
	"bytes"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// manifestPath is the path of the manifest in the pinned archive.
func manifestPath() string { return "manifest/" + specpin.Release() + "/constraints.json" }

// compareCopy returns an error that names the copy when the copy has other bytes than its file in the archive.
func compareCopy(archive fs.FS, copy []byte) error {
	want, err := fs.ReadFile(archive, manifestPath())
	if err != nil {
		return fmt.Errorf("read %s from the archive: %w", manifestPath(), err)
	}
	if !bytes.Equal(copy, want) {
		return fmt.Errorf("the copy constraints.json differs from %s of the pinned archive", manifestPath())
	}
	return nil
}

func pinnedArchive(t *testing.T) fs.FS {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

// TestCopyHasTheBytesOfTheArchive tests [CEV-001.01].
func TestCopyHasTheBytesOfTheArchive(t *testing.T) {
	if err := compareCopy(pinnedArchive(t), manifestJSON); err != nil {
		t.Error(err)
	}
}

// TestCopyThatDiffersFails tests [CEV-001.02]: one changed byte fails the comparison.
func TestCopyThatDiffersFails(t *testing.T) {
	changed := bytes.Clone(manifestJSON)
	changed[len(changed)/2] ^= 1
	err := compareCopy(pinnedArchive(t), changed)
	if err == nil {
		t.Fatal("a copy with one changed byte passed the comparison")
	}
	if !strings.Contains(err.Error(), "constraints.json") {
		t.Errorf("the error does not name the copy: %v", err)
	}
}

// TestEntriesOfThePinnedManifest checks the entries that the code builds from the copy. A pin move that adds a kind or
// changes a count fails this test, and Entries panics for a kind that it does not know.
func TestEntriesOfThePinnedManifest(t *testing.T) {
	entries := Entries()
	counts := map[Kind]int{}
	noID, noContext, partial := 0, 0, map[Kind]int{}
	for _, e := range entries {
		counts[e.Kind]++
		if e.ID == "" {
			noID++
		}
		if e.Context == nil {
			noContext++
		}
		if e.Partial {
			partial[e.Kind]++
		}
		if e.Target == nil {
			t.Errorf("the entry %q has no target query", e.ID)
		}
	}
	wantCounts := map[Kind]int{
		AllowedValues: 194, IsUnique: 47, Matches: 24, IndexHasKey: 22, Index: 20, HasCardinality: 7, Expect: 5,
	}
	for kind, n := range wantCounts {
		if counts[kind] != n {
			t.Errorf("the manifest has %d entries of the kind %s, want %d", counts[kind], kind, n)
		}
	}
	if len(entries) != 319 {
		t.Errorf("the manifest has %d entries, want 319", len(entries))
	}
	if noID != 9 {
		t.Errorf("%d entries have no id, want 9", noID)
	}
	if noContext != 1 {
		t.Errorf("%d entries have no document context query, want 1", noContext)
	}
	if partial[Index] != 1 || partial[IndexHasKey] != 1 || len(partial) != 2 {
		t.Errorf("the entries with partial true are %v, want one index entry and one index-has-key entry", partial)
	}
}

// TestEntriesIsBuiltOnce checks that Entries gives the same list at each call.
func TestEntriesIsBuiltOnce(t *testing.T) {
	a, b := Entries(), Entries()
	if &a[0] != &b[0] {
		t.Error("Entries builds its list at each call")
	}
}

// TestBuildEntriesPanics checks the failures of the build.
func TestBuildEntriesPanics(t *testing.T) {
	cases := map[string]string{
		"a kind that it does not know": `{"format":1,"entries":[{"kind":"new-kind","id":"x","target":["$[0]"]}]}`,
		"a query that does not compile": `{"format":1,"entries":[{"kind":"expect","id":"x","target":["$[0]"],` +
			`"test":"$[?@.a]"}]}`,
		"a format that it does not know": `{"format":2,"entries":[]}`,
		"a pattern that does not compile": `{"format":1,"entries":[{"kind":"matches","id":"x","target":["$[0]"],` +
			`"pattern":"(?:a)"}]}`,
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("buildEntries did not panic")
				}
			}()
			buildEntries([]byte(text))
		})
	}
}
