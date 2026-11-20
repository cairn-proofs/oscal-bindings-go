# Proposal

## Why

Issue #5, a part of #1, adds the JSON reader of the Go binding. Schema validation (#6), the typed
decoder (#7) and the evaluator of the constraint manifest (#9) all run on the tree that this reader
makes. The tree must keep what the contract compares: the order of the members of an object, the
text of each number, and the location of each node. Its shape follows the `Json` datatype of the
Dafny specification of store issue #142, so a verified evaluator can use it later.

Go stops the whole process with a fatal error, which no code can catch, when the stack grows too
far. An input with deep nesting must therefore fail with a parse error before the walkers of #6, #7
and #9 recurse into it. [PRS-010] requires that the binding documents each limit that it applies.

## What Changes

1. A new internal package holds the tree. A node is null, a boolean, a number, a string, an array or
   an object. A number keeps its text. An object keeps its members in document order.
2. A location is a list of steps. A step is a member name or an array index. A location renders as
   an RFC 9535 Normalized Path ([CNS-024]). A walk of a tree gives the location of each node.
3. The reader makes the tree from bytes. It reports a parse error for each of these inputs:
   1. Bytes that are not valid UTF-8 ([PRS-001.03]). The error is not a lower-level decoding error.
   2. Text that is not valid JSON, text after the document, a byte order mark at the start, and a
      number outside the JSON number grammar.
   3. An object with two members that have the same key. `docs/canonical-json.md` says that such a
      document is not valid input.
   4. A string with an escape of a lone surrogate. Store issue #157 asks the contract to state this
      rule.
4. A depth limit of 1000 levels. An input over the limit is a parse error that carries the limit
   property ([PRS-010], [ERR-004]). The reader stops at the first fault of an input in input order,
   so one rule decides the error when an input breaks more than one rule.
5. A new file `docs/limits.md` documents the depth limit. A limit that this file does not document
   must not exist ([PRS-010.04]).
6. The reader has unit tests for each rule, a fuzz test, and a benchmark on an input of 10 MB.

This change adds no public operation. The parse operations of #8 call the reader.

## Capabilities

### New Capabilities

- `json-tree`: the tree that the JSON reader makes, the Normalized Path of a location, the inputs
  that the reader rejects, and the depth limit.

### Modified Capabilities

None.

## Impact

1. A new internal package `internal/jsontree`. It uses the package `internal/oscalerr` to make its
   errors. It adds no exported name to `oscal/v1`, so `openspec/traceability.json` needs no new
   entry ([SRF-003]).
2. A new file `docs/limits.md`.
3. A new prefix `JTR` in `openspec/spec-ids.yaml`.
4. No new dependency.

[CNS-024]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-024-the-location-of-a-node-says-when-two-selections-are-the-same-node
[ERR-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-004-inputs-that-are-not-a-valid-document-are-a-parse-error
[PRS-001.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-001-parse-an-oscal-document-from-text-or-bytes
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-010.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[SRF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.9.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-003-a-binding-records-the-requirement-that-covers-each-public-operation
