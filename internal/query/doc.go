// Package query compiles the queries of the constraint manifest and selects nodes from a JSON tree.
//
// A query has the syntax of RFC 9535 that the pinned manifest uses: the root, child segments and descendant segments
// with a name, an index, a wildcard or a filter. A filter has existence tests, comparisons of a node with a string
// literal, calls of match(), and the operators !, && and ||. Compile gives an error for other syntax [QRY-003].
//
// Compile takes one text or several. For several texts, the query is their union. A query selects each node once, and
// a union selects each node once [QRY-006]. Select reads the tree in one pass, and it does not scan the items of an
// array to find an index [QRY-008]. Each selected node carries its location [QRY-005]. ComparePaths orders locations
// [QRY-007].
//
// The requirements of this package are in openspec/specs/query-engine/spec.md.
package query
