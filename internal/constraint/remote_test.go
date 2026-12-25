// Copyright 2026 Always August, LLC
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package constraint

import (
	"errors"
	"io/fs"
	"path"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

const (
	sspLink0 = "$['system-security-plan']['system-implementation']['leveraged-authorizations'][0]['links'][0]"
	sspLink1 = "$['system-security-plan']['system-implementation']['leveraged-authorizations'][0]['links'][1]"
	missing  = "$['system-security-plan']['control-implementation']['implemented-requirements'][0]" +
		"['by-components'][0]['links'][0]"
)

// fakeRemoteResult is the result of one call of a fake resolver.
type fakeRemoteResult struct {
	target jsontree.Value
	stop   bool
	err    error
}

// fakeRemoteResolver records the requested locations. A result of results serves one call in call order. The fields
// target, stop and err give the result of each call when results is nil.
type fakeRemoteResolver struct {
	locations []string
	results   []fakeRemoteResult
	target    jsontree.Value
	stop      bool
	err       error
}

// resolve implements ResolveLink.
func (f *fakeRemoteResolver) resolve(location jsontree.Path) (jsontree.Value, bool, error) {
	f.locations = append(f.locations, location.String())
	if len(f.results) > 0 {
		result := f.results[0]
		f.results = f.results[1:]
		return result.target, result.stop, result.err
	}
	return f.target, f.stop, f.err
}

// remoteCorpusTree reads a document of the resolution corpus of the pinned archive.
func remoteCorpusTree(t *testing.T, name string) jsontree.Value {
	t.Helper()
	archive := pinnedArchive(t)
	data, err := fs.ReadFile(archive, path.Join("corpus", specpin.Release(), "documents", "resolution", name))
	if err != nil {
		t.Fatal(err)
	}
	return tree(t, string(data))
}

// remoteEntry returns the one entry of the pinned manifest that has remote queries.
func remoteEntry(t *testing.T) Entry {
	t.Helper()
	for _, entry := range Entries() {
		if entry.Remote != nil {
			return entry
		}
	}
	t.Fatal("the pinned manifest has no entry with remote")
	return Entry{}
}

// TestEntriesWithRemote checks the remote member of the pinned entry [CNS-027].
func TestEntriesWithRemote(t *testing.T) {
	const id = "oscal-ssp-by-component-uuid-index"
	var found int
	for _, e := range Entries() {
		if e.ID == id {
			found++
			if e.Remote == nil {
				t.Fatalf("the entry %q has no remote member", id)
			}
			wantLink := "$[0]['system-implementation']['leveraged-authorizations'][*]" +
				"['links'][?@['rel'] == 'system-security-plan']"
			if len(e.Remote.LinkTexts) != 1 || e.Remote.LinkTexts[0] != wantLink {
				t.Errorf("the link queries are %q, want %q", e.Remote.LinkTexts, wantLink)
			}
		} else if e.Remote != nil {
			t.Errorf("the entry %q has a remote member", e.ID)
		}
	}
	if found != 1 {
		t.Errorf("the manifest has %d entries %q, want one", found, id)
	}
}

// TestRemoteEntryPanics checks the two manifest shapes that the remote member does not permit.
func TestRemoteEntryPanics(t *testing.T) {
	cases := map[string]string{
		"remote on another kind": `{"format":1,"entries":[{"kind":"expect","id":"x","target":["$[0]"],` +
			`"test":"$[0]","remote":{"link":[],"target":[]}}]}`,
		"a partial index with no remote": `{"format":1,"entries":[{"kind":"index","id":"x",` +
			`"index-name":"i","partial":true,"target":["$[0]"],` +
			`"key-fields":[{"target":["$[0]['id']"]}]}]}`,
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

// TestRemoteManifestQueries tests [CNS-027.01] and [CNS-027.02].
func TestRemoteManifestQueries(t *testing.T) {
	entry := remoteEntry(t)
	root := remoteCorpusTree(t, "ssp-remote-satisfied.json")
	r := newRun([]Entry{entry}, root, workFor(root, WorkPerNode))
	r.shareContexts()
	contexts := r.contextNodes(&entry)
	if len(contexts) != 1 {
		t.Fatalf("the context query selects %d nodes, want one", len(contexts))
	}
	links := entry.Remote.Link.SelectKeysFrom(r.table, contexts[0])
	if len(links) != 1 {
		t.Fatalf("the link query selects %d nodes, want one", len(links))
	}
	if got := r.table.Path(links[0].Key).String(); got != sspLink0 {
		t.Errorf("the link query selects %s, want %s", got, sspLink0)
	}

	target := remoteRootValue(remoteCorpusTree(t, "ssp-leveraged-remote-key.json"))
	if target == nil {
		t.Fatal("the target has no root value")
	}
	targetRun := newRun([]Entry{entry}, target, workFor(target, WorkPerNode))
	nodes := entry.Remote.Target.SelectKeysFrom(targetRun.table, query.Ref{Value: target, Key: query.Root})
	if len(nodes) != 1 {
		t.Fatalf("the target query selects %d nodes, want one", len(nodes))
	}
	keys := targetRun.keysOf(&entry, nodes[0])
	if len(keys) != 1 {
		t.Fatalf("the remote target node has keys %q, want one", keys)
	}
}

// TestCheckRemoteSatisfied tests [CNS-028.01].
func TestCheckRemoteSatisfied(t *testing.T) {
	target := remoteCorpusTree(t, "ssp-leveraged-remote-key.json")
	resolver := &fakeRemoteResolver{target: target}
	res, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-satisfied.json"), resolver.resolve, false)
	if err != nil {
		t.Fatalf("CheckRemote: %v", err)
	}
	if len(res.Failures) != 0 {
		t.Errorf("failures = %v, want none", res.Failures)
	}
	if len(resolver.locations) != 1 || resolver.locations[0] != sspLink0 {
		t.Errorf("resolved links = %q, want [%s]", resolver.locations, sspLink0)
	}
}

// TestCheckRemoteUnsatisfied tests [CNS-028.02].
func TestCheckRemoteUnsatisfied(t *testing.T) {
	target := remoteCorpusTree(t, "ssp-leveraged-remote-key.json")
	resolver := &fakeRemoteResolver{target: target}
	res, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-unsatisfied.json"), resolver.resolve, false)
	if err != nil {
		t.Fatalf("CheckRemote: %v", err)
	}
	if len(res.Failures) != 1 {
		t.Fatalf("failures = %v, want one", res.Failures)
	}
	failure := res.Failures[0]
	if failure.ID != "oscal-by-component-uuid-index" || failure.Location.String() != missing {
		t.Errorf("failure = %s %s, want oscal-by-component-uuid-index %s", failure.ID, failure.Location, missing)
	}
}

// TestCheckRemoteNoDocumentLink tests [CNS-028.03].
func TestCheckRemoteNoDocumentLink(t *testing.T) {
	resolver := &fakeRemoteResolver{}
	res, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-no-link.json"), resolver.resolve, false)
	if err != nil {
		t.Fatalf("CheckRemote: %v", err)
	}
	if len(res.Failures) != 1 || res.Failures[0].ID != "oscal-by-component-uuid-index" ||
		res.Failures[0].Location.String() != missing {
		t.Errorf("failures = %v, want the failure at %s", res.Failures, missing)
	}
	if len(resolver.locations) != 0 {
		t.Errorf("resolved links = %q, want none", resolver.locations)
	}
}

// TestCheckRemoteLocalAndRemoteKey tests [CNS-029.01].
func TestCheckRemoteLocalAndRemoteKey(t *testing.T) {
	resolver := &fakeRemoteResolver{target: remoteCorpusTree(t, "ssp-leveraged-local-key.json")}
	res, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-local-key.json"), resolver.resolve, false)
	if err != nil {
		t.Fatalf("CheckRemote: %v", err)
	}
	if len(res.Failures) != 0 {
		t.Errorf("failures = %v, want none", res.Failures)
	}
}

// TestCheckRemoteDoesNotReadTargetLinks tests [CNS-029.02].
func TestCheckRemoteDoesNotReadTargetLinks(t *testing.T) {
	resolver := &fakeRemoteResolver{target: remoteCorpusTree(t, "ssp-leveraged-with-link.json")}
	res, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-satisfied.json"), resolver.resolve, false)
	if err != nil {
		t.Fatalf("CheckRemote: %v", err)
	}
	if len(res.Failures) != 0 {
		t.Errorf("failures = %v, want none", res.Failures)
	}
	if len(resolver.locations) != 1 || resolver.locations[0] != sspLink0 {
		t.Errorf("resolved links = %q, want only %s", resolver.locations, sspLink0)
	}
}

// TestCheckRemoteUnresolved tests [CNS-030.01] to [CNS-030.03].
func TestCheckRemoteUnresolved(t *testing.T) {
	t.Run("not found in non-strict mode", func(t *testing.T) {
		resolver := &fakeRemoteResolver{err: oscalerr.NewNotFound(sspLink0, nil)}
		res, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-satisfied.json"), resolver.resolve, false)
		if err != nil {
			t.Fatalf("CheckRemote: %v", err)
		}
		if len(res.Failures) != 0 {
			t.Errorf("failures = %v, want none", res.Failures)
		}
	})
	t.Run("not found in strict mode", func(t *testing.T) {
		resolver := &fakeRemoteResolver{err: oscalerr.NewNotFound(sspLink0, nil)}
		_, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-satisfied.json"), resolver.resolve, true)
		if !errors.Is(err, oscalerr.ErrNotFound) {
			t.Errorf("error = %v, want the not-found category", err)
		}
	})
	t.Run("another document type in strict mode", func(t *testing.T) {
		resolver := &fakeRemoteResolver{err: oscalerr.NewDocumentTypeMismatch("system-security-plan")}
		_, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-satisfied.json"), resolver.resolve, true)
		if !errors.Is(err, oscalerr.ErrDocumentTypeMismatch) {
			t.Errorf("error = %v, want the document-type-mismatch category", err)
		}
	})
}

// TestCheckRemoteTwoLinks tests [CNS-030.05] and [CNS-030.06].
func TestCheckRemoteTwoLinks(t *testing.T) {
	t.Run("one link resolves in non-strict mode", func(t *testing.T) {
		resolver := &fakeRemoteResolver{results: []fakeRemoteResult{
			{target: remoteCorpusTree(t, "ssp-leveraged-remote-key.json")},
			{err: oscalerr.NewNotFound(sspLink1, nil)},
		}}
		res, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-two-links.json"), resolver.resolve, false)
		if err != nil {
			t.Fatalf("CheckRemote: %v", err)
		}
		if len(res.Failures) != 0 {
			t.Errorf("failures = %v, want none", res.Failures)
		}
		if len(resolver.locations) != 2 || resolver.locations[0] != sspLink0 || resolver.locations[1] != sspLink1 {
			t.Errorf("resolved links = %q, want both links in order", resolver.locations)
		}
	})
	t.Run("two links do not resolve in strict mode", func(t *testing.T) {
		first := oscalerr.NewNotFound(sspLink0, nil)
		resolver := &fakeRemoteResolver{results: []fakeRemoteResult{
			{err: first},
			{err: oscalerr.NewReadError(sspLink1, nil)},
		}}
		_, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-two-links.json"), resolver.resolve, true)
		if !errors.Is(err, oscalerr.ErrNotFound) {
			t.Errorf("error = %v, want the not-found category of the first link", err)
		}
		if len(resolver.locations) != 1 || resolver.locations[0] != sspLink0 {
			t.Errorf("resolved links = %q, want only the first link", resolver.locations)
		}
	})
}

// TestCheckRemoteResolvesOneLocationOnce gives two remote entries the same link. The resolver runs once, and the keys
// complete both indexes.
func TestCheckRemoteResolvesOneLocationOnce(t *testing.T) {
	const (
		context = "$['doc']"
		link    = "$[0]['links'][*]"
		target  = "$[0]['items'][*]"
	)
	entry := func(id, name, kind string) string {
		return `{"kind":"` + kind + `","id":"` + id + `","index-name":"` + name + `","partial":true,` +
			`"context":{"document":["` + context + `"]},"target":["` + target + `"],` +
			`"key-fields":[{"target":["$[0]['k']"]}],` +
			`"remote":{"link":["` + link + `"],"target":["` + target + `"]}}`
	}
	hasKey := func(id, name string) string {
		return `{"kind":"index-has-key","id":"` + id + `","index-name":"` + name + `","partial":true,` +
			`"context":{"document":["` + context + `"]},"target":["$[0]['refs'][*]"],` +
			`"key-fields":[{"target":["$[0]"]}]}`
	}
	entries := build(t,
		entry("first-index", "first", "index"), entry("second-index", "second", "index"),
		hasKey("first-ref", "first"), hasKey("second-ref", "second"))
	root := tree(t, `{"doc":{"links":[{"href":"https://example.org/ssp.json"}],"refs":["k"]}}`)
	remoteTarget := tree(t, `{"root":{"items":[{"k":"k"}]}}`)
	resolver := &fakeRemoteResolver{target: remoteTarget}
	res, err := checkRemote(Default, entries, root, resolver.resolve, false, WorkPerNode)
	if err != nil {
		t.Fatalf("checkRemote: %v", err)
	}
	if len(res.Failures) != 0 {
		t.Errorf("failures = %v, want none", res.Failures)
	}
	if len(resolver.locations) != 1 || resolver.locations[0] != "$['doc']['links'][0]" {
		t.Errorf("resolved links = %q, want one link", resolver.locations)
	}
}

// TestCheckRemoteTwoIndexNames checks that a remote node gives its keys to the index of the name of each entry that
// selects it, and that an index-has-key entry of a name with no remote key fails [CNS-028].
//
//spec:proves CNS-028.04
func TestCheckRemoteTwoIndexNames(t *testing.T) {
	const (
		context = "$['doc']"
		link    = "$[0]['links'][*]"
	)
	entry := func(id, name, target string) string {
		return `{"kind":"index","id":"` + id + `","index-name":"` + name + `","partial":true,` +
			`"context":{"document":["` + context + `"]},"target":["` + target + `"],` +
			`"key-fields":[{"target":["$[0]['k']"]}],` +
			`"remote":{"link":["` + link + `"],"target":["` + target + `"]}}`
	}
	hasKey := func(id, name string) string {
		return `{"kind":"index-has-key","id":"` + id + `","index-name":"` + name + `","partial":true,` +
			`"context":{"document":["` + context + `"]},"target":["$[0]['refs'][*]"],` +
			`"key-fields":[{"target":["$[0]"]}]}`
	}
	entries := build(t,
		entry("a-index", "a", "$[0]['a'][*]"),
		entry("b-index", "b", "$[0]['b'][*]"),
		hasKey("a-ref", "a"), hasKey("b-ref", "b"))
	root := tree(t, `{"doc":{"links":[{"href":"https://example.org/ssp.json"}],"refs":["k"]}}`)
	remoteTarget := tree(t, `{"root":{"a":[],"b":[{"k":"k"}]}}`)
	resolver := &fakeRemoteResolver{target: remoteTarget}
	res, err := checkRemote(Default, entries, root, resolver.resolve, false, WorkPerNode)
	if err != nil {
		t.Fatalf("checkRemote: %v", err)
	}
	if len(res.Failures) != 1 || res.Failures[0].ID != "a-ref" ||
		res.Failures[0].Location.String() != "$['doc']['refs'][0]" {
		t.Errorf("failures = %v, want a-ref $['doc']['refs'][0]", res.Failures)
	}
	if len(resolver.locations) != 1 || resolver.locations[0] != "$['doc']['links'][0]" {
		t.Errorf("resolved links = %q, want one link", resolver.locations)
	}
}

// TestCheckRemoteStop checks that stop returns its error in non-strict mode.
func TestCheckRemoteStop(t *testing.T) {
	stopErr := errors.New("stop the check")
	resolver := &fakeRemoteResolver{stop: true, err: stopErr}
	_, err := CheckRemote(Default, remoteCorpusTree(t, "ssp-remote-satisfied.json"), resolver.resolve, false)
	if !errors.Is(err, stopErr) {
		t.Errorf("error = %v, want the error of stop", err)
	}
	if len(resolver.locations) != 1 {
		t.Errorf("resolved links = %q, want one link", resolver.locations)
	}
}

// TestCheckRemoteWorkLimit gives one work unit for each node, so link selection passes the limit [CEV-007].
func TestCheckRemoteWorkLimit(t *testing.T) {
	root := remoteCorpusTree(t, "ssp-remote-satisfied.json")
	_, err := checkRemote(Default, Entries(), root, (&fakeRemoteResolver{}).resolve, false, 1)
	if !errors.Is(err, ErrWorkLimit) {
		t.Errorf("error = %v, want ErrWorkLimit", err)
	}
}
