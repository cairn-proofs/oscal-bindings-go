package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// The NIST SP 800-53 rev5 catalog is the large document of the benchmark. It is not in the pinned spec artifact. The
// command reads it from a commit of usnistgov/oscal-content, as the Python binding does, and checks its sha256 at each
// use. A pin move for this file changes nistCommit and nistSHA256 together.
const (
	nistCommit = "78650f02ad9321bb7b817846f8fbd4f2bcd620de"
	nistSHA256 = "01f37cf90ea99d92242c936cbfbdebcc338eef1f71454e2acac36cc56e9bc062"
	nistURL    = "https://raw.githubusercontent.com/usnistgov/oscal-content/" + nistCommit +
		"/nist.gov/SP800-53/rev5/json/NIST_SP-800-53_rev5_catalog.json"
)

// nistCatalog returns the bytes of the catalog. It downloads the file only when the cache has no copy, and it fails when
// the hash is not the pinned hash.
func nistCatalog() ([]byte, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "oscal-bindings-go")
	path := filepath.Join(dir, "nist-sp800-53-rev5-catalog-"+nistSHA256+".json")
	if data, err := os.ReadFile(path); err == nil {
		return checked(data, path)
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(nistURL)
	if err != nil {
		return nil, fmt.Errorf("download the NIST catalog: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download the NIST catalog: %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("download the NIST catalog: %w", err)
	}
	if _, err := checked(data, nistURL); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(dir, "nist-*.tmp")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	return data, os.Rename(tmp.Name(), path)
}

func checked(data []byte, from string) ([]byte, error) {
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != nistSHA256 {
		return nil, fmt.Errorf("the sha256 of %s is %s, not the pinned %s", from, got, nistSHA256)
	}
	return data, nil
}
