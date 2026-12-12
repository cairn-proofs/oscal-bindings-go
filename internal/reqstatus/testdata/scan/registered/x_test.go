package x

import "testing"

// TestRecordRepeatsThePin checks the pin.
//
//spec:proves SRF-021.01 PRS-024.01
func TestRecordRepeatsThePin(t *testing.T) {}

// TestUpper is a test whose name continues with a character that is not a lowercase letter.
//
//spec:proves SRF-021.01
func Test_upper(t *testing.T) {}

// TestUnnamed has a parameter with no name.
//
//spec:proves PRS-024.01
func Test(*testing.T) {}
