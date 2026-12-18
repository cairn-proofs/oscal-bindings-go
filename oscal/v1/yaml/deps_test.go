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

package yaml_test

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// oscalPackage is the import path of the package that must not link the YAML library.
const oscalPackage = "github.com/cairn-proofs/oscal-bindings-go/oscal/v1"

// TestOscalLinksNoYAMLParser proves that a program that imports oscal/v1 only has no package of the module
// go.yaml.in/yaml/v4 in its build [ROP-012.06]. The test lists the dependencies of oscal/v1 with the go tool, so it
// needs the go command on the path, as the other tests of the repository do.
func TestOscalLinksNoYAMLParser(t *testing.T) { // ROP-012.06
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "go", "list", "-deps", oscalPackage).Output()
	if err != nil {
		t.Fatalf("go list -deps %s: %v", oscalPackage, err)
	}
	deps := strings.Fields(string(out))
	if len(deps) == 0 {
		t.Fatal("go list gave no dependency")
	}
	for _, dep := range deps {
		if strings.HasPrefix(dep, "go.yaml.in/") {
			t.Errorf("oscal/v1 depends on %s", dep)
		}
	}
}
