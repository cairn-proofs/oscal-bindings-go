package oscal

// Parse reads an OSCAL JSON document from bytes [PRS-001]. It returns the wrapper of the document type in the
// [OscalDocument] value, for example a *[CatalogDocument]. Use a type switch to read the type.
//
// The bytes must be valid UTF-8. A failure gives no document and an *[Error] in the category [ErrParse]. The entries of
// the error list the failures of the schema check.
//
// Parse does not evaluate the constraint manifest yet, so it accepts a document that breaks a constraint.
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
// The limit json-depth applies to Valid as it applies to Parse. Valid does not evaluate the constraint manifest yet,
// so it returns true for a document that breaks a constraint.
func Valid(data []byte) bool {
	_, err := checkDocument(data)
	return err == nil
}
