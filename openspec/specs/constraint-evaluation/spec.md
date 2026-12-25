# constraint-evaluation Specification

## Purpose
Defines how this binding applies the constraint manifest to a document. Covers the copy of the
manifest, the interface of the evaluator, the entries that can fail, the order of the failures,
the entry of the parse error, and the limit on repeated work.

## Requirements

### Requirement: CEV-001 The evaluated manifest is the one of the pinned archive

The binding SHALL hold a copy of the constraint manifest `manifest/<release>/constraints.json` of
the pinned spec artifact. The copy SHALL have the bytes of its file in that artifact. The evaluator
SHALL read its entries from the copy.

#### Scenario: CEV-001.01 The copy has the bytes of the archive

- **WHEN** the binding is built from the pinned spec artifact
- **THEN** the copy of the manifest has the bytes of its file in the artifact

#### Scenario: CEV-001.02 A copy that differs from its file

- **WHEN** the copy has other bytes than its file in the pinned spec artifact
- **THEN** a test of the binding fails

### Requirement: CEV-002 One interface evaluates the entries on a tree

The evaluator SHALL give one interface. It takes the entries of the manifest and a tree that
passed the schema check. It returns the failures. A failure holds the `id` of its entry and its
location ([CNS-017]). The interface names no kind of entry.

#### Scenario: CEV-002.01 An evaluator that gives a fixed list

- **WHEN** a test gives the parse path an evaluator that returns one failure for each tree
- **THEN** the parse path reports a parse error for each document that passes the schema check

### Requirement: CEV-003 An entry with no id or no context node gives no failure

An entry with no `id` SHALL give no failure, because a failure carries the `id` of its entry
([CNS-017]). An entry with no document context query has no context node and SHALL give no
failure. An `allowed-values` entry with no `id` still takes part in the applicable sets of
[CNS-008].

#### Scenario: CEV-003.01 A closed entry with no id

- **WHEN** the only closed entry of the applicable set of a node has no `id`, and it does not
  list the value of the node
- **THEN** the evaluation gives no failure for the node

#### Scenario: CEV-003.02 An entry with no id lists the value

- **WHEN** a closed entry with an `id` does not list the value `x` of a node, and a closed entry
  with no `id` selects the same node and lists `x`
- **THEN** the node gives no failure

#### Scenario: CEV-003.03 An entry with no document context query

- **WHEN** an entry has an empty list of document context queries
- **THEN** the entry gives no failure, and the evaluation reports no error

### Requirement: CEV-004 The failures are in the order of their locations

The evaluator SHALL return the failures in the order of their locations ([CNS-026]). Failures at
one location SHALL be in the order of their entries in the manifest.

#### Scenario: CEV-004.01 Two locations that differ in an index

- **WHEN** one failure is at `$['a'][10]` and another failure is at `$['a'][2]`
- **THEN** the failure at `$['a'][2]` comes first

#### Scenario: CEV-004.02 Two entries at one location

- **WHEN** the entries `oscal-control-part-name` and `oscal-control-statement-part-name` both
  give a failure at one location, and the manifest lists `oscal-control-part-name` first
- **THEN** the failure of `oscal-control-part-name` comes first

### Requirement: CEV-005 A failure is an entry of the parse error

The parse error of a document that conforms to the schema and fails the manifest SHALL carry one
entry for each failure of the evaluator, in the order of [CEV-004], except as a documented limit of
the binding allows. The entry SHALL carry the `id`
as its constraint identifier, and the location as its location ([PRS-015]). Its message SHALL name
the `id`.

#### Scenario: CEV-005.01 The first property of the first control

- **WHEN** the parse path receives a catalog that conforms to the schema, and the first property
  of the first control has a name that `oscal-control-prop-name` rejects
- **THEN** the parse error carries an entry with the `id` `oscal-control-prop-name` and the
  location `$['catalog']['controls'][0]['props'][0]['name']`, and its message names the `id`

#### Scenario: CEV-005.02 Two entries at one location

- **WHEN** a part of a nested control has a name that two entries of the manifest reject
- **THEN** the parse error carries two entries with the location of that name, one for each entry
  of the manifest

#### Scenario: CEV-005.03 A document that fails the schema

- **WHEN** the parse path receives a catalog that fails the schema, and that also holds a property
  that an entry of the manifest rejects
- **THEN** no entry of the parse error carries a constraint identifier

#### Scenario: CEV-005.04 The validity check

- **WHEN** the validity check receives a catalog that conforms to the schema and fails an entry of
  the manifest
- **THEN** it returns false, and it reports no error

#### Scenario: CEV-005.05 Two entries with one id

- **WHEN** two entries of the manifest have the same `id`, and both fail at one location
- **THEN** the parse error carries two entries with that `id` and that location

### Requirement: CEV-006 The work of an evaluation does not compare each node with each other node

The evaluator SHALL find nodes with the same location or the same key without a comparison of
each pair of nodes. For one entry, its work SHALL be at most proportional to the nodes that its
queries reach, counted for each run of a query, times the logarithm of that number. A comparison
of two locations counts as the steps that it reads. Its memory SHALL NOT grow with the number of
context nodes that select one node.

#### Scenario: CEV-006.01 Many nodes with one key

- **WHEN** the metadata of a catalog holds 100,000 parties with the same `uuid`, and the evaluator
  runs with a failure limit of 200,000
- **THEN** the evaluation ends in less than 10 seconds, and it returns 99,999 failures with the
  `id` `oscal-index-metadata-party-uuid`

#### Scenario: CEV-006.02 Nested controls with many parts

- **WHEN** a catalog holds 80 controls, each inside the one before, and the innermost control holds
  2,000 parts that each have a `name` member and a `prose` member
- **THEN** the evaluation ends in less than 10 seconds, and its peak heap is less than 200 MB

#### Scenario: CEV-006.03 Nested groups with many properties

- **WHEN** a catalog holds 490 groups, each inside the one before, and the innermost group holds
  50,000 properties
- **THEN** the evaluation ends in less than 10 seconds, and its peak heap is less than 200 MB

### Requirement: CEV-007 The work of an evaluation has a limit that grows with the document

The evaluator SHALL count its work in units. A child that a query reads counts one unit, a node
that a query selects counts 32 more, and a step that a comparison of two locations reads counts
one. When the work of one evaluation is over 2,000 units for each node of the tree, the evaluator
SHALL stop. The parse path SHALL then report a parse error that
names the limit `constraint-work` and carries no entry ([PRS-010]). The binding SHALL document the
limit.

#### Scenario: CEV-007.01 A catalog within the limit

- **WHEN** the evaluator reads the NIST SP 800-53 rev5 catalog of 10 MB, at commit
  `78650f02ad9321bb7b817846f8fbd4f2bcd620de` of `usnistgov/oscal-content`
- **THEN** the evaluator returns no failure and does not report the limit, and it ends in less
  than 10 seconds

#### Scenario: CEV-007.02 Controls nested as deep as the JSON reader accepts

- **WHEN** a catalog holds controls nested as deep as the JSON reader accepts, and the innermost
  control holds 2,000 parts
- **THEN** the parse error names the limit `constraint-work` and carries no entry, and the parse
  ends in less than 10 seconds with a peak heap of less than 200 MB

#### Scenario: CEV-007.03 The validity check

- **WHEN** `Valid` reads the catalog of scenario CEV-007.02
- **THEN** `Valid` returns false

[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[QRY-012]: ../query-engine/spec.md#requirement-qry-012-a-union-of-queries-gives-the-nodes-of-each-query-in-one-read

### Requirement: CEV-008 A parse error carries at most 1,000 entries

When the evaluator finds more than 1,000 failures, the parse error SHALL carry the first 1,000
entries in the order of [CEV-004]. It SHALL name the limit `constraint-failures`, and it SHALL
state that its list of entries is incomplete ([PRS-012]). The binding SHALL document the limit.

#### Scenario: CEV-008.01 More failures than the limit

- **WHEN** a catalog that conforms to the schema holds a control with 2,000 properties that
  `oscal-control-prop-name` rejects
- **THEN** the parse error carries 1,000 entries, the first 1,000 in the order of [CEV-004], and it
  names the limit `constraint-failures` and states that its list is incomplete

#### Scenario: CEV-008.02 Fewer failures than the limit

- **WHEN** a catalog that conforms to the schema holds a control with 3 properties that
  `oscal-control-prop-name` rejects
- **THEN** the parse error carries one entry for each failure, names no limit, and does not state
  that its list is incomplete

#### Scenario: CEV-008.03 Many failures in a deep document

- **WHEN** a catalog that conforms to the schema holds 60 nested controls, and the innermost
  control holds 200,000 parts that each have a `name` member that two entries reject
- **THEN** the evaluator returns 1,000 failures and states that its list is incomplete, and it
  ends in less than 30 seconds with a peak heap of less than 300 MB

[CNS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-008-an-allowed-values-entry-checks-the-value-against-its-applicable-set
[CNS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-012-a-key-is-the-list-of-the-values-of-the-key-fields
[CNS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-017-a-document-meets-the-manifest-when-no-entry-fails-for-it
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order
[PRS-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-012-a-parse-error-carries-each-entry-or-100-entries-or-more
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-015-a-constraint-failure-is-a-parse-failure-that-names-its-constraint
[CEV-008]: #requirement-cev-008-a-parse-error-carries-at-most-1000-entries
[CEV-007]: #requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[CEV-004]: #requirement-cev-004-the-failures-are-in-the-order-of-their-locations

### Requirement: CEV-009 The entries share one read of the tree for their document context queries

The evaluator SHALL read the tree once for the distinct document context queries of all entries
([QRY-012]). An entry SHALL take the context nodes of its queries from that read, and it SHALL NOT
read the tree for its own context. An entry with more than one document context query SHALL take
each context node once. The failures of an evaluation SHALL be the same as when each entry reads
the tree for its own context.

#### Scenario: CEV-009.01 One read for all entries

- **WHEN** the evaluator selects the context nodes of the entries of the pinned manifest on each
  JSON document of the corpus of the pinned archive, and on the NIST SP 800-53 rev5 catalog
- **THEN** the evaluator counts at most one read for each node of the tree

#### Scenario: CEV-009.02 The same failures

- **WHEN** the evaluator checks each JSON document of the corpus of the pinned archive, once with
  the shared read and once with each entry reading its own context
- **THEN** the failures of the two checks are the same for each document

[QRY-012]: ../query-engine/spec.md#requirement-qry-012-a-union-of-queries-gives-the-nodes-of-each-query-in-one-read

### Requirement: CEV-010 The evaluator evaluates the element context queries of a type

The evaluator SHALL give the failures of an element of a named type. For each entry of each kind,
it SHALL run the element context queries of that type on the array that holds only the element
([CNS-007]), and then follow [CEV-003] and [CEV-004]. An entry with no element context query for
the type SHALL give no failure ([CNS-018]). An index holds the keys of the target nodes in the
element. The location of a failure is its Normalized Path in that array ([CNS-024]).

#### Scenario: CEV-010.01 A hash with the wrong length

- **WHEN** the evaluator checks a `hash` element with the algorithm `SHA-256` and a value of 63
  hexadecimal digits
- **THEN** it gives one failure with the `id` `oscal-check-hash-length-SHA2-3-256` and the location
  `$[0]['value']`

#### Scenario: CEV-010.02 A reference that the element cannot decide

- **WHEN** the evaluator checks a `responsible-party` element whose party identifier names no party
  in the element
- **THEN** it gives no failure

#### Scenario: CEV-010.03 An entry with no query for the type

- **WHEN** the evaluator checks a `property` element with the name `sort-id`, and the entry on
  `property` lists only the name `marking` and has no element context query for the type
  `property`
- **THEN** it gives no failure

#### Scenario: CEV-010.04 An index entry

- **WHEN** the evaluator checks a `catalog` element whose metadata holds a link with the `rel`
  `reference` and the `href` `#missing`, and the element holds no back-matter resource
- **THEN** it gives one failure with the `id`
  `oscal-metadata-link-reference-index-back-matter-resource` and the location
  `$[0]['metadata']['links'][0]`

#### Scenario: CEV-010.05 Two components with one identifier

- **WHEN** the evaluator checks a `system-implementation` element that holds two components with
  the same `uuid`
- **THEN** it gives one failure with the `id` `oscal-system-implementation-component-uuid-index`
  and the location `$[0]['components'][1]`

### Requirement: CEV-011 An element of a single-or-many type is evaluated item by item

For an element of a type of the kind `single-or-many`, the evaluator SHALL use the element context
queries of the item type ([CNS-023]). A list SHALL be evaluated item by item, each item on an
array that holds only that item. The location of a failure in the item `i` is `$[0][i]` followed by
the part of its location in that array after `$[0]`. A single item is evaluated at `$[0]`.

#### Scenario: CEV-011.01 A failure in the second item

- **WHEN** the evaluator checks an element of the type `mapping-collection-mappings` that is a
  list of two mappings, and the second mapping holds a property with the name `bogus`
- **THEN** it gives one failure with the `id` `oscal-metadata-prop-name-values` and the location
  `$[0][1]['props'][0]['name']`

#### Scenario: CEV-011.02 One item that is not in a list

- **WHEN** the evaluator checks an element of the type `mapping-collection-mappings` that is one
  mapping that holds a property with the name `bogus`
- **THEN** the location of the failure is `$[0]['props'][0]['name']`

#### Scenario: CEV-011.03 An empty list

- **WHEN** the evaluator checks an element of the type `mapping-collection-mappings` that is an
  empty list
- **THEN** it gives no failure

### Requirement: CEV-012 The limits of the work and of the failures apply to an element

The work of the evaluation of an element SHALL have the limit of [CEV-007], counted on the array
that holds the element. For a list of items, each item has its own array and its own limit. The
evaluator SHALL return at most 1,000 failures for one element, in the order of [CEV-004], and it
SHALL state that its list is incomplete when there are more ([CEV-008]).

#### Scenario: CEV-012.01 More failures than the limit

- **WHEN** the evaluator checks a `control` element that holds 2,000 properties that
  `oscal-control-prop-name` rejects
- **THEN** it returns 1,000 failures, the first 1,000 in the order of [CEV-004], and it states that
  its list is incomplete

#### Scenario: CEV-012.02 Failures of two items over the limit

- **WHEN** the evaluator checks a list of two mappings, and each mapping holds 600 properties that
  `oscal-metadata-prop-name-values` rejects
- **THEN** it returns 1,000 failures, the 600 of the first item and the first 400 of the second
  item, and it states that its list is incomplete

#### Scenario: CEV-012.03 Work over the limit

- **WHEN** the evaluator checks a `control` element that nests controls as deep as the JSON reader
  accepts, and the innermost control holds 2,000 parts
- **THEN** the evaluator reports that the work is over the limit and returns no failure

#### Scenario: CEV-012.04 Exactly 1,000 failures, and one more

- **WHEN** the evaluator checks a list of two mappings, and the first mapping holds 1,000
  properties that `oscal-metadata-prop-name-values` rejects, and the second mapping holds one
- **THEN** it returns 1,000 failures, the 1,000 of the first item, and it states that its list is
  incomplete

#### Scenario: CEV-012.05 Exactly 1,000 failures

- **WHEN** the evaluator checks the same list, and the second mapping holds none
- **THEN** it returns the 1,000 failures, and it does not state that its list is incomplete

[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-each-query-of-an-entry-selects-nodes-from-its-own-input
[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[CNS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-023-the-context-nodes-of-a-list-of-items-are-those-of-each-item
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node

### Requirement: CEV-013 An entry of the parse error carries the departure of its manifest entry

An entry of [CEV-005] SHALL carry the value of the member `departure` of its manifest entry as its
departure ([PRS-029]). An entry whose manifest entry has no `departure` SHALL carry no departure.

#### Scenario: CEV-013.01 A manifest entry with a departure

- **WHEN** the parse path receives a component definition that conforms to the schema, and the
  first property of its first component has a name that `oscal-component-prop-name` rejects
- **THEN** the entry with the `id` `oscal-component-prop-name` carries the `departure` of that
  entry in the copy of the manifest

#### Scenario: CEV-013.02 A manifest entry without a departure

- **WHEN** the parse path receives a catalog that conforms to the schema, and the first property
  of the first control has a name that `oscal-control-prop-name` rejects
- **THEN** the entry with the `id` `oscal-control-prop-name` carries no departure

[CEV-005]: #requirement-cev-005-a-failure-is-an-entry-of-the-parse-error
[PRS-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-029-a-constraint-failure-carries-the-departure-of-its-manifest-entry
