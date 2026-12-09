# Tasks

## 1. The documents of the tests

- [x] 1.1 Add `Scaled` to `internal/nistcatalog`, as design decision 2 states. Make the tests of
  selection in `internal/query` and `internal/constraint` read each JSON document of the corpus and
  the NIST catalog, as design decision 1 states. Check scenarios QRY-012.01, QRY-012.02, CEV-009.01
  and CEV-009.02.
- [x] 1.2 Make `BenchmarkParse` of `internal/jsontree`, and `BenchmarkManifest` and
  `BenchmarkScaling` of `internal/query`, read the NIST catalog. Set the budget as design decision
  3 states.
- [x] 1.3 Delete `internal/benchdoc`. Update `AGENTS.md`, `DEVELOPING.md` and
  `.agents/summary/`.

## Workflow follow-up

- Archive this change in the pull request of `apply-constraint-manifest`. The ledgers of
  `openspec/spec-ids.yaml` do not change. Run the binding checker.

