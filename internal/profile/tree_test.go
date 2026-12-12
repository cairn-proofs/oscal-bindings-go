package profile

import (
	"io/fs"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/canonical"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

func TestTreeRoundTripOfCorpusDocument(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	name := "corpus/" + specpin.Release() + "/documents/resolution/rp-basic.json"
	data, err := fs.ReadFile(archive, name)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := jsontree.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	fromJSON, err := canonical.JSON(data)
	if err != nil {
		t.Fatal(err)
	}
	fromTree, err := canonical.Tree(toTree(fromTree(tree)))
	if err != nil {
		t.Fatal(err)
	}
	if string(fromTree) != string(fromJSON) {
		t.Fatalf("round trip differs:\n%s\n%s", fromTree, fromJSON)
	}
}

func TestSetObjectsWithEmptySliceRemovesMember(t *testing.T) {
	obj := &object{}
	obj.set("controls", []any{&object{}})
	obj.setObjects("controls", nil)
	if _, ok := obj.get("controls"); ok {
		t.Fatal("setObjects left an empty controls member")
	}
}

func TestCloneExcept(t *testing.T) {
	original := parseObject(t, `{"id":"x","nested":{"v":"a"},"drop":true}`)
	copy := cloneExcept(original, "drop")
	if _, ok := copy.get("drop"); ok {
		t.Fatal("cloneExcept kept the omitted member")
	}
	nested, _ := copy.object("nested")
	nested.set("v", "b")
	originalNested, _ := original.object("nested")
	if value, _ := originalNested.str("v"); value != "a" {
		t.Fatal("cloneExcept shared a nested object with the original")
	}
}
