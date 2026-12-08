package query

import (
	"encoding/json"
	"io/fs"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// manifestEntry holds the members of an entry of constraints.json that hold queries [QRY-003.04].
type manifestEntry struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Context struct {
		Document []string            `json:"document"`
		Elements map[string][]string `json:"elements"`
	} `json:"context"`
	Target    []string `json:"target"`
	KeyFields []struct {
		Target []string `json:"target"`
	} `json:"key-fields"`
	Test   string `json:"test"`
	Remote *struct {
		Link   []string `json:"link"`
		Target []string `json:"target"`
	} `json:"remote"`
}

// queries returns each query text of the entry, in the members that [QRY-003.04] names, with the member of each.
func (e manifestEntry) queries() map[string][]string {
	q := map[string][]string{
		"context.document": e.Context.Document,
		"target":           e.Target,
	}
	for typ, list := range e.Context.Elements {
		q["context.elements."+typ] = list
	}
	for _, kf := range e.KeyFields {
		q["key-fields.target"] = append(q["key-fields.target"], kf.Target...)
	}
	if e.Test != "" {
		q["test"] = []string{e.Test}
	}
	if e.Remote != nil {
		q["remote.link"] = e.Remote.Link
		q["remote.target"] = e.Remote.Target
	}
	return q
}

// loadManifest reads the entries of constraints.json of the pinned archive.
func loadManifest(t testing.TB) []manifestEntry {
	t.Helper()
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(archive, "manifest/"+specpin.Release()+"/constraints.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Entries []manifestEntry `json:"entries"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest.Entries
}

// distinctManifestQueries returns the distinct query texts of the manifest.
func distinctManifestQueries(t testing.TB) []string {
	t.Helper()
	seen := map[string]bool{}
	var texts []string
	for _, e := range loadManifest(t) {
		for _, list := range e.queries() {
			for _, q := range list {
				if !seen[q] {
					seen[q] = true
					texts = append(texts, q)
				}
			}
		}
	}
	return texts
}

// manifestQueryCount is the number of distinct queries in the pinned manifest. A pin move can change it. A walk that
// leaves out a member of an entry finds fewer, so the test of [QRY-003.04] fails for it.
const manifestQueryCount = 557

// TestManifestQueriesCompile tests [QRY-003.04]: each distinct query of the manifest compiles.
func TestManifestQueriesCompile(t *testing.T) {
	texts := distinctManifestQueries(t)
	if len(texts) != manifestQueryCount {
		t.Errorf("the manifest has %d distinct queries in the members that the test reads, want %d", len(texts), manifestQueryCount)
	}
	for _, text := range texts {
		if _, err := Compile(text); err != nil {
			t.Errorf("the query %q does not compile: %v", text, err)
		}
	}
}
