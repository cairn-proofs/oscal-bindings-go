# Building and serializing documents

## Build a document

Build a document with the generated types. An optional scalar is a pointer, and a required one is a value.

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

## Go names and OSCAL names

A Go name is the OSCAL property key in PascalCase, so `last-modified` is `LastModified`. The names come from the naming
manifest of the pinned spec artifact. A datetime is a `string`, and a number is a `json.Number`, so each value keeps its
text.

## Serialize

`Serialize` writes the pretty form: each member and each item is on its own line, with two spaces of indent for each
level. `Serialize(doc, oscal.Compact())` writes the compact form. Both forms hold the same document.

```go
out, err := oscal.Serialize(doc)
if err != nil {
	return err
}
fmt.Println(string(out))
```

`json.Marshal` of a generated struct type, such as one control, also writes OSCAL JSON.

## Back-matter builders

`NewHash` builds a checked hash and uses SHA-256 by default. `NewRlink` builds a checked rlink. `NewResource` builds a
checked resource and generates a UUID version 4 when the caller gives no identifier or key. `WithKey` gives a resource a
stable UUID version 5. Each builder takes functional options. Invalid input gives an error in the category
`ErrBuilder`.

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
