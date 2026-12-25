# Tasks

## 1. Constant and test

- [x] 1.1 Create `oscal/v1/version.go` with the license header of `oscal/v1/typed.go` and
  `const SpecArtifactVersion = specpin.Version`, with the doc comment of design decision 4. Add the
  sentence that names `[SpecArtifactVersion]` to the section "# OSCAL release" of
  `oscal/v1/doc.go`. Verify: `go build ./...` exits 0.
- [x] 1.2 Create `oscal/v1/version_test.go` with `TestSpecArtifactVersionIsTheArchiveVersion` as
  design decision 5 states, with the doc comment line
  `//spec:proves VER-009.01 VER-009.03 VER-009.04`. Verify: the test fails with
  `go test ./oscal/v1 -run TestSpecArtifactVersionIsTheArchiveVersion` and names the missing record
  entry, because the record has no entry yet.

## 2. Record and statuses

- [x] 2.1 Add `{"name": "SpecArtifactVersion", "requirements": ["VER-009"]}` to `operations` of
  `openspec/traceability.json`, directly after the entry of `OSCALRelease`. Verify:
  `go test ./oscal/v1 -run TestSpecArtifactVersionIsTheArchiveVersion` passes.
- [x] 2.2 Run `go run ./internal/cmd/reqstatus`. Verify: `requirements` of the record gives VER-009
  `implemented`, the command prints no `VER-009` line, and `go test ./internal/reqstatus ./oscal/v1`
  passes.
- [x] 2.3 Extract the archive at the path that `go run ./internal/cmd/specfetch` prints into a
  temporary directory. Run
  `node <extracted archive>/templates/binding/bin/check-binding.mjs --contract-store <extracted archive> --write`
  in the root of the repository. Verify: the command exits 0, and `badge` of the record and
  `docs/conformance.md` show the new share and list VER-009 as `implemented`.

## 3. Documents

- [x] 3.1 In `DEVELOPING.md`, section "The spec pin", item 1, state that `oscal.SpecArtifactVersion`
  exports `Version`. Add the row `` `SpecArtifactVersion` | const string | VER-009 `` after the row
  of `OSCALRelease` in `.agents/summary/interfaces.md`. In item 1 of the code map of `AGENTS.md`,
  outside the contract store block, name `SpecArtifactVersion` next to `OSCALRelease`. Verify:
  `grep -n SpecArtifactVersion DEVELOPING.md AGENTS.md .agents/summary/interfaces.md` shows one
  match in each file, and the text between the two marker lines of `AGENTS.md` has no change
  (`git diff AGENTS.md`).

## 4. Final commands

- [x] 4.1 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and
  `mise run lint`. Verify: each
  command exits 0.
- [x] 4.2 Run `openspec validate --all --strict`. Verify: the command exits 0.
