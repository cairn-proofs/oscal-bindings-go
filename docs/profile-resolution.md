# Profile resolution

`ResolveProfile` resolves a profile and its imports to a catalog. It takes the profile, a base URI or none, a
`Resolver`, and the timestamp text for `last-modified`. A caller-supplied `Resolver` reads each target, as in
[Reference resolution](reference-resolution.md#the-resolver). The timestamp must include a timezone.

```go
catalog, err := oscal.ResolveProfile(context.Background(), doc,
	"https://example.org/p/profile.json", resolver, "2026-01-02T00:00:00Z")
if err != nil {
	return err
}
fmt.Println(catalog.Catalog.Metadata.Title)
```

## The result

The result is a new `*CatalogDocument`. The operation checks each target against the schema and not against the
constraint manifest, so a target that fails the manifest still resolves.

## Limits

The operation has no limit on the number of imports, so the caller caps the number of calls of the resolver. An
embedded (`base64`) target makes no call, so the caller also gives a context with a deadline.

## Errors

A profile that cannot be resolved, such as a circular import or a resolved catalog that does not conform to the schema,
gives an error in the category `ErrResolution`. See [Errors](errors.md).
