# Dependencies

## Go modules (go.mod)

| Module | Version | Used by | Use |
|---|---|---|---|
| `github.com/santhosh-tekuri/jsonschema/v6` | v6.0.3 | `internal/schemacheck`, `internal/gen` | Compile and validate the OSCAL JSON Schema (draft-07) and the manifest schema. The binding replaces its regex engine (`UseRegexpEngine`) and registers its own formats. |
| `golang.org/x/text` | v0.14.0 | `internal/schemacheck`, `internal/gen` | `message.NewPrinter(language.English)` for library messages. |
| `go.yaml.in/yaml/v4` | v4.0.0 (Apache-2.0) | `internal/yamljson`, `internal/conformance`, `oscal/v1/yaml` | Read a YAML document as a `Node` tree, and write the `Node` tree of a YAML serialization. Its `go.mod` has no `require`, so it adds no other module. A program that imports only `oscal/v1` does not link it [ROP-012]. |

Everything else is the Go standard library: `archive/tar`, `compress/gzip`, `crypto/sha256`, `net/http`,
`testing/fstest`, `go/format`, `go/parser`, `unicode/utf16`.

## The spec artifact

The largest dependency is not a Go module. It is the release archive of `cairn-proofs/oscal-bindings-specs` at
`0.14.0+oscal.1.2.3`. The binding uses these parts of it:

1. `schemas/1.2.3/oscal_complete_schema.json`: generator input, and the checked schema (embedded copy).
2. `manifest/1.2.3/names.json` and `manifest/names.schema.json`: generator input, and the wrapper and `anyOf` model
   of the schema check (embedded copy of `names.json`).
3. The conformance corpus: `cases.json`, inputs and expected files, plus its README rules that the runner encodes.
4. `docs/canonical-json.md`: the canonical form that `internal/conformance/canonical.go` implements.
5. The requirement index: `traceability_test.go` checks each contract id of the record against it.

The release ships `templates/binding`: the agent guide, the OpenSpec config, the pre-commit hook and the binding
checker `check-binding.mjs`. `bin/install.sh` installs them on a pin move (see AGENTS.md, "Binding notes").

## Tools (mise.toml)

| Tool | Version | Use |
|---|---|---|
| Go | 1.27.4 | Build, test and run the generator with stable formatting. |
| actionlint | 1.7.12 | Lint `.github/workflows`. |
| `npm:@fission-ai/openspec` | 2.0.0 | `openspec validate --all --strict` and the OpenSpec change workflow. |
| Node.js | not pinned | Runs the store binding checker `check-binding.mjs`. |

## CI actions

`actions/checkout@v7`, `actions/setup-go@v7`, `actions/cache@v6`. The workflow has `contents: read` permissions only.
The job `test-zip` of `release.yml` uses `actions/cache/restore@v6` to read the cache entries that `build.yml` saves.
