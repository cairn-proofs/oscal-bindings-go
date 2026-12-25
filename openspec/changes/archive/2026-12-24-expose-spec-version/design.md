# Design

## Context

1. The generator writes `const OSCALRelease = "1.2.3"` into `oscal/v1/models_gen.go`
   (`internal/gen/emit.go`, function `release`). The value comes from `specpin.Release()`, which
   reads the build metadata of `specpin.Version`.
2. `internal/specpin/specpin.go` holds `Version = "0.14.0+oscal.1.2.3"`. The file `VERSION` of the
   pinned archive holds the same text and one line end (`0.14.0+oscal.1.2.3\n`).
3. The package `oscal/v1` already imports `internal/specpin` in `typed.go`.
4. `TestTraceabilityRecord` in `oscal/v1/traceability_test.go` lists each exported identifier of
   `oscal/v1` that `models_gen.go` does not declare. It fails when an identifier has no operation
   entry in the record, or when an entry cites a requirement that is not `implemented`.
5. `internal/reqstatus` counts an operation entry and a `//spec:proves` test as evidence. The record
   gives VER-009 the status `not-implemented` today. It holds 155 `implemented`, 12 `not-offered`
   and 12 `not-implemented` statuses, and `badge` is
   `0.14.0+oscal.1.2.3 | 92% implemented | 100% pass (77 expected failures)`.

## Goals / Non-Goals

**Goals:**

1. Export the spec artifact version from `oscal/v1` in the same form as `OSCALRelease`, as
   [VER-009] requires.
2. Prove VER-009.01, VER-009.03 and VER-009.04 with one test against the pinned archive.
3. Give VER-009 the status `implemented` from evidence.

**Non-Goals:**

1. No change to the generator or to `models_gen.go`.
2. No change to `internal/specpin` or to the pin.
3. No binding-local requirement. [VER-009] states the full rule.

## Decisions

1. **Name: `SpecArtifactVersion`.** [VER-009] and issue #80 call the value "the spec artifact
   version", the term has one reading next to `OSCALRelease`, and the contract names no
   identifier.
2. **Form: an untyped string constant.** [VER-009] requires the same form as the OSCAL release,
   and `OSCALRelease` is an untyped string constant.
3. **Place: a new hand-written file `oscal/v1/version.go`, with
   `const SpecArtifactVersion = specpin.Version`.** The alternative is to emit the constant from the
   generator next to `OSCALRelease`. That alternative needs a new input to `gen.Generate` and a
   change of `models_gen.go`, and it gives no benefit. [VER-009] requires the package as the place.
   It does not require a file. The reference to
   `specpin.Version` keeps one source of the version, so a pin move changes no line of
   `version.go` (Tenet "Balanced and Pragmatic": the smallest durable change). The doc comment
   states the meaning of the value and does not repeat the text, so it also stays true after a pin
   move. The value at runtime is the literal text, because Go evaluates the constant at compile
   time.
4. **Doc comment.** The comment of `SpecArtifactVersion` says that it holds the text of `VERSION` of
   the pinned spec artifact archive. It says that the text has no `v` prefix and no archive hash,
   and it links [OSCALRelease]. The section "# OSCAL release" of `oscal/v1/doc.go` gets one sentence that names
   [SpecArtifactVersion], so the package overview shows both values.
5. **Test: `TestSpecArtifactVersionIsTheArchiveVersion` in a new file
   `oscal/v1/version_test.go`.** It is a package test (`package oscal`), as `models_test.go` is,
   so it can read the record type of `traceability_test.go`. Its doc comment ends with
   `//spec:proves VER-009.01 VER-009.03 VER-009.04`. It does these checks:
   1. It reads the archive with `specartifact.Pinned()` and `Open()`, reads the file `VERSION`, and
      removes one trailing `\n`. It fails with `t.Fatal` when the archive or the file cannot be
      read. It fails with both values when `SpecArtifactVersion` differs from the text
      (VER-009.01, VER-009.03).
   2. It fails when `SpecArtifactVersion` starts with `v` or holds the archive hash
      `specpin.SHA256` (VER-009.01).
   3. It reads `openspec/traceability.json` through `recordPath` and fails when no operation entry
      has the name `SpecArtifactVersion` and cites `VER-009` (VER-009.04).
   The test does not call `Skip`, as [RST-001] requires. VER-009.02 gets no directive. It states
   the place of the value, and the package of the constant shows that place. The operation entry
   is already evidence for VER-009.
6. **Record entry.** The new entry is `{"name": "SpecArtifactVersion", "requirements": ["VER-009"]}`
   directly after the entry of `OSCALRelease`, so the two version values are next to each other.
7. **Statuses and badge.** `go run ./internal/cmd/reqstatus` writes `implemented` for VER-009. The
   binding checker of the pinned archive with `--write` writes `badge` and `docs/conformance.md`.
   No person edits these members, as `DEVELOPING.md` states.
8. **Documents.** `DEVELOPING.md` item 1 of the section "The spec pin" says that
   `oscal.SpecArtifactVersion` exports `Version`, so a pin move needs no extra step.
   `.agents/summary/interfaces.md` gets a table row after `OSCALRelease`. Item 1 of the code map
   in `AGENTS.md`, outside the contract store block, names `SpecArtifactVersion` next to
   `OSCALRelease`.

## Error handling

The change adds no operation that can fail at runtime. The constant has no error path. The test
fails the run in each case of decision 5, and names the expected and the actual value.

## Risks / Trade-offs

1. A type of a future naming manifest named `SpecArtifactVersion` would collide with the constant.
   The compiler then fails the build of `oscal/v1` and names the duplicate declaration, so the
   collision cannot reach a release. This risk does not need a new check now.
2. The test downloads the archive when the cache has no copy, as the other archive tests do.

## Testability

1. Unit test: `TestSpecArtifactVersionIsTheArchiveVersion` checks the value and the record entry.
2. Existing checks: `TestTraceabilityRecord` checks that the entry exists and cites an
   `implemented` requirement. `TestRecordStatuses` checks that VER-009 is `implemented`. The binding
   checker checks `badge` and `docs/conformance.md`.

[VER-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/schema-versioning/spec.md#requirement-ver-009-a-binding-exposes-the-spec-artifact-version-that-it-pins
[RST-001]: ../../specs/requirement-status/spec.md#requirement-rst-001-a-test-registers-the-scenarios-that-it-proves-in-a-fixed-form
