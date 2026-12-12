package x

import "testing"

// helper is not a test function.
//
//spec:proves SRF-021.01
func helper(t *testing.T) {}

// TestWithMethod is a method, and go test does not run it.
//
//spec:proves SRF-021.01
func (s S) TestMethod(t *testing.T) {}

type S struct{}

// TestLowercase continues with a lowercase letter, so go test does not run it.
//
//spec:proves SRF-021.01
func Testlower(t *testing.T) {}

//spec:proves SRF-021.01

// TestDetached has a directive in a comment that is not its doc comment.
func TestDetached(t *testing.T) {
	//spec:proves SRF-021.01
}
