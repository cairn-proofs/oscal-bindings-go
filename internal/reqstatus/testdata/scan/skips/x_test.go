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
