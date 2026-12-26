# YAML

The package `oscal/v1/yaml` reads an OSCAL document from YAML and writes one to YAML. YAML is optional in the contract,
and this module offers it in a separate package, so that a program that reads only JSON links no YAML library.

```go
import "github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"
```

## The operations

The package `yaml` has `Parse`, `ParseString`, `ParseFile`, `ParseReport`, `ParseReportString`, `ParseReportFile`, the
eight typed parsers such as `ParseCatalog`, the eight typed report forms such as `ParseCatalogReport`, and `Serialize`.
Each returns the types and the errors of `oscal/v1`, with the same categories. The JSON text of a YAML input goes through
the parse path of `oscal/v1`, so a YAML document and the JSON document with the same value give equal results. The
schema decides the type of each scalar: the plain scalar `1.0` at a string location is the string `"1.0"`. `Serialize`
writes block style with double-quoted strings, so the output reads back to an equal document.

```go
doc, err := yaml.ParseFile("catalog.yaml")
if err != nil {
	return err
}
out, err := yaml.Serialize(doc)
```

## YAML targets

The import of `oscal/v1/yaml` also makes `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and
`ResolveProfile` read a target that is YAML, and use an `rlink` or a `base64` object with a YAML media type. A program
that does not import the package gets a parse error for a YAML target, and the message names the package. A blank import
(`import _ "github.com/cairn-proofs/oscal-bindings-go/oscal/v1/yaml"`) is enough.

## Limits

The YAML parse applies the limits `json-depth`, `yaml-alias-nodes` and `yaml-alias-bytes` ([resource limits](limits.md)).

## The YAML library

The package uses the library `go.yaml.in/yaml/v4` v4.0.0, which supports most of YAML 1.2 and not all of it. The
sections below state which YAML 1.2 inputs the package does not read as the contract [YML-002] requires. Each valid
input that the package rejects gives `ErrParse`.

## Valid YAML 1.2 that the package rejects

The package gives an error in the category `ErrParse`, with no entry, for each of these inputs, although each is one
document of valid YAML 1.2. The list comes from the YAML test suite (tag `data-2022-01-17`): the 34 cases that the
library lists as load failures, each run through the YAML parse operation of the package. The contract store issue
[#275] records the gap. This binding does not work around it.

1. A directive. The library rejects `%YAML 1.2` and `%YAML 1.3`, and a reserved directive such as `%FOO bar baz`.
   Test cases `27NA`, `2LFX`, `6LVF`, `BEC7`, `DK95-07`, `MUS6-05`, `MUS6-06` and `RTP8`.
2. An anchor or alias name that the library does not scan. The library rejects a name that holds `:`, a name that
   holds `@`, `*`, `!`, `$`, `"`, `<` or `>`, and a name with a non-ASCII character. Test cases `2SXE`, `8XYN`
   and `W5VH`.

An OSCAL document with none of these forms reads as the contract states.

## Invalid YAML 1.2 that the package reads

The library also reads these five inputs of the same list, although each is not well-formed YAML 1.2: `9C9N` (a
flow sequence with wrong indent), `DK95-01` and `Y79Y-003` (a tab as indentation), `QB6E` (a multiline quoted scalar
with wrong indent) and `S98Z` (a block scalar with more spaces than its first content line). The package does not
report a parse error for them. The parse path of `oscal/v1` still checks the value that such an input reads as.

## Inputs that follow the contract

The other 18 cases give the result that the contract states. Sixteen hold a key that is not a scalar, or two keys with
the same text ([YML-003]), `W4TN` holds two documents ([YML-002]), and `QLJ7` is not valid YAML 1.2 and is rejected.

[YML-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-002-a-yaml-input-is-one-yaml-12-document-in-utf-8
[YML-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-003-a-yaml-document-reads-as-a-json-value
[#275]: https://github.com/cairn-proofs/oscal-bindings-specs/issues/275
