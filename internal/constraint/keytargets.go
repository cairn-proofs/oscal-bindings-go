package constraint

import (
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/query"
)

// KeyTargets returns the locations of the target nodes of each index-has-key entry whose index is index. It selects
// the document context nodes and then the target nodes on one location table, and gives each target location once, in
// the order of selection. It applies no limit of the constraint check [QRY-008].
func KeyTargets(root jsontree.Value, index string) []jsontree.Path {
	table := query.NewTable()
	var paths []jsontree.Path
	var seen keySet
	for i := range Entries() {
		e := &Entries()[i]
		if e.Kind != IndexHasKey || e.IndexName != index || e.Context == nil {
			continue
		}
		for _, ctx := range e.Context.SelectKeys(table, root) {
			for _, target := range e.Target.SelectKeysFrom(table, ctx) {
				if seen.add(target.Key) {
					paths = append(paths, table.Path(target.Key))
				}
			}
		}
	}
	return paths
}
