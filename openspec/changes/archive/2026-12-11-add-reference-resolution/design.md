# Design

## Context

See [proposal.md, Why](proposal.md#why) for the reason. These facts of the current code and of the
pinned archive shape the design:

1. `checkDocument` in `oscal/v1/codec.go` runs the parse path on bytes and returns the
   `jsontree` tree of a valid document, or an `*Error` in the category `ErrParse`. The generated
   decoders, such as `decodeOscalDocument` and `decodeBackMatterResource`, read a tree that passed
   it. The encoder (`render` with `encodeOscalDocument`) writes a document as JSON.
2. The root object of a valid document has one member whose key is the document type, and
   optionally the member `$schema`.
3. `internal/query` compiles RFC 9535 queries and selects nodes of a tree with their locations.
   `jsontree.Path.String` gives a Normalized Path. A failure entry gives its location in this form.
4. `internal/constraint` holds the entries of the constraint manifest with compiled queries. The
   four `index-has-key` entries of the index `index-back-matter-resource` select the links of
   [REF-011]. The code does not read the member `remote` of an entry. Only one entry of the pinned
   manifest has `remote`. Its `link` query names the links of a leveraged authorization with the
   `rel` `system-security-plan`, which are the only document links of [REF-015].
5. `internal/schemacheck/uri.go` reads the ABNF of RFC 3986 directly, because Go `net/url`
   accepts values that the grammar rejects. `net/url` also escapes a path again when it writes a
   URL, so it does not meet "no other normalization" of [REF-003].
6. `internal/oscalerr` has a constructor for each category except `ErrReference`, `ErrIntegrity`
   and `ErrResolution`. `*Error` has no `Unwrap` method, so the text of a cause goes into the
   message.
7. The `Adapter` of `internal/conformance` has no method for the resolve operations, and the
   runner reports their cases as not run. The runner cannot import `oscal/v1`.
8. The binding offers no YAML. The runner skips the 3 cases with `"yaml": true` and runs the 5
   cases with `"yaml": false`.
9. The module supports Go 1.26 and Go 1.27. `crypto/sha3` is in the standard library since Go
   1.24.

## Goals / Non-Goals

**Goals:**

1. One parse path. Each target goes through `checkDocument`, so a target meets the schema and the
   constraint manifest, and the limits of the parse apply to it.
2. The steps of the resolution run on `jsontree` trees in an internal package with no reference to
   `oscal/v1`, as `internal/query` and `internal/constraint` do. Only the public layer decodes.
3. No change to the generator or to `models_gen.go`.

**Non-Goals:**

1. A resolver that the binding offers, for example for `file` or `https` URIs ([REF-012]). A
   caller writes a resolver in a few lines with `os.ReadFile` or `net/http`.
2. Profile resolution and the check of remote constraints. Their corpus cases stay in the record
   of expected failures. `ErrResolution` stays unreported.
3. A check of the input document against the schema. The operations take the document as the
   caller gives it. [ROP-007] covers the one value that the steps cannot follow.

## Decisions

### 1. Package layout

The change adds these parts:

1. `oscal/v1/resolve.go`: `Resolver`, `ResolveImport`, `ResolveDocumentLink` and `ResolveLink`.
   Each function checks its arguments, writes the document to a tree, calls `internal/reference`,
   and decodes the result.
2. `internal/reference`: the tables of decision 5, the location check, the fragment search, the
   candidates, the bytes, the hash check, the first-byte check and the type check. It has no I/O
   of its own. It reads a target only through the `Fetch` function that it receives.
3. `internal/uri`: the RFC 3986 grammar and the resolution of a reference (decision 7).
4. `internal/constraint`: the function `KeyTargets` (decision 6).
5. `internal/oscalerr`: `NewReferenceError(msg string) *Error` and
   `NewIntegrityError(msg string) *Error`, which follow `NewBuilderError`.

Alternative: all steps in `oscal/v1`. Rejected: the steps work on trees and need no model type.
A separate package has its own unit tests, with trees from JSON text, and keeps `oscal/v1` small.

### 2. The resolver is a function type with a context

`type Resolver func(ctx context.Context, uri string) (data []byte, retrievalURI string, err
error)` ([ROP-001]). `ResolveImport` and `ResolveDocumentLink` take `ctx` as the first argument,
and give it to each call of the resolver. They do nothing else with it. `ResolveLink` reads no
target, so it takes no context and no resolver.

The public layer makes the `Fetch` of `internal/reference` as
`func(uri string) ([]byte, string, error) { return resolver(ctx, uri) }`. `internal/reference`
maps an error of the resolver: `errors.Is(err, oscalerr.ErrNotFound)` gives
`oscalerr.NewNotFound(uri, err)`, and each other error gives `oscalerr.NewReadError(uri, err)`. A
caller returns `oscal.ErrNotFound` or `oscal.ErrRead`, or wraps one of them with `%w`. The
category constants are error values, so the caller needs no constructor.

Alternative: an interface with a method `Resolve` and an adapter type `ResolverFunc`. Rejected:
two exported names for one concept. A caller with state gives a method value, such as
`cache.Resolve`. Alternative: no context. Rejected: a resolver over a network needs to stop, and
profile resolution will call the resolver many times in one operation. A context added later
changes the signature of a v1 function.

### 3. A location names the reference

The caller names an import reference or a link by a Normalized Path ([ROP-002]), as the corpus
field `reference` does and as a failure entry names its location. `internal/reference` checks a
location in these steps:

1. `query.Compile(location)`. A compile error gives the access error of decision 8.
2. `Select` on the tree of the document. The location names a node only when the result has one
   node, and `Path.String()` of that node is equal to `location`. This rejects a query that is not
   in the normalized form, such as `$.profile` or `$["profile"]`.
3. The node must be one of the nodes that the operation accepts (decisions 5 and 6).

Alternative: a pointer to the Go value of the import, such as `*ProfileImport`. Rejected: five
import types need an `any` argument. A link is found by the queries of the manifest, which need the
location of the link in a tree.

### 4. Each operation reads the tree of the written document

The public layer writes the document with the encoder in the compact form and reads it back with
`jsontree.Parse`. The locations of [ROP-002] are locations in this tree. The queries of the
manifest and of the tables run on it. The steps then do not depend on the Go types. The cost is
one write and one read of the document for each call, which is linear in its size. An error of the
encoder is returned with no change ([ROP-006]). The read of the written bytes does not fail for
output of the encoder. A failure there is a defect, and the function panics.

### 5. The tables of import references and document links

`internal/reference` holds the import references of [REF-004] as a table. Each row has a query,
the allowed root keys, and the search of [REF-005]:

| Query | Allowed root keys | Search |
|---|---|---|
| `$['profile']['imports'][*]['href']` | `catalog`, `profile` | document |
| `$['system-security-plan']['import-profile']['href']` | `catalog`, `profile` | document |
| `$['assessment-plan']['import-ssp']['href']` | `system-security-plan` | document |
| `$['plan-of-action-and-milestones']['import-ssp']['href']` | `system-security-plan` | document |
| `$['assessment-results']['import-ap']['href']` | `assessment-plan` | document |
| `$['component-definition']['import-component-definitions'][*]['href']` | `component-definition` | document, then earlier imports |

The allowed root keys come from the description of each `href` in the vendored metaschema, as
[REF-004] states. The table of document links of [REF-015] has one row: the query
`$['system-security-plan']['system-implementation']['leveraged-authorizations'][*]['links'][?@['rel'] == 'system-security-plan']`
and the root key `system-security-plan`. It comes from the `doc()` call in the constraint of the
index `by-component-uuid` in the vendored metaschema.

A unit test reads `manifest/<release>/constraints.json` of the pinned archive. For each entry with
`remote`, it replaces `$[0]` at the start of each `remote.link` query with the document context
query of the entry. The set of these queries must equal the set of the queries of the table of
document links. A pin move that adds a document link then fails the test.

Alternative: derive the tables from the manifest at run time. Rejected: the manifest holds no
import reference and no target type. Alternative: read the metaschema XML. Rejected: the binding
reads no XML today, and the descriptions are prose.

### 6. The links to a back-matter resource come from the manifest

`internal/constraint` gets
`func KeyTargets(root jsontree.Value, index string) []jsontree.Path`. For each `index-has-key`
entry whose `IndexName` is `index`, it selects the document context nodes with
`Context.SelectKeys` and then the target nodes with `Target.SelectKeysFrom` on a new
`query.Table`. It returns the location of each target node once, in the order of selection. It
applies no limit of the constraint check, because a selection reads each node a fixed number of
times ([QRY-008]). `ResolveLink` accepts a location when it is in
`KeyTargets(tree, "index-back-matter-resource")` ([REF-011]).

### 7. The package `internal/uri`

The grammar of `internal/schemacheck/uri.go` and its tests move to `internal/uri`, with the
exported names `IsURI(s string) bool` and `IsReference(s string) bool`. `formats.go` of
`internal/schemacheck` calls them, and it keeps its own `isDigit`, which its date-time check
uses. The package also has
`Resolve(base, ref string) string`:

1. The precondition is `IsReference(ref)` and either `IsURI(base)`, or `base` is empty and
   `IsURI(ref)`. The function panics for another input, because the caller checks first. With an
   empty `base`, the function only normalizes an absolute `ref`: it removes dot segments and the
   fragment, as items 3 and 4 state.
2. It splits each string into scheme, authority, path, query and fragment, as RFC 3986,
   Appendix B, states. The grammar check came first, so the split is exact.
3. It runs the strict algorithm of RFC 3986, Section 5.2.2, with "merge" of Section 5.2.3 and
   "remove_dot_segments" of Section 5.2.4. A reference with a scheme keeps its scheme, so
   `http:catalog.json` stays `http:catalog.json` ([REF-003]).
4. It joins the parts as Section 5.3 states, with no fragment. It changes no case, decodes no
   percent-encoding, and adds no escape.

The unit tests are the normal and the abnormal examples of RFC 3986, Section 5.4, with the
fragment removed from each expected value, and the scenarios of [REF-003].

### 8. The steps of ResolveImport and ResolveDocumentLink

The first step that fails gives the error. The messages are in decision 9.

1. Check the arguments of [ROP-006]: `doc` and `resolver`.
2. Check the base URI. An empty `baseURI` is no base URI. Another value must meet `uri.IsURI`
   ([REF-002]). This step needs no tree, so it comes before the write of the document.
3. Write and read the document (decision 4).
4. Check the location (decision 3). The node must be a string that a query of the table of the
   operation selects (decision 5). For `ResolveDocumentLink`, the node is a `link` object, and the
   `href` is its member.
5. Check that the `href` meets `uri.IsReference` ([ROP-007]).
6. When the `href` starts with `#`, search the resource (step 7). Otherwise resolve the `href`
   against the base URI with `uri.Resolve`, read the bytes with `Fetch` (step 9), and go to
   step 11. With no base URI, an `href` that does not meet `uri.IsURI` (a relative `href`) is a
   reference error ([REF-003]). An absolute `href` with no base URI goes to `uri.Resolve("", href)`.
7. Search for the first `resource` in `$[<type>]['back-matter']['resources']` of the document
   whose `uuid` equals the text after `#`, byte for byte ([REF-005]). For the last row of the
   table, then search the target of each earlier `import-component-definition`, in document
   order. Each earlier import resolves only when the search reaches it, with these steps from
   step 4 on, the same base URI and the same `Fetch` ([REF-013]). A map from the index of an
   import to its target holds each result, so an import resolves at most once in one call. The
   search stops at the first match. An error of an earlier import is the error of the call. The
   base URI of the found resource is the base URI of the document that holds it.
8. Choose the candidate of the resource ([REF-006], [REF-014]). The binding offers no YAML, so
   the candidates are the `rlink` objects with no `media-type` or a JSON type, in document order,
   and then the `base64` object with no `media-type` or a JSON type. A media type is a JSON type
   when, with the text from the first `;` removed, spaces trimmed and letters in lower case, it
   is `application/json` or ends in `+json`. No candidate is a reference error.
9. Read the bytes of the candidate ([REF-007]):
   1. For an `rlink`, check its `href` with step 5, resolve it with `uri.Resolve` against the base
      URI of the resource, and call `Fetch`. With no base URI, an `href` that does not meet
      `uri.IsURI` is a reference error, and an absolute `href` goes to `uri.Resolve("", href)`. An error of `Fetch` maps as decision 2 states. A retrieval URI that does not meet
      `uri.IsURI` is a read error ([REF-010]). Then check the hashes (step 10).
   2. For a `base64` object, a value that holds `\r` or `\n` is a reference error, because
      `base64.StdEncoding` skips these characters. Then `base64.StdEncoding.Strict()` decodes the
      value. An error of the decoder is a reference error. The base URI of the target is the base
      URI of the resource, or none.
10. For each `hash` of the `rlink` whose `algorithm` is a key of the map of decision 10, compare
    the lowercase hexadecimal digest of the bytes with the value, with case ignored. The first
    hash that differs gives an integrity error ([REF-008], [ROP-008]).
11. Find the first byte that is not a part of a UTF-8 byte order mark (`EF BB BF` at the start), a
    space, a tab, a line feed or a carriage return. When it is not `{`, or when no such byte
    exists, the bytes are a parse error ([REF-009]). Otherwise give the bytes, with no change, to
    the `Parse` function, which is `checkDocument`. Its error is the error of the call, with no
    change.
12. Read the root key of the target: the key of its root member that is not `$schema`. A key that
    is not an allowed root key of the row gives
    `oscalerr.NewDocumentTypeMismatch(<allowed keys joined by " or ">)` ([REF-004], [REF-015]).
13. Return the tree and the base URI of the target: the retrieval URI, or the base URI of
    step 9.2. The public layer decodes the tree with `decodeOscalDocument`.

`ResolveLink` has no resolver and no base URI. It runs step 1 for `doc`, step 3, step 4 with the
locations of `KeyTargets` (decision 6), step 5, and then the search of step 7 in the document
only. A link whose `href` does not start with `#` is not a target of
`KeyTargets`, so it gives the access error of step 4. No match is a not-found error. The public
layer decodes the resource node with `decodeBackMatterResource`, which gives a new value that
shares no memory with `doc` ([ROP-005]).

### 9. The errors

Each error of a step has the dynamic type `*Error`, except the errors of step 1 and of the encoder.
The package has no logger and logs nothing.

| Failure | Category | Message after `oscal: <category>: ` |
|---|---|---|
| `doc` is nil, or a nil wrapper pointer | none | `oscal: <function> needs a document, and received nil` |
| `resolver` is nil | none | `oscal: <function> needs a resolver, and received nil` |
| The encoder cannot write `doc` | none | the error of the encoder, with no change |
| The base URI is not a URI | `ErrReference` | `the base URI "<b>" is not an absolute URI` |
| The location is not a Normalized Path of a node | `ErrAccess` | `the location "<l>" names no node of the document` |
| The node is not an import reference | `ErrAccess` | `the location "<l>" names no import reference` |
| The node is not a document link | `ErrAccess` | `the location "<l>" names no document link` |
| The node is not a link to a back-matter resource | `ErrAccess` | `the location "<l>" names no link to a back-matter resource` |
| An `href` is not a URI reference | `ErrReference` | `the href "<h>" is not a URI reference` |
| A relative `href` with no base URI | `ErrReference` | `the href "<h>" is relative, and the document has no base URI` |
| No resource has the `uuid` | `ErrNotFound` | `"<href>": no back-matter resource has this uuid` |
| A resource with no candidate | `ErrReference` | `the resource "<uuid>" has no rlink or base64 object that this binding reads` |
| A `base64` value that is not valid | `ErrReference` | `the base64 value of the resource "<uuid>" is not valid RFC 4648 base64` |
| The resolver reports not-found | `ErrNotFound` | `"<uri>": <text of err>` |
| Each other error of the resolver | `ErrRead` | `"<uri>": <text of err>` |
| A retrieval URI that is not a URI | `ErrRead` | `"<uri>": the retrieval URI "<r>" is not an absolute URI` |
| A digest that differs | `ErrIntegrity` | `the <algorithm> digest of "<uri>" is <hex>, and the hash states <value>` |
| Bytes that are not JSON | `ErrParse` | `the target "<uri or #uuid>" is not JSON, and this binding reads no YAML` |
| A target that fails the parse path | `ErrParse` | the error of `checkDocument`, with no change |
| A target of another type | `ErrDocumentTypeMismatch` | `expected document type <keys joined by " or ">` |

Each error is fatal for the call. The call returns a nil document, the empty base URI and the
error, or the zero `BackMatterResource` and the error. The caller can try again with another
resolver or another base URI. The godoc of `ErrReference` and `ErrIntegrity` names the operations
that report them, and loses "No operation of this package reports it yet". The godoc of
`ErrResolution` keeps it.

### 10. The validation of each input

| Input | Operations | Required | Rule | On failure |
|---|---|---|---|---|
| `ctx` | `ResolveImport`, `ResolveDocumentLink` | yes | not checked, as Go code does for a context | the resolver decides |
| `doc` | all | yes | not nil, and the encoder can write it | error with no category |
| `resolver` | `ResolveImport`, `ResolveDocumentLink` | yes | not nil | error with no category |
| `baseURI` | `ResolveImport`, `ResolveDocumentLink` | no, `""` is none | the production `URI` of RFC 3986 | `ErrReference` |
| `reference`, `link` | all | yes | decision 3, and the node kind of the operation | `ErrAccess` |
| `data` of the resolver | the two that read | — | any bytes, with no limit of size | steps 10 to 12 |
| `retrievalURI` | the two that read | yes | the production `URI` of RFC 3986 | `ErrRead` |
| `err` of the resolver | the two that read | — | decision 2 | `ErrNotFound` or `ErrRead` |

The map of the hash algorithms has the eight texts of the constants of `HashAlgorithm` as keys,
and `sha256.Sum224`, `sha256.Sum256`, `sha512.Sum384`, `sha512.Sum512`, `sha3.Sum224`,
`sha3.Sum256`, `sha3.Sum384` and `sha3.Sum512` as values. `internal/reference` exports the keys as
`HashAlgorithms() []string`. A test in `oscal/v1` checks that they equal the eight constants.

### 11. Which layer owns each invariant

1. A target is read only through the resolver: `internal/reference`. It receives `Fetch` and
   imports no package for files or networks. The public layer makes `Fetch` from the resolver
   only.
2. An earlier import resolves at most once: the map of step 7, which lives for one call.
3. A target meets the schema and the manifest: the parse path. `internal/reference` gets it only
   as the `Parse` function, so no second check exists.
4. The base URI check comes first: step 2, before the write of the document and the location check. [REF-016.05] needs this
   order.
5. A returned value shares no memory with `doc`: the decoders, which build new values from the
   tree.

### 12. The conformance runner

`internal/conformance` gets these parts:

1. `Case` reads `reference`, `base-uri`, `resolver`, `expected-base-uri` and `expected-requests`.
   `BaseURI` is a `*string`. `Resolver` is a map from a URI to an entry with `input`,
   `retrieval-uri` and `category`. `ExpectedBaseURI` is a `*string`, and `HasExpectedBaseURI`
   tells a `null` from an absent field. `ExpectedRequests` is nil when the field is absent, and
   an empty slice for `[]`.
2. `operationFields` gets `resolve-import` and `resolve-document-link` with `expected`,
   `expected-base-uri`, `expected-category` and `expected-requests`, and `resolve-link` with
   `expected-category` and `expected-element`.
3. A type `Resolve func(uri string) (data []byte, retrievalURI string, err error)`. The runner
   makes one for each case from the table. It appends each URI to a list of requests. An entry
   with `input` gives the bytes of that file and the retrieval URI of the entry, or the key. An
   entry with `category` gives `oscalerr.NewNotFound(uri, nil)` or
   `oscalerr.NewReadError(uri, nil)`. A URI that is not in the table gives not-found. Another
   category name fails the case, because the corpus README permits only these two.
4. Three methods of `Adapter`:
   `ResolveImport(text, reference string, baseURI *string, resolve Resolve) ([]byte, *string, error)`,
   `ResolveDocumentLink` with the same form, and `ResolveLink(text, reference string) ([]byte, error)`.
   The first result is the JSON of the target or of the resource.
5. The checks of the corpus README: the category, or the canonical form of the target and the
   base URI. The list of requests must equal `expected-requests` in each case that has the field,
   also when the case expects a category.

The adapter in `oscal/v1/conformance_test.go` parses the text with `ParseString`, maps a nil
`*string` to `""` and back, wraps `resolve` in a `Resolver` that ignores the context, calls
`context.Background()`, and returns `Serialize` of the target or `json.Marshal` of the resource.
It calls the public API only.

### 13. Traceability

`openspec/traceability.json` gets these entries:

1. `Resolver`: [REF-001].
2. `ResolveImport`: [REF-001] to [REF-010], [REF-013], [REF-014], [ERR-001], [ERR-014] and
   [ERR-015].
3. `ResolveDocumentLink`: [REF-001], [REF-002], [REF-003], [REF-005] to [REF-010], [REF-014] to
   [REF-016], [ERR-001], [ERR-014] and [ERR-015].
4. `ResolveLink`: [REF-005], [REF-011] and [ERR-001].

[REF-001] to [REF-011] and [REF-013] to [REF-016] get the status `implemented`. [REF-012] stays
`not-implemented`, as [YML-001] does for the optional YAML capability that the binding does not
offer.

### 14. Tests

1. Unit tests in `internal/uri`: the moved grammar tests, the examples of RFC 3986, Section 5.4,
   and the scenarios of [REF-003].
2. Unit tests in `internal/reference`, with trees from JSON text and a fake `Fetch` that records
   its requests: the media types of [REF-014], the candidates of [REF-006] for a binding without
   YAML, the `base64` values `QQ`, `QR==` and a value with `\r\n`, each hash algorithm, an
   unsupported algorithm, the first byte, the location check, the search of [REF-013] with the
   count of requests, and the test of decision 5 against the manifest.
3. A unit test in `internal/constraint` for `KeyTargets` on the corpus documents of the
   `resolve-link` cases.
4. Unit tests in `internal/oscalerr` for the two new constructors, in the existing table.
5. Unit tests in `internal/conformance` with `fakeAdapter`: a request list that differs, a base
   URI that differs, `null` and absent `expected-base-uri`, and a table entry with each category.
6. Unit tests in `oscal/v1/resolve_test.go` for each scenario of [ROP-001] to [ROP-008], and the
   test of decision 10 for `HashAlgorithms`.
7. `ExampleResolveImport` in `oscal/v1/example_test.go` resolves the import of a profile with a
   resolver over a map.
8. The conformance run covers the 60 cases.

## Risks / Trade-offs

1. [Each call writes and reads the whole document] → The cost is linear and is smaller than the
   parse of the target. Profile resolution can call `internal/reference` with trees and skip the
   write.
2. [The tables of decision 5 go out of date on a pin move] → The test of decision 5 fails for a
   new document link. Each row of the import table has a corpus case, so a changed row fails the
   conformance run.
3. [A resolver gives very large bytes] → The binding sets no limit on the bytes of an input, as
   `docs/limits.md` states. The resolver decides what it reads.
4. [A caller writes a location by hand] → The location of a failure entry and of a query has the
   same form. The godoc of each operation gives an example location.

[ERR-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-001-error-situations-map-to-a-fixed-taxonomy
[ERR-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-014-a-reference-error-has-no-parent-category
[ERR-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/error-model/spec.md#requirement-err-015-an-integrity-error-has-no-parent-category
[QRY-008]: ../../specs/query-engine/spec.md#requirement-qry-008-the-work-of-a-query-is-linear-in-the-nodes-that-it-reaches
[REF-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-001-a-resolver-from-the-caller-reads-each-target
[REF-002]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-002-the-caller-gives-the-base-uri-of-a-document
[REF-003]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-003-an-href-resolves-against-the-base-uri
[REF-004]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-004-each-import-reference-allows-document-types
[REF-005]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-005-a-fragment-reference-names-a-back-matter-resource
[REF-006]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-006-the-binding-reads-the-first-candidate-of-a-resource
[REF-007]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-007-the-bytes-of-a-candidate-are-its-content
[REF-008]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-008-the-binding-checks-each-hash-of-an-rlink
[REF-009]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-009-the-first-byte-selects-json-or-yaml
[REF-010]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-010-resolve-an-import-reference
[REF-011]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-011-resolve-a-link-to-a-back-matter-resource
[REF-012]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-012-a-resolver-that-a-binding-offers-reports-a-refused-uri-as-a-read-error
[REF-013]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-013-an-earlier-component-definition-import-resolves-when-the-search-reaches-it
[REF-014]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-014-a-media-type-names-json-or-yaml
[REF-015]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-015-a-document-link-allows-the-document-type-that-its-doc-call-names
[REF-016]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#requirement-ref-016-resolve-a-document-link
[REF-016.05]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/reference-resolution/spec.md#scenario-ref-01605-a-relative-base-uri-and-a-link-that-is-not-a-document-link
[YML-001]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/yaml-documents/spec.md#requirement-yml-001-yaml-support-is-optional-and-a-binding-that-offers-it-conforms-in-full
[ROP-001]: specs/reference-operations/spec.md#requirement-rop-001-a-resolver-function-reads-each-target
[ROP-002]: specs/reference-operations/spec.md#requirement-rop-002-a-location-is-a-normalized-path-in-the-written-document
[ROP-005]: specs/reference-operations/spec.md#requirement-rop-005-resolvelink-returns-a-copy-of-the-resource
[ROP-006]: specs/reference-operations/spec.md#requirement-rop-006-a-missing-argument-is-an-error-with-no-category
[ROP-007]: specs/reference-operations/spec.md#requirement-rop-007-an-href-that-is-not-a-uri-reference-is-a-reference-error
[ROP-008]: specs/reference-operations/spec.md#requirement-rop-008-the-binding-checks-the-eight-algorithms-of-hashalgorithm
