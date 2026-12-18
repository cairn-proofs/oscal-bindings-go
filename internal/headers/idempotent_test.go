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

package headers

import (
	"testing"
	"testing/quick"
)

// Feature: license-headers, Property 2: Fix is idempotent
//
// For all styles, shebangs and bodies, with x = shebang + body, Fix(Fix(x, style), style) equals Fix(x, style), and the
// second call reports Unchanged. The same holds for the content after Fix, which is the start of every further run.
//
// Validates: Requirements 3.4
func TestProperty2FixIdempotent(t *testing.T) {
	// idempotent reports whether a second Fix of content leaves the result of the first Fix as it was.
	idempotent := func(content string, style Style) bool {
		once, _ := Fix(content, style)
		twice, status := Fix(once, style)
		return twice == once && status == Unchanged
	}
	property := func(c fixCase) bool {
		x := c.Content()
		if !idempotent(x, c.Style) {
			return false
		}
		y, _ := Fix(x, c.Style)
		return idempotent(y, c.Style)
	}
	if err := quick.Check(property, propertyConfig); err != nil {
		t.Error(err)
	}
}
