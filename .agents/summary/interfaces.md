# Interfaces

## Public API of oscal/v1

The public API today is the model types, the OSCAL release, the error model, the document operations, the element
operations, the builders, the reference resolution operations, remote constraint checking and profile resolution.
Each generated struct type has `MarshalJSON`, and each of the eight document wrappers has `UnmarshalJSON`.

| Identifier | Kind | Contract requirements (from `openspec/traceability.json`) |
|---|---|---|
| `OSCALRelease` | const string | VER-002 |
| `SpecArtifactVersion` | const string | VER-009 |
| `Error` | type alias of `*oscalerr.Error` | ERR-001, ERR-003, ERR-009, ERR-010, PRS-006, PRS-011, PRS-012 |
| `Failure` | type alias | ERR-003, PRS-006, PRS-015 |
| `VersionProperty` | type alias of `oscalerr.VersionProperty`, the type of `Error.Version` | ERR-010, PRS-027 |
| `Category` | type alias | ERR-001, ERR-009 |
| `ErrParse`, `ErrDocumentTypeMismatch`, `ErrNotFound`, `ErrAccess`, `ErrUnknownElementType`, `ErrLimitExceeded`, `ErrRead`, `ErrBuilder` | `Category` constants | ERR-001 plus one ERR requirement each |
| `ErrReference` | `Category` constant | ERR-001, ERR-014 |
| `ErrIntegrity` | `Category` constant | ERR-001, ERR-015 |
| `ErrResolution` | `Category` constant | ERR-001, ERR-016 |
| `Parse`, `ParseString` | functions `(...) (OscalDocument, error)` | PRS-001, PRS-020, PRS-021, PRS-022, PRS-023, ERR-004 |
| `ParseFile` | function `(path string) (OscalDocument, error)` | PRS-002, ERR-006, ERR-012 |
| `ParseReport`, `ParseReportString`, `ParseReportFile` | functions `(data []byte)`, `(text string)`, `(path string)` returning `(OscalDocument, []Failure, error)` | PRS-031 |
| `ParseAssessmentPlan`, `ParseAssessmentResults`, `ParseCatalog`, `ParseComponentDefinition`, `ParseMappingCollection`, `ParsePlanOfActionAndMilestones`, `ParseProfile`, `ParseSystemSecurityPlan` | functions `(data []byte) (*<T>Document, error)` | PRS-003, ERR-005 |
| `ParseAssessmentPlanReport`, `ParseAssessmentResultsReport`, `ParseCatalogReport`, `ParseComponentDefinitionReport`, `ParseMappingCollectionReport`, `ParsePlanOfActionAndMilestonesReport`, `ParseProfileReport`, `ParseSystemSecurityPlanReport` | functions `(data []byte) (*<T>Document, []Failure, error)` | PRS-031 |
| `Valid` | function `(data []byte) bool` | ERR-002 |
| `ElementTypes` | function `() []string` | ELV-002 |
| `ValidateElement` | function `(elementType string, data []byte) (ElementResult, error)` | ELV-001, ELV-003 to ELV-006, CNS-007, CNS-018, CNS-023, CNS-024, ERR-008, ERR-011, PRS-009 |
| `ElementResult` | struct `Valid`, `Failures`, `Incomplete`, `Limit` | ELV-001 |
| `NewHash` | function `(value string, opts ...HashOption) (Hash, error)` | BMB-001, BMB-005, ERR-013 |
| `HashOption`, `WithAlgorithm` | option type and constructor | BMB-001 |
| `NewRlink` | function `(href string, opts ...RlinkOption) (BackMatterResourceRlink, error)` | BMB-002, BMB-005, ERR-013, PRS-017 |
| `RlinkOption`, `WithMediaType`, `WithHashes` | option type and constructors | BMB-002 |
| `NewResource` | function `(opts ...ResourceOption) (BackMatterResource, error)` | BMB-003, BMB-004, BMB-005, ERR-013 |
| `ResourceOption`, `WithTitle`, `WithDescription`, `WithRlinks`, `WithIdentifier`, `WithDocumentIDs` | option type and constructors | BMB-003 |
| `WithKey` | option constructor | BMB-004 |
| `Serialize` | function `(doc OscalDocument, opts ...SerializeOption) ([]byte, error)` | SER-003, SER-004 |
| `SerializeOption`, `Compact` | option type and constructor | SER-003 |
| `Facade` | struct with the methods `Wrapper`, `Body`, `Metadata`, `OSCALVersion`, `UUID` and `AssessmentPeriod` | FAC-001, FAC-002, FAC-004 to FAC-007, ERR-007, PRS-008 |
| `DocumentBody` | sealed interface, implemented by the eight body types | FAC-002 |
| `NewFacade` | function `(doc OscalDocument) (*Facade, error)` | FAC-001 |
| `ParseFacade`, `ParseFacadeString`, `ParseFacadeFile` | functions `(...) (*Facade, error)` | FAC-003 |
| `Resolver` | function type `(ctx context.Context, uri string) ([]byte, string, error)` | REF-001 |
| `ResolveImport` | function `(ctx, doc, reference, baseURI, resolver) (OscalDocument, string, error)` | REF-001 to REF-010, REF-013, REF-014, ERR-001, ERR-014, ERR-015 |
| `ResolveDocumentLink` | function `(ctx, doc, link, baseURI, resolver) (OscalDocument, string, error)` | REF-001, REF-002, REF-003, REF-005 to REF-010, REF-014 to REF-016, ERR-001, ERR-014, ERR-015 |
| `CheckRemoteConstraints` | function `(ctx, doc, baseURI, resolver, strict) ([]Failure, error)` | CNS-012, CNS-014, CNS-015, CNS-026 to CNS-030, REF-001, REF-002, REF-003, REF-005 to REF-010, REF-014 to REF-016, ERR-001, ERR-014, ERR-015 |
| `ResolveLink` | function `(doc, link) (BackMatterResource, error)` | REF-005, REF-011, ERR-001 |
| `ResolveProfile` | function `(ctx, doc, baseURI, resolver, timestamp) (*CatalogDocument, error)` | PRR-001 to PRR-050, ERR-001, ERR-016 |
| Generated types and enum constants | from `models_gen.go` | not in the record ([SRF-001] scenario SRF-001.03) |

Rules for callers:

1. Test a category with `errors.Is(err, oscal.ErrParse)`. Never compare with `==`.
2. Read `Limit`, `Entries`, `Incomplete` and `Version` with `errors.As(err, &e)` where `e` is `*oscal.Error`.
3. `json.Unmarshal` into a document wrapper runs the parse path, and `json.Marshal` of a generated struct type writes
   OSCAL JSON. The parse path checks the constraint manifest of a document that passed the schema check, so `Parse` and
   the typed parsers report each failed constraint as an entry, and `Valid` returns false. The types that are not document wrappers have no `UnmarshalJSON`, so do not read
   an element with `json.Unmarshal`.
4. `Parse`, `ParseString` and `ParseFile` return an `OscalDocument`. Use a type switch to read the document type. A
   failure gives a nil document. A typed parser gives `ErrDocumentTypeMismatch` for a valid document of another type.
5. `Valid` returns true exactly when `Parse` reports no error for the same bytes. It never reports an error.
6. `Serialize` writes the pretty form. `Serialize(doc, oscal.Compact())` writes the compact form.
7. The public parse operations report input that is not valid JSON, and nesting over 10000 levels, as a parse error.
   `json.Unmarshal` returns its own error for them.
8. `ValidateElement` gives a result for an element that is not valid, with locations that start with `$[0]`. It gives an
   error for an unknown type (`ErrUnknownElementType`), for bytes that are not JSON (`ErrParse`), and for the limits
   `json-depth` and `constraint-work` (`ErrLimitExceeded`). The limit `constraint-failures` gives a result with
   `Incomplete` true.
9. `NewHash`, `NewRlink` and `NewResource` return their zero value for invalid input, and an error in the category
   `ErrBuilder` with no entry. The limit `constraint-work` gives `ErrLimitExceeded` instead. `WithKey` derives a UUID
   version 5. With no identifier and no key, `NewResource` generates a UUID version 4.
10. `ResolveImport` and `ResolveDocumentLink` read a target only through the caller's `Resolver`. A location is an
    RFC 9535 Normalized Path in the JSON that `Serialize` writes. An empty base URI is no base URI. A target goes
    through the parse path, and its limits apply. `ResolveLink` reads no target and returns a copy of the resource.
11. `ResolveProfile` writes the profile, resolves each import through the caller's `Resolver`, and applies the
    selection, merge, modify, metadata, back-matter and pruning rules. It returns a new `*CatalogDocument`. The
    resolved catalog gets a schema check. A target gets the JSON read and the schema check, with no constraint
    manifest, so a target that fails the manifest still resolves. The operation reads a target once for each import
    that names it, and has no limit on the number of imports. The caller caps the calls of the resolver.
12. `CheckRemoteConstraints` checks the document against the schema, resolves each selected
    document link through the caller's `Resolver`, and returns the failures of the remote index
    entries. With `strict` false, an unresolved link leaves its index incomplete. With `strict`
    true, the first unresolved link gives its error. A target goes through the parse path. The
    operation has no failure limit.

Each new exported identifier of `oscal/v1` needs an entry in `openspec/traceability.json`. `TestTraceabilityRecord`
fails otherwise. The test also fails for an entry that cites a requirement whose status is not `implemented`. The JSON
methods are methods, so they need no entry.

## Public API of oscal/v1/yaml

`Parse`, `ParseString`, `ParseFile`, `ParseReport`, `ParseReportString`, `ParseReportFile`, the eight typed parsers
(`ParseCatalog` and seven more), the eight typed report forms such as `ParseCatalogReport` and `Serialize`. They use
the types and errors of `oscal/v1`. The package has no option, no `Valid` and no facade. Importing the package also
sets the hook that makes `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and `ResolveProfile` read
YAML targets [ROP-012].

Each exported identifier needs an entry in `openspec/traceability.json` with the prefix `yaml.`, for example
`yaml.Parse`, because the record holds each name once. `exportedOperations` in `oscal/v1/traceability_test.go` reads
the directory `oscal/v1/yaml`.

## Error text

`(*Error).Error()` gives `oscal: <category>[: <message>][: entries: <n>, first at <path>: <message>[ (list
incomplete)]]`.

## Internal interfaces

```mermaid
classDiagram
    class Adapter {
        <<interface>>
        RoundTrip(in Input, documentType) serialized, valid, err
        Parse(in Input) valid, err
        ParseTyped(text, documentType) err
        ParseFile(path) err
        YAMLRoundTrip(in Input) serializedJSON, serializedYAML, err
        YAMLParse(in Input) err
        YAMLParseFile(path) err
        YAMLParseTyped(text, documentType) err
        AssessmentPeriod(text) start, end, err
        ValidateElement(text, elementType) valid, failures, limit, err
        ElementTypes() types, err
        BuildResource(args) json, err
        BuildHash(args) json, err
        BuildRlink(args) json, err
        Facade(in Input) FacadeResult, err
        ResolveImport(text, reference, baseURI, resolve) target, base, err
        ResolveDocumentLink(text, reference, baseURI, resolve) target, base, err
        ResolveProfile(text, baseURI, resolve, timestamp) catalog, err
        ResolveLink(text, reference) resource, err
        CheckRemoteConstraints(text, baseURI, resolve, strict) failures, err
    }
    class adapter {
        oscal/v1 conformance_test.go
    }
    class publicAPI {
        oscal/v1 Parse, ParseFile, Valid, Serialize
    }
    Adapter <|.. adapter
    adapter ..> publicAPI : calls the public API only
```

1. `conformance.Adapter` is the seam between the runner and the binding. A method returns
   `conformance.ErrNotImplemented` for an operation that has no implementation. Such cases are `NotRun` and must be
   in the record.
2. `jsontree.Parse(data []byte) (Value, error)` and `jsontree.Walk`.
3. `schemacheck.Check(root jsontree.Value) error`: nil, or a parse error with entries. It returns a parse error
   without entries when the input names no document type, and one entry at `$` when it names two.
4. `gen.Generate(in Inputs, release string) ([]byte, error)` and `gen.ReadInputs(fsys fs.FS, release string)`.
5. `specartifact.Pinned()`, `Source.Ensure()`, `Source.Open() (fs.FS, error)`.

## Integration points

1. GitHub release download of the spec artifact (`specpin.ArchiveURL`), over HTTPS, at most once per cache.
2. The Go user cache directory. CI caches `~/.cache/oscal-bindings-go` keyed on the hash of `specpin.go`.
3. The binding checker of the pinned archive (`templates/binding/bin/check-binding.mjs`), run by `.githooks/pre-commit`. See
   [AGENTS.md](../../AGENTS.md#checks-before-each-commit).
