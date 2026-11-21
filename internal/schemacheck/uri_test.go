package schemacheck

import (
	"encoding/json"
	"testing"
)

// quote makes the JSON text of a string.
func quote(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// catalogWithHref makes a catalog whose only resource has one rlink with the given href.
func catalogWithHref(t *testing.T, href string) string {
	t.Helper()
	return catalogWith("", `,"back-matter":{"resources":[{"uuid":"7b1c3d52-8e4f-4a6b-9c0d-2e5f6a7b8c91",`+
		`"rlinks":[{"href":`+quote(t, href)+`}]}]}`)
}

// catalogWithNS makes a catalog whose metadata has one property with the given ns.
func catalogWithNS(t *testing.T, ns string) string {
	t.Helper()
	return catalogWith(`,"props":[{"name":"x","ns":`+quote(t, ns)+`,"value":"v"}]`, "")
}

// TestURIParseScenarios tests [PRS-017.01] to [PRS-017.07] and [PRS-017.10] to [PRS-017.13] through Check, with a
// catalog as input.
func TestURIParseScenarios(t *testing.T) {
	const href = "$['catalog']['back-matter']['resources'][0]['rlinks'][0]['href']"
	const ns = "$['catalog']['metadata']['props'][0]['ns']"
	rejected := []struct {
		id, doc, location string
	}{
		{"PRS-017.01", catalogWithHref(t, "a b"), href},
		{"PRS-017.02", catalogWithHref(t, "%zz"), href},
		{"PRS-017.03", catalogWithHref(t, "http://[x"), href},
		{"PRS-017.04", catalogWithHref(t, "#a "), href},
		{"PRS-017.05", catalogWithHref(t, "java\tscript:alert(1)"), href},
		{"PRS-017.06", catalogWithNS(t, "http://exa mple.org"), ns},
		{"PRS-017.10", catalogWithHref(t, "http://é.example/"), href},
		{"PRS-017.11", catalogWithHref(t, `/a\b`), href},
		{"PRS-017.12", catalogWithHref(t, "#a\n"), href},
		{"PRS-017.13", catalogWithNS(t, "http:"), ns},
	}
	for _, c := range rejected {
		t.Run(c.id, func(t *testing.T) {
			wantEntries(t, failures(t, c.doc), []string{c.location})
		})
	}
	t.Run("PRS-017.07", func(t *testing.T) {
		var rlinks string
		for i, h := range []string{"#a", "../x", "a%20b", "./a:b", "//h/p", "?q", "https://example.org/a",
			"ftp://u:pw@h:21/x", "http://[::1]/", ""} {
			if i > 0 {
				rlinks += ","
			}
			rlinks += `{"href":` + quote(t, h) + `}`
		}
		doc := catalogWith(`,"props":[{"name":"a","ns":"https://example.org/ns","value":"v"},`+
			`{"name":"b","ns":"urn:example:ns","value":"v"}]`, `,"back-matter":{"resources":[`+
			`{"uuid":"7b1c3d52-8e4f-4a6b-9c0d-2e5f6a7b8c91","rlinks":[`+rlinks+`]}]}`)
		if err := Check(mustTree(t, doc)); err != nil {
			t.Errorf("a catalog with valid references fails: %v", err)
		}
	})
}

// TestURIGrammar tests the productions of RFC 3986 with a table. The expected results follow from the ABNF of the RFC.
func TestURIGrammar(t *testing.T) {
	cases := []struct {
		in          string
		uri, uriRef bool
		note        string
	}{
		{in: "http://example.org/a?b#c", uri: true, uriRef: true},
		{in: "http:", uri: true, uriRef: true, note: "path-empty after the scheme"},
		{in: "mailto:a@b.example", uri: true, uriRef: true},
		{in: "urn:example:ns", uri: true, uriRef: true},
		{in: "a+b-c.d:x", uri: true, uriRef: true},
		{in: "1a:x", note: "a scheme starts with a letter, and a first segment has no colon"},
		{in: ":x"},
		{in: "", uriRef: true, note: "an empty relative-ref"},
		{in: "#", uriRef: true},
		{in: "?", uriRef: true},
		{in: "?a?b/c", uriRef: true, note: "a query holds ? and /"},
		{in: "#a#b"},
		{in: "?a#b?c/d", uriRef: true},
		{in: "//h", uriRef: true},
		{in: "///p", uriRef: true, note: "an empty host"},
		{in: "http:///p", uri: true, uriRef: true},
		{in: "//u@h:80/", uriRef: true},
		{in: "//u@@h/"},
		{in: "//h:80a/"},
		{in: "//h:/", uriRef: true, note: "an empty port"},
		{in: "//h h/"},
		{in: "//[::1]/", uriRef: true},
		{in: "//[::1]:80/", uriRef: true},
		{in: "//[::1]x/"},
		{in: "//[1:2:3:4:5:6:7:8]/", uriRef: true},
		{in: "//[1:2:3:4:5:6:7::]/", uriRef: true},
		{in: "//[1:2:3:4:5:6:7:8:9]/"},
		{in: "//[1:2:3:4:5:6:7:8::]/"},
		{in: "//[::ffff:192.168.0.1]/", uriRef: true},
		{in: "//[::192.168.0.256]/"},
		{in: "//[::192.168.01.1]/"},
		{in: "//[1.2.3.4::]/"},
		{in: "//[:::1]/"},
		{in: "//[1::2::3]/"},
		{in: "//[12345::]/"},
		{in: "//[v1.a:b]/", uriRef: true},
		{in: "//[v.a]/"},
		{in: "//[v1.]/"},
		{in: "//[]/"},
		{in: "//1.2.3.4/", uriRef: true},
		{in: "/a/b/", uriRef: true},
		{in: "/a b"},
		{in: "a/b:c", uriRef: true, note: "a colon after the first segment"},
		{in: "a:b/c", uri: true, uriRef: true},
		{in: "./a:b", uriRef: true},
		{in: "a%2", note: "a short escape"},
		{in: "a%2g"},
		{in: "a%41b", uriRef: true},
		{in: "a\\b"},
		{in: "a\tb"},
		{in: "a\x7fb"},
		{in: "é"},
		{in: "http://é/"},
		{in: "a<b"},
		{in: "a{b}"},
		{in: "a|b"},
		{in: "a^b"},
		{in: "a`b"},
		{in: `a"b`},
		{in: "a[b"},
		{in: "a]b"},
		{in: "!$&'()*+,;=-._~:@", uriRef: false, note: "a first segment of a relative-ref has no colon"},
		{in: "a!$&'()*+,;=-._~@", uriRef: true},
	}
	for _, c := range cases {
		if got := checkURI(c.in); got != c.uri {
			t.Errorf("checkURI(%q) = %v, want %v %s", c.in, got, c.uri, c.note)
		}
		if got := checkURIReference(c.in); got != c.uriRef {
			t.Errorf("checkURIReference(%q) = %v, want %v %s", c.in, got, c.uriRef, c.note)
		}
	}
}
