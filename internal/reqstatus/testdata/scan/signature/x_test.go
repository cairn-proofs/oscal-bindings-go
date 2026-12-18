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

// TestBenchmark has the wrong parameter type.
//
//spec:proves SRF-021.01
func TestBenchmark(b *testing.B) {}

// TestNoParameter has no parameter.
//
//spec:proves SRF-021.01
func TestNoParameter() {}

// TestTwo has two parameters.
//
//spec:proves SRF-021.01
func TestTwo(t *testing.T, n int) {}
