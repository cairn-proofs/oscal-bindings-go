# Proposal

## Why

Issue [#10], a part of [#1], applies the constraint manifest in the parse path and in the validity
check. 239 of the 271 `parse` cases of the corpus expect constraint failures. A constraint failure
is a parse failure ([PRS-015], [ERR-004]). Today the parse path stops after the schema check, so
`Parse` accepts each document that breaks a constraint, and `Valid` returns true for it.

Issue [#9] added the query engine and the I-Regexp mapping. The seven kinds of the manifest need
only those two parts and the tree.

## What Changes

1. A new internal package `internal/constraint` holds a copy of `manifest/1.2.3/constraints.json`
   of the pinned archive. A test checks that the copy has the bytes of its file in the archive.
2. The package reads the manifest into entries and compiles their queries once.
3. The package evaluates the seven kinds on a tree that passed the schema check: `allowed-values`,
   `matches`, `has-cardinality`, `is-unique`, `index`, `index-has-key` and `expect`. It uses the
   document context queries only.
4. The package gives one interface. The interface takes the entries and the tree, and returns the
   failures. A failure has the `id` of its entry and its location. The code has the shape of the
   Dafny specification, so that a verified implementation can replace one kind later (issue
   [#16]).
5. The parse path runs the evaluation after the schema check. Each failure becomes one entry of the
   parse error, with the `id` and the Normalized Path. A schema failure gives no constraint entry.
6. `Valid` returns false for a document that fails a constraint, and it reports no error.
7. The adapter of the conformance runner already calls the public API. The record of expected
   failures loses the 239 `parse/` cases that now pass.
8. `internal/query` gets a way to select nodes as keys of a location table, with no copy of a path
   ([QRY-009], [QRY-010]), and a comparison of two keys that builds no location ([QRY-011]). The
   input of `Parse` is untrusted, and without this way a deeply nested document costs too much time
   (design decisions 9 and 10).
9. The evaluation has a work limit, `constraint-work`. It is 2,000 units for each node of the
   tree. Over the limit, the parse path reports a parse error that names the limit and carries no
   entry, and `Valid` returns false. The limit is in `docs/limits.md` ([CEV-007], [PRS-010]).
10. A parse error that a constraint failure gives carries at most 1,000 entries. Over that, it
    carries the first 1,000, names the limit `constraint-failures`, and states that its list is
    incomplete. The limit is in `docs/limits.md` ([CEV-008], [PRS-011]).
11. The binding sets no limit on the bytes of the input. The caller sets it. `docs/limits.md` says
    so and states the cost of each byte of input of the constraint check. It also states the costs
    of the schema check for adversarial input, which this change does not change (design decision
    12, [PRS-010]).
12. New tests cover what the corpus does not: a document with nested controls, one test for each
    rule of [CNS-017], and a benchmark on a generated catalog of 10 MB.

245 corpus cases have an `expected-constraints` list that is not empty. 239 of them are `parse`
cases. The other six use other operations: two `validate-element` cases, one `build-hash` case, one
`build-resource` case and two `check-remote-constraints` cases. Issues [#11] and [#13] add the first
four operations, and issue [#30] passes the last two, so this change does not pass those six cases.
The element context queries, [CNS-018] and [CNS-023] also belong to issue [#11]. Issue [#11] says so
in its scope.

This change adds no exported identifier to `oscal/v1`. `openspec/traceability.json` changes only in
the status of the requirements that this change implements.

## Capabilities

### New Capabilities

- `constraint-evaluation`: the copy of the manifest, the interface of the evaluator, the entries
  that give no failure, the order of the failures, the parse entry of a
  constraint failure, the limit on repeated work, the work limit, and the failure limit of the
  constraint check.

### Modified Capabilities

- `json-codec`: the parse path has a step that checks the tree against the constraint manifest
  ([JCD-001]).

- `query-engine`: a way to select nodes as keys of a location table, from the root or from a start
  node, and a comparison of two keys ([QRY-009], [QRY-010], [QRY-011]).

## Impact

1. New package `internal/constraint`. It imports `internal/jsontree`, `internal/query`,
   `internal/iregexp` and, in tests only, `internal/specartifact`. `oscal/v1` maps its failures
   to the entries of the parse error.
2. `oscal/v1/codec.go` calls the evaluator in `checkDocument`. `oscal/v1/parse.go`,
   `oscal/v1/doc.go` and `README.md` lose the sentences that say the parse path does not evaluate
   the manifest.
3. `oscal/v1/testdata/conformance-expected-failures.txt` loses 239 case ids and the comment about
   them.
4. `openspec/traceability.json`: the requirements [CNS-006], [CNS-008], [CNS-010] to [CNS-017],
   [CNS-025] and [CNS-026] get the status `implemented`. [CNS-007], [CNS-018], [CNS-023] and
   [CNS-024] state a rule for an element, so they stay `not-implemented`. The `badge` text is
   refreshed.
5. `.agents/summary/` lists the new package. `AGENTS.md` changes only in its section "Binding
   notes".
6. A new prefix `CEV` in `openspec/spec-ids.yaml`. No new dependency.
7. `docs/limits.md` gets the entries `constraint-work` and `constraint-failures`, and a section that
   says the binding has no limit on the bytes of the input. `internal/oscalerr` does not change.
8. `oscal/v1/conformance_test.go` changes in a comment only, and `DEVELOPING.md` changes in the
   steps of the pin move and the commands.
9. `internal/query` gets the table of locations, and a method of `Query` that selects nodes as
   keys of the table. The existing `Select` does not change.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#10]: https://github.com/cairn-proofs/oscal-bindings-go/issues/10
[#11]: https://github.com/cairn-proofs/oscal-bindings-go/issues/11
[#13]: https://github.com/cairn-proofs/oscal-bindings-go/issues/13
[#16]: https://github.com/cairn-proofs/oscal-bindings-go/issues/16
[#9]: https://github.com/cairn-proofs/oscal-bindings-go/issues/9
[CNS-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-006-a-binding-evaluates-the-queries-of-the-manifest-as-rfc-9535-defines
[CNS-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-007-a-binding-runs-each-query-of-an-entry-on-its-own-input
[CNS-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-008-an-allowed-values-entry-checks-the-value-against-its-applicable-set
[CNS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-010-a-matches-entry-checks-the-full-value-against-its-pattern
[CNS-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-011-a-has-cardinality-entry-counts-the-target-nodes-of-each-context-node
[CNS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-017-a-document-meets-the-manifest-when-no-entry-fails-for-it
[CNS-018]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-018-an-element-meets-the-manifest-when-no-entry-that-it-can-decide-fails
[CNS-023]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-023-the-element-queries-of-a-single-or-many-type-are-those-of-its-item-type
[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[PRS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-015-a-constraint-failure-is-a-parse-failure-that-names-its-constraint
[CEV-008]: specs/constraint-evaluation/spec.md#requirement-cev-008-a-parse-error-carries-at-most-1000-entries
[PRS-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-011-a-binding-can-limit-the-structured-entries-of-a-parse-error
[CEV-007]: specs/constraint-evaluation/spec.md#requirement-cev-007-the-work-of-an-evaluation-has-a-limit-that-grows-with-the-document
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[QRY-009]: specs/query-engine/spec.md#requirement-qry-009-a-query-can-select-nodes-as-keys-of-a-location-table
[QRY-010]: specs/query-engine/spec.md#requirement-qry-010-a-keyed-run-can-start-at-a-node-that-has-a-key
[QRY-011]: specs/query-engine/spec.md#requirement-qry-011-the-table-compares-two-keys-as-the-function-of-qry-007-compares-locations
[JCD-001]: ../../specs/json-codec/spec.md#requirement-jcd-001-the-parse-path-decodes-a-tree-that-passed-the-schema-check
[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[CNS-025]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-025-an-allowed-values-entry-compares-values-character-for-character
[CNS-026]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-026-locations-are-in-a-fixed-order
[#30]: https://github.com/cairn-proofs/oscal-bindings-go/issues/30
