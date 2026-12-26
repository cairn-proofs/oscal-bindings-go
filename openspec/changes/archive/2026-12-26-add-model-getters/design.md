# Design

## Context

1. See proposal.md, section Why, for the motivation, and the spec delta for the requirements
   MGN-013 to MGN-016.
2. `internal/gen` writes one file, `oscal/v1/models_gen.go`. `Generate` returns its bytes.
   `internal/cmd/gen` writes the file, or with `-check` compares it with the committed file.
   `TestCommittedCodeEqualsGeneratorOutput` runs the generator twice and compares the bytes.
3. `fieldType` in `internal/gen/emit.go` gives the Go type of each field. `fieldWrite` in
   `internal/gen/encode.go` gives the write rule of each field from the same classification.
4. A single-or-many type is a struct with the fields `Items` and `Single`. The model of the
   generator lists no fields for it. `typ` writes the two fields directly.
5. [SRF-001] excludes the members of a generated model type, and SRF-001.03 names field accessors.
   `TestTraceabilityRecord` counts functions with no receiver only. The getters need no entry in
   the traceability record.

## Goals / Non-Goals

**Goals:**

1. The getters, their doc comments and the name check come from the generator, so that a pin move
   regenerates them with the types.

**Non-Goals:**

1. A setter method or a `Ptr` function. Go 1.26 `new(expr)` sets an optional field, and the docs
   show it.
2. A getter on a type that is not a struct: an enum, a union interface or a document union.

## Decisions

1. **A second generated file.** `Generate` returns the bytes of two files: `models_gen.go` with
   the types and the codec, and `accessors_gen.go` with the getters. `internal/cmd/gen` writes
   both files. With `-check` it compares both files and names each file that differs. `Emit`
   keeps its result, the bytes of `models_gen.go`. A new function `EmitAccessors` gives the bytes
   of `accessors_gen.go` from the same model, so the tests of `internal/gen` that call `Emit` do
   not change. A reader or an agent that searches `models_gen.go` for a type does not read the 984
   getters. The alternative,
   one file, is simpler but adds several thousand lines of trivial methods to the type file.
2. **One classification for the type, the write rule and the getter.** The getter emitter takes
   its case from the same switch on `TypeRef.Kind`, the entry kind and `Field.Required` that
   `fieldType` and `fieldWrite` use. `RefScalar` is `string`, `bool` or `json.Number` only. An
   enum is a `RefNamed` with the entry kind `enum`. The four result rules of MGN-014 map to these
   cases:
   1. `RefScalar` optional, not `json.Number`, or `RefNamed` enum optional: return `*x.F`, or the
      zero value of the result type when `x.F` is nil.
   2. `RefNamed` object, document or single-or-many, optional: return `x.F`.
   3. `RefNamed` object, document or single-or-many, required: return `&x.F`. This case includes
      `MappingCollection.Mappings`, so that `GetMappings().GetItems()` compiles.
   4. Each other case: return `x.F`. These are `RefSlice`, `RefNamed` union or document-union,
      `json.Number`, a required scalar and a required enum.

   A separate classification in the getter emitter could drift from `fieldType`. A test in
   `internal/gen` parses `models_gen.go` and `accessors_gen.go` with `go/ast`. For each field of
   each struct type it computes the expected result type from the type expression of the field,
   and compares it with the result type of the getter. It also checks that each field has exactly
   one getter. A drift fails the test.
3. **Nil receiver.** Each getter starts with `if x == nil` and returns the zero value of its
   result type. The receiver name is `x` in every getter, as in protobuf-go.
4. **Single-or-many types.** The emitter writes `GetItems` and `GetSingle` for each single-or-many
   type from fixed code, beside the fixed fields that `typ` writes. Without them a chain stops at
   a single-or-many field such as `MappingCollection.Mappings`.
5. **Doc comments.** Each getter has a one-sentence doc comment. The getter of an optional scalar
   or enum has a second sentence for MGN-015, with the zero value of its result type, for example:
   `GetRemarks returns the value of Remarks, or "" when Remarks is nil or x is nil. It returns ""
   for an absent value and for an empty value. Read Remarks to tell them apart.` The models have
   no optional `bool` today, so each such getter returns a string or an enum. The comments use
   plain field names, not doc links, so that [APR-002] has no new link to check.
6. **Name check.** After the model is built and before any file is written, the generator checks
   that no getter name of a struct type equals a field name of that type. The check reports every
   clash and stops, as MGN-016 requires. The other methods that the generator writes on a struct
   (`MarshalJSON`, `UnmarshalJSON` and the union markers `is<Union>`) do not start with `Get`, so
   they cannot clash with a getter. Two getters cannot have one name, because MGN-011 already stops
   on two equal field names.
7. **Docs and examples.** The package doc of `oscal/v1` gets a section "Optional fields". It
   states the pointer rule, the getter chain, when to read the field instead (an absent `end` of a
   result means an open period), and `new(expr)` for a write. `example_test.go` gets an example of
   a getter chain and an example of `new(expr)`. The README gets the same two short examples. The
   two test sites that assign `&x` after a local variable use `new(expr)`.

## Risks / Trade-offs

1. [Risk] pkg.go.dev lists the getters under each type, so the type pages get longer. →
   Accepted. protobuf-go and go-github have the same layout, and Go users know it.
2. [Risk] A caller calls a getter where an absent member and a zero value differ. → The doc comment
   of MGN-015 and the package doc section state the rule, and an example reads a field directly.
3. [Risk] A pin move adds a property whose Go name starts with `Get` and clashes. → MGN-016 stops
   the generator with the names. The fix is a decision at that time, with the clash in hand.

## Migration Plan

The change only adds methods. A caller needs no change. A rollback deletes `accessors_gen.go` and
reverts the generator.

[SRF-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-001-a-binding-exposes-only-operations-that-a-requirement-defines
[APR-002]: ../../specs/api-reference/spec.md#requirement-apr-002-each-doc-link-resolves-and-each-link-to-an-identifier-has-its-anchor
