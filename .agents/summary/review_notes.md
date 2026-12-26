# Review notes

## Consistency

1. `README.md` exists. It follows the shape of the READMEs of the TypeScript and Python bindings: the features, the
   installation, a quick start, the highlights, the versions, and the links. The detail of each operation is in
   `docs/` (`parsing.md`, `models.md`, `yaml.md`, `reference-resolution.md`, `remote-constraints.md`,
   `profile-resolution.md`, `errors.md`). `DEVELOPING.md` and `AGENTS.md` cover setup and rules.
2. `oscal/v1/doc.go` states which uses of `encoding/json` conform. The summary repeats it in `interfaces.md`, and
   `README.md`, `docs/parsing.md` and `AGENTS.md` repeat it. When an element type gets `UnmarshalJSON`, update all of them.
3. No conflicts found between `DEVELOPING.md`, `AGENTS.md`, the binding specs and the code for the pin, the cache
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

1. After each new public operation, add it to the matching page of `docs/`, and to the highlights of `README.md` when
   it is a new feature.
2. Regenerate this summary after each pin move and after each new public operation. The public API section of
   `interfaces.md` and the conformance state in `codebase_info.md` go stale first.
