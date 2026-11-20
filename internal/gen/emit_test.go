package gen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

func TestEnumValueWithQuoteAndBackslash(t *testing.T) { // GEN-008.01
	value := `a"b\c` + "\n"
	schema, err := ParseJSON([]byte(`{"definitions": {"x": {"enum": ["plain", ` + strconv.Quote(value) + `]}}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manifest{Entries: []*Entry{{Name: "Thing", Kind: "enum", Sites: []string{"#/definitions/x"}}}}
	model, err := BuildModel(m, schema, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	src, err := Emit(model)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "generated.go", src, 0)
	if err != nil {
		t.Fatalf("the generated code is not valid Go: %v\n%s", err, src)
	}
	got := map[string]string{}
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok && len(spec.Names) == 1 && len(spec.Values) == 1 {
			if lit, ok := spec.Values[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				got[spec.Names[0].Name] = s
			}
		}
		return true
	})
	// The name of the constant comes from the words of the value, never from the value text.
	if got["ThingPlain"] != "plain" || got["ThingABC"] != value {
		t.Errorf("constants = %q, want ThingABC to equal %q", got, value)
	}
}

func TestStructTagWithUnusualKeyIsValid(t *testing.T) { // GEN-008
	schema, err := ParseJSON([]byte(`{"definitions": {"x": {"type": "object", "properties": {
		"a\"b` + "`" + `c": {"type": "string"}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manifest{Entries: []*Entry{{Name: "X", Kind: "object", Sites: []string{"#/definitions/x"}}}}
	model, err := BuildModel(m, schema, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	src, err := Emit(model)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", src, 0); err != nil {
		t.Fatalf("the generated code is not valid Go: %v\n%s", err, src)
	}
}
