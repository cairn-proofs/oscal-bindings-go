# Errors

Each error of the package is an `*oscal.Error` with a category. Test the category with `errors.Is`. Read the failure
entries and the limit with `errors.As`. The test also holds for an error that the caller wraps with `%w`.

```go
if errors.Is(err, oscal.ErrParse) {
	var oe *oscal.Error
	if errors.As(err, &oe) {
		for _, f := range oe.Entries {
			fmt.Println(f.Location, f.Message) // location is an RFC 9535 Normalized Path
		}
	}
}
```

## Entries

Each entry has a `Location`, an RFC 9535 Normalized Path, and a `Message`. The entry of a failed constraint also has the
`ConstraintID` of its manifest entry. An entry of a parse error carries the `Departure` of its failure, the id of a
departure of the contract from OSCAL, or the empty string.

## Categories

The eleven categories are `ErrParse`, `ErrDocumentTypeMismatch` (a kind of parse error), `ErrNotFound`, `ErrAccess`,
`ErrUnknownElementType`, `ErrLimitExceeded`, `ErrRead`, `ErrBuilder`, `ErrReference`, `ErrIntegrity` and
`ErrResolution`. `ErrResolution` is the category of a profile that cannot be resolved, such as a circular import or a
resolved catalog that does not conform to the schema.
