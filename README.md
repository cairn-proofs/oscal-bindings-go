# oscal-bindings (Go)

<p align="center">
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/blob/main/docs/conformance.md"><img alt="oscal-bindings-specs" src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fcairn-proofs%2Foscal-bindings-go%2Fmain%2Fopenspec%2Ftraceability.json&query=%24.badge&label=oscal-bindings-specs"></a>
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/actions/workflows/build.yml?query=branch%3Amain"><img alt="build" src="https://img.shields.io/github/actions/workflow/status/cairn-proofs/oscal-bindings-go/build.yml?branch=main&label=build"></a>
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/cairn-proofs/oscal-bindings-go"></a>
  <a href="https://go.dev/"><img alt="Go versions" src="https://img.shields.io/badge/Go-%3E%3D1.26-blue"></a>
  <a href="https://github.com/cairn-proofs/oscal-bindings-go/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-blue"></a>
</p>

Typed Go data bindings for [OSCAL](https://pages.nist.gov/OSCAL/) (Open Security Controls Assessment Language) v1.2.3, generated from the NIST JSON Schema and the naming manifest of [cairn-proofs/oscal-bindings-specs](https://github.com/cairn-proofs/oscal-bindings-specs).

> [!NOTE]
> **Ready to use, pre-1.0.** The module runs the 632 cases of the conformance corpus of the pinned spec artifact. [The conformance report](docs/conformance.md) gives the result. The module has the generated types for every OSCAL document type, the error model, and the operations to parse, validate and serialize a JSON document, check the constraint manifest, validate a single element, and resolve a profile. It also reads and writes YAML, which the contract makes optional, in the separate package `oscal/v1/yaml` (see [YAML](#yaml)). Until `v1.0.0`, a minor version can change the API (see [Versions](#versions)).

- **Every OSCAL document type.** Catalog, Profile, Component Definition, System Security Plan, Assessment Plan, Assessment Results, Plan of Action and Milestones, and Mapping Collection, as Go types with their canonical names from the naming manifest.
- **Generated, and checked in CI.** The types come from the pinned spec artifact. CI fails when the committed file differs from the generator output.
- **One error type.** Each error is an `*oscal.Error` with a category. Test the category with `errors.Is`. Read the failure entries and the limit with `errors.As`.
- **Conformance corpus.** The tests run the 632 cases of the conformance corpus of the pinned spec artifact. The record names the follow-up issue of each case that does not pass, and the run fails when a listed case passes.
- **Three dependencies.** `github.com/santhosh-tekuri/jsonschema/v6` and `golang.org/x/text` for `oscal/v1`, and `go.yaml.in/yaml/v4` for YAML. A program that imports only `oscal/v1` does not link the YAML library.

## Installation

```sh
go get github.com/cairn-proofs/oscal-bindings-go/oscal/v1
```

The module supports Go 1.26 and Go 1.27. The package name is `oscal`, so import it with a name:

```go
import oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
```

## What works today

`json.Unmarshal` into a document wrapper, such as `oscal.CatalogDocument`, runs the parse path, and `json.Marshal` of a generated struct type writes OSCAL JSON. The parse path checks the constraint manifest of a document that conforms to the schema. `Parse` and the typed parsers report each failed constraint as an entry of the parse error, and `Valid` returns false. `ValidateElement` checks one element against an element type, and `ElementTypes` lists the element types. The types that are not document wrappers have no `UnmarshalJSON` method, so do not read an element with `json.Unmarshal`.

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

**Parse a document and write it again.** `Parse` reads bytes, `ParseString` reads text, and `ParseFile` reads a file. The report forms `ParseReport`, `ParseReportString`, `ParseReportFile`, and the typed report forms such as `ParseCatalogReport`, return the document and the constraint failures of a document that fails only the constraint manifest. Each returns an `oscal.OscalDocument`. `ParseCatalog` and the seven other typed parsers return the wrapper of one document type. `Valid` returns a boolean and never reports an error. `Serialize` writes the pretty form, and `Serialize(doc, oscal.Compact())` writes the compact form.

```go
doc, err := oscal.ParseFile("catalog.json")
if err != nil {
	return err
}
if catalog, ok := doc.(*oscal.CatalogDocument); ok {
	fmt.Println(catalog.Catalog.Metadata.Title)
}
out, err := oscal.Serialize(doc)
if err != nil {
	return err
}
fmt.Println(string(out))
```

**Validate an element.** `ValidateElement` takes an element type name and the JSON bytes of one element. It checks the element against the schema of the type, and then against the constraints that the element can decide. An element that is not valid is a result, and an unknown type, bytes that are not JSON, or a limit is an error. `ElementTypes` lists the 244 type names. A location starts with `$[0]`, because the element is the one item of an array.

```go
res, err := oscal.ValidateElement("hash", []byte(`{"algorithm":"SHA-256","value":"abc"}`))
if err != nil {
	return err
}
for _, f := range res.Failures {
	fmt.Println(f.Location, f.ConstraintID, f.Message)
}
```

**Build back-matter values.** `NewHash` builds a checked hash and uses SHA-256 by default. `NewRlink` builds a checked
rlink. `NewResource` builds a checked resource and generates a UUID version 4 when the caller gives no identifier or
key. `WithKey` gives a resource a stable UUID version 5. Each builder takes functional options. Invalid input gives an
error in the category `ErrBuilder`.

```go
hash, err := oscal.NewHash("9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08")
if err != nil {
	return err
}
rlink, err := oscal.NewRlink("https://example.org/policy.pdf",
	oscal.WithMediaType("application/pdf"), oscal.WithHashes(hash))
if err != nil {
	return err
}
resource, err := oscal.NewResource(
	oscal.WithKey("https://example.org/policies/access-control"),
	oscal.WithTitle("Access Control Policy"),
	oscal.WithRlinks(rlink))
if err != nil {
	return err
}
fmt.Println(resource.Uuid)
```

**Read the common fields of any document type.** `ParseFacade`, `ParseFacadeString` and `ParseFacadeFile` give a `Facade`, and `NewFacade` wraps a document that the caller already has. The facade gives the wrapper, the body, the metadata, the OSCAL version and the uuid with no type switch. `AssessmentPeriod` gives the start and the end of the period of an Assessment Plan or of Assessment Results. A bound is nil when it is empty. Any other document type gives an `ErrAccess` error.

```go
f, err := oscal.ParseFacadeFile("document.json")
if err != nil {
	return err
}
fmt.Println(f.UUID(), f.OSCALVersion(), f.Metadata().Title)
start, end, err := f.AssessmentPeriod()
```

**Resolve a reference.** `ResolveImport` resolves an import reference, `ResolveDocumentLink` resolves a document link, and `ResolveLink` returns a copy of the back-matter resource that a link names. The caller gives the location of the reference as an RFC 9535 Normalized Path in the JSON that `Serialize` writes, and a base URI or none. A caller-supplied `Resolver` reads each target, so the package reads no file and no network URI itself.

```go
doc, err := oscal.ParseFile("profile.json")
if err != nil {
	return err
}
resolver := func(ctx context.Context, uri string) ([]byte, string, error) {
	data, err := os.ReadFile("documents/" + path.Base(uri))
	if errors.Is(err, fs.ErrNotExist) {
		err = fmt.Errorf("%w: %w", oscal.ErrNotFound, err) // report not-found, not read-error
	}
	return data, uri, err
}
target, baseURI, err := oscal.ResolveImport(context.Background(), doc,
	"$['profile']['imports'][0]['href']", "", resolver)
```

**Check remote constraints.** `CheckRemoteConstraints` checks the constraints that read
another document. It resolves each document link that the manifest selects, adds the keys
of the target nodes to the index, and returns the failures of the index-has-key entries. The
resolver of the preceding example reads each target. With `strict` false, an unresolved link
leaves its index incomplete, and that index gives no failure. With `strict` true, the
operation returns the error of the first unresolved link. The operation checks the document
against the schema before it calls the resolver. The limit `constraint-work` applies, and the
operation has no failure limit.

```go
doc, err := oscal.ParseFile("ssp.json")
if err != nil {
	return err
}
failures, err := oscal.CheckRemoteConstraints(context.Background(), doc,
	"https://example.org/plans/ssp.json", resolver, false)
if err != nil {
	return err
}
for _, f := range failures {
	fmt.Println(f.Location, f.ConstraintID, f.Message)
}
```

**Resolve a profile.** `ResolveProfile` resolves a profile and its imports to a catalog. It takes the
profile, a base URI or none, a `Resolver`, and the timestamp text for `last-modified`. The resolver of
the preceding example reads each target. The timestamp must include a timezone. The result is a new
`*CatalogDocument`. The operation checks each target against the schema and not against the constraint manifest, so a
target that fails the manifest still resolves. The operation has no limit on the number of imports, so the caller caps
the number of calls of the resolver. An embedded (`base64`) target makes no call, so the caller also gives a context
with a deadline.

```go
catalog, err := oscal.ResolveProfile(context.Background(), doc,
	"https://example.org/p/profile.json", resolver, "2026-01-02T00:00:00Z")
if err != nil {
	return err
}
fmt.Println(catalog.Catalog.Metadata.Title)
```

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

The eleven categories are `ErrParse`, `ErrDocumentTypeMismatch` (a kind of parse error), `ErrNotFound`, `ErrAccess`, `ErrUnknownElementType`, `ErrLimitExceeded`, `ErrRead`, `ErrBuilder`, `ErrReference`, `ErrIntegrity` and `ErrResolution`. `ErrResolution` is the category of a profile that cannot be resolved, such as a circular import or a resolved catalog that does not conform to the schema.

## YAML

YAML is optional in the contract, and this module offers it in a separate package, so that a program that reads only JSON links no YAML library:

```go
import "github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
```

The package `yaml` has `Parse`, `ParseString`, `ParseFile`, `ParseReport`, `ParseReportString`, `ParseReportFile`, the eight typed parsers such as `ParseCatalog`, the eight typed report forms such as `ParseCatalogReport`, and `Serialize`. Each returns the types and the errors of `oscal/v1`, with the same categories. The JSON text of a YAML input goes through the parse path of `oscal/v1`, so a YAML document and the JSON document with the same value give equal results. The schema decides the type of each scalar: the plain scalar `1.0` at a string location is the string `"1.0"`. `Serialize` writes block style with double-quoted strings, so the output reads back to an equal document.

```go
doc, err := yaml.ParseFile("catalog.yaml")
if err != nil {
	return err
}
out, err := yaml.Serialize(doc)
```

The import of `oscal/v1/yaml` also makes `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and `ResolveProfile` read a target that is YAML, and use an `rlink` or a `base64` object with a YAML media type. A program that does not import the package gets a parse error for a YAML target, and the message names the package. A blank import (`import _ "github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"`) is enough.

The YAML parse applies the limits `json-depth`, `yaml-alias-nodes` and `yaml-alias-bytes` ([resource limits](docs/limits.md)). The YAML library does not read some valid YAML 1.2 inputs, and it reads a few inputs that are not well-formed. [docs/yaml.md](docs/yaml.md) lists them. Each valid input that the package rejects gives `ErrParse`.

## OSCAL versions

> [!NOTE]
> The types come from one OSCAL release, held in `oscal.OSCALRelease` (currently `"1.2.3"`). A document from a newer 1.x release can fail on a field that the binding has not seen.

The import path ends in `v1`, the OSCAL major version. Types for a later OSCAL major version get a new path in the same module.

## Versions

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

## Documentation

- [API reference](https://cairn-proofs.github.io/oscal-bindings-go/): the godoc of oscal/v1 on
  the main branch. It is not the reference of a release, and it can differ from the release that
  you use.
- [Resource limits](docs/limits.md): the limits of the binding.
- [YAML](docs/yaml.md): the YAML 1.2 inputs that the YAML library does not read as the contract requires.
- [Regular expressions](docs/regex.md): how the patterns of the OSCAL JSON Schema map to the regular expression engine of Go.
- [DEVELOPING.md](DEVELOPING.md): the tools, the spec pin, the commands, and how to move the pin.
- [AGENTS.md](AGENTS.md): how this binding relates to the spec store, and where each kind of change goes.

## Project information

- [Source](https://github.com/cairn-proofs/oscal-bindings-go) · [Issues](https://github.com/cairn-proofs/oscal-bindings-go/issues)
- Other languages: [oscal-bindings (TypeScript)](https://github.com/cairn-proofs/oscal-bindings-typescript) and [oscal-bindings (Python)](https://github.com/cairn-proofs/oscal-bindings-python) follow the same [language-neutral contract](https://github.com/cairn-proofs/oscal-bindings-specs).

## License

Apache License 2.0. See [LICENSE](LICENSE).
