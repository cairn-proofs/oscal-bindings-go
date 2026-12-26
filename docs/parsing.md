# Parsing and reading documents

The package `oscal/v1` reads an OSCAL JSON document into the generated types. For YAML, see [YAML](yaml.md).

## The parse operations

`Parse` reads bytes, `ParseString` reads text, and `ParseFile` reads a file. Each returns an `oscal.OscalDocument`.
`ParseCatalog` and the seven other typed parsers return the wrapper of one document type, such as
`*oscal.CatalogDocument`. `Valid` returns a boolean and never reports an error.

```go
doc, err := oscal.ParseFile("catalog.json")
if err != nil {
	return err
}
if catalog, ok := doc.(*oscal.CatalogDocument); ok {
	fmt.Println(catalog.Catalog.Metadata.Title)
}
```

The parse path checks the document against the schema, and then checks the constraint manifest of a document that
conforms to the schema. `Parse` and the typed parsers report each failed constraint as an entry of the parse error, and
`Valid` returns false. [Errors](errors.md) gives the error model.

## The report forms

The report forms `ParseReport`, `ParseReportString`, `ParseReportFile`, and the typed report forms such as
`ParseCatalogReport`, return the document and the constraint failures of a document that fails only the constraint
manifest. A document that does not conform to the schema gives an error, as from `Parse`.

## encoding/json

`json.Unmarshal` into a document wrapper, such as `oscal.CatalogDocument`, runs the parse path. The types that are not
document wrappers have no `UnmarshalJSON` method, so do not read an element with `json.Unmarshal`. To check an element,
use `ValidateElement`.

## The facade

`ParseFacade`, `ParseFacadeString` and `ParseFacadeFile` give a `Facade`, and `NewFacade` wraps a document that the
caller already has. The facade gives the wrapper, the body, the metadata, the OSCAL version and the uuid with no type
switch. `AssessmentPeriod` gives the start and the end of the period of an Assessment Plan or of Assessment Results. A
bound is nil when it is empty. Any other document type gives an `ErrAccess` error.

```go
f, err := oscal.ParseFacadeFile("document.json")
if err != nil {
	return err
}
fmt.Println(f.UUID(), f.OSCALVersion(), f.Metadata().Title)
start, end, err := f.AssessmentPeriod()
```

## Validate an element

`ValidateElement` takes an element type name and the JSON bytes of one element. It checks the element against the
schema of the type, and then against the constraints that the element can decide. An element that is not valid is a
result, and an unknown type, bytes that are not JSON, or a limit is an error. `ElementTypes` lists the 244 type names.
A location starts with `$[0]`, because the element is the one item of an array.

```go
res, err := oscal.ValidateElement("hash", []byte(`{"algorithm":"SHA-256","value":"abc"}`))
if err != nil {
	return err
}
for _, f := range res.Failures {
	fmt.Println(f.Location, f.ConstraintID, f.Message)
}
```
