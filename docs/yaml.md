# YAML

The package `oscal/v1/yaml` reads an OSCAL document from YAML and writes one to YAML. This file states which
YAML 1.2 inputs the package does not read as the contract [YML-002] requires. The package uses the library
`go.yaml.in/yaml/v4` v4.0.0, which supports most of YAML 1.2 and not all of it.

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

[YML-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-002-a-yaml-input-is-one-yaml-12-document-in-utf-8
[YML-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.13.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-003-a-yaml-document-reads-as-a-json-value
[#275]: https://github.com/cairn-proofs/oscal-bindings-specs/issues/275
