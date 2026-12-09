package constraint

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/benchdoc"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
)

// checkBudget is the time that one call of Default.Check can take on a generated catalog of 10 MB. It is the budget of
// internal/query. The first run measured 3.6 s on an Intel Core Ultra 7 165H with Go 1.27.4. The catalog fails some
// constraints, so the time is the time of the path with failures.
const checkBudget = 30 * time.Second // measured: 3.6 s

// nestedBudget is the time that one call of Run can take on the document of [CEV-007.02]. The run stops at the work
// limit. The first run measured 0.11 s on the machine above.
const nestedBudget = 10 * time.Second // measured: 0.11 s

// withinBudget runs the step b.N times, and fails the benchmark when one run takes longer than the budget. It is a copy of
// the helper of internal/query/bench_test.go, which is in a test file of another package.
func withinBudget(b *testing.B, budget time.Duration, step func()) {
	b.Helper()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		step()
		if elapsed := time.Since(start); elapsed > budget {
			b.Fatalf("a run took %v, and the budget is %v", elapsed, budget)
		}
	}
}

// BenchmarkCheck runs Default.Check on a generated catalog of 10 MB, with no limit on the work.
func BenchmarkCheck(b *testing.B) {
	catalog, err := jsontree.Parse(benchdoc.Catalog(10_000_000))
	if err != nil {
		b.Fatal(err)
	}
	entries := Entries()
	b.ReportAllocs()
	b.ResetTimer()
	withinBudget(b, checkBudget, func() {
		res, err := Default.Check(entries, catalog, Limits{Work: math.MaxInt64, Failures: FailureLimit})
		if err != nil {
			b.Fatal(err)
		}
		if len(res.Failures) == 0 {
			b.Fatal("the generated catalog gives no failure, so the benchmark does not time the path with failures")
		}
	})
}

// BenchmarkNested runs Run on the document of [CEV-007.02]: controls nested as deep as the reader accepts. The run stops
// at the work limit.
func BenchmarkNested(b *testing.B) {
	parts := nameAndProse(2000)
	depth := 400
	for {
		if _, err := jsontree.Parse([]byte(nestedControlsDoc(depth+1, parts))); err != nil {
			break
		}
		depth++
	}
	root, err := jsontree.Parse([]byte(nestedControlsDoc(depth, parts)))
	if err != nil {
		b.Fatal(err)
	}
	entries := Entries()
	b.ReportAllocs()
	b.ResetTimer()
	withinBudget(b, nestedBudget, func() {
		if _, err := Run(Default, entries, root); err == nil {
			b.Fatal("Run did not stop at the work limit")
		}
	})
}

// countNodes returns the number of nodes of the tree.
func countNodes(root jsontree.Value) int {
	n := 0
	jsontree.Walk(root, func(jsontree.Path, jsontree.Value) { n++ })
	return n
}

// TestMeasureTheWork measures the work of the documents of the table of design decision 10 with the units of [CEV-007].
// It logs the count of the units, the work for each node and the time. Run it with -v. It fails when the catalog of
// 10 MB has more than 1,000 units for each node. The measures are in the comment of WorkPerNode.
func TestMeasureTheWork(t *testing.T) {
	if testing.Short() {
		t.Skip("a measure")
	}
	docs := []struct {
		name string
		doc  func() jsontree.Value
	}{
		{"catalog of 10 MB", func() jsontree.Value { return tree(t, string(benchdoc.Catalog(10_000_000))) }},
		{"3 nested controls, 2,000 parts", func() jsontree.Value { return tree(t, nestedControlsDoc(3, nameAndProse(2000))) }},
		{"80 nested controls, 2,000 parts", func() jsontree.Value { return tree(t, nestedControlsDoc(80, nameAndProse(2000))) }},
		{"400 nested controls, 2,000 parts", func() jsontree.Value { return tree(t, nestedControlsDoc(400, nameAndProse(2000))) }},
		{"400 nested controls, 20,000 parts", func() jsontree.Value { return tree(t, nestedControlsDoc(400, nameAndProse(20_000))) }},
	}
	for _, d := range docs {
		root := d.doc()
		nodes := countNodes(root)
		start := time.Now()
		_, units, err := check(Entries(), root, Limits{Work: math.MaxInt64, Failures: math.MaxInt32})
		elapsed := time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
		perNode := float64(units) / float64(nodes)
		t.Logf("%-36s nodes %9d  units %12d  units/node %7.0f  time %8.2f s  %5.1f ns/unit", d.name, nodes, units, perNode,
			elapsed.Seconds(), float64(elapsed.Nanoseconds())/float64(units))
		if strings.HasPrefix(d.name, "catalog") && perNode > 1000 {
			t.Errorf("the catalog of 10 MB has %.0f units for each node, want at most 1000: ask the owner", perNode)
		}
	}
}
