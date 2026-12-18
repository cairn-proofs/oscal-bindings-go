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

// Package nistcatalog gives the bytes of the NIST SP 800-53 rev5 catalog, the large valid document of the benchmark and of
// the tests of the work limit. The document is not in the pinned spec artifact. The package reads it from a commit of
// usnistgov/oscal-content, as the Python binding does, and checks its sha256 at each use.
package nistcatalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// A pin move for this file changes Commit and SHA256 together.
const (
	// Commit is the commit of usnistgov/oscal-content that holds the catalog.
	Commit = "78650f02ad9321bb7b817846f8fbd4f2bcd620de"
	// SHA256 is the hash of the catalog, as lower-case hexadecimal text.
	SHA256 = "01f37cf90ea99d92242c936cbfbdebcc338eef1f71454e2acac36cc56e9bc062"
	url    = "https://raw.githubusercontent.com/usnistgov/oscal-content/" + Commit +
		"/nist.gov/SP800-53/rev5/json/NIST_SP-800-53_rev5_catalog.json"
)

// Bytes returns the bytes of the catalog. It downloads the file only when the cache has no copy, and it fails when the
// hash is not the pinned hash.
func Bytes() ([]byte, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "oscal-bindings-go")
	path := filepath.Join(dir, "nist-sp800-53-rev5-catalog-"+SHA256+".json")
	if data, err := os.ReadFile(path); err == nil {
		return checked(data, path)
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(url)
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
	if _, err := checked(data, url); err != nil {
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
	if got := hex.EncodeToString(sum[:]); got != SHA256 {
		return nil, fmt.Errorf("the sha256 of %s is %s, not the pinned %s", from, got, SHA256)
	}
	return data, nil
}

// Scaled returns compact JSON catalogs of several sizes, for the benchmarks that check that a time grows in proportion to
// the size. Each catalog holds the first top-level groups of the NIST catalog, enough of them that their size reaches the
// fraction of the size of all groups, and at least one. A fraction of 1 gives all groups. Each catalog is a valid OSCAL
// catalog of the same shape as the whole one. The members of a catalog other than its groups are the same in all of them.
func Scaled(fractions ...float64) ([][]byte, error) {
	data, err := Bytes()
	if err != nil {
		return nil, err
	}
	var doc struct {
		Catalog map[string]json.RawMessage `json:"catalog"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var groups []json.RawMessage
	if err := json.Unmarshal(doc.Catalog["groups"], &groups); err != nil {
		return nil, fmt.Errorf("the groups of the NIST catalog: %w", err)
	}
	total := 0
	for _, g := range groups {
		total += len(g)
	}
	out := make([][]byte, 0, len(fractions))
	for _, f := range fractions {
		n, size := 0, 0
		for n < len(groups) && (n == 0 || float64(size) < f*float64(total)) {
			size += len(groups[n])
			n++
		}
		part, err := json.Marshal(groups[:n])
		if err != nil {
			return nil, err
		}
		members := make(map[string]json.RawMessage, len(doc.Catalog))
		for k, v := range doc.Catalog {
			members[k] = v
		}
		members["groups"] = part
		b, err := json.Marshal(map[string]any{"catalog": members})
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}
