// Package jsontree reads a JSON document into a tree and gives the location of each node of the tree.
//
// A node is a Value. Each Value is one of six types: Null, Bool, Number, String, Array and Object. A Number holds
// the text of the number as the input wrote it. An Array holds its items in input order. An Object is a list of
// Member values in input order, not a map. A String holds only Unicode scalar values.
//
// Parse reads the tree from bytes. It reports a parse error for each input that is not valid UTF-8 or not valid JSON,
// for an object with a duplicate key, for a string with an escape of a lone surrogate, and for nesting over MaxDepth.
// It stops at the first fault of the input. The limit on nesting depth is documented as json-depth in docs/limits.md.
//
// Walk calls a function for each node of a tree, with the Path of the node. A Path is a list of steps from the
// root. A Path renders as an RFC 9535 Normalized Path. The Path that Walk passes to the function is valid only during
// that call. A caller that keeps a Path must copy it.
//
// The requirements of this package are in openspec/specs/json-tree/spec.md. The limits are in docs/limits.md.
package jsontree
