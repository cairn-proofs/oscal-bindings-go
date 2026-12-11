# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. These facts of the current code and of the
pinned archive shape the design:

1. `models_gen.go` has the types `Hash`, `HashAlgorithm` with eight constants,
   `BackMatterResourceRlink`, `BackMatterResource` and `DocumentId`. An optional string field is a
   `*string`. A list field is a slice, and the encoder writes a list only when its length is above
   0. Thus an empty slice and a nil slice give the same JSON.
2. The encoder (`render` in `oscal/v1/codec.go`) gives an error with no category for a string that
   is not valid UTF-8. The generated decoders, such as `decodeHash`, read a value from a
   `jsontree` tree that passed the schema check.
3. `ValidateElement` in `oscal/v1/element.go` reads the JSON of an element, runs the schema check
   and then the constraint check of the type. The element types of the builders are `hash`,
   `back-matter-resource-rlink` and `back-matter-resource`.
4. `oscalerr.NewBuilderError(msg)` and the alias `ErrBuilder` exist. A builder error has no entry.
   The godoc of `Error` states that only a parse error has entries.
5. `Serialize` takes functional options of the type `SerializeOption`, and it ignores a nil option.
6. The adapter of the conformance runner has the methods `BuildHash`, `BuildRlink` and
   `BuildResource`. Each takes the `arguments` of a case as JSON, and returns the JSON of the
   result. Each returns `ErrNotImplemented` today. The runner already checks the results. The
   runner gives each item of a list argument to the builder as the element of the binding with the
   same JSON. It does not validate the item (corpus README).
7. The UUID datatype of the schema accepts a UUID version 4 or 5 only. Go 1.27 adds the standard package `uuid`, with `NewV4` and no version 5 function. The module
   also supports Go 1.26, which has no UUID package. Since Go 1.24, `crypto/rand.Read` never returns an error.
8. The module has two dependencies: `santhosh-tekuri/jsonschema` and `golang.org/x/text`.

## Goals / Non-Goals

**Goals:**

1. One check of validity for the builders, `ValidateElement` and nothing else. The builders do no
   check that the schema or the manifest already does.
2. No change to the generator or to `models_gen.go`.

**Non-Goals:**

1. Builders for the other fields of a resource: `props`, `citation`, `base64` and `remarks`. The
   contract defines no input for them. A caller sets them on the result and checks the whole
   element with `ValidateElement`.
2. A check that two resources in one back-matter have different keys. The parse path already
   rejects two resources with the same `uuid` in one document.
3. Failure entries on a builder error.

## Decisions

### 1. The optional inputs are functional options

Each builder has its own option type: `HashOption`, `RlinkOption` and `ResourceOption`. Each is a
`func` type over an unexported input struct, as `SerializeOption` is. The options are:

1. `WithAlgorithm(HashAlgorithm) HashOption`.
2. `WithMediaType(string) RlinkOption` and `WithHashes(...Hash) RlinkOption`.
3. `WithTitle(string)`, `WithDescription(string)`, `WithRlinks(...BackMatterResourceRlink)`,
   `WithIdentifier(string)`, `WithKey(string)` and `WithDocumentIDs(...DocumentId)`, each a
   `ResourceOption`.

The input struct records whether the caller gave each option: a `*string` for a string option, and
a slice with a `bool` for a list option. Thus `WithKey("")` is a given empty key, and `WithRlinks()`
is a given empty list. A builder skips a nil option. A later option replaces an earlier option of
the same kind ([BOP-005]). The option names have no prefix of the builder. No package-level name of
`oscal/v1` starts with `With`. The compiler rejects an option of one builder in a call of another
builder.

A string converts to `HashAlgorithm` with no cast when it is a constant, for example
`WithAlgorithm("SHA-512")`. A caller with a string variable `s` writes
`WithAlgorithm(oscal.HashAlgorithm(s))`. The godoc of `WithAlgorithm` shows both forms ([BMB-001]).

Alternative: one input struct for each builder, with pointer fields. Rejected: the caller must make
a pointer for each string, and a nil slice and an empty slice then mean two different things.

Alternative: positional arguments, where `""` means "not given". Rejected: `WithKey("")` must be an
error ([BMB-004]), so `""` cannot also mean "no key".

### 2. The builders are New functions that return values

`NewHash(value string, opts ...HashOption) (Hash, error)`,
`NewRlink(href string, opts ...RlinkOption) (BackMatterResourceRlink, error)` and
`NewResource(opts ...ResourceOption) (BackMatterResource, error)`. The required inputs of
[BMB-001] and [BMB-002] are positional. `NewResource` has no required input ([BMB-003]). The
results are values, so that a result goes into `WithHashes` or `WithRlinks` with no copy and no
dereference. The prefix `New` follows `NewFacade` and the Go convention for a constructor. On an
error, the result is the zero value.

### 3. Each builder writes, checks and reads back its result

Each builder runs these steps. The first step that fails gives the error:

1. Apply the options.
2. Check the inputs that the JSON of the element cannot show, in this order:
   1. A list option with no item. The encoder omits an empty list, so the schema cannot see it.
   2. `NewResource` only: a key with an identifier, then an empty key, then a key that is not
      valid UTF-8 ([BMB-004]). The key is not a field of the element.
3. Make the struct. For `NewHash` with no algorithm, the algorithm is `HashAlgorithmSha256`. For
   `NewResource`, `Uuid` comes from decision 4.
4. Write the struct with the generated encoder in the compact form.
5. Run the shared check of decision 5 on the bytes, with the element type of the builder.
6. Read the result from the tree of that check with the generated decoder, for example
   `decodeHash(tree)`, and return it.

Step 6 gives a deep copy. The result then shares no slice with the arguments, and it holds the
exact value that the check accepted ([BOP-005]).

Alternative: return the struct of step 3 and copy each slice by hand. Rejected: the nested slices,
such as the hashes of each rlink, need a copy too. The decoder already makes the copy.

### 4. The package `internal/uuid` makes the identifiers

The new package `internal/uuid` has these identifiers:

1. `type UUID [16]byte`, with the method `String()`. It gives the lowercase form
   `xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`.
2. `V5(namespace UUID, name []byte) UUID`. It takes the first 16 bytes of the SHA-1 of the
   namespace bytes and then the name bytes. It then sets the version bits of byte 6 to `0101` and
   the variant bits of byte 8 to `10` (RFC 9562, Section 5.5).
3. `V4() UUID`. It reads 16 bytes with `crypto/rand.Read`, and then sets the version bits to
   `0100` and the variant bits to `10` (RFC 9562, Section 5.4).

`oscal/v1/backmatter.go` holds the namespace of [BMB-004] as the unexported variable
`resourceKeyNamespace`, a `uuid.UUID` literal of 16 bytes. The builder gives `[]byte(key)` as the
name. A Go string is bytes, so a key that is valid UTF-8 is its own UTF-8 bytes. The builder does
not normalize the key ([BOP-004]). The result of `String()` goes into `Uuid`.

Alternative: the standard package `uuid` of Go 1.27. Rejected: it has no version 5 function, and
Go 1.26 lacks it. The package comment of `internal/uuid` says that it is not the standard `uuid`.
Alternative: the module `github.com/google/uuid`. Rejected: a new dependency for about 30 lines
of code. Alternative: unexported functions in `oscal/v1`. Rejected: profile resolution also needs
a UUID version 5 ([Resolved catalog identifiers]), and a separate package has its own unit tests.

### 5. `ValidateElement` and the builders share one check

`oscal/v1/element.go` gets the unexported function
`validateElement(elementType string, data []byte) (jsontree.Value, ElementResult, error)`. It holds
the body of `ValidateElement` today, and it also returns the tree. `ValidateElement` calls it and
drops the tree, so its behavior does not change. A builder maps the outcome of the check:

1. An error in the category `ErrLimitExceeded`: the builder returns that error with no change
   ([BOP-007]).
2. Any other error: the builder panics with a message that names the element type and the error.
   Only a defect gives it: the element type is a constant, and the encoder writes valid JSON. This
   follows the readers of `codec.go`, which panic for a defect and not for a bad input.
3. A result that is not valid: the builder returns a builder error with the message of decision 6.
   A result that the limit `constraint-failures` stopped is not valid, so it gives a builder error
   too. The error carries no limit property, because the limit stopped the list and not the
   verdict.

### 6. The message of a builder error

Each builder error comes from `oscalerr.NewBuilderError`. `Error()` then starts with
`oscal: builder error: `. The message part is one of these:

| Failure | Message |
|---|---|
| A list option with no item | `the list <name> has no item`, where `<name>` is `hashes`, `rlinks` or `document-ids` |
| A key with an identifier | `a resource takes a key or an identifier, not both` |
| An empty key | `the key is empty` |
| A key that is not valid UTF-8 | `the key is not valid UTF-8` |
| An encoder error | `the <type> cannot be written: <text of the encoder error>` |
| A result that is not valid | `the <type> is not valid: <n> failures, first at <location>: <message>` |

`<type>` is the element type. For a result that the limit stopped, `<n> failures` reads
`1000 failures or more`. The location starts with `$[0]`, as for `ValidateElement`. The builder
logs nothing. The package has no logger.

### 7. The validation of each input

| Input | Builder | Required | Rule | Check |
|---|---|---|---|---|
| `value` | `NewHash` | yes | the schema and the hash-length entries of the manifest | step 5 |
| `WithAlgorithm` | `NewHash` | no, default `SHA-256` | the schema of `hash` | step 5 |
| `href` | `NewRlink` | yes | the `URIReferenceDatatype` rules ([PRS-017]) | step 5 |
| `WithMediaType` | `NewRlink` | no | the schema | step 5 |
| `WithHashes` | `NewRlink` | no | 1 item or more, each a valid hash | step 2, step 5 |
| `WithTitle`, `WithDescription` | `NewResource` | no | the schema | step 5 |
| `WithRlinks` | `NewResource` | no | 1 item or more, and the manifest, such as `oscal-unique-resource-rlink-href` | step 2, step 5 |
| `WithIdentifier` | `NewResource` | no | the UUID datatype, and no key | step 2, step 5 |
| `WithKey` | `NewResource` | no | not empty, valid UTF-8, and no identifier | step 2 |
| `WithDocumentIDs` | `NewResource` | no | 1 item or more, each a valid document id | step 2, step 5 |

Each string input must be valid UTF-8. The encoder checks this in step 4 for each string that it
writes. The schema owns each rule of the element, so a builder adds no rule for a field. The
builder owns only the rules of step 2, because the element cannot show them. `WithIdentifier`
keeps the case of the identifier. The schema accepts uppercase hexadecimal digits.

### 8. The adapter decodes the arguments into local structs

`BuildHash`, `BuildRlink` and `BuildResource` in `oscal/v1/conformance_test.go` decode the
`arguments` with `encoding/json` into local structs. Each optional member is a pointer, so the
adapter gives an option only for a member that the case has. The local struct of a list item has
the fields of its JSON object, for example `{algorithm, value}` for a hash. The adapter maps each
item to the oscal type field by field. It then calls the builder and returns `json.Marshal` of the
result. It does not read an oscal element with `json.Unmarshal`, because no element has
`UnmarshalJSON`. The adapter calls the public API only.

### 9. Traceability

`openspec/traceability.json` gets one entry for each new exported identifier:

1. `NewHash`: [BMB-001], [BMB-005], [ERR-013].
2. `HashOption` and `WithAlgorithm`: [BMB-001].
3. `NewRlink`: [BMB-002], [BMB-005], [ERR-013], [PRS-017].
4. `RlinkOption`, `WithMediaType` and `WithHashes`: [BMB-002].
5. `NewResource`: [BMB-003], [BMB-004], [BMB-005], [ERR-013].
6. `ResourceOption`, `WithTitle`, `WithDescription`, `WithRlinks`, `WithIdentifier` and
   `WithDocumentIDs`: [BMB-003].
7. `WithKey`: [BMB-004].

[BMB-001] to [BMB-005] get the status `implemented`.

### 10. Tests

1. Unit tests in `internal/uuid`:
   1. The version 5 example of RFC 9562, Appendix A.4. The DNS namespace and `www.example.com`
      give `2ed6657d-e927-568b-95e1-2665a8aea6a2`.
   2. The two values of [BMB-004.01] and [BMB-004.03], with the namespace of [BMB-004].
   3. The version bits and the variant bits of 1,000 values of `V4`.
2. Unit tests in `oscal/v1/backmatter_test.go` (package `oscal`): one test for each scenario of
   [BOP-001] to [BOP-007]. The scenario BOP-007.01 replaces `constraintEvaluator`, as
   `constraint_test.go` does. A test checks that each element type of the builders is in
   `ElementTypes`, so the panic of decision 5 cannot come from a wrong name.
3. `ExampleNewResource` in `oscal/v1/example_test.go` builds a resource with a key, a title and an
   rlink with a hash.
4. The conformance run covers the 17 cases of the contract scenarios.

## Risks / Trade-offs

1. [A caller passes an option of one builder to another builder] → The compiler rejects it,
   because the option types differ.
2. [A caller uses the same key for two resources in one back-matter] → The two resources get the
   same `uuid`. The parse path rejects the document. The godoc of `WithKey` links
   [Back-matter resource keys], which states the rule.
3. [Each call runs the schema check and the constraint check] → A builder costs about as much as
   `ValidateElement` on the same element. A back-matter has tens of resources, not millions.
4. [The builder error has no entries] → The message names the first failure and the count. A
   caller that needs each failure calls `ValidateElement` on `json.Marshal` of the value that it
   built.

[Back-matter resource keys]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/docs/back-matter-keys.md
[Resolved catalog identifiers]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/docs/resolved-catalog-uuid.md
[BMB-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-001-build-a-back-matter-hash-value
[BMB-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-002-build-a-back-matter-rlink-value
[BMB-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-003-build-a-back-matter-resource-value
[BMB-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-004-a-key-gives-the-resource-identifier
[BMB-004.01]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#scenario-bmb-00401-a-key-gives-the-derived-identifier
[BMB-004.03]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#scenario-bmb-00403-the-name-is-the-utf-8-bytes-of-the-key
[BMB-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/backmatter-builders/spec.md#requirement-bmb-005-a-builder-input-is-invalid-when-its-element-fails-the-constraint-manifest
[ERR-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-013-invalid-input-to-a-back-matter-builder-is-a-builder-error
[PRS-017]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-017-a-uri-value-matches-the-grammar-of-rfc-3986
[BOP-001]: specs/builder-operations/spec.md#requirement-bop-001-newhash-builds-a-hash
[BOP-004]: specs/builder-operations/spec.md#requirement-bop-004-a-key-gives-a-uuid-version-5
[BOP-005]: specs/builder-operations/spec.md#requirement-bop-005-the-options-and-the-result
[BOP-007]: specs/builder-operations/spec.md#requirement-bop-007-the-limits-of-the-binding-apply-to-the-builders
