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

// Command bench measures the parse, the validity check and the serialization of this binding, for time and for memory.
//
// The inputs are documents of the corpus of the pinned spec artifact, and the NIST SP 800-53 rev5 catalog (10.4 MB), which
// nist.go pins by commit and by hash. So each run measures the same bytes. Each case checks its own outcome before it is
// timed: a valid input must parse, and an invalid input must give an *oscal.Error. A case that does the wrong thing fails
// the run, so a number never describes the wrong work.
//
// Measures for each case:
//
//  1. Time: the median time of one operation, from many samples. Each sample is one batch of operations. The column
//     "±%" is the relative standard deviation of the samples.
//  2. Allocated: the bytes that one operation allocates. This number is stable between runs, so it is the best signal
//     for a small regression.
//  3. Retained: the heap bytes that one parsed document keeps alive after a garbage collection. For the parse of valid
//     input only.
//
// Usage:
//
//	go run ./internal/cmd/bench                          Print the results as Markdown.
//	go run ./internal/cmd/bench -json tmp/bench.json     Also write the results as JSON.
//	go run ./internal/cmd/bench -baseline tmp/base.json  Add the change from a saved run to each row.
//	go run ./internal/cmd/bench -quick                   A short run, to check that the command works. Not for numbers.
//
// To measure a change: run with -json on main, switch to the branch, and run again with -baseline. Run both on the same
// machine with nothing else busy. Time moves with the machine, so compare a time only with a run from the same machine.
// The allocation numbers do not move with the machine.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"

	"github.com/cairn-proofs/oscal-bindings-go/internal/constraint"
	"github.com/cairn-proofs/oscal-bindings-go/internal/jsontree"
	"github.com/cairn-proofs/oscal-bindings-go/internal/nistcatalog"
	"github.com/cairn-proofs/oscal-bindings-go/internal/schemacheck"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// validDocs are the documents of the corpus of the eight document types, and the smallest valid document.
var validDocs = []string{
	"minimal-catalog", "mapping-collection", "profile", "component-definition", "assessment-plan",
	"plan-of-action-and-milestones", "assessment-results", "catalog", "system-security-plan",
}

// invalidDocs are the documents of the corpus that Parse must reject, from the cheapest failure to the most expensive one.
var invalidDocs = []string{
	"not-json", "invalid-utf8", "unknown-root", "missing-required-field", "two-failures", "many-failures",
}

// Group names the table that a result belongs to.
type Group string

const (
	groupParse     Group = "Parse, valid input"
	groupValid     Group = "Valid, valid input"
	groupSerialize Group = "Serialize, valid input"
	groupInvalid   Group = "Parse, invalid input"
	groupStages    Group = "Stages of the parse of the NIST catalog"
)

// Result is the measure of one case.
type Result struct {
	// ID is the stable key of the case, used to match a run with a baseline.
	ID    string `json:"id"`
	Group Group  `json:"group"`
	Name  string `json:"name"`
	// Bytes is the size of the input, or of the output for Serialize.
	Bytes int `json:"bytes"`
	// MedianUs is the median time of one operation, in microseconds.
	MedianUs float64 `json:"medianUs"`
	// RsdPct is the relative standard deviation of the samples, in percent.
	RsdPct float64 `json:"rsdPct"`
	// AllocatedBytes is the heap bytes that one operation allocates.
	AllocatedBytes float64 `json:"allocatedBytes"`
	// RetainedBytes is the heap bytes that one result keeps alive. Only for the parse of valid input.
	RetainedBytes *int64 `json:"retainedBytes,omitempty"`
}

// Report is the output of one run.
type Report struct {
	Version     int      `json:"version"`
	GeneratedAt string   `json:"generatedAt"`
	Environment Env      `json:"environment"`
	Settings    Settings `json:"settings"`
	PeakSys     uint64   `json:"peakSysBytes"`
	Results     []Result `json:"results"`
}

// Env describes the machine and the inputs of a run.
type Env struct {
	Go           string `json:"go"`
	Platform     string `json:"platform"`
	CPU          string `json:"cpu"`
	SpecArtifact string `json:"specArtifact"`
	NISTCatalog  string `json:"nistCatalog"`
}

// Settings are the sampling settings of a run.
type Settings struct {
	Samples  int `json:"samples"`
	SampleMs int `json:"sampleMs"`
}

// benchCase is one case. check runs once before the timing.
type benchCase struct {
	id, name string
	group    Group
	bytes    int
	check    func() error
	op       func()
	// retain, when not nil, makes one result that the case keeps alive, to measure the retained heap.
	retain func() any
}

func main() {
	jsonOut := flag.String("json", "", "write the results as JSON to this file")
	baselinePath := flag.String("baseline", "", "compare with the JSON results of an earlier run")
	quick := flag.Bool("quick", false, "a short run to check the command, not for numbers")
	flag.Parse()
	if err := run(*jsonOut, *baselinePath, *quick); err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
}

func run(jsonOut, baselinePath string, quick bool) error {
	settings := Settings{Samples: 7, SampleMs: 200}
	if quick {
		settings = Settings{Samples: 1, SampleMs: 1}
	}
	src, err := specartifact.Pinned()
	if err != nil {
		return err
	}
	archive, err := src.Open()
	if err != nil {
		return err
	}
	corpus := "corpus/" + specpin.Release() + "/documents/"
	read := func(dir, name string) ([]byte, error) { return fs.ReadFile(archive, corpus+dir+"/"+name+".json") }
	nist, err := nistcatalog.Bytes()
	if err != nil {
		return err
	}

	cases, err := buildCases(read, nist)
	if err != nil {
		return err
	}
	var baseline map[string]Result
	if baselinePath != "" {
		if baseline, err = loadBaseline(baselinePath); err != nil {
			return err
		}
	}

	report := Report{
		Version:     1,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Environment: Env{
			Go: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH, CPU: cpuName(),
			SpecArtifact: specpin.Version, NISTCatalog: nistcatalog.Commit,
		},
		Settings: settings,
	}
	order := []Group{groupParse, groupValid, groupSerialize, groupInvalid, groupStages}
	slices.SortStableFunc(cases, func(a, b benchCase) int { return slices.Index(order, a.group) - slices.Index(order, b.group) })
	for _, c := range cases {
		if err := c.check(); err != nil {
			return fmt.Errorf("case %q: %w", c.id, err)
		}
		fmt.Fprintf(os.Stderr, "measuring %s\n", c.id)
		report.Results = append(report.Results, measure(c, settings))
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	report.PeakSys = ms.Sys

	w := bufio.NewWriter(os.Stdout)
	printMarkdown(w, report, baseline)
	if err := w.Flush(); err != nil {
		return err
	}
	if jsonOut != "" {
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(jsonOut, append(data, '\n'), 0o644)
	}
	return nil
}

// buildCases makes the cases of the document groups and of the stages.
func buildCases(read func(dir, name string) ([]byte, error), nist []byte) ([]benchCase, error) {
	type input struct {
		name string
		data []byte
	}
	var valid []input
	for _, n := range validDocs {
		data, err := read("valid", n)
		if err != nil {
			return nil, err
		}
		valid = append(valid, input{n, data})
	}
	valid = append(valid, input{"NIST SP 800-53 rev5 catalog", nist})

	var cases []benchCase
	for _, in := range valid {
		in := in
		parseOK := func() error {
			_, err := oscal.Parse(in.data)
			return err
		}
		cases = append(cases,
			benchCase{
				id: "parse/" + in.name, name: in.name, group: groupParse, bytes: len(in.data), check: parseOK,
				op:     func() { _, _ = oscal.Parse(in.data) },
				retain: func() any { d, _ := oscal.Parse(in.data); return d },
			},
			benchCase{
				id: "valid/" + in.name, name: in.name, group: groupValid, bytes: len(in.data),
				check: func() error {
					if !oscal.Valid(in.data) {
						return errors.New("oscal.Valid reports false for a valid document")
					}
					return nil
				},
				op: func() { _ = oscal.Valid(in.data) },
			})
		doc, err := oscal.Parse(in.data)
		if err != nil {
			return nil, fmt.Errorf("%s does not parse: %w", in.name, err)
		}
		out, err := oscal.Serialize(doc, oscal.Compact())
		if err != nil {
			return nil, err
		}
		cases = append(cases, benchCase{
			id: "serialize/" + in.name, name: in.name, group: groupSerialize, bytes: len(out),
			check: func() error { _, err := oscal.Serialize(doc, oscal.Compact()); return err },
			op:    func() { _, _ = oscal.Serialize(doc, oscal.Compact()) },
		})
	}

	for _, n := range invalidDocs {
		data, err := read("invalid", n)
		if err != nil {
			return nil, err
		}
		n := n
		cases = append(cases, benchCase{
			id: "invalid/" + n, name: n, group: groupInvalid, bytes: len(data),
			check: func() error {
				_, err := oscal.Parse(data)
				var e *oscal.Error
				if !errors.As(err, &e) {
					return fmt.Errorf("oscal.Parse gives %v, want an *oscal.Error", err)
				}
				return nil
			},
			op: func() { _, _ = oscal.Parse(data) },
		})
	}

	// The stages run on the tree that the first stage makes, as the parse path does.
	var tree jsontree.Value
	stageTree := func() jsontree.Value {
		if tree == nil {
			t, err := jsontree.Parse(nist)
			if err != nil {
				panic(err)
			}
			tree = t
		}
		return tree
	}
	entries := constraint.Entries()
	cases = append(cases,
		benchCase{
			id: "stage/read", name: "read the bytes into a tree", group: groupStages, bytes: len(nist),
			check: func() error { _, err := jsontree.Parse(nist); return err },
			op:    func() { _, _ = jsontree.Parse(nist) },
		},
		benchCase{
			id: "stage/schema", name: "check the tree against the schema", group: groupStages, bytes: len(nist),
			check: func() error { return schemacheck.Check(stageTree()) },
			op:    func() { _ = schemacheck.Check(stageTree()) },
		},
		benchCase{
			id: "stage/constraints", name: "check the tree against the manifest", group: groupStages, bytes: len(nist),
			check: func() error {
				res, err := constraint.Default.Check(entries, stageTree(), constraint.Limits{Work: math.MaxInt64, Failures: constraint.FailureLimit})
				if err == nil && len(res.Failures) != 0 {
					err = fmt.Errorf("the NIST catalog gives %d constraint failures, want none", len(res.Failures))
				}
				return err
			},
			op: func() {
				_, _ = constraint.Default.Check(entries, stageTree(), constraint.Limits{Work: math.MaxInt64, Failures: constraint.FailureLimit})
			},
		})
	return cases, nil
}

// measure times and counts the allocations of one case, and measures the retained heap when the case has retain.
func measure(c benchCase, s Settings) Result {
	// Warm up once, and learn the size of a batch that takes about SampleMs.
	start := time.Now()
	c.op()
	perOp := time.Since(start)
	batch := max(1, int(time.Duration(s.SampleMs)*time.Millisecond/max(perOp, time.Nanosecond)))

	times := make([]float64, 0, s.Samples)
	allocs := make([]float64, 0, s.Samples)
	var before, after runtime.MemStats
	for range s.Samples {
		runtime.GC() // Start each sample from a clean heap, so a collection in the middle is rare.
		runtime.ReadMemStats(&before)
		t0 := time.Now()
		for range batch {
			c.op()
		}
		elapsed := time.Since(t0)
		runtime.ReadMemStats(&after)
		times = append(times, float64(elapsed.Microseconds())/float64(batch))
		allocs = append(allocs, float64(after.TotalAlloc-before.TotalAlloc)/float64(batch))
	}
	r := Result{
		ID: c.id, Group: c.group, Name: c.name, Bytes: c.bytes,
		MedianUs: median(times), RsdPct: rsd(times), AllocatedBytes: median(allocs),
	}
	if c.retain != nil {
		heap := func() int64 {
			runtime.GC()
			runtime.GC() // The second collection frees what the sweep of the first one left.
			runtime.ReadMemStats(&after)
			return int64(after.HeapAlloc)
		}
		base := heap()
		kept := c.retain()
		n := heap() - base
		runtime.KeepAlive(kept)
		r.RetainedBytes = &n
	}
	return r
}

func median(xs []float64) float64 {
	s := slices.Clone(xs)
	slices.Sort(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// rsd is the relative standard deviation of xs, in percent.
func rsd(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	var sum float64
	for _, x := range xs {
		sum += x
	}
	mean := sum / float64(len(xs))
	var sq float64
	for _, x := range xs {
		sq += (x - mean) * (x - mean)
	}
	return math.Sqrt(sq/float64(len(xs)-1)) / mean * 100
}

func loadBaseline(path string) (map[string]Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r Report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	m := make(map[string]Result, len(r.Results))
	for _, x := range r.Results {
		m[x.ID] = x
	}
	return m, nil
}

// cpuName reads the model name of the first CPU from /proc/cpuinfo, and gives "unknown" when it cannot.
func cpuName() string {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return "unknown"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "model name" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}

func ms(us float64) string {
	if us >= 1000 {
		return fmt.Sprintf("%.1f ms", us/1000)
	}
	return fmt.Sprintf("%.0f µs", us)
}

func bytesText(n float64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", n/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", n/(1<<10))
	}
	return fmt.Sprintf("%.0f B", n)
}

func change(now, then float64) string {
	if then == 0 {
		return "-"
	}
	return fmt.Sprintf("%+.1f%%", (now-then)/then*100)
}

func printMarkdown(w *bufio.Writer, r Report, baseline map[string]Result) {
	fmt.Fprintf(w, "Go %s on %s, %s. Spec artifact %s. NIST catalog at commit %s.\n", r.Environment.Go, r.Environment.Platform,
		r.Environment.CPU, r.Environment.SpecArtifact, r.Environment.NISTCatalog[:12])
	fmt.Fprintf(w, "%d samples of about %d ms. Peak memory from the system: %s.\n\n", r.Settings.Samples, r.Settings.SampleMs,
		bytesText(float64(r.PeakSys)))
	var last Group
	for _, x := range r.Results {
		if x.Group != last {
			if last != "" {
				fmt.Fprintln(w)
			}
			last = x.Group
			fmt.Fprintf(w, "### %s\n\n| Case | Input | Time | ±%% | Allocated | Retained |", x.Group)
			if baseline != nil {
				fmt.Fprint(w, " Time vs base | Allocated vs base |")
			}
			fmt.Fprint(w, "\n|---|---:|---:|---:|---:|---:|")
			if baseline != nil {
				fmt.Fprint(w, "---:|---:|")
			}
			fmt.Fprintln(w)
		}
		retained := "-"
		if x.RetainedBytes != nil {
			retained = bytesText(float64(*x.RetainedBytes))
		}
		fmt.Fprintf(w, "| %s | %s | %s | %.0f | %s | %s |", x.Name, bytesText(float64(x.Bytes)), ms(x.MedianUs), x.RsdPct,
			bytesText(x.AllocatedBytes), retained)
		if baseline != nil {
			if b, ok := baseline[x.ID]; ok {
				fmt.Fprintf(w, " %s | %s |", change(x.MedianUs, b.MedianUs), change(x.AllocatedBytes, b.AllocatedBytes))
			} else {
				fmt.Fprint(w, " new | new |")
			}
		}
		fmt.Fprintln(w)
	}
}
