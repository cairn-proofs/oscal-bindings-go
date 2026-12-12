//go:build race

package x

import "testing"

// TestRace is built only with the tag race.
//
//spec:proves SRF-021.01
func TestRace(t *testing.T) {}
