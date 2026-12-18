# Proposal

## Why

Issue [#15], a part of [#1], adds YAML to the binding. The contract makes YAML optional
([YML-001]). A binding that offers one YAML operation must conform to each requirement of the
capability ([YML-001.02]). Today the binding offers no YAML, and the conformance runner skips the
31 corpus cases that need YAML. Issue [#8], which added the JSON parse and serialize operations,
is closed. This change uses its code.

## What Changes

1. A new package in this module holds the public YAML operations. It parses an OSCAL document
   from YAML bytes, text and a file path, and it has the eight typed YAML parsers ([YML-005] to
   [YML-007]). It serializes a document to YAML ([YML-008]). Source: the decision comments of
   [#15] (layout: a separate package in the same module, so that a program that uses only JSON
   does not link the YAML parser).
2. The YAML parse reads one YAML 1.2 document in UTF-8 ([YML-002]) into a JSON value
   ([YML-003]). The schema decides the type of each scalar ([YML-004]). Aliases, tags and merge
   keys add no meaning ([YML-009]). A scalar with the wrong grammar is a schema failure with a
   location ([YML-010]). The JSON text then goes through the parse path of the JSON operations.
3. The YAML parse reads YAML with the `Node` API of `go.yaml.in/yaml/v4` (v4.0.0). The binding
   writes no YAML reader of its own. Source: the decision comment "Decision: YAML library" of
   [#15].
4. A new documented limit stops alias expansion ([PRS-010.03]). The limit `json-depth` also
   applies to the YAML operations. The binding turns off the limits of the library, because a
   binding must not reject an input for a limit that it does not document ([PRS-010]).
5. The resolve operations read a YAML target ([REF-009]), treat a YAML media type as a YAML type
   ([REF-014]), and use a YAML `rlink` or `base64` object as a candidate in the order of
   [REF-006]. Source: the decision comment "Decisions: scope and layout" of [#15].
6. The conformance runner runs the 31 cases that need YAML: the 13 `yaml-parse`, 13
   `yaml-round-trip`, 1 `yaml-parse-file` and 1 `yaml-parse-typed` cases, and the 3
   `resolve-import` cases with `"yaml": true`. It skips the 5 `resolve-import` cases with
   `"yaml": false`, as the corpus README states for a binding that offers YAML. The adapter gets
   the YAML methods. Source: the done criterion of the decision comment "Decisions: scope and
   layout" of [#15].
7. The traceability record gets an entry for each new exported identifier. The statuses of
   [YML-001] to [YML-010] derive from the new evidence, and the badge is refreshed.
8. `README.md`, `DEVELOPING.md`, `docs/limits.md`, the knowledge base and the code map in
   `AGENTS.md` describe the YAML operations.

## Capabilities

### New Capabilities

- `yaml-operations`: the Go form of the YAML parse, parse-from-file, typed parse and serialize
  operations, the faults of the YAML reader, the output form of the YAML serialization, and the
  limits of the YAML parse.

### Modified Capabilities

- `conformance-run`: a case with an operation that starts with `yaml-` or with `"yaml": true`
  runs, and a case with `"yaml": false` is skipped.
- `requirement-status`: the example of a skipped case names a case with `"yaml": false`, because
  a YAML case is no longer skipped.
- `reference-operations`: the resolve operations read a YAML target, and a YAML `rlink` or
  `base64` object is a candidate.

## Impact

1. A new package under `oscal/v1/` holds the YAML operations. A new package under `internal/`
   converts a YAML node tree to JSON text. `internal/schemacheck` gets a lookup of the types that
   the schema names at a location.
2. New external dependency: `go.yaml.in/yaml/v4` v4.0.0 (Apache-2.0). Its `go.mod` has no
   requirement, so it adds no other module.
3. `internal/reference` gets YAML candidates and the YAML parse of a target.
4. `internal/conformance` changes its skip rule, and its `Adapter` gets the YAML methods.
   `oscal/v1/conformance_test.go` gets their bodies.
5. `oscal/v1/traceability_test.go` also scans the new package. `openspec/traceability.json` gets
   the new entries and the derived statuses.
6. No change to the generator, to `models_gen.go` or to a byte copy of the archive.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#8]: https://github.com/cairn-proofs/oscal-bindings-go/issues/8
[#15]: https://github.com/cairn-proofs/oscal-bindings-go/issues/15
[PRS-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[PRS-010.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[REF-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-006-the-binding-reads-the-first-candidate-of-a-resource
[REF-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-009-the-first-byte-selects-json-or-yaml
[REF-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-014-a-media-type-names-json-or-yaml
[YML-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-001-yaml-support-is-optional-and-a-binding-that-offers-it-conforms-in-full
[YML-001.02]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-001-yaml-support-is-optional-and-a-binding-that-offers-it-conforms-in-full
[YML-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-002-a-yaml-input-is-one-yaml-12-document-in-utf-8
[YML-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-003-a-yaml-document-reads-as-a-json-value
[YML-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-004-the-schema-decides-the-type-of-each-scalar
[YML-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-005-parse-an-oscal-document-from-yaml-text-or-bytes
[YML-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-007-a-typed-yaml-parser-behaves-as-a-typed-json-parser
[YML-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-008-serialize-an-oscal-document-to-yaml
[YML-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-009-aliases-tags-and-merge-keys-add-no-meaning
[YML-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-010-a-grammar-error-of-a-scalar-carries-the-location-of-the-scalar
