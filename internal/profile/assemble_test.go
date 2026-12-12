package profile

import (
	"errors"
	"strings"
	"testing"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

func TestParseVersion(t *testing.T) {
	valid := map[string]string{
		"1.2.3":                              "1.2.3",
		"01.002.0003":                        "1.2.3",
		"0.0.0":                              "0.0.0",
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
	for _, text := range []string{"1.2", "1.2.3.4", "1.a.3", "1.2.3-rc2", " 1.2.3"} {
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
	t.Run("invalid version", func(t *testing.T) {
		_, err := buildMetadata(profile, []*imported{{catalog: &object{}, versions: []string{"1.0.0-rc2"}}}, "2026-01-02T00:00:00Z", "")
		if !errors.Is(err, oscalerr.ErrResolution) {
			t.Fatalf("error = %v, want ErrResolution", err)
		}
	})
	t.Run("another major", func(t *testing.T) {
		_, err := buildMetadata(profile, []*imported{{catalog: &object{}, versions: []string{"2.0.0"}}}, "2026-01-02T00:00:00Z", "")
		if !errors.Is(err, oscalerr.ErrResolution) {
			t.Fatalf("error = %v, want ErrResolution", err)
		}
	})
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
