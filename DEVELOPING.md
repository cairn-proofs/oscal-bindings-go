# Developing

## Tools

1. Install the tools of `mise.toml`: `mise install`. This installs Go `1.27.4` and `actionlint`.
2. The module supports Go 1.26 and Go 1.27. `go.mod` declares `go 1.26.0`.

## The spec pin

The binding uses one version of the spec artifact of `cairn-proofs/oscal-bindings-specs`. The pin is in
`internal/specpin/specpin.go`. No other file holds the version or the hash.

1. `Version` is the pinned version of the spec artifact: `0.10.0+oscal.1.2.3`.
2. `SHA256` is the hash of the release archive of that version.
3. `ArchiveURL` is the download URL of the release archive.
4. The OSCAL release is the build metadata of `Version` after `+oscal.`. For this pin, the release is `1.2.3`.

To change the pin, do these steps in order:

1. Change the three constants together, and `version` in `spec-pin.json`. The README sticker reads that file.
   `TestStickerFileNamesThePin` fails when it differs from `Version`.
2. Copy two files of the new archive into `internal/schemacheck` without a change. Do not edit them.
   1. `schemas/<release>/oscal_complete_schema.json` to `internal/schemacheck/oscal_complete_schema.json`.
   2. `manifest/<release>/names.json` to `internal/schemacheck/names.json`.
3. Run `go test ./internal/schemacheck`. The test `TestCopiesHaveTheBytesOfTheArchive` fails and names
   each copy that has other bytes than its file in the archive. The test
   `TestCopiesAreTheCheckedInputsOfTheGenerator` fails when the manifest does not pass the checks of
   the generator, for example for a new format version.
4. Run the checks of the section "Commands".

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

Commit `oscal/v1/models_gen.go` together with each change to the pin or the generator.
Two Go releases can format code in different ways. Run the generator with the Go release of `mise.toml`.
