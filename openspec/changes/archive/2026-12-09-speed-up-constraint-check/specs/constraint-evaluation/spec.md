# Spec Delta

## ADDED Requirements

### Requirement: CEV-009 The entries share one read of the tree for their document context queries

The evaluator SHALL read the tree once for the distinct document context queries of all entries
([QRY-012]). An entry SHALL take the context nodes of its queries from that read, and it SHALL NOT
read the tree for its own context. An entry with more than one document context query SHALL take
each context node once. The failures of an evaluation SHALL be the same as when each entry reads
the tree for its own context.

#### Scenario: CEV-009.01 One read for all entries

- **WHEN** the evaluator selects the context nodes of the entries of the pinned manifest on a
  generated catalog of 1 MB
- **THEN** the evaluator counts at most one read for each node of the tree

#### Scenario: CEV-009.02 The same failures

- **WHEN** the evaluator checks each JSON document of the corpus of the pinned archive, once with
  the shared read and once with each entry reading its own context
- **THEN** the failures of the two checks are the same for each document

## MODIFIED Requirements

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

[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[QRY-012]: ../query-engine/spec.md#requirement-qry-012-a-union-of-queries-gives-the-nodes-of-each-query-in-one-read
