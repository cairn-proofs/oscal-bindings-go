# Limits

This file lists each limit of the binding. A limit that this file does not list must not exist
([PRS-010.04]).

Each entry gives four facts:

1. The name. An error that a limit stopped carries this name in its limit property.
2. The value of the limit.
3. The measure. It states what the limit counts.
4. The operations that the limit applies to.

## json-depth

1. Name: `json-depth`.
2. Value: 1000.
3. Measure: The depth of an array or an object that the reader reaches, where the reader stops at the
   first fault of the input. The depth of an array or an object is 1 plus the number of arrays and
   objects that hold it. A scalar has no depth.
4. Operations: the `UnmarshalJSON` method of each document wrapper. The method runs the parse path,
   and the JSON reader of `internal/jsontree` applies this limit. The encoder applies the same
   limit to the arrays and objects that it writes. Each parse operation of the contract uses that
   reader. No public operation calls the reader yet.

   The `encoding/json` path applies its own limit of 10000 levels before it calls the reader. The
   error of that limit is not a parse error of this package.

[PRS-010.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.11.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
