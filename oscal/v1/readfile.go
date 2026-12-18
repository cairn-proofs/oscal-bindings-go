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
	"io/fs"
	"os"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// readFile reads the file at path. A path that the platform reports as missing gives a not-found error [ERR-006]. Each
// other failure gives a read error [ERR-012]. The message of both errors names the path. The file-path parse operations
// call readFile.
func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, oscalerr.NewNotFound(path, err)
		}
		return nil, oscalerr.NewReadError(path, err)
	}
	return data, nil
}
