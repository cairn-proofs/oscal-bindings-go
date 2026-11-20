package gen

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

var (
	inputsOnce sync.Once
	inputsVal  Inputs
	inputsErr  error
)

// pinnedInputs returns the three input files of the pinned archive.
func pinnedInputs(t *testing.T) Inputs {
	t.Helper()
	inputsOnce.Do(func() {
		src, err := specartifact.Pinned()
		if err != nil {
			inputsErr = err
			return
		}
		fsys, err := src.Open()
		if err != nil {
			inputsErr = err
			return
		}
		release := specpin.Release()
		inputsVal, inputsErr = ReadInputs(fsys, release)
	})
	if inputsErr != nil {
		t.Fatal(inputsErr)
	}
	return inputsVal
}

// editManifest returns a copy of in whose names.json is changed by edit.
func editManifest(t *testing.T, in Inputs, edit func(m map[string]any)) Inputs {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(in.Manifest, &m); err != nil {
		t.Fatal(err)
	}
	edit(m)
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	in.Manifest = data
	return in
}

// entries returns the entries of a decoded manifest.
func entries(m map[string]any) []map[string]any {
	var out []map[string]any
	for _, e := range m["types"].([]any) {
		out = append(out, e.(map[string]any))
	}
	return out
}

func entryNamed(t *testing.T, m map[string]any, name string) map[string]any {
	t.Helper()
	for _, e := range entries(m) {
		if e["name"] == name {
			return e
		}
	}
	t.Fatalf("no entry named %s", name)
	return nil
}
