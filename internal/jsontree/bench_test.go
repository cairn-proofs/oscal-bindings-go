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

package jsontree

import (
	"fmt"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/nistcatalog"
)

// BenchmarkParse reads the NIST SP 800-53 rev5 catalog at four sizes: the first groups of it, in proportion 1/8, 1/4, 1/2
// and all. The time is linear when MB/s is about the same for all four.
func BenchmarkParse(b *testing.B) {
	docs, err := nistcatalog.Scaled(0.125, 0.25, 0.5, 1)
	if err != nil {
		b.Fatal(err)
	}
	for _, doc := range docs {
		b.Run(fmt.Sprintf("%.1fMB", float64(len(doc))/1e6), func(b *testing.B) {
			if _, err := Parse(doc); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(len(doc)))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := Parse(doc); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
