# Proposal

## Why

Issue [#104](https://github.com/cairn-proofs/oscal-bindings-go/issues/104): the generated models
use a pointer for each optional field. The pointer keeps an absent member apart from a present
zero value, so a parse and a serialize give the same document. But a caller must write a nil check
before each read, and a chain through optional objects needs one nil check at each level. A missed
check panics at run time on a real document. Most callers use AI agents to write this code, and an
agent writes the shortest code that compiles. The safe read must therefore also be the short read.

## What Changes

1. The generator writes a nil-safe getter method for each field of each generated struct type, in
   the new generated file `oscal/v1/accessors_gen.go`. A getter of an optional scalar gives the
   value, or the zero value when the field is nil. A getter of an object gives a pointer, so that
   a caller can chain getters through optional objects with no nil check.
2. The generator stops and writes nothing when the name of a getter equals the name of a field of
   its type.
3. The doc comment of each getter of an optional scalar states that the getter gives the same
   result for an absent member and for a present zero value.
4. The package doc of `oscal/v1` gets a section that tells when to call the getter and when to
   read the field. It also shows `new(expr)` of Go 1.26 to set an optional field.
5. The README and the example tests of `oscal/v1` show a getter chain for a read and `new(expr)`
   for a write.
6. The field types of the models do not change. No operation changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `model-generation`: new requirements for the getters, their results, their doc comments, and
   the stop on a name clash of a getter with a field.

## Impact

1. `internal/gen`: a new emit step for the getters, and a check for name clashes. `Generate` gives
   two files.
2. `internal/cmd/gen`: writes and checks `oscal/v1/accessors_gen.go` beside
   `oscal/v1/models_gen.go`.
3. `oscal/v1`: 984 new exported methods on the generated types, one for each field (982 model
   fields, and `Items` and `Single` of the single-or-many type). Also a new package doc section and
   new example tests.
4. Each file that names `models_gen.go` as the only generated file: `oscal/v1/doc.go`,
   `internal/cmd/gen/main.go`, `NOTICE`, `DEVELOPING.md`, `.golangci.yml`, the binding notes of
   `AGENTS.md` and the knowledge base in `.agents/summary/`. `NOTICE` names `accessors_gen.go`
   too, because the getters also come from the OSCAL schema.
5. The contract: no change. [SRF-001] excludes the members of a generated model type, and its
   scenario SRF-001.03 names field accessors. The getters need no entry in the traceability record.
6. Callers: no breaking change. The getters add methods only.

[SRF-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/binding-surface/spec.md#requirement-srf-001-a-binding-exposes-only-operations-that-a-requirement-defines
