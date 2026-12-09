# query-engine Specification

## Purpose

Defines the query engine of this binding. The engine compiles the RFC 9535 queries of the
constraint manifest, selects nodes from the JSON tree, gives the location of each node, and orders
locations.

## Requirements

### Requirement: QRY-001 The engine compiles the segments and selectors that the manifest uses

The engine SHALL compile a query of RFC 9535 that has this syntax:

1. The root `$`, then zero or more segments.
2. A segment is a child segment `[S]` or a descendant segment `..[S]`. S is one selector.
3. A selector is a name, an index, `*`, or a filter `?E`. An index is 0, or a number from 1 to
   9007199254740991 with no leading zero.
4. A name is a string in single or double quotes, with the escapes of RFC 9535.
5. Blank space between tokens is as RFC 9535 allows.

#### Scenario: QRY-001.01 The root alone

- **WHEN** the query is `$`
- **THEN** the engine compiles it, and it selects the root of the tree

#### Scenario: QRY-001.02 A name in double quotes

- **WHEN** the query is `$["a"]`
- **THEN** the engine compiles it, and it selects what `$['a']` selects

#### Scenario: QRY-001.03 Blank space

- **WHEN** the query is `$ [ 'a' ] [ ? @['b'] ]`
- **THEN** the engine compiles it

### Requirement: QRY-002 The engine compiles the filter expressions that the manifest uses

The engine SHALL compile a filter expression E of one of these forms:

1. An existence test: `@` with child segments of [QRY-001].
2. A comparison `A == B`. One of A and B is a string literal. The other is `@` with name and index
   segments only.
3. `match(@..., 'P')`. `@...` has name and index segments only. P is a string literal.
4. `E && E`, `E || E` and `(E)`. `&&` binds before `||`.
5. `!` before an existence test, before a `match` call, or before `(E)`.

#### Scenario: QRY-002.01 Precedence

- **WHEN** the query is `$[?!@['ns'] || @['ns'] == 'u' && @['n'] == 'x']`
- **THEN** the engine reads the filter as `(!@['ns']) || ((@['ns'] == 'u') && (@['n'] == 'x'))`

#### Scenario: QRY-002.02 Parentheses around a test

- **WHEN** the query is `$[?!(@['depends-on'])]`
- **THEN** the engine compiles it

#### Scenario: QRY-002.03 A comparison with the literal on the left

- **WHEN** the query is `$[?'u' == @['ns']]`
- **THEN** the engine compiles it, and it selects what `$[?@['ns'] == 'u']` selects

#### Scenario: QRY-002.04 A negation before a call

- **WHEN** the query is `$[?!match(@['h'], 'a')]`
- **THEN** the engine compiles it

### Requirement: QRY-003 The engine gives a compile error for other text

The engine SHALL give a compile error for text that is not a query of [QRY-001] and [QRY-002]. The
error SHALL give the byte offset of the first fault. This includes a `match` pattern that RFC 9485
does not allow. The engine SHALL NOT compile any query from that text.

#### Scenario: QRY-003.01 Syntax that RFC 9535 defines and the engine does not compile

- **WHEN** the query is one of `$[1:3]`, `$[-1]`, `$['a','b']`, `$.a`, `$..a`, `$[?@['a'] != 'x']`,
  `$[?@['n'] < 1]`, `$[?@['n'] == 1]` and `$[?count(@[*]) == 1]`
- **THEN** the engine gives a compile error for each

#### Scenario: QRY-003.05 Text that RFC 9535 does not allow

- **WHEN** the query is `$[?!@['a'] == 'x']`, `$[?!!@['a']]`, `$[01]` or `$[9007199254740992]`
- **THEN** the engine gives a compile error for each

#### Scenario: QRY-003.06 A descendant segment in a filter

- **WHEN** the query is `$[?@..['a']]`
- **THEN** the engine gives a compile error

#### Scenario: QRY-003.02 Text that is not a query

- **WHEN** the query is `$['a'`
- **THEN** the engine gives a compile error with the offset 5

#### Scenario: QRY-003.03 A pattern that is not an I-Regexp

- **WHEN** the query is `$[?match(@['a'], '\\d')]`
- **THEN** the engine gives a compile error

#### Scenario: QRY-003.04 The queries of the manifest

- **WHEN** the engine compiles each distinct query in `manifest/<release>/constraints.json` of the
  pinned archive
- **THEN** each query compiles

### Requirement: QRY-004 A query selects the nodes that RFC 9535 defines

For a tree, a query SHALL select the nodes that RFC 9535 defines for it. The relative query of a
filter starts at the node that the filter tests. A filter tests each item of an array and each
member value of an object.

#### Scenario: QRY-004.01 A name

- **WHEN** the query is `$['a']` and the tree is `{"a":1,"b":2}`
- **THEN** the query selects the node 1

#### Scenario: QRY-004.02 An index

- **WHEN** the query is `$[1]` and the tree is `[10,20,30]`, and then the query is `$[5]`
- **THEN** the first query selects the node 20, and the second query selects no node

#### Scenario: QRY-004.03 A wildcard

- **WHEN** the query is `$[*]` and the tree is `{"b":1,"a":2}`, and then the tree is `[1,2]`
- **THEN** the query selects two nodes for each tree

#### Scenario: QRY-004.04 A name on a value that is not an object

- **WHEN** the query is `$['a']` and the tree is `[1]`
- **THEN** the query selects no node

#### Scenario: QRY-004.05 A descendant segment

- **WHEN** the query is `$..['a']` and the tree is `{"a":1,"b":[{"a":2}],"c":{"a":{"a":3}}}`
- **THEN** the query selects four nodes: the values 1, 2 and 3, and the object that holds 3

#### Scenario: QRY-004.06 An existence test

- **WHEN** the query is `$[?@['isbn']]` and the tree is `[{"isbn":"x"},{"t":1},{"isbn":null}]`
- **THEN** the query selects the first item and the third item

#### Scenario: QRY-004.07 A filter on the members of an object

- **WHEN** the query is `$[?@['a']]` and the tree is `{"x":{"a":1},"y":{}}`
- **THEN** the query selects the value of the member `x`

#### Scenario: QRY-004.08 A comparison

- **WHEN** the query is `$[?@['k'] == 'x']` and the tree is `[{"k":"x"},{"k":"y"},{},{"k":1}]`
- **THEN** the query selects the first item only

#### Scenario: QRY-004.09 A negation and a disjunction

- **WHEN** the query is `$[?!@['ns'] || @['ns'] == 'u']` and the tree is
  `[{},{"ns":"u"},{"ns":"v"}]`
- **THEN** the query selects the first item and the second item

#### Scenario: QRY-004.10 A match of the full string

- **WHEN** the query is `$[?match(@['h'], '#(.|\\n|\\r)*')]` and the tree is
  `[{"h":"#a"},{"h":"x#a"},{"h":"#a\rb"},{"h":1}]`
- **THEN** the query selects the first item and the third item

#### Scenario: QRY-004.11 An index on an object

- **WHEN** the query is `$[0]` and the tree is `{"0":1}`
- **THEN** the query selects no node

#### Scenario: QRY-004.12 A wildcard and a filter on a scalar

- **WHEN** the query is `$[*]` or `$[?@['a']]` and the tree is `1`
- **THEN** the query selects no node

#### Scenario: QRY-004.13 A filter after a descendant segment

- **WHEN** the query is `$..[?@['a']]` and the tree is `{"x":{"a":1},"y":[{"a":2}]}`
- **THEN** the query selects the value of `x` and the first item of `y`

### Requirement: QRY-005 Each selected node carries its location

Each node that a query selects SHALL carry its location. The location is the RFC 9535 Normalized
Path of the node in the tree, as [JTR-004] states ([CNS-024]).

#### Scenario: QRY-005.01 The root

- **WHEN** the query is `$`
- **THEN** the location of the selected node is `$`

#### Scenario: QRY-005.02 Nested nodes

- **WHEN** the query is `$..['a']` and the tree is `{"a":[{"a":1}]}`
- **THEN** the locations are `$['a']` and `$['a'][0]['a']`

### Requirement: QRY-006 Each node is selected once

A query SHALL select each node once. A union of queries SHALL select each node once, even when
several of its queries select the node ([CNS-006]). Two selections are the same node when they have
the same location ([CNS-024]).

#### Scenario: QRY-006.01 Two descendant segments reach one node twice

- **WHEN** the query is `$..['a']..['b']` and the tree is `{"a":{"a":{"b":1}}}`
- **THEN** the query selects one node, at `$['a']['a']['b']`

#### Scenario: QRY-006.02 Two queries select the same node

- **WHEN** the union of `$['a']` and `$[*]` runs on the tree `{"a":1}`
- **THEN** the union selects one node

#### Scenario: QRY-006.03 Two queries that name the same member

- **WHEN** the union of `$['a']` and `$["a"]` runs on the tree `{"a":1}`
- **THEN** the union selects one node

### Requirement: QRY-007 One function orders two locations

The engine SHALL give one function that compares two locations as [CNS-026] states. The function
SHALL give the same result for the same two locations, whatever query selected them.

#### Scenario: QRY-007.01 Two equal locations

- **WHEN** the two locations are the same
- **THEN** the function reports that neither comes first

#### Scenario: QRY-007.02 The query does not decide the order

- **WHEN** the queries `$..['a']` and `$[*]` select nodes of one tree, and the function sorts the
  nodes of both results together
- **THEN** the order of the sorted nodes is the same for each order of the input

### Requirement: QRY-008 The work of a query is linear in the nodes that it reaches

For one query, or for one union of queries, the work of the engine SHALL be at most proportional to
the number of nodes that its segments reach, times the number of its segments. A segment in a
filter counts as a segment of the query. The engine SHALL NOT
scan the items of an array to find the item of an index.

#### Scenario: QRY-008.01 Six descendant segments in a deep tree

- **WHEN** the tree is `{"a":{"a":...{"a":1}...}}` with 300 nested members named `a`, and the
  query is `$..['a']..['a']..['a']..['a']..['a']..['a']`
- **THEN** the query selects 295 nodes, and the selection ends in less than one second

[QRY-001]: #requirement-qry-001-the-engine-compiles-the-segments-and-selectors-that-the-manifest-uses
[QRY-002]: #requirement-qry-002-the-engine-compiles-the-filter-expressions-that-the-manifest-uses
[JTR-004]: ../json-tree/spec.md#requirement-jtr-004-a-location-renders-as-an-rfc-9535-normalized-path
[CNS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-006-a-binding-evaluates-the-queries-of-the-manifest-as-rfc-9535-defines
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order

### Requirement: QRY-009 A query can select nodes as keys of a location table

The engine SHALL give a way to select the nodes of a query as keys of a location table. In one
table, two selections of one location give the same key. The engine SHALL build a location only on
request, SHALL NOT copy it for a selection, and SHALL count the children that its runs read.

#### Scenario: QRY-009.01 Two queries select one node

- **WHEN** the tree is `{"a":{"b":{"c":1}}}`, and the queries `$..['c']` and `$['a']..['c']` run
  with one table
- **THEN** each run selects the node at `$['a']['b']['c']`, and the two keys are equal

#### Scenario: QRY-009.02 The location of a key

- **WHEN** a run selects a node, and the table builds the location of its key
- **THEN** the location is the one that `Select` gives for the same node ([QRY-005])

#### Scenario: QRY-009.03 The count of reads

- **WHEN** a keyed run and `Select` run the same query on the same tree, and each counts its reads
- **THEN** the two counts are equal

### Requirement: QRY-010 A keyed run can start at a node that has a key

A keyed run SHALL be able to start at a node that has a key. It runs the query on an array that
holds that node. The location of a selected node is the start location followed by the steps after
the first step.

#### Scenario: QRY-010.01 Two runs select one node

- **WHEN** the tree is `{"a":{"b":{"c":1}}}`, and the query `$[0]..['c']` runs from the node at
  `$['a']` and from the node at `$['a']['b']` with one table
- **THEN** each run selects the node at `$['a']['b']['c']`, and the two keys are equal

#### Scenario: QRY-010.02 The location of a key

- **WHEN** a run selects a node, and the table builds the location of its key
- **THEN** the location is the start location followed by the steps after `$[0]` of the location
  that `Select` gives for the same query on an array that holds the start node ([QRY-005])

#### Scenario: QRY-010.03 A run from each of many nested nodes

- **WHEN** the tree is `{"a":{"a":...{"a":1}...}}` with 300 nested members named `a`, and the
  query `$[0]..['a']` runs from the value of each of these members with one table
- **THEN** the runs select 44,850 nodes in all, they end in less than one second, and they
  allocate less than 32 MB

### Requirement: QRY-011 The table compares two keys as the function of QRY-007 compares locations

The table SHALL compare two keys as the function of [QRY-007] compares their locations. A
comparison SHALL build no location, and its work SHALL be at most proportional to the steps of
the two locations.

#### Scenario: QRY-011.01 The same order as the function of QRY-007

- **WHEN** a tree holds nodes in the members `a` and `b` of an object, at the indexes 2 and 10 of
  an array, and a node inside another node, and the table compares the keys of each pair of them
- **THEN** each result is the result of the function of [QRY-007] for the two locations

#### Scenario: QRY-011.02 No allocation at depth

- **WHEN** the table compares two keys at depth 900
- **THEN** the comparison allocates no memory

[QRY-005]: #requirement-qry-005-each-selected-node-carries-its-location
[QRY-007]: #requirement-qry-007-one-function-orders-two-locations

### Requirement: QRY-012 A union of queries gives the nodes of each query in one read

The engine SHALL give a call that reads the tree once with a union of queries and returns the
nodes of each query of the union, in the order of the texts that `Compile` got. A node SHALL be in
the list of a query once. The call SHALL read each child of the tree at most once, however many
queries the union has.

#### Scenario: QRY-012.01 Each query gets its own nodes

- **WHEN** the call runs the distinct queries of the pinned manifest as one union on each JSON
  document of the corpus of the pinned archive, and on the NIST SP 800-53 rev5 catalog
- **THEN** the list of each query holds the locations that the query selects when it runs on its
  own

#### Scenario: QRY-012.02 One read for many queries

- **WHEN** the call runs the distinct queries of the pinned manifest as one union on each of the
  documents of scenario QRY-012.01
- **THEN** the table counts at most one read for each node of the tree

#### Scenario: QRY-012.03 A tree with no root

- **WHEN** the call runs a union of two queries on no tree
- **THEN** it returns two empty lists

### Requirement: QRY-013 A selection can give values with no location

The engine SHALL give a call that runs a query on an array that holds a start value, as the call of
requirement QRY-010 does, and returns the selected values with no key. The call SHALL add no
location to the table. It SHALL add its reads to the table.

#### Scenario: QRY-013.01 The same values with no location

- **WHEN** the call runs each distinct query of the pinned manifest on each JSON document of the
  corpus of the pinned archive, and on the NIST SP 800-53 rev5 catalog
- **THEN** it returns the values that the call of requirement QRY-010 returns, in the same order
- **AND** the table holds the same number of locations as before the call
- **AND** the table counts the same reads as the call of requirement QRY-010 counts
