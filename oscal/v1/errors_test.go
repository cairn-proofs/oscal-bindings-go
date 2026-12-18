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

package oscal

import (
	"errors"
	"fmt"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

func TestErrorsAsGivesTheErrorType(t *testing.T) {
	inner := &oscalerr.Error{
		Category:   oscalerr.ErrParse,
		Entries:    []oscalerr.Failure{{Location: "$['catalog']", Message: "bad", ConstraintID: "c1"}},
		Incomplete: true,
		Limit:      "depth",
	}
	err := fmt.Errorf("context: %w", inner)

	var got *Error
	if !errors.As(err, &got) {
		t.Fatal("errors.As to *oscal.Error failed")
	}
	if got != inner {
		t.Error("errors.As gave another error value")
	}
	if got.Limit != "depth" || !got.Incomplete || len(got.Entries) != 1 || got.Entries[0].ConstraintID != "c1" {
		t.Errorf("the fields of the error changed: %+v", got)
	}
	if !errors.Is(err, ErrParse) {
		t.Error("errors.Is(err, oscal.ErrParse) = false, want true")
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("errors.Is(err, oscal.ErrNotFound) = true, want false")
	}
}
