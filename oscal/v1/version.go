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

import "github.com/cairn-proofs/oscal-bindings-go/internal/specpin"

// SpecArtifactVersion is the version of the pinned spec artifact archive. It holds the text of the file VERSION of
// that archive, with no "v" prefix and no archive hash. [OSCALRelease] is the OSCAL release of the same artifact.
const SpecArtifactVersion = specpin.Version
