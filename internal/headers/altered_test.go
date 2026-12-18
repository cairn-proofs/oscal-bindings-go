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

// Feature: license-headers, Property 3: An altered header is rejected and left alone
//
// For all styles, bodies and mutations, with z = mutation(Render(style)) + "\n" + body, Check(z, style) is false and
// Fix(z, style) returns z unchanged with status Altered.
//
// Validates: Requirements 1.2, 3.5
func TestProperty3AlteredHeaderRejected(t *testing.T) {
	property := func(c mutationCase) bool {
		z := c.Content()
		if Check(z, c.Style) {
			return false
		}
		got, status := Fix(z, c.Style)
		return got == z && status == Altered
	}
	if err := quick.Check(property, propertyConfig); err != nil {
		t.Error(err)
	}
}
