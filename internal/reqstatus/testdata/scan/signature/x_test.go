package x

import "testing"

// TestBenchmark has the wrong parameter type.
//
//spec:proves SRF-021.01
func TestBenchmark(b *testing.B) {}

// TestNoParameter has no parameter.
//
//spec:proves SRF-021.01
func TestNoParameter() {}

// TestTwo has two parameters.
//
//spec:proves SRF-021.01
func TestTwo(t *testing.T, n int) {}
