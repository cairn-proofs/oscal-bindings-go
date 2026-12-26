# Reference resolution

`ResolveImport` resolves an import reference, `ResolveDocumentLink` resolves a document link, and `ResolveLink` returns
a copy of the back-matter resource that a link names. The caller gives the location of the reference as an RFC 9535
Normalized Path in the JSON that `Serialize` writes, and a base URI or none.

## The resolver

A caller-supplied `Resolver` reads each target, so the package reads no file and no network URI itself. The resolver
returns the bytes of the target and its URI. Wrap a missing target in `oscal.ErrNotFound`, so that the operation reports
not-found and not a read error.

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

## YAML targets

The import of `oscal/v1/yaml` makes the resolve operations read a target that is YAML. See [YAML](yaml.md#yaml-targets).
