package jsontree

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// catalogDocument makes a catalog-like document of about size bytes, with nested groups, controls and parts. The same
// size always gives the same document.
func catalogDocument(size int) []byte {
	var b strings.Builder
	b.Grow(size + 4096)
	b.WriteString(`{"catalog":{"uuid":"51beb3e9-30bb-535f-ba49-e68d4661aaa9","metadata":{"title":"Generated catalog",` +
		`"last-modified":"2026-01-01T00:00:00Z","version":"1.0","oscal-version":"1.2.3"},"groups":[`)
	for g := 0; b.Len() < size; g++ {
		if g > 0 {
			b.WriteByte(',')
		}
		writeGroup(&b, "g"+strconv.Itoa(g), 3)
	}
	b.WriteString(`]}}`)
	return []byte(b.String())
}

func writeGroup(b *strings.Builder, id string, nested int) {
	fmt.Fprintf(b, `{"id":%q,"class":"family","title":"Group %s","props":[{"name":"label","value":"%s"}],"controls":[`, id, id, id)
	for c := 0; c < 4; c++ {
		if c > 0 {
			b.WriteByte(',')
		}
		cid := id + "-" + strconv.Itoa(c)
		fmt.Fprintf(b, `{"id":%q,"class":"SP800-53","title":"Control %s \"quoted\" é","props":[`+
			`{"name":"label","value":"%s"},{"name":"sort-id","value":"%s","class":"sp800-53a"}],"parts":[`, cid, cid, cid, cid)
		fmt.Fprintf(b, `{"id":%q,"name":"statement","prose":"The organization defines the parameter values %s and 12.5 percent.",`+
			`"parts":[{"id":%q,"name":"item","prose":"Nested item of control %s."}]},`, cid+"_smt", cid, cid+"_smt.a", cid)
		fmt.Fprintf(b, `{"id":%q,"name":"guidance","prose":"Guidance for control %s, with links and more text to fill the node."}`,
			cid+"_gdn", cid)
		b.WriteString(`],"links":[{"href":"#ref","rel":"reference"}]}`)
	}
	b.WriteString(`]`)
	if nested > 0 {
		b.WriteString(`,"groups":[`)
		for i := 0; i < 2; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			writeGroup(b, id+"."+strconv.Itoa(i), nested-1)
		}
		b.WriteString(`]`)
	}
	b.WriteString(`}`)
}

// BenchmarkParse reads a generated catalog at four sizes. The time is linear when MB/s is about the same for all four.
func BenchmarkParse(b *testing.B) {
	for _, mb := range []float64{1.25, 2.5, 5, 10} {
		doc := catalogDocument(int(mb * 1e6))
		b.Run(fmt.Sprintf("%gMB", mb), func(b *testing.B) {
			if _, err := Parse(doc); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(len(doc)))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := Parse(doc); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
