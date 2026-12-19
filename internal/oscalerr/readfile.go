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

package oscalerr

import (
	"errors"
	"io/fs"
	"os"
)

// ReadFile reads the file at path. A path that the platform reports as missing gives a not-found error [ERR-006]. Each
// other failure gives a read error [ERR-012]. The message of both errors names the path, and the error is an *Error.
// The file-path parse operations of the JSON and the YAML packages call ReadFile, so both formats map the errors of the
// platform in the same way.
func ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, NewNotFound(path, err)
		}
		return nil, NewReadError(path, err)
	}
	return data, nil
}
