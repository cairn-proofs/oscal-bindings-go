# Proposal

## Why

Issue [#26] moves the spec pin from `0.10.0+oscal.1.2.3` to `0.11.0+oscal.1.2.3`. The release is
breaking. A binding that passes the 0.10.0 corpus fails the 0.11.0 corpus until it makes the
changes of the upgrade notes. The pre-commit hook of the 0.11.0 archive also reads the pin from a
traceability record of a new format, so the hook and the checker fail on the current record.

This change makes the four required steps of the upgrade notes. It does not implement reference
resolution, profile resolution, remote constraints or the shipped constraint evaluator. A binding
can mark a requirement `not-implemented` and list its failed cases as expected failures, and this
change does that for them.

## What Changes

1. The pin moves. `Version`, `SHA256` and `ArchiveURL` in `internal/specpin/specpin.go` name the
   0.11.0 archive. The generator output and the two byte copies in `internal/schemacheck` are
   checked against the new archive.
2. The archive of the pin goes into the repository, in `spec-archive/`. The installer and the hook
   of 0.11.0 need a file in the repository. The record gets `pin.archive` and `pin.sha256`. The
   Go source stays the pin for the Go tools, and a test checks that the record agrees with it. The
   pin is then in two places. Issue [#200] of the contract store asks whether the contract needs
   this.
3. The installer of the 0.11.0 archive writes the templates again: `openspec/config.yaml`,
   `AGENTS.md` above the binding notes, and the pre-commit hook. The hook reads the pin from the
   record. The two hook lines that ran `specfetch` and read `specpin.go` go away.
4. The record moves to format 2. It gets `pin`, a status for each of the 181 requirements of the
   index, and `badge`. `spec-pin.json` and its test go away. The README shows the sticker of the
   archive. The record has no `corpus` member.
5. The citations follow the retired and moved identifiers. A binding spec drops each citation of a
   requirement that the contract store now implements, and states the rule in its own words. The
   contract store now owns the prefix `GEN`, so the capability `model-generation` takes the prefix
   `MGN`, and its twelve requirements move to `MGN-001` to `MGN-012`.
6. The error model gets three categories: reference error, integrity error and resolution error.
   None has a parent category. The binding exports `ErrReference`, `ErrIntegrity` and
   `ErrResolution`, with one record entry for each.
7. The conformance runner reads the three new category names, and skips a case with
   `"yaml": true`. The five new operations stay without an adapter method, so their cases are not
   run. The expected-failures list gets those cases, and the cases of existing operations that
   the new corpus adds and this binding does not pass yet.
8. The scheduled pin-move check reads the pin from the record, so it loses its `pinned-version`
   input. Its `uses` reference moves to a commit of the 0.11.0 release.
9. The documentation changes to match: `README.md`, `DEVELOPING.md`, the binding notes of
   `AGENTS.md` and the knowledge base in `.agents/summary`.
10. Three issues are created for the deferred features, and issue [#16] is updated. This happens
    after the pull request merges.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

1. `spec-pin`: [PIN-001] drops its citation of a requirement that the contract store implements
   and names the Go source as the pin. A new requirement, `PIN-003`, makes the record agree with
   the pin and names the archive copy in the repository.
2. `conformance-run`: [CFR-001] skips a case that has `"yaml": true`.
3. `json-codec`: `JCD-001`, `JCD-002` and `JCD-003` state their rules without citations of
   retired requirements.
4. `schema-conformance`: `SCC-002` and `SCC-005` state their rules without citations of retired
   requirements.
5. `model-generation`: the prefix changes from `GEN` to `MGN`. Each requirement keeps its rule,
   and the citations of retired requirements follow the upgrade notes.

## Impact

1. Code: `internal/specpin`, `internal/oscalerr`, `oscal/v1/errors.go`, `internal/conformance`,
   the tests that cite `GEN-` identifiers, and `oscal/v1/models_gen.go` if the generator output
   changes.
2. Files: `spec-archive/` is new, `spec-pin.json` goes away, and `openspec/traceability.json`,
   `openspec/spec-ids.yaml`, `openspec/config.yaml`, `.githooks/pre-commit`, `AGENTS.md`,
   `README.md`, `DEVELOPING.md`, `.agents/summary` and `.github/workflows/pin-move-check.yml`
   change.
3. Public API: three new exported error values. Nothing else.
4. Out of scope: the upgrade steps 5 to 7. Three new issues carry reference resolution, profile
   resolution and remote constraints, and join the dependency chain of issue [#1]. Issue [#16]
   covers the shipped evaluator. It is optional, and it starts with a performance evaluation
   before the evaluator enters the parse path.

[#1]: https://github.com/cairn-proofs/oscal-bindings-go/issues/1
[#16]: https://github.com/cairn-proofs/oscal-bindings-go/issues/16
[#26]: https://github.com/cairn-proofs/oscal-bindings-go/issues/26
[#200]: https://github.com/cairn-proofs/oscal-bindings-specs/issues/200
[PIN-001]: ../../specs/spec-pin/spec.md#requirement-pin-001-the-binding-pins-one-spec-artifact-version-by-its-content-hash
[CFR-001]: ../../specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
