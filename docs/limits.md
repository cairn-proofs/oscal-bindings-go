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
4. Operations: `Parse`, `ParseReport`, `ParseString`, `ParseReportString`, `ParseFile`, `ParseReportFile`,
   the typed parsers, the typed report forms, `ParseFacade`, `ParseFacadeString`, `ParseFacadeFile`, `Valid`,
   `Serialize`, `ValidateElement`, `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints`, `ResolveLink`,
   `ResolveProfile`, and the `UnmarshalJSON` method of each document wrapper. Each parse
   operation runs the parse path, and the JSON reader of `internal/jsontree` applies this limit.
   The encoder applies the same limit to the arrays and objects that it writes.

   The YAML parse operations `yaml.Parse`, `yaml.ParseString`, `yaml.ParseFile`, `yaml.ParseReport`,
   `yaml.ParseReportString`, `yaml.ParseReportFile`, the eight typed YAML parsers and the eight typed YAML report
   forms apply the limit to the mappings and the sequences of the YAML input. A mapping counts as an object and a sequence counts
   as an array. An alias is read at its own location, so the depth of an alias is the depth of its location plus the
   depth of its anchored node. When the program imports `oscal/v1/yaml`, `ResolveImport`, `ResolveDocumentLink`,
   `CheckRemoteConstraints` and `ResolveProfile` apply the same limit to a YAML target.

   For `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and `ResolveLink`, the
   write of the document and the read of its JSON apply the limit. For `ResolveImport`,
   `ResolveDocumentLink` and `CheckRemoteConstraints`, the parse of each target applies the limit
   as well. For `ResolveProfile`, the write of the profile, the read of its JSON, and the read of
   each target apply the limit.

   For `ValidateElement`, an element that nests deeper than the limit gives an error in the
   category `ErrLimitExceeded` with the limit property `json-depth`. It is not a parse error, and
   `ValidateElement` returns no result.

   The `encoding/json` path applies its own limit of 10000 levels before it calls the reader. The
   error of that limit is not a parse error of this package.

## constraint-work

1. Name: `constraint-work`.
2. Value: 2000 units for each node of the tree.
3. Measure: The work of the evaluation of the constraint manifest, in units. A child that a query
   reads counts one unit. A node that a query selects counts 32 more. A step that a comparison of
   two locations reads counts one. The limit is 2000 times the number of nodes of the tree. When
   the work passes the limit, the evaluation stops and gives no failure. The limit grows with the
   document, because a normal catalog uses about 300 units for each node. A deep document that
   nests controls costs more units for each node, and the limit stops it.
4. Operations: `Parse`, `ParseReport`, `ParseString`, `ParseReportString`, `ParseFile`, `ParseReportFile`,
   the typed parsers, the typed report forms, `ParseFacade`, `ParseFacadeString`, `ParseFacadeFile`, `Valid`,
   `ValidateElement`, `NewHash`, `NewRlink`, `NewResource`, `ResolveImport`, `ResolveDocumentLink`,
   `CheckRemoteConstraints` and the `UnmarshalJSON` method of each document wrapper. Each of these runs the
   constraint evaluation after the schema check. The parse error carries no entry. `Valid` returns false.
   The YAML parse operations `yaml.Parse`, `yaml.ParseString`, `yaml.ParseFile`, `yaml.ParseReport`,
   `yaml.ParseReportString`, `yaml.ParseReportFile`, the eight typed YAML parsers and the eight typed YAML report
   forms run the same evaluation on the JSON text of the YAML input, so the limit applies to them in the same way.

   A report form gives the parse error that its parse function gives, and returns no document.

   For `ResolveImport`, `ResolveDocumentLink` and `CheckRemoteConstraints`, the parse of each
   target runs the constraint evaluation. The limit applies to each target on its own. For
   `ResolveImport` and `ResolveDocumentLink`, the error is the parse error of the target, and the
   operation returns no target and the empty base URI. For `CheckRemoteConstraints` with `strict`
   true, the error is the parse error of the target. With `strict` false, a target over the limit
   gives no error: its link leaves the index incomplete, and that index gives no failure.

   `CheckRemoteConstraints` also applies this limit to the link selection and to the evaluation
   on its document. The link selection, the evaluation of the document and the key selection of
   each target each have their own limit. When the work passes the limit, the operation gives an
   error in the category `ErrLimitExceeded` with the limit property `constraint-work`. It returns
   no failure. The error is not a parse error. The operation has no failure limit, so it returns
   every failure of its remote index entries.

   `ResolveProfile` does not run the constraint evaluation on a target or on the resolved catalog, so this limit does
   not apply to it. A target gets the JSON read and the schema check only.

   For `ValidateElement`, the tree is the array that holds only the element, so the limit is 2000
   times the number of nodes of that array, and the array counts as one node. An element of a
   single-or-many type that is a list has one limit for each item. Each item is evaluated on its own
   array and gets its own budget of 2000 units for each node. When the work passes the limit,
   `ValidateElement` gives an error in the category `ErrLimitExceeded` with the limit property
   `constraint-work`. It returns no result and no failure.

   For `NewHash`, `NewRlink` and `NewResource`, the tree is the array that holds only the result. When the work passes
   the limit, the builder gives an error in the category `ErrLimitExceeded` with the limit property
   `constraint-work`. It returns its zero value. The error is not a builder error.

## constraint-failures

1. Name: `constraint-failures`.
2. Value: 1000.
3. Measure: The number of entries of a parse error that name a constraint. When a document fails
   more than 1000 constraints, the parse error carries the first 1000 entries, in the order of
   their locations. The error names the limit and states that its list is incomplete. A document
   that fails 1000 constraints or fewer gets one entry for each failure. For `ValidateElement`, the
   measure is the number of failures of the constraints in the result. For a list, the limit counts
   the failures of all items together: an item has the budget that the earlier items leave, and the
   result is incomplete when an item has more failures than its budget.
4. Operations: `Parse`, `ParseReport`, `ParseString`, `ParseReportString`, `ParseFile`, `ParseReportFile`,
   the typed parsers, the typed report forms, `ParseFacade`, `ParseFacadeString`, `ParseFacadeFile`, `ValidateElement`,
   `NewHash`, `NewRlink`, `NewResource`, `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and the
   `UnmarshalJSON` method of each document wrapper. `Valid` returns false for the document and
   reports no entry. The YAML parse operations `yaml.Parse`, `yaml.ParseString`, `yaml.ParseFile`, `yaml.ParseReport`,
   `yaml.ParseReportString`, `yaml.ParseReportFile`, the eight typed YAML parsers and the eight typed YAML report
   forms apply the limit to the JSON text of the YAML input, in the same way.

   For a report form, the measure is the number of constraint failures that it returns. When a document fails more
   than 1000 constraints, the report form gives the parse error that its parse function gives, and returns no
   document.

   For `ResolveImport`, `ResolveDocumentLink` and `CheckRemoteConstraints`, the limit applies to
   the parse of each target. For `ResolveImport` and `ResolveDocumentLink`, the error is the parse
   error of the target, and the operation returns no target and the empty base URI. For
   `CheckRemoteConstraints` with `strict` true, the error is the parse error of the target. With
   `strict` false, a target over the limit gives no error: its link leaves the index incomplete,
   and that index gives no failure.

   `CheckRemoteConstraints` has no failure limit. It returns every failure of its remote index
   entries.

   `ValidateElement` gives no error for this limit. It gives a result with the first 1000 failures
   in the order of their locations, `Incomplete` true and `Limit` set to `constraint-failures`.

   For `NewHash`, `NewRlink` and `NewResource`, the limit stops the check of the result. The builder gives an error in
   the category `ErrBuilder` with no entry and no limit property ([BOP-007]).

## yaml-alias-nodes

1. Name: `yaml-alias-nodes`.
2. Value: 1000000 nodes.
3. Measure: The number of nodes that the aliases of one input add. An alias adds the nodes of its anchored node at its
   own location. A node is a mapping, a sequence or a scalar, and each key of a mapping counts as a node. The budget is
   for each input or target: the count starts at 0 for each call, and it counts the nodes of all aliases of the input
   together. When the count passes the value, the parse stops and gives an error in the category `ErrParse` with the
   limit property `yaml-alias-nodes` and no entry. The value is about five times the 184,785 nodes of the NIST
   SP 800-53 rev5 catalog, so an input can repeat content with aliases up to about five such catalogs. The cost of the
   YAML read is linear in the size of the input plus this value.
4. Operations: `yaml.Parse`, `yaml.ParseString`, `yaml.ParseFile`, `yaml.ParseReport`, `yaml.ParseReportString`,
   `yaml.ParseReportFile`, the eight typed YAML parsers and the eight typed YAML report forms. When the program
   imports `oscal/v1/yaml`, also `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and `ResolveProfile`,
   for each YAML target that they read. For `ResolveImport` and `ResolveDocumentLink`, the error is the parse error of
   the target. For `CheckRemoteConstraints` with `strict` true, the error is the parse error of the target. With
   `strict` false, a target over the limit gives no error: its link leaves the index incomplete, and that index gives
   no failure. For `ResolveProfile`, the error is the parse error of the target.

## yaml-alias-bytes

1. Name: `yaml-alias-bytes`.
2. Value: 67108864 bytes (64 MiB).
3. Measure: The sum of the lengths, in bytes, of the text of the scalars and the keys that the aliases of one input
   write. The count of nodes of [`yaml-alias-nodes`](#yaml-alias-nodes) does not bound the size of the output, because
   one scalar can hold any number of bytes. The budget is for each input or target: the sum starts at 0 for each call.
   When the sum passes the value, the parse stops and gives an error in the category `ErrParse` with the limit property
   `yaml-alias-bytes` and no entry.
4. Operations: the same operations as [`yaml-alias-nodes`](#yaml-alias-nodes), with the same errors.

## Input size

The binding sets no limit on the bytes of the input. The caller knows its memory and its
documents, so the caller sets the limit before the parse. This note is not a limit, so
[PRS-010.04] does not apply to it.

1. `Parse`, `ParseString` and the typed parsers take bytes that the caller already holds. The
   caller caps the read of those bytes, for example with `io.LimitReader` or
   `http.MaxBytesReader`.
2. For `ParseFile`, the caller reads the size of the file with `os.Stat` first. A pipe, or a file
   under `/proc`, reports the size 0. For such an input, the caller reads it through
   `io.LimitReader` and calls `Parse`. A file that grows between the check and the read is a known
   gap of this check.
3. For a document wrapper that `encoding/json` fills, the caller caps the bytes or the stream
   before the call. `json.Decoder` buffers the whole value before it calls the wrapper.
4. For `ResolveImport`, `ResolveDocumentLink`, `CheckRemoteConstraints` and `ResolveProfile`, the resolver
   gives the bytes of each target. The caller caps those bytes in the resolver, for example with `io.LimitReader` or
   `http.MaxBytesReader`.
5. `ResolveProfile` reads a target once for each import that names it, and has no limit on the number of imports or on
   the length of the import chain. Two imports of one target give two reads. A profile that two imports name at each
   level of a chain gives a number of reads that doubles with each level, and a resolver can give an endless chain of
   new profiles. The caller caps the number of calls of the resolver, for example with a counter in the resolver, and
   cancels the context. The operation stops before each call of the resolver when the context is done. An embedded
   (`base64`) target makes no call of the resolver, so a counter in the resolver does not limit it. Two imports of an
   embedded profile at each level double the work too. The operation checks the context at each embedded target, so the
   caller also gives a context with a deadline.
6. `CheckRemoteConstraints` resolves each distinct document link of the document. For each link, the
   resolution scans the document-link table of the document again, outside the `constraint-work`
   limit. The time of a call grows with the square of the number of document links, in the strict
   and in the non-strict mode, also when the resolver fails at once. The caller gives a context with
   a deadline, and caps the bytes of the document before the call. The operation checks the context
   before each call of the resolver.
7. `yaml.Parse`, `yaml.ParseString` and the typed YAML parsers take bytes that the caller already holds, and
   `yaml.ParseFile` reads a file. The caller caps the bytes as for item 1 and item 2. The binding sets no limit on the
   bytes of a YAML input. The limits [`yaml-alias-nodes`](#yaml-alias-nodes) and
   [`yaml-alias-bytes`](#yaml-alias-bytes) bound the content that aliases repeat, and [`json-depth`](#json-depth)
   bounds the nesting. When the program imports `oscal/v1/yaml`, the caller caps the bytes of a YAML target in the
   resolver, as item 4 states.

The constraint check costs time in proportion to the input. [`performance.md`](performance.md) has the measures. For the
NIST SP 800-53 rev5 catalog (10.4 MB, 184,785 nodes), `Parse` takes about 0.33 seconds. The check of
the constraint manifest is about 0.15 seconds of that, and it costs about 62 units of
[`constraint-work`](#constraint-work) for each node.

1. A document that is at the limit of `constraint-work` costs at most 2000 units for each node. At
   about 19 nanoseconds for each unit, that is about 38 microseconds for each node. At 6.5 bytes for
   each node, that is about 6 microseconds for each byte. A node of 4 bytes, for example an item of
   a list of short strings, gives about 10 microseconds for each byte.

The schema check has three costs for adversarial input that a limit on the bytes does not bound.
They exist in the current code, and issue [#34] tracks them:

1. The memory grows with the faults times their depth. The JSON Schema library
   (`github.com/santhosh-tekuri/jsonschema/v6`, version 6.0.3) copies the location of each error
   and returns the tree of all errors. A document of 490 nested groups with faulty `props` took
   518 MB for 18 KB, and 2.5 GB for 42 KB. At depth 4, 200,000 faults in 2.6 MB took 323 MB.
2. The time is quadratic for an object with many unknown members. An object with 100,000 members
   in 1.1 MB took 10.7 seconds.
3. The parse error of the schema check has no limit on its entries. The failures of the schema
   check in the result of `ValidateElement` have no limit either.

[PRS-010.04]: https://github.com/cairn-proofs/oscal-bindings-specs/blob/v0.14.0%2Boscal.1.2.3/openspec/specs/document-parsing/spec.md#requirement-prs-010-a-binding-can-limit-the-resources-that-a-parse-uses
[BOP-007]: ../openspec/specs/builder-operations/spec.md#requirement-bop-007-the-limits-of-the-binding-apply-to-the-builders
[#34]: https://github.com/cairn-proofs/oscal-bindings-go/issues/34
