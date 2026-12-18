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

// Command gen writes the Go model types of the pinned OSCAL release to oscal/v1/models_gen.go.
//
// With -check, it runs the generator to memory and compares the output with the committed file. It writes no file.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cairn-proofs/oscal-bindings-go/internal/gen"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// outputPath is the generated file, relative to the module root.
const outputPath = "oscal/v1/models_gen.go"

func main() {
	check := flag.Bool("check", false, "compare the generator output with the committed file, and write nothing")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run(check bool) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	src, err := specartifact.Pinned()
	if err != nil {
		return err
	}
	fsys, err := src.Open()
	if err != nil {
		return err
	}
	release := specpin.Release()
	in, err := gen.ReadInputs(fsys, release)
	if err != nil {
		return err
	}
	output, err := gen.Generate(in, release)
	if err != nil {
		return err
	}
	target := filepath.Join(root, filepath.FromSlash(outputPath))
	if check {
		committed, err := os.ReadFile(target)
		if err != nil {
			return fmt.Errorf("read %s: %w", outputPath, err)
		}
		if !bytes.Equal(committed, output) {
			return fmt.Errorf("%s is different from the generator output. Run \"go generate ./oscal/v1\" and commit the file", outputPath)
		}
		return nil
	}
	return writeAtomic(target, output)
}

// writeAtomic writes data to a temporary file in the directory of target, then renames the file. Thus a failed run does
// not change the target.
func writeAtomic(target string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(target), ".gen-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

// moduleRoot finds the directory with go.mod, from the working directory upward.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod in the working directory or above")
		}
		dir = parent
	}
}
