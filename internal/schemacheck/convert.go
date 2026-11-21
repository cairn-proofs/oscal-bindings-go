package schemacheck

import "github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"

// convert turns a tree into the values that the JSON Schema library takes: map[string]any, []any, json.Number, string,
// bool and nil. A number goes to the library as its stand-in [design decision 8]. The conversion loses the order of the
// members. The checker does not need it, because it resolves locations on the tree.
func convert(v jsontree.Value) any {
	switch v := v.(type) {
	case jsontree.Null:
		return nil
	case jsontree.Bool:
		return bool(v)
	case jsontree.Number:
		return classOf(string(v)).standIn()
	case jsontree.String:
		return string(v)
	case jsontree.Array:
		items := make([]any, len(v))
		for i, item := range v {
			items[i] = convert(item)
		}
		return items
	case jsontree.Object:
		members := make(map[string]any, len(v))
		for _, m := range v {
			members[m.Key] = convert(m.Value)
		}
		return members
	}
	panic("schemacheck: unknown kind of tree node")
}
