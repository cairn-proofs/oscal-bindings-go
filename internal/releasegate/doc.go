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

// Package releasegate holds the test that checks the release pipeline of this repository [SRF-022]. It has no code of
// its own: the test reads .github/workflows/release.yml and .github/workflows/build.yml as text and checks that the
// pipeline publishes an artifact only after a conformance run of the pinned corpus on the tagged commit.
package releasegate
