// Copyright 2026 Always August, LLC
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package query

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/nistcatalog"
)

// budget is the time that each step of BenchmarkManifest can take on the NIST catalog of 10 MB [QRY-008]. It is 10 times
// the time of the slowest step, rounded up to a whole second. A slow runner then does not fail the benchmark, and an
// engine that repeats work does. Measured on an Intel Core Ultra 7 165H with Go 1.27.4, with the step times:
//
//	separate  0.55 s
//	union     0.02 s
//	entries   1.13 s  (the slowest: 10 times 1.13 s, rounded up, is 12 s)
const budget = 12 * time.Second // measured: 1.13 s for the slowest step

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

// BenchmarkManifest runs the queries of the manifest on the NIST SP 800-53 rev5 catalog of 10 MB, in the three steps of
// design decision 7.
func BenchmarkManifest(b *testing.B) {
	entries := loadManifest(b)
	data, err := nistcatalog.Bytes()
	if err != nil {
		b.Fatal(err)
	}
	catalog, err := jsontree.Parse(data)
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

// BenchmarkScaling runs one query on the NIST SP 800-53 rev5 catalog at four sizes: the first groups of it, in proportion
// 1/8, 1/4, 1/2 and all. The time is linear when the time for each MB is about the same for all four. The benchmark fails
// when the time for each MB at the largest size is over 4 times the time for each MB at the smallest size.
func BenchmarkScaling(b *testing.B) {
	q, err := Compile(scalingQuery)
	if err != nil {
		b.Fatal(err)
	}
	docs, err := nistcatalog.Scaled(0.125, 0.25, 0.5, 1)
	if err != nil {
		b.Fatal(err)
	}
	var perMB []float64 // nanoseconds for each MB
	var sizes []float64
	for _, data := range docs {
		mb := float64(len(data)) / 1e6
		doc, err := jsontree.Parse(data)
		if err != nil {
			b.Fatal(err)
		}
		if len(q.Select(doc)) == 0 {
			b.Fatal("the query selects no node of the catalog, so the benchmark measures nothing")
		}
		b.Run(fmt.Sprintf("%.1fMB", mb), func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				q.Select(doc)
			}
			perMB = append(perMB, float64(b.Elapsed().Nanoseconds())/float64(b.N)/mb)
			sizes = append(sizes, mb)
		})
	}
	if len(perMB) == len(docs) && perMB[len(perMB)-1] > 4*perMB[0] {
		b.Fatalf("the time for each MB is %.0f ns at %.1f MB and %.0f ns at %.1f MB: the ratio is over 4", perMB[0], sizes[0],
			perMB[len(perMB)-1], sizes[len(sizes)-1])
	}
}
