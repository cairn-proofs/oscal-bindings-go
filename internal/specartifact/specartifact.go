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

// Package specartifact gives read access to the files of the pinned spec artifact archive.
//
// At each use, the package calculates the sha256 of the archive bytes and compares it with the pin. It reads files
// only from the bytes that it checked. It never extracts the archive to disk.
package specartifact

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing/fstest"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specpin"
)

// maxArchiveBytes limits the size of a download and of the expanded archive.
const maxArchiveBytes = 64 << 20

// Source describes where an archive comes from and which hash it must have.
type Source struct {
	// URL is the download URL of the release archive.
	URL string
	// SHA256 is the expected hash of the archive, as lower-case hexadecimal text.
	SHA256 string
	// CacheDir is the directory that holds the cached archive.
	CacheDir string
	// Client downloads the archive. When Client is nil, http.DefaultClient is used.
	Client *http.Client
}

// Pinned returns the source of the pinned archive, with the user cache directory.
func Pinned() (Source, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return Source{}, fmt.Errorf("specartifact: find the user cache directory: %w", err)
	}
	return Source{
		URL:      specpin.ArchiveURL,
		SHA256:   specpin.SHA256,
		CacheDir: filepath.Join(base, "oscal-bindings-go"),
	}, nil
}

// CachePath returns the path of the cached archive.
func (s Source) CachePath() string {
	return filepath.Join(s.CacheDir, s.SHA256+".tar.gz")
}

// Ensure makes sure that the cache holds an archive with the pinned hash. It downloads the archive only when the
// cache file is missing. It returns the cache path and the checked archive bytes. When the hash is wrong, it returns an
// error that names both hashes and returns no bytes.
func (s Source) Ensure() (cachePath string, data []byte, err error) {
	cachePath = s.CachePath()
	data, err = os.ReadFile(cachePath)
	switch {
	case err == nil:
		if err := s.check(data, "cached archive "+cachePath); err != nil {
			return "", nil, err
		}
		return cachePath, data, nil
	case !errors.Is(err, fs.ErrNotExist):
		return "", nil, fmt.Errorf("specartifact: read cache file %s: %w", cachePath, err)
	}

	data, err = s.download()
	if err != nil {
		return "", nil, err
	}
	if err := s.check(data, "downloaded archive "+s.URL); err != nil {
		return "", nil, err
	}
	if err := writeAtomic(cachePath, data); err != nil {
		return "", nil, err
	}
	return cachePath, data, nil
}

// Open returns the files of the checked archive. The root of the result is the top-level directory of the archive.
func (s Source) Open() (fs.FS, error) {
	_, data, err := s.Ensure()
	if err != nil {
		return nil, err
	}
	return Expand(data)
}

func (s Source) check(data []byte, what string) error {
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != s.SHA256 {
		return fmt.Errorf("specartifact: %s has the wrong sha256: expected %s, actual %s", what, s.SHA256, got)
	}
	return nil
}

func (s Source) download() ([]byte, error) {
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Get(s.URL)
	if err != nil {
		return nil, fmt.Errorf("specartifact: download %s (cache path %s): %w", s.URL, s.CachePath(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("specartifact: download %s (cache path %s): status %s", s.URL, s.CachePath(), resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArchiveBytes+1))
	if err != nil {
		return nil, fmt.Errorf("specartifact: download %s: %w", s.URL, err)
	}
	if len(data) > maxArchiveBytes {
		return nil, fmt.Errorf("specartifact: download %s: more than %d bytes", s.URL, maxArchiveBytes)
	}
	return data, nil
}

func writeAtomic(target string, data []byte) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("specartifact: create cache directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return fmt.Errorf("specartifact: create temporary file: %w", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("specartifact: write temporary file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("specartifact: close temporary file: %w", err)
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return fmt.Errorf("specartifact: move archive into the cache: %w", err)
	}
	return nil
}

// Expand reads a .tar.gz archive from bytes into memory. The archive must have one top-level directory and only
// regular files and directories. The root of the result is the top-level directory.
func Expand(data []byte) (fs.FS, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("specartifact: read gzip: %w", err)
	}
	tr := tar.NewReader(io.LimitReader(gz, maxArchiveBytes))
	files := fstest.MapFS{}
	top := ""
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("specartifact: read tar: %w", err)
		}
		if hdr.Typeflag == tar.TypeXGlobalHeader {
			// The pax global header of "git archive" holds the commit ID. It is not a file.
			continue
		}
		name := path.Clean(strings.TrimSuffix(hdr.Name, "/"))
		if path.IsAbs(name) || name == ".." || strings.HasPrefix(name, "../") || name == "." {
			return nil, fmt.Errorf("specartifact: archive entry %q has an unsafe path", hdr.Name)
		}
		first, rest, _ := strings.Cut(name, "/")
		if top == "" {
			top = first
		} else if first != top {
			return nil, fmt.Errorf("specartifact: archive has more than one top-level entry: %q and %q", top, first)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			continue
		case tar.TypeReg:
			if rest == "" {
				return nil, fmt.Errorf("specartifact: archive entry %q is a file at the top level", hdr.Name)
			}
			body, err := io.ReadAll(tr)
			if err != nil {
				return nil, fmt.Errorf("specartifact: read archive entry %q: %w", hdr.Name, err)
			}
			files[rest] = &fstest.MapFile{Data: body, Mode: 0o444}
		default:
			return nil, fmt.Errorf("specartifact: archive entry %q has the unsupported type %q", hdr.Name, hdr.Typeflag)
		}
	}
	if top == "" {
		return nil, errors.New("specartifact: archive is empty")
	}
	return files, nil
}
