package x

import "testing"

// TestSkips calls Skip in a subtest.
//
//spec:proves SRF-021.01
func TestSkips(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		t.Skip("no")
	})
}

// TestSkipf calls Skipf.
//
//spec:proves SRF-021.01
func TestSkipf(t *testing.T) { t.Skipf("no %d", 1) }

// TestSkipNow calls SkipNow.
//
//spec:proves SRF-021.01
func TestSkipNow(t *testing.T) { t.SkipNow() }

// TestNoSkip has no call of Skip.
//
//spec:proves SRF-021.01
func TestNoSkip(t *testing.T) {}
