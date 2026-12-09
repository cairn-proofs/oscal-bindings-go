# Spec Delta

## ADDED Requirements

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
