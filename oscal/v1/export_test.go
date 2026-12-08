package oscal

// ParseDocument gives the conformance adapter in package oscal_test access to the parse path. The file is compiled in
// tests only, so it adds no public name. The issue #8 replaces its use with the public parse operations and removes this
// file.
var ParseDocument = parseDocument
