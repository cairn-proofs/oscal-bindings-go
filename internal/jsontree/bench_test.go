package jsontree

import (
	"fmt"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/benchdoc"
)

// BenchmarkParse reads a generated catalog at four sizes. The time is linear when MB/s is about the same for all four.
func BenchmarkParse(b *testing.B) {
	for _, mb := range []float64{1.25, 2.5, 5, 10} {
		doc := benchdoc.Catalog(int(mb * 1e6))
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
