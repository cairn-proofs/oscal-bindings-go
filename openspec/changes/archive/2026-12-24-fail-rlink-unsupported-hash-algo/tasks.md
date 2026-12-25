# Tasks

## 1. Fail an rlink whose hash algorithm is not supported

- [x] 1.1 In `checkHashes` in `internal/reference/content.go`, find the `continue` for an
  algorithm that is not a key of `hashAlgorithms`. Replace it with the integrity error of
  [design decision 2](design.md#2-the-message), and keep the loop in document order. Change the
  doc comment of `checkHashes` to say that the function checks each hash and that an unsupported
  algorithm fails the `rlink`. In `TestHashAlgorithmsAndChecks` in `internal/reference/content_test.go`, change the
  `SHA-999` check to expect `oscalerr.ErrIntegrity` and `SHA-999` in the message, and add the two
  checks of [design decision 4](design.md#4-tests), item 1. Verify:
  `go test ./internal/reference` passes.
- [x] 1.2 In `oscal/v1/resolve_test.go`, change the subtest
  `ROP-008.02 an algorithm that the binding does not support` of `TestResolveHashAlgorithms` to
  expect `errors.Is(err, ErrIntegrity)` and `SHA-999` in `err.Error()`. Keep the subtest name.
  Verify: `go test ./oscal/v1 -run '^TestResolveHashAlgorithms$'` passes.
- [x] 1.3 Change the doc comments of `ResolveImport` and `ResolveDocumentLink` in
  `oscal/v1/resolve.go`, `CheckRemoteConstraints` in `oscal/v1/remote.go` and `ErrIntegrity` in
  `oscal/v1/errors.go` as [design decision 6](design.md#6-doc-comments) states. Run `gofmt -w` on
  the three files. Verify:
  `grep -c 'does not support' oscal/v1/resolve.go oscal/v1/remote.go oscal/v1/errors.go` gives
  at least 2, 1 and 1, and `go vet ./oscal/v1` passes.

## 2. Records

- [x] 2.1 Remove the line `# #77 Fail an rlink whose hash algorithm is not supported.` and the ids
  `resolve-import/hash-algorithm-unsupported` and `resolve-import/hash-matches-and-unsupported`
  from `oscal/v1/testdata/conformance-expected-failures.txt`. Verify:
  `grep -c 'hash-algorithm-unsupported\|hash-matches-and-unsupported\|#77' oscal/v1/testdata/conformance-expected-failures.txt`
  prints `0`.
- [x] 2.2 Refresh `corpus`, `badge` and `docs/conformance.md` with steps 1 to 3 of the section
  "The corpus result" of `DEVELOPING.md`. Run `mise run archive` first, so that
  `.cache/oscal-bindings-specs.tar.gz` exists, and extract it to a temporary directory for the
  binding checker. Verify: `go test ./oscal/v1 -run '^TestConformance$'` passes, the `badge` of
  `openspec/traceability.json` ends with `(77 expected failures)`, and `docs/conformance.md`
  states `Expected failures: 77`.
- [x] 2.3 Run `go run ./internal/cmd/reqstatus`, which writes the derived statuses into
  `openspec/traceability.json` ([design decision 5](design.md#5-records), item 3). If it changes a
  status, run the binding checker with `--write` again, as task 2.2 does, to refresh `badge` and
  `docs/conformance.md`. Verify: `"REF-008": "implemented"` is in the record, and
  `go test ./internal/reqstatus -run '^TestRecordStatuses$'` passes.

## 3. Checks

- [x] 3.1 Run the binding checker of the extracted archive without `--write`:
  `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive>`
  in the root of the repository. Verify: it exits 0.
- [x] 3.2 Run `go vet ./...`, `go run ./internal/cmd/gen -check` and `mise run lint`. Verify: each
  exits 0.
- [x] 3.3 Run `openspec validate fail-rlink-unsupported-hash-algo --strict` and
  `openspec validate --all --strict`. Verify: both exit 0.
