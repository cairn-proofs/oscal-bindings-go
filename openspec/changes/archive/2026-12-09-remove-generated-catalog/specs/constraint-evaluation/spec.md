# Spec Delta

## MODIFIED Requirements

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
