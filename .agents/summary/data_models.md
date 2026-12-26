# Data models

## Generated OSCAL model (oscal/v1/models_gen.go and oscal/v1/accessors_gen.go)

The generator maps each naming-manifest entry to one exported Go type ([MGN-001]). The mapping depends on the kind of
the entry.

| Manifest kind | Go form | Example |
|---|---|---|
| `object` | struct, one field per property, JSON tag = property key ([MGN-002]) | `Action`, `Address` |
| `document` | struct wrapper with an optional `Schema` (`$schema`) and the body field | `CatalogDocument` has `Catalog Catalog` |
| `document-union` | interface implemented by pointers to each document type | `OscalDocument` |
| `enum` | named `string` type plus a constant for each value ([MGN-003]) | `AddressType`, `AddressTypeHome` |
| `union` | interface with an unexported method, implemented only by pointers to branch types ([MGN-004]) | `CatalogGroup`, `TaskTiming` |
| `single-or-many` | struct with `Items []T` and `Single bool`, which records whether the input was one item or a list ([MGN-005]) | `MappingCollectionMappings` |

Field rules:

1. Field names are the property key in PascalCase: `party-uuids` gives `PartyUuids` ([MGN-011]).
2. Enum constants are the type name plus the value in PascalCase: `SHA3-256` gives `HashAlgorithmSha3256`.
3. An optional scalar is a pointer, for example `*string`. A required one is a value.
4. Datetimes are `string`, and numbers are `json.Number`, so each value keeps its text ([MGN-006]).
5. An open enum can hold a value that is not on the list.

```mermaid
classDiagram
    class OscalDocument {
        <<interface>>
        isOscalDocument()
    }
    class CatalogDocument
    class ProfileDocument
    class SystemSecurityPlanDocument
    OscalDocument <|.. CatalogDocument : pointer
    OscalDocument <|.. ProfileDocument : pointer
    OscalDocument <|.. SystemSecurityPlanDocument : pointer
    note for OscalDocument "Also AssessmentPlan, AssessmentResults,\nComponentDefinition, MappingCollection,\nPlanOfActionAndMilestones documents"
```

## Error model (internal/oscalerr)

```mermaid
classDiagram
    class Error {
        Category Category
        Entries []Failure
        Incomplete bool
        Limit string
        Version *VersionProperty
        -msg string
        Error() string
        Is(target error) bool
    }
    class Failure {
        Location string
        Message string
        ConstraintID string
        Departure string
    }
    class VersionProperty {
        Declared string
        Release string
    }
    class Category {
        <<int, implements error>>
        ErrParse
        ErrDocumentTypeMismatch
        ErrNotFound
        ErrAccess
        ErrUnknownElementType
        ErrLimitExceeded
        ErrRead
        ErrBuilder
        ErrReference
        ErrIntegrity
        ErrResolution
    }
    Error --> Category
    Error "1" --> "*" Failure
    Error "1" --> "0..1" VersionProperty
```

1. `Category` zero value means no category.
2. The only parent edge: `ErrDocumentTypeMismatch` → `ErrParse`.
3. `Failure.Location` is an RFC 9535 Normalized Path such as `$['catalog']['controls'][0]`, never empty.
4. `Failure.ConstraintID` is set only for a constraint failure. A document that fails the schema gives no constraint
   entry.
5. `Failure.Departure` is the departure of [ERR-017], `D-` and three digits, for an entry of a parse error whose
   failure has one ([PRS-029], [PRS-030]). Each other entry carries the empty string.
6. A parse error stopped by a limit carries no entry, or 100 or more entries with `Incomplete` true ([PRS-012]).
7. `Version` is the version property of a parse error ([PRS-027]): the declared version of the input and the active
   release. It is set only when the input is JSON that no limit stopped, has a declared version (the `oscal-version` of
   the metadata), and that version is not the text of the active release. A document-type mismatch carries it too,
   because it is a parse error. A document of another major version is a schema fault at the `oscal-version`
   ([PRS-026]).

## JSON tree (internal/jsontree)

1. `Value` is a closed interface: `Null`, `Bool`, `Number` (text), `String` (Unicode scalar values), `Array`,
   `Object` (`[]Member` in input order).
2. `Path` is `[]Step`. A `Step` is a member name or an index (`IsIndex`). The `Path` that `Walk` passes is valid only
   during the callback.

## Conformance data (internal/conformance)

1. `Case` mirrors one entry of the corpus `cases.json`: id, operation, input, input form, document or element type,
   arguments, and the `expected*` fields. `ExpectedConstraints` is a list of `{id, location}` pairs, and
   `ExpectedLocations` lists the locations of schema failures. The runner compares each as a multiset. `ExpectedFields` lists each `expected*` name so the runner can mark a case
   `NotRun` when it has no check for one.
2. `Status`: `Passed`, `Failed`, `NotRun`, `Skipped`.
3. `Record`: ordered, deduplicated case ids from the expected-failure file.

## Repository records

1. `openspec/traceability.json`: `{"format": 1, "operations": [{"name", "requirements" | "binding-local"}]}`.
2. `openspec/spec-ids.yaml`: identifier ledger. One prefix per capability with its `next` number, and a `retired`
   list.
3. `oscal/v1/testdata/conformance-expected-failures.txt`: one case id per line. `#` starts a comment.
