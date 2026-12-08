package gen

import (
	"strings"
	"testing"
)

func TestGoName(t *testing.T) { // MGN-011.01, MGN-011.02
	cases := map[string]string{
		"party-uuids": "PartyUuids",
		"media-type":  "MediaType",
		"SHA3-256":    "Sha3256",
		"$schema":     "Schema",
		"a-b":         "AB",
		"a_b":         "AB",
		"SHA-512/256": "Sha512256",
	}
	for in, want := range cases {
		got, err := GoName(in)
		if err != nil || got != want {
			t.Errorf("GoName(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
}

func TestGoNameRejectsEmptyName(t *testing.T) { // MGN-011
	for _, in := range []string{"", "-", "$_"} {
		if got, err := GoName(in); err == nil {
			t.Errorf("GoName(%q) = %q, want an error", in, got)
		}
	}
}

func TestFieldNameRejectsLeadingDigit(t *testing.T) {
	if _, err := fieldName("3d"); err == nil {
		t.Error("fieldName(3d) succeeded, want an error")
	}
}

func TestTwoValuesWithOneGoName(t *testing.T) { // MGN-011.03
	_, err := enumConstants("Thing", []string{"a-b", "a_b"})
	if err == nil {
		t.Fatal("enumConstants succeeded, want an error")
	}
	for _, want := range []string{`"a-b"`, `"a_b"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %s:\n%v", want, err)
		}
	}
}

func TestEnumConstantNames(t *testing.T) { // MGN-011.02, MGN-003
	consts, err := enumConstants("HashAlgorithm", []string{"SHA3-256"})
	if err != nil || len(consts) != 1 || consts[0].Name != "HashAlgorithmSha3256" || consts[0].Value != "SHA3-256" {
		t.Errorf("enumConstants = %+v, %v", consts, err)
	}
}

func TestEqualFieldNamesInOneStructStopTheGenerator(t *testing.T) { // MGN-011
	schema, err := ParseJSON([]byte(`{"definitions": {"x": {"type": "object", "properties": {
		"media-type": {"type": "string"}, "media_type": {"type": "string"}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manifest{Entries: []*Entry{{Name: "X", Kind: "object", Sites: []string{"#/definitions/x"}}}}
	_, err = BuildModel(m, schema, "1.2.3")
	if err == nil || !strings.Contains(err.Error(), "have the same Go name MediaType") {
		t.Fatalf("BuildModel = %v, want the error for equal field names", err)
	}
}

func TestEqualExportedNamesInThePackageStopTheGenerator(t *testing.T) { // MGN-011
	err := checkUnique(map[string][]string{"FooBar": {"type FooBar", "constant FooBar of enum Foo"}, "Ok": {"type Ok"}})
	if err == nil || !strings.Contains(err.Error(), "FooBar") || strings.Contains(err.Error(), "Ok") {
		t.Fatalf("checkUnique = %v", err)
	}
}
