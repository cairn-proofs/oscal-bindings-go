# Developing

## Tools

1. Install the tools of `mise.toml`: `mise install`. This installs Go `1.27.4` and `actionlint`.
2. The module supports Go 1.26 and Go 1.27. `go.mod` declares `go 1.26.0`.

## The spec pin

The binding uses one version of the spec artifact of `cairn-proofs/oscal-bindings-specs`. The pin is in
`internal/specpin/specpin.go`. The member `pin` of `openspec/traceability.json` repeats the hash and names a copy of
the archive in `spec-archive/`. The test `TestRecordRepeatsThePin` fails when the record and the constants differ
([PIN-003](openspec/specs/spec-pin/spec.md)). No other file holds the version or the hash.

1. `Version` is the pinned version of the spec artifact: `0.11.0+oscal.1.2.3`.
2. `SHA256` is the hash of the release archive of that version.
3. `ArchiveURL` is the download URL of the release archive.
4. The OSCAL release is the build metadata of `Version` after `+oscal.`. For this pin, the release is `1.2.3`.

To change the pin, do these steps in order:

1. Change the three constants together.
2. Put the new archive in `spec-archive/`, and delete the old archive. Change `archive` and `sha256` in `pin` in
   `openspec/traceability.json`. `TestRecordRepeatsThePin` fails when the record differs from the constants.
3. Extract the new archive to a temporary directory. In the root of the repository, run
   `sh <extracted archive>/templates/binding/bin/install.sh` with no argument. The script writes
   `openspec/config.yaml`, `.githooks/pre-commit`, `AGENTS.md` above the section "Binding notes", and `badge` in the
   record. It reports each requirement that has no status in the record.
4. Copy three files of the new archive into the binding without a change. Do not edit them.
   1. `schemas/<release>/oscal_complete_schema.json` to `internal/schemacheck/oscal_complete_schema.json`.
   2. `manifest/<release>/names.json` to `internal/schemacheck/names.json`.
   3. `manifest/<release>/constraints.json` to `internal/constraint/constraints.json`.
5. Run `go test ./internal/schemacheck ./internal/constraint`. The test `TestCopiesHaveTheBytesOfTheArchive` fails
   and names each copy that has other bytes than its file in the archive. The test
   `TestCopiesAreTheCheckedInputsOfTheGenerator` fails when the manifest does not pass the checks of
   the generator, for example for a new format version. The test `TestCopyHasTheBytesOfTheArchive` of
   `internal/constraint` fails when `constraints.json` differs from the archive. The test
   `TestEntriesOfThePinnedManifest` fails when the new manifest has another number of entries or a kind that
   the code does not know.
6. Run the checks of the section "Commands".

## The archive cache

The tools read the contract files only from the release archive. They never read the `main` branch of the spec
repository.

1. The cache directory is `oscal-bindings-go` in the user cache directory of Go. On Linux, this is
   `~/.cache/oscal-bindings-go`. Set `XDG_CACHE_HOME` to change it.
2. The cache file is `<sha256>.tar.gz`.
3. If the cache file is missing, the tools download the archive. They check the hash before they write the cache file.
4. At each use, the tools calculate the hash of the cache file again. If it is not the pinned hash, they stop and
   print both hashes. They do not download the archive again. Delete the cache file to force a new download.
5. The tools read the archive into memory. They do not extract it to disk.

The first run of a command that needs the archive needs network access to GitHub.

## Commands

1. `go run ./internal/cmd/specfetch` downloads the archive if the cache has no copy, checks the hash, and prints the
   cache path.
2. `go vet ./...` checks the code.
3. `go test ./...` runs the tests. Tests that need the archive download it on the first run.
4. `go generate ./oscal/v1` runs the generator. The generator reads the checked archive and writes
   `oscal/v1/models_gen.go`. Do not edit that file by hand. A failed run does not change the file.
5. `go run ./internal/cmd/gen -check` runs the generator to memory and compares the output with the committed
   `oscal/v1/models_gen.go`. It fails and names the file when they are different. It writes no file.
6. `actionlint` checks the files in `.github/workflows`.
7. `go test -run '^$' -bench . ./internal/query` runs the benchmarks of the query engine. CI does
   not run them. The command takes about 15 seconds. It needs the archive cache, as `go test ./...`
   does. The benchmarks also need the NIST catalog, which
   `internal/nistcatalog` downloads once.
   1. `BenchmarkManifest` runs the queries of the manifest on the NIST SP 800-53 rev5 catalog of 10 MB, in three
      steps: each document context query alone, the union of these queries, and the target,
      key-field and test queries of each entry on each node that its context selects. A step fails
      when one run takes longer than the constant `budget` in `internal/query/bench_test.go`.
   2. The budget is 10 times the time of the slowest step on one machine, rounded up to a whole
      second. A slow runner does not fail it. An engine that repeats work does fail it. A change
      that makes the engine slower by a constant factor can pass. Compare the times by hand for such
      a change.
   3. `BenchmarkScaling` runs one query on the first groups of the NIST catalog, in proportion 1/8, 1/4,
      1/2 and all. It fails when the time for each MB at the largest size is more than 4 times the
      time for each MB at the smallest size.
8. `go test -run '^$' -bench . ./internal/constraint` runs the benchmarks of the constraint evaluation. CI does not
   run them. The command takes about 15 seconds. It needs the archive cache.
   1. `BenchmarkNested` runs `Run` on a catalog with controls nested as deep as the JSON reader accepts. The run stops
      at the work limit. The benchmark fails when one run takes longer than the constant `nestedBudget`.
   2. `go test -v -run TestMeasureTheWork ./internal/constraint` prints the units of work, the units for each node and
      the time of five documents. Use it after a change to the evaluation, and compare with the table in the comment
      of `WorkPerNode`.

9. `go run ./internal/cmd/bench` measures the parse, the validity check and the serialization for time and memory. It
   reads the documents of the corpus of the pinned archive and the NIST SP 800-53 rev5 catalog, which it downloads
   once, checks by its sha256 and keeps in the user cache directory. `docs/performance.md` holds the numbers and the options
   (`-json`, `-baseline`, `-quick`). Timing is not a test. A pull request that changes a number updates
   `docs/performance.md`.
10. Build and check the API reference of `oscal/v1`. Run these commands from the root of the repository:

    ```sh
    export DOC2GO_VERSION=v0.12.2
    export LABEL='local build, not a release'
    go run "go.abhg.dev/doc2go@${DOC2GO_VERSION}" \
      -out _site \
      -home github.com/cairn-proofs/oscal-bindings-go/oscal/v1 \
      -pagefind=false \
      -pkg-version "$LABEL" \
      ./oscal/v1
    sh .github/scripts/check-api-reference.sh _site "$LABEL"
    ```

    The output is in `_site/`, and `.gitignore` excludes it. The value of `DOC2GO_VERSION` is the
    value in `.github/workflows/docs.yml`. Keep the two values equal.

Commit `oscal/v1/models_gen.go` together with each change to the pin or the generator.
Two Go releases can format code in different ways. Run the generator with the Go release of `mise.toml`.
