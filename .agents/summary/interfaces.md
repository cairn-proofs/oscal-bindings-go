# Interfaces

## Public API of oscal/v1

The public API today is the model types, the OSCAL release and the error model. Each generated struct type has
`MarshalJSON`, and each of the eight document wrappers has `UnmarshalJSON`. The parse, serialize, facade,
element-validation and builder operations of the contract do not exist yet.

| Identifier | Kind | Contract requirements (from `openspec/traceability.json`) |
|---|---|---|
| `OSCALRelease` | const string | VER-002 |
| `Error` | type alias of `*oscalerr.Error` | ERR-001, ERR-003, ERR-009, ERR-010, PRS-006, PRS-011, PRS-012 |
| `Failure` | type alias | ERR-003, PRS-006, PRS-015 |
| `Category` | type alias | ERR-001, ERR-009 |
| `ErrParse`, `ErrDocumentTypeMismatch`, `ErrNotFound`, `ErrAccess`, `ErrUnknownElementType`, `ErrLimitExceeded`, `ErrRead`, `ErrBuilder` | `Category` constants | ERR-001 plus one ERR requirement each |
| `ErrReference` | `Category` constant | ERR-001, ERR-014 |
| `ErrIntegrity` | `Category` constant | ERR-001, ERR-015 |
| `ErrResolution` | `Category` constant | ERR-001, ERR-016 |
| Generated types and enum constants | from `models_gen.go` | not in the record ([SRF-001] scenario SRF-001.03) |

Rules for callers:

1. Test a category with `errors.Is(err, oscal.ErrParse)`. Never compare with `==`.
2. Read `Limit`, `Entries` and `Incomplete` with `errors.As(err, &e)` where `e` is `*oscal.Error`.
3. `json.Unmarshal` into a document wrapper runs the parse path, and `json.Marshal` of a generated struct type writes
   OSCAL JSON. The parse path does not evaluate the constraint manifest yet. The types that are not document wrappers
   have no `UnmarshalJSON`, so do not read an element with `json.Unmarshal`.

Each new exported identifier of `oscal/v1` needs an entry in `openspec/traceability.json`. `TestTraceabilityRecord`
fails otherwise. The JSON methods are methods, so they need no entry.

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
        AssessmentPeriod(text) start, end, err
        ValidateElement(text, elementType) valid, failures, limit, err
        ElementTypes() types, err
        BuildResource(args) json, err
        BuildHash(args) json, err
        BuildRlink(args) json, err
        Facade(in Input) FacadeResult, err
    }
    class adapter {
        oscal/v1 conformance_test.go
    }
    class Value {
        <<interface jsontree>>
        isValue()
    }
    Adapter <|.. adapter
    adapter ..> Value : Parse uses jsontree.Parse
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
