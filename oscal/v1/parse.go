package oscal

// Parse reads an OSCAL JSON document from bytes [PRS-001]. It returns the wrapper of the document type in the
// [OscalDocument] value, for example a *[CatalogDocument]. Use a type switch to read the type.
//
// The bytes must be valid UTF-8. A failure gives no document and an *[Error] in the category [ErrParse]. The entries of
// the error list the failures of the schema check, or the failures of the constraint manifest. A document that conforms
// to the schema is checked against the manifest, and each failed constraint is one entry with the id of the constraint.
// The limits constraint-work and constraint-failures can stop the check. docs/limits.md lists them.
func Parse(data []byte) (OscalDocument, error) {
	return parseDocument(data)
}

// ParseString reads an OSCAL JSON document from text [PRS-001]. It gives the same result as [Parse] for the same
// content.
func ParseString(text string) (OscalDocument, error) {
	return parseDocument([]byte(text))
}

// ParseFile reads an OSCAL JSON document from the file at path [PRS-002]. It reads the file as bytes, and then it runs
// the same steps as [Parse].
//
// A path that does not exist gives an *[Error] in the category [ErrNotFound]. Each other failure to read the file, such
// as a path that is a directory, gives an *[Error] in the category [ErrRead]. The message of both errors names the
// path. A file that is not a valid document gives an error in the category [ErrParse].
func ParseFile(path string) (OscalDocument, error) {
	data, err := readFile(path)
	if err != nil {
		return nil, err
	}
	return parseDocument(data)
}

// Valid reports whether data is a valid OSCAL JSON document [ERR-002]. It returns true when [Parse] gives no error for
// the same bytes, and false otherwise. It never reports an error. It builds no model.
//
// The limits of Parse apply to Valid. Valid returns false for a document that breaks a constraint, and for a document
// that a limit stops.
func Valid(data []byte) bool {
	_, err := checkDocument(data)
	return err == nil
}
