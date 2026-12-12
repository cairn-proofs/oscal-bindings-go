package canonical

import (
	"io/fs"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

func TestTreeEqualsJSONForCorpusDocuments(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	root := "corpus/" + specpin.Release() + "/documents/valid"
	checked := 0
	err = fs.WalkDir(archive, root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || len(name) < 5 || name[len(name)-5:] != ".json" {
			return nil
		}
		data, err := fs.ReadFile(archive, name)
		if err != nil {
			return err
		}
		tree, err := jsontree.Parse(data)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return nil
		}
		fromTree, err := Tree(tree)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return nil
		}
		fromJSON, err := JSON(data)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return nil
		}
		if string(fromTree) != string(fromJSON) {
			t.Errorf("%s: Tree and JSON differ", name)
		}
		checked++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no corpus document checked")
	}
}

func TestTreeRejectsANumberWithoutADouble(t *testing.T) {
	if _, err := Tree(jsontree.Number("1e999")); err == nil {
		t.Fatal("Tree accepted 1e999")
	}
}
