# Remote constraint checks

`CheckRemoteConstraints` checks the constraints that read another document. It resolves each document link that the
manifest selects, adds the keys of the target nodes to the index, and returns the failures of the index-has-key entries.
A caller-supplied `Resolver` reads each target, as in [Reference resolution](reference-resolution.md#the-resolver).

## Strict mode

With `strict` false, an unresolved link leaves its index incomplete, and that index gives no failure. With `strict`
true, the operation returns the error of the first unresolved link.

## Order and limits

The operation checks the document against the schema before it calls the resolver. The limit `constraint-work` applies,
and the operation has no failure limit ([Resource limits](limits.md)).

```go
doc, err := oscal.ParseFile("ssp.json")
if err != nil {
	return err
}
failures, err := oscal.CheckRemoteConstraints(context.Background(), doc,
	"https://example.org/plans/ssp.json", resolver, false)
if err != nil {
	return err
}
for _, f := range failures {
	fmt.Println(f.Location, f.ConstraintID, f.Message)
}
```
