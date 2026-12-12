# Tasks

## 1. The remote member and the remote keys ([CNS-027], [CNS-029])

- [x] 1.1 Add the type `Remote` and the field `Entry.Remote` to `internal/constraint/manifest.go`,
  and read the member `remote` in `buildEntry`, with the two panics of design decision 2. Remove
  the sentence about `remote` from the package comment. Add tests: the pinned entry
  `oscal-ssp-by-component-uuid-index` has `Remote`, no other entry has it, and each panic of
  decision 2 occurs for a manifest from JSON text. Check with `go test ./internal/constraint`.
- [x] 1.2 Add `Entry.RemoteKeys` and the `remote` keys of the type `index` in `groups.go`, as
  design decision 3 states. Add the test of design decision 10, item 2. Check with
  `go test ./internal/constraint`, which must also pass with no change to an existing expected
  value.
- [x] 1.3 Add the test of design decision 10, item 3, to `internal/reference`. Check with
  `go test ./internal/reference`.

## 2. The steps of the remote check ([CNS-028] to [CNS-030])

- [x] 2.1 Add `internal/constraint/remote.go` with `ResolveLink`, `CheckRemote` and
  `checkRemote`, as design decision 4 states. Add the unit tests of design decision 10, item 1,
  in `remote_test.go`. Check with `go test ./internal/constraint` and
  `go test -race ./internal/constraint`.

## 3. The public operation ([ROP-009] to [ROP-011])

- [x] 3.1 Add `oscal/v1/remote.go` with `CheckRemoteConstraints`, as design decisions 5 and 6
  state, with its godoc. Update the godoc of `Resolver` in `oscal/v1/resolve.go` so that it names
  `CheckRemoteConstraints`. Run `go vet ./oscal/v1`.
- [x] 3.2 Add `oscal/v1/remote_test.go` with the tests of design decision 10, item 4: one test for
  each scenario of ROP-009 to ROP-011. Check with
  `go test ./oscal/v1 -run CheckRemoteConstraints`.
- [x] 3.3 Update `docs/limits.md` as design decision 7 states. Check that each section that names
  `ResolveDocumentLink` for the parse of a target also names `CheckRemoteConstraints`, and that the
  section `constraint-work` states that the operation has no failure limit.

## 4. The conformance run ([CFR-001], [CFR-002])

- [x] 4.1 Extend `internal/conformance` as design decision 9, items 1 to 4, state. Give
  `fakeAdapter` the method, and add the runner tests of design decision 10, item 5. Check with
  `go test ./internal/conformance`.
- [x] 4.2 Add the body of `CheckRemoteConstraints` to the adapter in
  `oscal/v1/conformance_test.go`, and remove the 11 ids and their two comment lines from
  `oscal/v1/testdata/conformance-expected-failures.txt`, as design decision 9, items 5 and 6,
  state. Check with `go test ./oscal/v1 -run TestConformance`, which must pass with each case of
  `check-remote-constraints` passed and no listed case.

## 5. The record and the documents

- [x] 5.1 Add the entry of design decision 11, item 1, to `openspec/traceability.json`, and set
  CNS-027 to CNS-030 to `implemented`. Run the install script of the pinned archive again with the
  same `--record` and `--hooks-dir`, to refresh `badge`. Check with
  `go test ./oscal/v1 -run TestTraceabilityRecord` and with the binding checker of the pinned
  archive.
- [x] 5.2 Update `README.md`, `oscal/v1/doc.go`, the knowledge base in `.agents/summary/` and the
  section "Binding notes" of `AGENTS.md`, as design decision 11, items 2 and 3, state. Check with
  `grep -rn "CheckRemoteConstraints" README.md oscal/v1/doc.go .agents/summary AGENTS.md`, which
  must print a line for each of these files.

## 6. The full checks

- [x] 6.1 Run `go vet ./...`, `go test ./...`, `go test -race ./internal/...`,
  `go run ./internal/cmd/gen -check` and `openspec validate --all --strict`. Each must pass.

## Workflow follow-up

- Archive the change in the pull request that implements it, after the owner approves the archive
  step. In that commit, set `next` of `ROP` to 12 in `openspec/spec-ids.yaml`, apply design
  decision 11, item 4, and run the binding checker of the pinned archive.
- Close issue #30 when the pull request merges, and update the status of the parent issue #1.

[CFR-001]: ../../specs/conformance-run/spec.md#requirement-cfr-001-go-test-runs-each-corpus-case-as-a-subtest
[CFR-002]: ../../specs/conformance-run/spec.md#requirement-cfr-002-the-expected-failure-record-decides-the-result-of-the-run
[CNS-027]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-027-an-index-entry-that-reads-another-document-holds-the-queries-of-that-part
[CNS-028]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-028-check-the-entries-that-read-another-document
[CNS-029]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-029-a-remote-node-adds-a-key-and-gives-no-other-result
[CNS-030]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/constraint-validation/spec.md#requirement-cns-030-an-unresolved-document-link-gives-no-failure-or-an-error-in-strict-mode
[ROP-009]: specs/reference-operations/spec.md#requirement-rop-009-checkremoteconstraints-checks-the-entries-that-read-another-document
[ROP-011]: specs/reference-operations/spec.md#requirement-rop-011-checkremoteconstraints-stops-for-the-work-limit-and-for-a-done-context
