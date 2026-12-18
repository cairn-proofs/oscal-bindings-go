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

package profile

import (
	"errors"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

func TestParseVersion(t *testing.T) { // PRR-027.04, PRR-027.06
	valid := map[string]string{
		"1.2.3":                              "1.2.3",
		"0.0.0":                              "0.0.0",
		"10.20.30":                           "10.20.30",
		"1.2.999999999999999999999999999999": "1.2.999999999999999999999999999999",
	}
	for text, want := range valid {
		version, ok := parseVersion(text)
		if !ok {
			t.Errorf("parseVersion(%q) failed", text)
			continue
		}
		if got := versionText(version); got != want {
			t.Errorf("versionText(parseVersion(%q)) = %q, want %q", text, got, want)
		}
	}
	for _, text := range []string{"1.2", "1.2.3.4", "1.a.3", "1.2.3-rc2", " 1.2.3", "1.0.0-rc2", "01.2.3", "1.02.0",
		"1.2.003", "1..3", "1.2.\u0663", ""} {
		if _, ok := parseVersion(text); ok {
			t.Errorf("parseVersion(%q) succeeded", text)
		}
	}
	large, _ := parseVersion("1.2.999999999999999999999999999999")
	small, _ := parseVersion("1.2.3")
	if compareVersions(large, small) <= 0 {
		t.Error("a component of 30 digits does not compare by length")
	}
}

func TestBuildMetadataVersions(t *testing.T) {
	profile := parseObject(t, `{"uuid":"00000000-0000-4000-8000-000000000001","metadata":{"title":"P","version":"1","oscal-version":"1.2.3"}}`)
	tests := []struct {
		name     string
		versions []string
		want     string
	}{
		{"most recent minor", []string{"1.1.0"}, "1.2.3"},
		{"cap at active release", []string{"1.3.0"}, "1.2.3"},
		{"later patch", []string{"1.2.3"}, "1.2.3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metadata, err := buildMetadata(profile, []*imported{{catalog: &object{}, versions: tt.versions}}, "2026-01-02T00:00:00Z", "https://example.org/p.json")
			if err != nil {
				t.Fatal(err)
			}
			if got, _ := metadata.str("oscal-version"); got != tt.want {
				t.Errorf("oscal-version = %q, want %q", got, tt.want)
			}
			if got, _ := metadata.str("last-modified"); got != "2026-01-02T00:00:00Z" {
				t.Errorf("last-modified = %q", got)
			}
		})
	}
	t.Run("a version that is not comparable", func(t *testing.T) { // PRR-027.04
		metadata, err := buildMetadata(profile, []*imported{{catalog: &object{}, versions: []string{"1.0.0-rc2"}}}, "2026-01-02T00:00:00Z", "")
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := metadata.str("oscal-version"); got != "1.2.3" {
			t.Errorf("oscal-version = %q, want 1.2.3", got)
		}
	})
	t.Run("no comparable value", func(t *testing.T) { // PRR-027.05
		abc := parseObject(t, `{"uuid":"00000000-0000-4000-8000-000000000001","metadata":{"title":"P","version":"1","oscal-version":"abc"}}`)
		metadata, err := buildMetadata(abc, []*imported{{catalog: &object{}, versions: []string{"1.0.0-rc2"}}}, "2026-01-02T00:00:00Z", "")
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := metadata.str("oscal-version"); got != "1.2.3" {
			t.Errorf("oscal-version = %q, want 1.2.3", got)
		}
	})
	t.Run("a leading zero", func(t *testing.T) { // PRR-027.06
		low := parseObject(t, `{"uuid":"00000000-0000-4000-8000-000000000001","metadata":{"title":"P","version":"1","oscal-version":"1.1.0"}}`)
		metadata, err := buildMetadata(low, []*imported{{catalog: &object{}, versions: []string{"1.02.0"}}}, "2026-01-02T00:00:00Z", "")
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := metadata.str("oscal-version"); got != "1.1.0" {
			t.Errorf("oscal-version = %q, want 1.1.0", got)
		}
	})
	t.Run("numeric order", func(t *testing.T) { // PRR-027.07
		low := parseObject(t, `{"uuid":"00000000-0000-4000-8000-000000000001","metadata":{"title":"P","version":"1","oscal-version":"1.1.9"}}`)
		metadata, err := buildMetadata(low, []*imported{{catalog: &object{}, versions: []string{"1.1.10"}}}, "2026-01-02T00:00:00Z", "")
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := metadata.str("oscal-version"); got != "1.1.10" {
			t.Errorf("oscal-version = %q, want 1.1.10", got)
		}
	})
	for _, text := range []string{"2.0.0", "2.0.0-rc1", "0.9.0", "10.0.0", "2"} {
		t.Run("another major "+text, func(t *testing.T) { // PRR-041.02, PRR-041.03
			_, err := buildMetadata(profile, []*imported{{catalog: &object{}, versions: []string{text}}}, "2026-01-02T00:00:00Z", "")
			if !errors.Is(err, oscalerr.ErrResolution) || errors.Is(err, oscalerr.ErrParse) {
				t.Fatalf("error = %v, want ErrResolution and not ErrParse", err)
			}
		})
	}
	t.Run("the profile of another major", func(t *testing.T) { // PRR-041.03
		other := parseObject(t, `{"uuid":"00000000-0000-4000-8000-000000000001","metadata":{"title":"P","version":"1","oscal-version":"2.0.0-rc1"}}`)
		_, err := buildMetadata(other, nil, "2026-01-02T00:00:00Z", "")
		if !errors.Is(err, oscalerr.ErrResolution) {
			t.Fatalf("error = %v, want ErrResolution", err)
		}
	})
}

func TestCheckMajor(t *testing.T) { // PRR-041
	for _, text := range []string{"1.2.3", "1.0.0-rc2", "1.2", "1", "abc", "", "v2.0.0"} {
		if err := CheckMajor(text); err != nil {
			t.Errorf("CheckMajor(%q) = %v, want nil", text, err)
		}
	}
	for _, text := range []string{"2.0.0", "0.9.0", "10.0.0", "2.0.0-rc1", "2"} {
		err := CheckMajor(text)
		if !errors.Is(err, oscalerr.ErrResolution) || errors.Is(err, oscalerr.ErrParse) {
			t.Errorf("CheckMajor(%q) = %v, want ErrResolution and not ErrParse", text, err)
		}
		if err != nil && !strings.Contains(err.Error(), text) {
			t.Errorf("CheckMajor(%q) message %q does not name the value", text, err)
		}
	}
}

func TestMergeResourcesKeepAlways(t *testing.T) { // PRR-029.03 and PRR-029.04
	resource := func(title, keep string) string {
		props := ""
		if keep != "" {
			props = `,"props":[{"name":"keep","value":"` + keep + `"}]`
		}
		return `{"uuid":"r1","title":"` + title + `"` + props + `}`
	}
	importedWith := func(text string) *imported {
		catalog := parseObject(t, `{"back-matter":{"resources":[`+text+`]}}`)
		return &imported{catalog: catalog}
	}
	profile := parseObject(t, `{}`)
	earlier := importedWith(resource("earlier", "always"))
	later := importedWith(resource("later", ""))
	resources := mergeResources(profile, []*imported{earlier, later})
	if len(resources) != 1 {
		t.Fatalf("resources = %d, want 1", len(resources))
	}
	if title, _ := resources[0].str("title"); title != "earlier" {
		t.Errorf("kept resource = %q, want earlier", title)
	}
	laterKeep := importedWith(resource("later", "always"))
	resources = mergeResources(profile, []*imported{earlier, laterKeep})
	if title, _ := resources[0].str("title"); title != "later" {
		t.Errorf("kept resource = %q, want later", title)
	}
}

func TestPruneInsertMarkerKeepsParam(t *testing.T) { // PRR-038.01
	body := parseObject(t, `{"params":[{"id":"p1"}],"controls":[{"id":"ac-1","parts":[{"name":"statement","prose":"Use {{ insert: param, p1 }}"}]}]}`)
	prune(body, &merged{})
	requireIDs(t, body.objects("params"), "p1")
}

func TestPruneInsertMarkerOnlyCountsInAMarkupMember(t *testing.T) { // PRR-038.04, PRR-053
	notMarkup := parseObject(t, `{"params":[{"id":"p1"}],"controls":[{"id":"ac-1","props":[{"name":"marker","value":"{{ insert: param, p1 }}"}]}]}`)
	prune(notMarkup, &merged{})
	if len(notMarkup.objects("params")) != 0 {
		t.Errorf("a marker in the value of a prop kept %q", objectIDs(notMarkup.objects("params")))
	}
	inChoice := parseObject(t, `{"params":[{"id":"p1"}],"controls":[{"id":"ac-1","params":[{"id":"ac-1_prm","select":{"choice":["{{ insert: param, p1 }}"]}}]}]}`)
	prune(inChoice, &merged{})
	requireIDs(t, inChoice.objects("params"), "p1")
	reference := parseObject(t, `{"params":[{"id":"p1"}],"controls":[{"id":"ac-1","props":[{"name":"x","value":"#p1"}]}]}`)
	prune(reference, &merged{})
	requireIDs(t, reference.objects("params"), "p1")
}

// The label and the usage of a param are markup members, but the schema gives them in the branches of an anyOf of the
// parameter definition. A marker in them keeps the loose param [PRR-038] [PRR-053].
func TestPruneInsertMarkerInTheLabelAndTheUsageOfAParam(t *testing.T) { // PRR-038.01, PRR-053
	for _, member := range []string{"label", "usage"} {
		t.Run(member, func(t *testing.T) {
			body := parseObject(t, `{"params":[{"id":"p1"}],"controls":[{"id":"ac-1","params":[{"id":"ac-1_prm","`+member+
				`":"Use {{ insert: param, p1 }}"}]}]}`)
			prune(body, &merged{})
			requireIDs(t, body.objects("params"), "p1")
		})
	}
}

func TestPruneUsesLongestIdentifier(t *testing.T) { // PRR-038.03
	body := parseObject(t, `{"params":[{"id":"p"},{"id":"p-long"}],"controls":[{"id":"ac-1","parts":[{"name":"statement","prose":"#p-long"}]}]}`)
	prune(body, &merged{})
	requireIDs(t, body.objects("params"), "p-long")
}

func TestPruneRemovesUnusedPair(t *testing.T) { // PRR-046.01
	body := parseObject(t, `{"params":[{"id":"p1","links":[{"href":"#p2"}]},{"id":"p2","links":[{"href":"#p1"}]}]}`)
	prune(body, &merged{})
	if len(body.objects("params")) != 0 {
		t.Fatalf("unused params remain: %q", objectIDs(body.objects("params")))
	}
}

func TestPruneKeepsParamOfCustomGroup(t *testing.T) { // PRR-046.02
	group := parseObject(t, `{"id":"g1","params":[{"id":"p1"}]}`)
	body := parseObject(t, `{"groups":[{"id":"g1","params":[{"id":"p1"}]}]}`)
	param := body.objects("groups")[0].objects("params")[0]
	prune(body, &merged{customParams: map[*object]bool{param: true}})
	if len(body.objects("groups")[0].objects("params")) != 1 {
		t.Fatal("the custom-group param was pruned")
	}
	_ = group
}

func TestAssembledMessage(t *testing.T) {
	if got := assembledMessage("", "is not schema-valid: x"); !strings.Contains(got, "resolved catalog") {
		t.Errorf("message = %q", got)
	}
}
