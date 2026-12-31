# oscal-bindings: OSCAL library for Go

<p align="center">
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/blob/main/docs/conformance.md"><img alt="oscal-bindings-specs" src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fcairn-proofs%2Foscal-bindings-go%2Fmain%2Fopenspec%2Ftraceability.json&query=%24.badge&label=oscal-bindings-specs"></a>
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/actions/workflows/build.yml"><img alt="CI" src="https://github.com/cairn-proofs/oscal-bindings-go/actions/workflows/build.yml/badge.svg?branch=main"></a>
  <a href="https://pkg.go.dev/github.com/cairn-proofs/oscal-bindings-go/oscal/v1"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/cairn-proofs/oscal-bindings-go/oscal/v1.svg"></a>
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/cairn-proofs/oscal-bindings-go"></a>
  <a href="https://go.dev/"><img alt="Go versions" src="https://img.shields.io/badge/Go-%3E%3D1.26-blue"></a>
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-blue"></a>
</p>

A Go (Golang) library and SDK for [OSCAL](https://pages.nist.gov/OSCAL/) (Open Security Controls Assessment Language). Parse, validate, build and serialize OSCAL v1.2.3 JSON and YAML as typed Go structs, generated from the NIST JSON Schema and the naming manifest of [cairn-proofs/oscal-bindings-specs](https://github.com/cairn-proofs/oscal-bindings-specs).

- **Every OSCAL document type.** Catalog, Profile, Component Definition, System Security Plan, Assessment Plan, Assessment Results, Plan of Action and Milestones, and Mapping Collection, each with a typed parser.
- **Strict input.** A parse rejects unknown fields and values that break an OSCAL pattern. It also rejects a document that breaks an OSCAL constraint, for example a control with no statement. It reports each failure with its location.
- **JSON and YAML.** Read and write both. A YAML document gives the same result as the same document in JSON. YAML is in a separate package, so a program that reads only JSON links no YAML library.
- **Profile and reference resolution.** Resolve a profile to a catalog, resolve imports and links, and check the constraints that read another document. A resolver that you give reads each target, so the module reads no file and no network URI by itself.
- **Measured performance.** [docs/performance.md](docs/performance.md) has the parse, validity check, serialization, and memory costs, also for the NIST SP 800-53 rev5 catalog.
- **Three dependencies.** `github.com/santhosh-tekuri/jsonschema/v6` and `golang.org/x/text` for `oscal/v1`, and `go.yaml.in/yaml/v4` for YAML.
- **Consistent interoperability.** The binding implements the [language-neutral OSCAL bindings spec](https://github.com/cairn-proofs/oscal-bindings-specs) and passes its full conformance corpus. [The conformance report](docs/conformance.md) gives the result. The same corpus tests the [formally verified constraint evaluator](https://github.com/cairn-proofs/oscal-bindings-specs/blob/main/formal/README.md) of the spec. The constraint checker of this library is not itself formally verified.

API reference: <https://pkg.go.dev/github.com/cairn-proofs/oscal-bindings-go/oscal/v1> for each release, and <https://cairn-proofs.github.io/oscal-bindings-go/> for the `main` branch.

## Installation

> [!IMPORTANT]
> **Pre-1.0.** The module reads, checks, and writes OSCAL JSON and OSCAL YAML. Until `v1.0.0`, a minor version can change the API (see [Module versions](#module-versions)).

```sh
go get github.com/cairn-proofs/oscal-bindings-go/oscal/v1
```

The module supports Go 1.26 and Go 1.27. The package name is `oscal`, so import it with a name:

```go
import oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
```

[Check a release](#check-a-release) gives the commands that verify a release.

## Quick start

**Parse** a document. Each document type has a typed parser that returns its wrapper (`*oscal.CatalogDocument` here). `Parse` takes any type. The control has a statement part, because an OSCAL constraint requires one.

```go
text := `{"catalog": {
  "uuid": "74c8ba1e-5cd4-4ad1-bbfd-d888e2f6c724",
  "metadata": {"title": "Demo catalog", "last-modified": "2026-01-02T03:04:05Z",
               "version": "1.0", "oscal-version": "1.2.3"},
  "controls": [{"id": "ac-1", "title": "Policy and Procedures",
                "parts": [{"id": "ac-1_smt", "name": "statement"}]}]}}`
doc, err := oscal.ParseCatalog([]byte(text))
if err != nil {
	return err
}
```

**Read** it as typed Go values. A Go name is the OSCAL property key in PascalCase.

```go
doc.Catalog.Metadata.Title // "Demo catalog"
doc.Catalog.Controls[0].Id // "ac-1"
```

**Serialize** it back. The output is OSCAL JSON, with an indent of 2 spaces. Pass `oscal.Compact()` for no whitespace.

```go
out, err := oscal.Serialize(doc)
```

**Reject** input that is not valid OSCAL. Here a wrong key stands in for an OSCAL name.

```go
_, err = oscal.ParseCatalog([]byte(strings.Replace(text, `"oscal-version"`, `"oscal_version"`, 1)))
var oe *oscal.Error
if errors.As(err, &oe) {
	for _, f := range oe.Entries {
		fmt.Println(f.Location, f.Message)
	}
}
// $['catalog']['metadata'] missing required property "oscal-version"
// $['catalog']['metadata'] unknown property "oscal_version"
```

## Validate an OSCAL document

The JSON Schema alone does not catch every invalid OSCAL document. A parse checks the schema and also the OSCAL constraints, such as allowed values, unique identifiers and required statements.

```go
_, err := oscal.ParseFile("catalog.json")
var oe *oscal.Error
switch {
case err == nil:
	fmt.Println("valid")
case errors.As(err, &oe):
	for _, f := range oe.Entries {
		fmt.Println(f.Location, f.Message)
	}
default:
	log.Fatal(err)
}
```

For a catalog with a control that has no statement, which the JSON Schema accepts, this prints:

```text
$['catalog']['controls'][0] constraint oscal-catalog-control-require-statement-when-appropriate fails
```

`ParseReport` returns the document together with its constraint failures.

## Highlights

**One facade for every document type.** `Facade` gives the metadata, the uuid, and the OSCAL version with no type switch ([details](docs/parsing.md#the-facade)):

```go
f, err := oscal.ParseFacadeFile("ssp.json")
if err != nil {
	return err
}
f.Metadata().Title
```

**Nil-safe getters** read an optional field with no nil check. A getter accepts a nil receiver, and `new(expr)` sets an optional field ([details](docs/models.md#optional-fields)):

```go
catalog := &doc.Catalog
n := len(catalog.GetBackMatter().GetResources()) // 0 when there is no back-matter
remarks := catalog.GetMetadata().GetRemarks()    // "" when remarks is absent
prop := oscal.Property{Name: "label", Value: "AC-1", Remarks: new("Set with new.")}
```

**Back-matter builders** check what they build ([details](docs/models.md#back-matter-builders)):

```go
digest := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
hash, err := oscal.NewHash(digest)
if err != nil {
	return err
}
rlink, err := oscal.NewRlink("https://example.com/audit-q1.pdf",
	oscal.WithMediaType("application/pdf"), oscal.WithHashes(hash))
if err != nil {
	return err
}
resource, err := oscal.NewResource(oscal.WithTitle("Evidence: signed audit report"), oscal.WithRlinks(rlink))
```

**YAML** works the same way as JSON, with the package `oscal/v1/yaml` ([details](docs/yaml.md)):

```go
import "github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"

doc, err := yaml.ParseFile("catalog.yaml")
if err != nil {
	return err
}
out, err := yaml.Serialize(doc)
```

**One error type.** Each error is an `*oscal.Error` with a category, such as `oscal.ErrParse`. Test the category with `errors.Is`, and read the failure entries with `errors.As` ([details](docs/errors.md)).

**One element at a time.** `ValidateElement` checks a single element, for example an `observation`, against its schema. It also rejects an element that breaks an OSCAL constraint. The back-matter builders reject such an element too ([details](docs/parsing.md#validate-an-element)).

**Resolution through your resolver.** `ResolveProfile` resolves a profile to a catalog ([details](docs/profile-resolution.md)). `ResolveImport`, `ResolveDocumentLink` and `ResolveLink` resolve one reference ([details](docs/reference-resolution.md)). `CheckRemoteConstraints` checks the constraints that read another document ([details](docs/remote-constraints.md)).

**`encoding/json` works.** `json.Unmarshal` into a document wrapper runs the parse path, and `json.Marshal` of a generated type writes OSCAL JSON ([details](docs/parsing.md#encodingjson)).

**Resource limits.** A parse limits the nesting depth of its input and the alias expansion of a YAML input, and the constraint check limits its work. See [Limits](docs/limits.md).

## OSCAL versions

> [!NOTE]
> The types come from one OSCAL release, held in `oscal.OSCALRelease` (currently `"1.2.3"`). A document from a newer 1.x release can fail on a field that the binding has not seen.

The import path ends in `v1`, the OSCAL major version. Types for a later OSCAL major version get a new path in the same module.

## Module versions

The module version stays below `v1.0.0` until the maintainer decides to release `v1.0.0`. Before `v1.0.0`, a minor version can change the API.

The `v1` in the import path `github.com/cairn-proofs/oscal-bindings-go/oscal/v1` is the OSCAL major version. It is not the module version. The module path has no `/v1` suffix, and a `v1.x.y` module release keeps this import path.

## Check a release

A release is made by the workflow [`release.yml`](.github/workflows/release.yml). The workflow creates the tag only after it ran the tests of the commit and the tests of the module zip. It publishes the GitHub release only after `proxy.golang.org` served the module with the hashes of that zip.

The commands below check the release `v0.2.0`. Replace the version for another release. They need `go`, `gh` and a shell with process substitution, such as `bash` or `zsh`. Run `go get` in a Go module, so that its `go.sum` holds the two lines of the version.

```sh
go get github.com/cairn-proofs/oscal-bindings-go/oscal/v1@v0.2.0
M=github.com/cairn-proofs/oscal-bindings-go
diff <(grep -F "$M v0.2.0" go.sum | sort) \
     <(gh release view v0.2.0 --repo cairn-proofs/oscal-bindings-go --json body --jq .body \
       | grep -F "$M v0.2.0" | sort)
gh release download v0.2.0 --repo cairn-proofs/oscal-bindings-go
sha256sum -c SHA256SUMS
gh attestation verify oscal-bindings-go-v0.2.0.zip --repo cairn-proofs/oscal-bindings-go \
  --signer-workflow cairn-proofs/oscal-bindings-go/.github/workflows/release.yml
gh attestation verify SHA256SUMS --repo cairn-proofs/oscal-bindings-go \
  --signer-workflow cairn-proofs/oscal-bindings-go/.github/workflows/release.yml
```

1. `go get` checks the two `go.sum` lines of the version against `sum.golang.org`. The `diff` exits with status 0 only when these two lines are equal to the two lines in the release notes.
2. `SHA256SUMS` covers the zip of the release page. It does not cover the download of `go get`, because the proxy builds its own zip. The `h1:` lines are the check that a `go get` download can repeat.
3. `gh attestation verify` checks that the release workflow of this repository made the zip, and in the same way that it made `SHA256SUMS`.

## Other Go OSCAL libraries

- [go-oscal](https://github.com/defenseunicorns/go-oscal) (0.7.3) has generated Go types for each OSCAL release from 1.0.4, validation against the schema of each release, and a CLI that moves a document to a newer release. Use it when you need several OSCAL versions at once.
- [oscal-sdk-go](https://github.com/oscal-compass/oscal-sdk-go) (0.0.9) adds the extensions and the transformations of compliance-trestle to the types of go-oscal. Use it with a compliance-trestle workflow. It does not check OSCAL constraints.
- [oscalkit](https://github.com/GoComply/oscalkit) (0.3.4) is an SDK and a CLI that converts between XML, JSON and YAML. Its last release is from 2020, before OSCAL 1.0.

oscal-bindings is the typed data-binding layer for one OSCAL release: types for all eight document types, schema and constraint checks that report each failing location, JSON and YAML in and out, profile resolution, and three dependencies.

## Documentation

- [Parsing and reading documents](docs/parsing.md): the parse operations, the report forms, the facade, and element validation
- [Building and serializing documents](docs/models.md): the generated types, Go names and OSCAL names, optional fields, serialization, and the back-matter builders
- [YAML](docs/yaml.md): the package `oscal/v1/yaml`, and the YAML 1.2 inputs that the YAML library does not read as the contract requires
- [Reference resolution](docs/reference-resolution.md): the caller's resolver, locations, and resources
- [Remote constraint checks](docs/remote-constraints.md): `CheckRemoteConstraints` and strict mode
- [Profile resolution](docs/profile-resolution.md): `ResolveProfile`, its result, and its errors
- [Errors](docs/errors.md): the error entries and the categories
- [Resource limits](docs/limits.md): each limit of the binding
- [Regular expressions](docs/regex.md): how the patterns of the OSCAL JSON Schema map to the regular expression engine of Go
- [Performance](docs/performance.md): measured parse, validity check, serialization, and memory costs, and how to measure
- [Conformance report](docs/conformance.md): the status of each requirement of the contract, and the corpus result
- API reference: [pkg.go.dev](https://pkg.go.dev/github.com/cairn-proofs/oscal-bindings-go/oscal/v1) for each release, and the [godoc of the `main` branch](https://cairn-proofs.github.io/oscal-bindings-go/), which can differ from the release that you use

## Project information

- [Source](https://github.com/cairn-proofs/oscal-bindings-go) · [Issues](https://github.com/cairn-proofs/oscal-bindings-go/issues) · [pkg.go.dev](https://pkg.go.dev/github.com/cairn-proofs/oscal-bindings-go/oscal/v1) · [Releases](https://github.com/cairn-proofs/oscal-bindings-go/releases)
- Contributing: [DEVELOPING.md](DEVELOPING.md) covers the tools, the spec pin, the commands, and the release steps. [AGENTS.md](AGENTS.md) covers how this binding relates to the spec store, and where each kind of change goes.
- OSCAL libraries for other languages: [Python](https://github.com/cairn-proofs/oscal-bindings-python), [TypeScript](https://github.com/cairn-proofs/oscal-bindings-typescript) and [Rust](https://github.com/cairn-proofs/oscal-bindings-rust). All follow the same [language-neutral contract](https://github.com/cairn-proofs/oscal-bindings-specs).

## License

Apache License 2.0. See [LICENSE](LICENSE). The models are generated from the OSCAL JSON Schema of NIST, which is in the public domain. See [NOTICE](NOTICE).
