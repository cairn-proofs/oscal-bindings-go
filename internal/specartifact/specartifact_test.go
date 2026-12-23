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

package specartifact

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func makeArchive(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "top/", Typeflag: tar.TypeDir, Mode: 0o755}); err != nil {
		t.Fatal(err)
	}
	for name, body := range entries {
		hdr := &tar.Header{Name: "top/" + name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(body))}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// server returns a source whose URL serves body, and a counter of the requests.
func server(t *testing.T, body []byte, wantHash string) (Source, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return Source{URL: srv.URL, SHA256: wantHash, CacheDir: t.TempDir(), Client: srv.Client()}, &hits
}

func TestMatchingArchiveGivesFiles(t *testing.T) { // PIN-002.01
	archive := makeArchive(t, map[string]string{"schemas/1.2.3/s.json": "{}"})
	src, _ := server(t, archive, hashOf(archive))
	fsys, err := src.Open()
	if err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(fsys, "schemas/1.2.3/s.json")
	if err != nil || string(got) != "{}" {
		t.Fatalf("ReadFile = %q, %v", got, err)
	}
}

// An archive whose bytes are not the pinned bytes, as the archive of a moved tag, fails the hash check. The error names
// both hashes, and the archive does not enter the cache. It covers PIN-002.02 and PIN-002.03.
//
//spec:proves VER-005.02
func TestDownloadedArchiveWithWrongHashFails(t *testing.T) {
	archive := makeArchive(t, map[string]string{"f": "x"})
	want := hashOf([]byte("another archive"))
	src, _ := server(t, archive, want)
	fsys, err := src.Open()
	if err == nil || fsys != nil {
		t.Fatalf("Open = %v, %v, want an error and no files", fsys, err)
	}
	for _, hash := range []string{want, hashOf(archive)} {
		if !strings.Contains(err.Error(), hash) {
			t.Errorf("error %q does not name hash %s", err, hash)
		}
	}
	if _, statErr := os.Stat(src.CachePath()); statErr == nil {
		t.Error("a downloaded archive with a wrong hash entered the cache")
	}
}

func TestCachedArchiveWithWrongHashFails(t *testing.T) { // PIN-002.02
	archive := makeArchive(t, map[string]string{"f": "x"})
	want := hashOf(archive)
	src, hits := server(t, archive, want)
	tampered := append(append([]byte{}, archive...), 0)
	if err := os.WriteFile(src.CachePath(), tampered, 0o644); err != nil {
		t.Fatal(err)
	}
	fsys, err := src.Open()
	if err == nil || fsys != nil {
		t.Fatalf("Open = %v, %v, want an error and no files", fsys, err)
	}
	for _, hash := range []string{want, hashOf(tampered)} {
		if !strings.Contains(err.Error(), hash) {
			t.Errorf("error %q does not name hash %s", err, hash)
		}
	}
	if hits.Load() != 0 {
		t.Error("a cached archive with a wrong hash caused a download")
	}
}

func TestSecondUseReadsTheCache(t *testing.T) {
	archive := makeArchive(t, map[string]string{"f": "x"})
	src, hits := server(t, archive, hashOf(archive))
	for range 2 {
		if _, _, err := src.Ensure(); err != nil {
			t.Fatal(err)
		}
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("downloads = %d, want 1", got)
	}
}

func TestExpandSkipsPaxGlobalHeader(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{Name: "pax_global_header", Typeflag: tar.TypeXGlobalHeader, PAXRecords: map[string]string{"comment": "c"}}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if err := tw.WriteHeader(&tar.Header{Name: "top/f", Typeflag: tar.TypeReg, Mode: 0o644, Size: 1}); err != nil {
		t.Fatal(err)
	}
	_, _ = tw.Write([]byte("x"))
	tw.Close()
	gz.Close()
	fsys, err := Expand(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := fs.ReadFile(fsys, "f"); err != nil || string(got) != "x" {
		t.Fatalf("ReadFile = %q, %v", got, err)
	}
}

func TestExpandRejectsUnsafeArchives(t *testing.T) {
	tarOf := func(hdrs ...tar.Header) []byte {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		for _, h := range hdrs {
			if err := tw.WriteHeader(&h); err != nil {
				t.Fatal(err)
			}
		}
		tw.Close()
		gz.Close()
		return buf.Bytes()
	}
	cases := map[string][]byte{
		"symlink":        tarOf(tar.Header{Name: "top/l", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}),
		"absolute path":  tarOf(tar.Header{Name: "/top/f", Typeflag: tar.TypeReg}),
		"parent path":    tarOf(tar.Header{Name: "../f", Typeflag: tar.TypeReg}),
		"two top-levels": tarOf(tar.Header{Name: "a/f", Typeflag: tar.TypeReg}, tar.Header{Name: "b/f", Typeflag: tar.TypeReg}),
		"top-level file": tarOf(tar.Header{Name: "f", Typeflag: tar.TypeReg}),
		"empty archive":  tarOf(),
	}
	for name, data := range cases {
		if _, err := Expand(data); err == nil {
			t.Errorf("%s: Expand succeeded, want an error", name)
		}
	}
}
