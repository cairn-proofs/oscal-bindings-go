package query

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/benchdoc"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// budget is the time that each step of BenchmarkManifest can take on a generated catalog of 10 MB [QRY-008]. It is 10
// times the time of the slowest step, rounded up to a whole second. A slow runner then does not fail the benchmark, and
// an engine that repeats work does. Measured on an Intel Core Ultra 7 165H with Go 1.27.4, with the step times:
//
//	separate  1.2 s
//	union     0.4 s
//	entries   3.0 s  (the slowest: 10 times 3.0 s, rounded up, is 30 s)
const budget = 30 * time.Second // measured: 3.0 s for the slowest step

// withinBudget runs the step b.N times, and fails the benchmark when one run takes longer than the budget.
func withinBudget(b *testing.B, step func()) {
	b.Helper()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		step()
		if elapsed := time.Since(start); elapsed > budget {
			b.Fatalf("a run took %v, and the budget is %v", elapsed, budget)
		}
	}
}

// documentQueries returns the distinct document context queries of the manifest.
func documentQueries(entries []manifestEntry) []string {
	var texts []string
	for _, e := range entries {
		for _, text := range e.Context.Document {
			if !slices.Contains(texts, text) {
				texts = append(texts, text)
			}
		}
	}
	return texts
}

// BenchmarkManifest runs the queries of the manifest on a generated catalog of 10 MB, in the three steps of design
// decision 7. The catalog replaces the catalog NIST SP 800-53 rev5 of issue #9: the pinned archive does not hold that
// catalog, and a benchmark must not download a file.
func BenchmarkManifest(b *testing.B) {
	entries := loadManifest(b)
	catalog, err := jsontree.Parse(benchdoc.Catalog(10_000_000))
	if err != nil {
		b.Fatal(err)
	}
	texts := documentQueries(entries)

	// Step 1: compile each distinct document context query, and select with each one.
	b.Run("separate", func(b *testing.B) {
		b.ReportAllocs()
		withinBudget(b, func() {
			for _, text := range texts {
				q, err := Compile(text)
				if err != nil {
					b.Fatal(err)
				}
				q.Select(catalog)
			}
		})
	})

	// Step 2: select with the union of the document context queries in one call.
	b.Run("union", func(b *testing.B) {
		b.ReportAllocs()
		withinBudget(b, func() {
			q, err := Compile(texts...)
			if err != nil {
				b.Fatal(err)
			}
			q.Select(catalog)
		})
	})

	// Step 3: for each entry, run its target, key-fields and test queries on an array that holds one node that the
	// document context queries of the entry select [CNS-007]. These queries hold all the filters and calls of match().
	b.Run("entries", func(b *testing.B) {
		b.ReportAllocs()
		withinBudget(b, func() {
			contextNodes := 0
			for _, e := range entries {
				if len(e.Context.Document) == 0 {
					continue
				}
				context, err := Compile(e.Context.Document...)
				if err != nil {
					b.Fatal(err)
				}
				var inner []string
				inner = append(inner, e.Target...)
				for _, kf := range e.KeyFields {
					inner = append(inner, kf.Target...)
				}
				if e.Test != "" {
					inner = append(inner, e.Test)
				}
				run, err := Compile(inner...)
				if err != nil {
					b.Fatal(err)
				}
				for _, n := range context.Select(catalog) {
					run.Select(jsontree.Array{n.Value})
					contextNodes++
				}
			}
			if contextNodes == 0 {
				b.Fatal("no document context query selects a node of the catalog, so the step measures nothing")
			}
		})
	})
}

// scalingQuery is a query with a descendant segment and a filter, for the benchmark of the scaling.
const scalingQuery = `$..['controls'][?@['class'] == 'SP800-53']['parts'][?@['name'] == 'statement']`

// BenchmarkScaling runs one query on a generated catalog at four sizes. The time is linear when the time for each MB is
// about the same for all four. The benchmark fails when the time for each MB at 10 MB is over 4 times the time for each
// MB at 1.25 MB.
func BenchmarkScaling(b *testing.B) {
	q, err := Compile(scalingQuery)
	if err != nil {
		b.Fatal(err)
	}
	perMB := map[float64]float64{} // nanoseconds for each MB
	sizes := []float64{1.25, 2.5, 5, 10}
	for _, mb := range sizes {
		doc, err := jsontree.Parse(benchdoc.Catalog(int(mb * 1e6)))
		if err != nil {
			b.Fatal(err)
		}
		if len(q.Select(doc)) == 0 {
			b.Fatal("the query selects no node of the catalog, so the benchmark measures nothing")
		}
		b.Run(fmt.Sprintf("%gMB", mb), func(b *testing.B) {
			b.SetBytes(int64(mb * 1e6))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				q.Select(doc)
			}
			perMB[mb] = float64(b.Elapsed().Nanoseconds()) / float64(b.N) / mb
		})
	}
	small, large := perMB[sizes[0]], perMB[sizes[len(sizes)-1]]
	if small > 0 && large > 4*small {
		b.Fatalf("the time for each MB is %.0f ns at %g MB and %.0f ns at %g MB: the ratio is over 4", small, sizes[0], large,
			sizes[len(sizes)-1])
	}
}
