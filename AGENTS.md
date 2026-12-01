# AGENTS.md

This file tells an agent how this binding relates to the OSCAL bindings spec store, and where each kind of change
goes. It is based on `templates/binding/AGENTS.md` of the store. The pinned release does not ship that template, so
note 5 of [Binding notes](#binding-notes) states which parts differ from the store. The section Binding notes belongs
to this binding. On each pin move, keep that section.

A citation such as [PRS-001] names a requirement of the store. It resolves in `openspec/specs/` of the pinned spec
artifact.

## The store and this binding

1. The store, [cairn-proofs/oscal-bindings-specs](https://github.com/cairn-proofs/oscal-bindings-specs), holds the
   language-neutral contract: the capability specs, the vendored NIST OSCAL JSON Schema, the naming manifest, the
   conformance corpus and the binding templates. It holds no binding code.
2. This binding implements the contract in one programming language. It holds its code, its binding-local
   requirements, its traceability record and its expected conformance failures.
3. Dependencies go from this binding to the store, never back [VER-006]. Do not put the state of this binding in the
   store: no defect, no expected failure, no supported version, and no link to an issue of this binding.

## How this binding reads the store

1. For planning, the `references` entry in `openspec/config.yaml` makes the main specs of the store read-only context.
   It pins no version. Do not use it for a build, a test or a check.
2. For builds, conformance runs and checks, use only the release archive that this binding pins by its sha256
   [VER-005]. Do not read the `main` branch of the store.
3. Do not copy a contract file of the store into this binding and edit it. The schemas, the manifest and the corpus
   come from the pinned archive without change.

## The contract rules that this binding follows

1. A contract requirement defines each public operation, or the operation is binding-local [SRF-001]. A
   binding-local operation adds no contract behavior [SRF-002].
2. A binding-local requirement is in `openspec/specs/` of this binding. Its identifier uses a prefix of this binding
   from `openspec/spec-ids.yaml`, never a prefix of the store [SRF-010].
3. The traceability record, `openspec/traceability.json` by default, holds one entry for each public operation
   [SRF-003]. Each contract identifier in it is in the requirement index of the pinned archive [SRF-004].
4. This binding keeps its expected conformance failures in its own repository [VER-007].

## Where a change goes

1. A change to the code of this binding, or to a binding-local requirement that meets [SRF-002], is an OpenSpec change
   in this repository.
2. A change to the contract goes to the
   [store issue tracker](https://github.com/cairn-proofs/oscal-bindings-specs/issues). Examples: an operation that
   does not meet [SRF-002], a defect in a store spec, the corpus or the manifest, and a rule that this binding cannot
   meet. Do not work around the contract in this binding.
3. A binding-local operation that another binding also needs goes to the store issue tracker for promotion. When a
   pinned release defines it, follow [SRF-005].
4. A pin move changes the pin of this binding, and applies the requirements of the new release. When the new release
   ships `templates/binding`, run its `bin/install.sh` with the archive path and the sha256. The script updates
   `openspec/config.yaml`, this file above the section Binding notes, and the pre-commit hook. When the new release
   does not ship it, note 5 of [Binding notes](#binding-notes) still applies.

## Checks before each commit

This binding has no pre-commit hook, and the pinned release ships no binding checker. Run these checks by hand before
each commit, and fix each failure. Do not commit when one fails.

1. `go vet ./...`, `go test ./...` and `go run ./internal/cmd/gen -check`.
2. `openspec validate --all --strict`.
3. The binding checker. It applies the identifier rules of the store to the specs of this binding, and checks the
   traceability record. Each failure starts with the name of its rule.
   1. Extract the pinned archive into a new empty directory. The cache file is `<sha256>.tar.gz` (note 3 of
      [Binding notes](#binding-notes)). `<extracted archive>` below is its top-level directory.
   2. Run, in the root directory of this binding:
      `SPEC_IDS_BASE=main node <store>/templates/binding/bin/check-binding.mjs --store <extracted archive>`.
      `<store>` is a checkout of the store at the `main` branch. `SPEC_IDS_BASE` names the git ref whose scenario
      identifiers must not vanish. Use the base branch of the pull request.
   3. The checker comes from the `main` branch of the store, because no release ships it yet. This is the one use
      of `main` that the section [How this binding reads the store](#how-this-binding-reads-the-store) permits. It
      applies rules that are newer than the pin, so a result is advisory. It never replaces the pinned archive as the
      source of the contract.

## Binding notes

<!-- Facts of this binding that an agent needs: its language, its pin location, its commands. Keep this section on
     each pin move. -->

1. Language: Go. The module supports Go 1.26 and Go 1.27. `DEVELOPING.md` gives the tools and the commands.
2. The pin is in `internal/specpin/specpin.go`: `Version`, `SHA256` and `ArchiveURL`. No other file holds the version
   or the hash.
3. The tools read the archive from the cache file `<sha256>.tar.gz` in the user cache directory of Go, and check its
   hash at each use.
4. Checks: the manual checks of [Checks before each commit](#checks-before-each-commit).
5. The files `AGENTS.md` and `openspec/config.yaml` come from `templates/binding` of the `main` branch of the store,
   not from the pinned release. The release `0.9.0+oscal.1.2.3` has no `templates/binding`, no binding checker and no
   hook. It also does not define [SRF-010], which this file and `openspec/config.yaml` cite, or [SRF-012] and
   [SRF-013], the rules of the checker. These resolve only on `main`. Until the pin moves to a release that ships them,
   read these citations as rules of the store `main`, and the contract of the pin as the source of each other
   requirement.

### Code map

<!-- tags: navigation, packages. Detail: .agents/summary/index.md -->

The detailed knowledge base is `.agents/summary/index.md`. Read it before you look for code.

1. `oscal/v1` (package `oscal`) is the one public package. Today it exports the generated model types,
   `OSCALRelease` and the error model. It has no parse, serialize, facade, element-validation or builder operation
   yet.
2. `internal/oscalerr` holds the error model. `oscal/v1/errors.go` exports it again as aliases, because an internal
   package cannot import `oscal/v1`.
3. `internal/jsontree` is the JSON reader. It keeps the member order and the number text, and has the `json-depth`
   limit.
4. `internal/schemacheck` checks a tree against the embedded schema and builds the failure entries.
5. `internal/gen` and `internal/cmd/gen` generate `oscal/v1/models_gen.go`.
6. `internal/conformance` runs the corpus through the `Adapter` interface. It has no reference to `oscal/v1`. The
   adapter is in `oscal/v1/conformance_test.go`.
7. `internal/specartifact` and `internal/specpin` hold the pin and give hash-checked access to the archive.
8. `internal/cmd/specfetch` fills the archive cache and prints its path. Use that path for the binding checker.

### Gotchas

<!-- tags: generated-code, tests, traceability. Detail: .agents/summary/workflows.md -->

1. Do not edit `oscal/v1/models_gen.go`, `internal/schemacheck/oscal_complete_schema.json` or
   `internal/schemacheck/names.json`. The generator writes the first file. The other two are byte copies of the archive,
   and a test compares them with it.
2. Each new exported identifier of `oscal/v1`, except the generated types and constants, needs an entry in
   `openspec/traceability.json`. If it has none, `TestTraceabilityRecord` fails.
3. When an adapter method gets a body, the run fails for each listed case that now passes. Remove those ids from
   `oscal/v1/testdata/conformance-expected-failures.txt`.
4. The `Parse` method of the adapter calls internal packages, not the public API. This body is temporary. Issue #8
   replaces it.
5. Do not use `encoding/json` to read or write OSCAL documents with the generated types. They do not conform to the
   contract yet.
6. CI runs only `go vet`, `go test` and `gen -check`. It does not run `openspec validate` or the binding checker.

## Custom Instructions
<!-- This section is for human and agent-maintained operational knowledge.
     Add repo-specific conventions, gotchas, and workflow rules here.
     This section is preserved exactly as-is when re-running codebase-summary. -->
