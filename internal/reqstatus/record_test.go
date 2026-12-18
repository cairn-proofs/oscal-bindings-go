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
