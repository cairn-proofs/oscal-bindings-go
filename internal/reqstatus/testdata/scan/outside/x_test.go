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
