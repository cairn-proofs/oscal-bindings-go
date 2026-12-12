package x

import "testing"

// TestOther is a test with no directive, and a comment that only looks like one.
//
// //spec:proves SRF-021.01
// spec:proves SRF-021.01
//
//spec:provesSRF-021.01x
func TestOther(t *testing.T) {}
