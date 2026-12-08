# Review notes

## Consistency

1. `README.md` exists. It states the purpose, the state and the installation. `DEVELOPING.md` and `AGENTS.md` cover
   setup and rules.
2. `docs/limits.md` says that no public operation calls the JSON reader yet. The conformance adapter calls it, but
   that is test code, so the statement holds.
3. `oscal/v1/doc.go` states which uses of `encoding/json` conform. The summary repeats it in `interfaces.md`, and
   `README.md` and `AGENTS.md` repeat it. When the element operations of issue #11 add `UnmarshalJSON` to an element,
   update all of them.
4. The comment of `conformance-expected-failures.txt` and the adapter in `conformance_test.go` both name issue #8 as
   the end of the temporary `Parse` and `RoundTrip` bodies, and as the removal of `round-trip/catalog-path`. Keep them
   in step when that issue lands.
5. No conflicts found between `DEVELOPING.md`, `AGENTS.md`, the binding specs and the code for the pin, the cache
   path or the commands.

## Completeness

1. **Not analyzed in full:** `oscal/v1/models_gen.go`. The summary describes it through the generator and the
   manifest kinds. For a question about one type, read that type in the file.
2. **Contract text not in the repository:** store requirement ids (`PRS-*`, `ERR-*`, `VER-*`, `SRF-*`, `NAM-*`) resolve
   only in the pinned archive. `docs/canonical-json.md` and the corpus README are also in the archive. The summary
   cannot quote them. Run `go run ./internal/cmd/specfetch` and read the archive for the exact text.
3. **Detailed algorithms summarized only:** the entry builder in `internal/schemacheck/entries.go` (ranks of missing,
   unknown and value faults, `anyOf` handling), and the URI grammar in `uri.go`. The specs
   `openspec/specs/schema-conformance/spec.md` and the archived design
   `openspec/changes/archive/2026-11-20-check-tree-against-schema/design.md` hold the reasoning.
4. **Design records:** each archived change in `openspec/changes/archive/` has a `design.md` with numbered decisions
   that code comments cite as "design decision N". The summary does not index them.

## Language support

The repository is Go only, so the analysis had no language gap. The non-Go parts (OpenSpec Markdown, YAML and JSON
records) were read as text.

## Recommendations

1. Keep the state note of `README.md` in step with this summary after each new public operation.
2. Regenerate this summary after each pin move and after each new public operation. The public API section of
   `interfaces.md` and the conformance state in `codebase_info.md` go stale first.
3. When the binding has public parse operations, add a sequence diagram for them to `workflows.md` and replace the
   adapter-based diagram.
