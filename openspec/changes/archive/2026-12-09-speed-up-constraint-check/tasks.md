# Tasks

## 1. The query engine ([QRY-012])

- [x] 1.1 Add `SelectKeysEach` to the `Query` interface and to the compiled query, as design
  decision 1 states. An accept state holds the number of its query. Check with the tests for
  scenarios QRY-012.01 to QRY-012.03.
- [x] 1.2 Keep a descendant state active for its subtree, as design decision 2 states, and add the
  pool of evaluators of design decision 3. Check with the existing tests of `internal/query`,
  among them the differential test against the reference evaluator, and with `go test -race
  ./internal/query`.

## 2. The constraint evaluation ([CEV-009], [CEV-007])

- [x] 2.1 Add `ContextTexts` to `Entry`, and read the distinct document context queries of all
  entries in one call of `SelectKeysEach` at the start of `check`, as design decision 1 states.
  Check with the tests for scenarios CEV-009.01 and CEV-009.02.
- [x] 2.2 Add `internal/nistcatalog`, as design decision 5 states, and use it in
  `TestWorkLimitCatalog` for scenario CEV-007.01 and in `TestMeasureTheWork`. Remove
  `BenchmarkCheck`, which timed a generated catalog that fails the schema.

## 3. The documents

- [x] 3.1 Update `PERFORMANCE.md`, `docs/limits.md`, `DEVELOPING.md`, `AGENTS.md`, the table in
  the comment of `WorkPerNode`, and `.agents/summary/components.md` with the measures and the new
  call.

## Workflow follow-up

- Archive this change in the pull request of `apply-constraint-manifest`. In the archive commit,
  set the ledger of `QRY` to `next: 13` and the ledger of `CEV` to `next: 10` in
  `openspec/spec-ids.yaml`. Run the binding checker.
