# Spec Delta

## MODIFIED Requirements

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
