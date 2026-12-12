# Proposal

## Why

Issue [#30], a part of [#1], adds the check of the constraints that read another document
([CNS-027] to [CNS-030], [ERR-001] and [ERR-014]). Today the binding does not read the member
`remote` of the constraint manifest. An `index-has-key` entry whose index is partial gives no
failure ([CNS-015]). Thus no operation reports a `provided-by` link that names a `by-component`
that neither the plan nor the leveraged system security plan holds. The 11 corpus cases of the
operation `check-remote-constraints` are in the record of expected failures.

The issues [#9] and [#10] added the constraint evaluation, and [#28] added the resolution of a
document link ([REF-016]). These three issues are closed. This change uses their code.

## What Changes

1. `internal/constraint` reads the member `remote` of an `index` entry: its link queries and its
   target queries ([CNS-027]).
2. The package `oscal/v1` exports `CheckRemoteConstraints`. It takes a context, a document, a
   base URI or none, a `Resolver` and a strict flag ([CNS-028]). It resolves each document link
   that the link queries select, with the steps of `ResolveDocumentLink`. It adds the keys of the
   remote target nodes to the index of the entry, and returns the failures of the
   `index-has-key` entries of that index.
3. A remote target node adds a key and gives no other result. The operation does not read a
   document link of a target ([CNS-029]).
4. A document link that does not resolve leaves its index partial, so that index gives no
   failure. With the strict flag set, the operation returns the error of the first such link, in
   the order of locations. A base URI that is not an absolute URI gives `ErrReference` in each
   mode ([CNS-030], [ERR-014]).
5. Two rules of the Go form are binding-local. The operation checks `doc` against the schema
   first, because the constraint evaluation needs a tree that conforms to the schema. When the
   context is done before a call of the resolver, the operation stops with `ErrRead`, also when
   the strict flag is not set. Without this rule, a cancelled call in the non-strict mode returns
   no failure, and the caller cannot see that the check did not run.
6. The conformance runner supports the operation `check-remote-constraints`. It reads the field
   `strict` and checks `expected-category`, `expected-constraints` and `expected-requests`. The
   `Adapter` gets the method `CheckRemoteConstraints`, and `oscal/v1/conformance_test.go` gets
   its body. The record of expected failures loses the 11 case ids.
7. The record `openspec/traceability.json` gets an entry for `CheckRemoteConstraints`. [CNS-027]
   to [CNS-030] get the status `implemented`, and the install script refreshes `badge`.
8. Godoc, `README.md`, `docs/limits.md`, the knowledge base and the code map in `AGENTS.md`
   describe the operation.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `reference-operations`: adds the Go form of `CheckRemoteConstraints`, the check of the
  document against the schema, the work limit and the stop on a done context.

## Impact

1. A new file `oscal/v1/remote.go` holds `CheckRemoteConstraints`. `oscal/v1/errors.go` gets no
   new category.
2. `internal/constraint` gets the `remote` member of an entry, a new file `remote.go` with the
   steps of [CNS-028] to [CNS-030] on a JSON tree, and remote keys in the index group. The
   package keeps no reference to `oscal/v1` or to `internal/reference`. It receives the
   resolution of a document link as a function.
3. `internal/conformance` reads `strict`, and its `Adapter` gets one method.
   `oscal/v1/testdata/conformance-expected-failures.txt` loses 11 ids and the comment about them.
4. `openspec/traceability.json`: one new entry, four statuses change to `implemented`, and the
   `badge` text is refreshed.
5. No new external dependency. No change to the generator, to `models_gen.go` or to a byte copy
   of the archive.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#9]: https://github.com/cairn-proofs/oscal-bindings-go/issues/9
[#10]: https://github.com/cairn-proofs/oscal-bindings-go/issues/10
[#28]: https://github.com/cairn-proofs/oscal-bindings-go/issues/28
[#30]: https://github.com/cairn-proofs/oscal-bindings-go/issues/30
[CNS-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-015-an-index-has-key-entry-fails-for-a-key-that-is-not-in-the-index
[CNS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-027-an-index-entry-that-reads-another-document-holds-the-queries-of-that-part
[CNS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-028-check-the-entries-that-read-another-document
[CNS-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-029-a-remote-node-adds-a-key-and-gives-no-other-result
[CNS-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-030-an-unresolved-document-link-gives-no-failure-or-an-error-in-strict-mode
[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-014-a-reference-error-has-no-parent-category
[REF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-016-resolve-a-document-link
