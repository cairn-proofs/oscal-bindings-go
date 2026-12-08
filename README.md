# oscal-bindings (Go)
<p align="center">
  <a href="https://github.com/cairn-proofs/oscal-bindings-specs"><img alt="oscal-bindings-specs" src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fcairn-proofs%2Foscal-bindings-go%2Fmain%2Fspec-pin.json&query=%24.version&label=oscal-bindings-specs"></a>
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/actions/workflows/build.yml"><img alt="conformance" src="https://img.shields.io/github/actions/workflow/status/cairn-proofs/oscal-bindings-go/build.yml?branch=main&label=conformance"></a>
  <a href="https://go.dev/"><img alt="Go versions" src="https://img.shields.io/badge/Go-%3E%3D1.26-blue"></a>
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-blue"></a>
</p>

Typed Go data bindings for [OSCAL](https://pages.nist.gov/OSCAL/) (Open Security Controls Assessment Language) v1.2.3, generated from the NIST JSON Schema and the naming manifest of [cairn-proofs/oscal-bindings-specs](https://github.com/cairn-proofs/oscal-bindings-specs).

> [!IMPORTANT]
> **Early development.** The module has the generated types for every OSCAL document type, and the error model. It has no operation yet to parse, serialize or validate a document. `json.Unmarshal` into a document wrapper, such as `oscal.CatalogDocument`, runs the parse path, and `json.Marshal` of a generated struct type writes OSCAL JSON. The parse path does not evaluate the constraint manifest yet. The types that are not document wrappers have no `UnmarshalJSON` method, so do not read an element with `json.Unmarshal`. The API can change without notice.

- **Every OSCAL document type.** Catalog, Profile, Component Definition, System Security Plan, Assessment Plan, Assessment Results, Plan of Action and Milestones, and Mapping Collection, as Go types with their canonical names from the naming manifest.
- **Generated, and checked in CI.** The types come from the pinned spec artifact. CI fails when the committed file differs from the generator output.
- **One error type.** Each error is an `*oscal.Error` with a category. Test the category with `errors.Is`. Read the failure entries and the limit with `errors.As`.
- **Conformance corpus.** The tests run each case of the conformance corpus of the pinned spec artifact. A record lists the cases that do not pass yet, and the run fails when a listed case passes.
- **Two dependencies.** `github.com/santhosh-tekuri/jsonschema/v6` and `golang.org/x/text`.

## Installation

```sh
go get github.com/cairn-proofs/oscal-bindings-go/oscal/v1
```

The module supports Go 1.26 and Go 1.27. The package name is `oscal`, so import it with a name:

```go
import oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
```

## What works today

**Build a document** with the generated types. An optional scalar is a pointer, and a required one is a value.

```go
doc := oscal.CatalogDocument{
	Catalog: oscal.Catalog{
		Uuid: "74c8ba1e-5cd4-4ad1-bbfd-d888e2f6c724",
		Metadata: oscal.Metadata{
			Title:        "Demo catalog",
			LastModified: "2026-01-02T03:04:05Z",
			Version:      "1.0",
			OscalVersion: oscal.OSCALRelease,
		},
		Controls: []oscal.Control{{Id: "ac-1", Title: "Policy and Procedures"}},
	},
}
```

A Go name is the OSCAL property key in PascalCase, so `last-modified` is `LastModified`. A datetime is a `string`, and a number is a `json.Number`, so each value keeps its text.

**Test an error** by its category. The test also holds for an error that the caller wraps with `%w`.

```go
if errors.Is(err, oscal.ErrParse) {
	var oe *oscal.Error
	if errors.As(err, &oe) {
		for _, f := range oe.Entries {
			fmt.Println(f.Location, f.Message) // location is an RFC 9535 Normalized Path
		}
	}
}
```

The eight categories are `ErrParse`, `ErrDocumentTypeMismatch` (a kind of parse error), `ErrNotFound`, `ErrAccess`, `ErrUnknownElementType`, `ErrLimitExceeded`, `ErrRead` and `ErrBuilder`.

## Not yet available

The [tracking issue](https://github.com/cairn-proofs/oscal-bindings-go/issues/1) lists the work. These operations of the contract have no public implementation yet:

1. Parse and serialize of JSON, with the typed parsers and the validity check.
2. The constraint manifest, in parse and in element validation.
3. Element validation, the document facade and the assessment period, and the back-matter builders.
4. YAML, which the contract makes optional. It is deferred.

## OSCAL versions

> [!NOTE]
> The types come from one OSCAL release, held in `oscal.OSCALRelease` (currently `"1.2.3"`). A document from a newer 1.x release can fail on a field that the binding has not seen.

The import path ends in `v1`, the OSCAL major version. Types for a later OSCAL major version get a new path in the same module.

## Documentation

- [Resource limits](docs/limits.md): the limits of the binding.
- [Regular expressions](docs/regex.md): how the patterns of the OSCAL JSON Schema map to the regular expression engine of Go.
- [DEVELOPING.md](DEVELOPING.md): the tools, the spec pin, the commands, and how to move the pin.
- [AGENTS.md](AGENTS.md): how this binding relates to the spec store, and where each kind of change goes.

## Project information

- [Source](https://github.com/cairn-proofs/oscal-bindings-go) · [Issues](https://github.com/cairn-proofs/oscal-bindings-go/issues)
- Other languages: [oscal-bindings (TypeScript)](https://github.com/cairn-proofs/oscal-bindings-typescript) and [oscal-bindings (Python)](https://github.com/cairn-proofs/oscal-bindings-python) follow the same [language-neutral contract](https://github.com/cairn-proofs/oscal-bindings-specs).

## License

Apache License 2.0. See [LICENSE](LICENSE).
