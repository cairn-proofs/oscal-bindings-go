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

package followup_test

import (
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/followup"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
	oscal "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"
)

// TestEachListedDocumentWaitsForItsIssue fails when a listed document gives its expected result. Such a document no
// longer waits for its issue, and its entry must leave followup.Documents.
func TestEachListedDocumentWaitsForItsIssue(t *testing.T) {
	source, err := specartifact.Pinned()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	for name, issue := range followup.Documents {
		data, err := fs.ReadFile(archive, path.Join("corpus", specpin.Release(), name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		_, parseErr := oscal.Parse(data)
		switch valid := strings.HasPrefix(name, "documents/valid/"); {
		case valid && parseErr == nil:
			t.Errorf("%s parses: remove it from Documents, because issue #%d gave the expected result", name, issue)
		case !valid && parseErr != nil:
			t.Errorf("%s gives an error: remove it from Documents, because issue #%d gave the expected result", name, issue)
		}
	}
}
