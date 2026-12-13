package reqstatus

import (
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

// TestRecordStatuses checks that each status in the member requirements of openspec/traceability.json is the status
// that the evidence gives, and that each directive of a test of the module follows the fixed form. The check reads
// files only, so a run of this test alone gives the same result as a run of all tests [RST-004].
//
// To repair a failure, run "go run ./internal/cmd/reqstatus", and then the binding checker with --write. The text of
// the failure says so.
//
//spec:proves SRF-016.01
func TestRecordStatuses(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	in, problems, err := Load(archive, "../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
	if err := Compare(in.Recorded, Derive(in)); err != nil {
		t.Error(err)
	}
}
