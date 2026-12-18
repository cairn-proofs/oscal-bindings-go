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

import "testing"

func TestSetParameterReplacesPropWithSameUUID(t *testing.T) { // PRR-019.02
	body := parseObject(t, `{"params":[{"id":"p","props":[{"name":"x","value":"old","uuid":"u1"}]}]}`)
	setting := parseObject(t, `{"param-id":"p","props":[{"name":"x","value":"new","uuid":"u1"}]}`)
	modifyParams := map[*object]bool{}
	setParameter(firstByID(paramsInOrder(body)), setting, modifyParams)
	param := body.objects("params")[0]
	props := param.objects("props")
	if len(props) != 1 {
		t.Fatalf("props = %d, want 1", len(props))
	}
	if value, _ := props[0].str("value"); value != "new" {
		t.Fatalf("prop value = %q, want new", value)
	}
	if !modifyParams[param] {
		t.Fatal("set-parameter did not record its target")
	}
}

func TestRemoveDoesNotEnterNestedControl(t *testing.T) { // PRR-025.03
	body := parseObject(t, `{"controls":[{"id":"ac-2","parts":[{"id":"p","name":"statement","props":[{"name":"x","value":"1"}]}],"controls":[{"id":"ac-2.1","props":[{"name":"y","value":"2"}]}]}]}`)
	profile := parseObject(t, `{"modify":{"alters":[{"control-id":"ac-2","removes":[{"by-item-name":"prop"}]}]}}`)
	modifyValue, _ := profile.get("modify")
	applyModify(body, modifyValue, map[*object]bool{})
	control := body.objects("controls")[0]
	if len(control.objects("parts")[0].objects("props")) != 0 {
		t.Fatal("the prop of the part was not removed")
	}
	if len(control.objects("controls")[0].objects("props")) != 1 {
		t.Fatal("the prop of the nested control was removed")
	}
}

func TestRemoveDefaultNamespace(t *testing.T) { // PRR-049.01
	body := parseObject(t, `{"controls":[{"id":"ac-1","props":[{"name":"x","value":"1"}]}]}`)
	profile := parseObject(t, `{"modify":{"alters":[{"control-id":"ac-1","removes":[{"by-ns":"http://csrc.nist.gov/ns/oscal"}]}]}}`)
	modifyValue, _ := profile.get("modify")
	applyModify(body, modifyValue, map[*object]bool{})
	if len(body.objects("controls")[0].objects("props")) != 0 {
		t.Fatal("the prop with the default namespace was not removed")
	}
}

func TestExplicitAddAfterTargetPart(t *testing.T) { // PRR-048.01
	body := parseObject(t, `{"controls":[{"id":"ac-1","parts":[{"id":"p1","name":"statement","prose":"1"},{"id":"p2","name":"statement","prose":"2"}]}]}`)
	profile := parseObject(t, `{"modify":{"alters":[{"control-id":"ac-1","adds":[{"by-id":"p1","position":"after","parts":[{"id":"p3","name":"statement","prose":"3"}]}]}]}}`)
	modifyValue, _ := profile.get("modify")
	applyModify(body, modifyValue, map[*object]bool{})
	requireIDs(t, body.objects("controls")[0].objects("parts"), "p1", "p3", "p2")
}

func TestSetParameterUsesDocumentOrder(t *testing.T) { // PRR-045.01
	body := parseObject(t, `{"params":[{"id":"p1","label":"loose"}],"controls":[{"id":"ac-1","params":[{"id":"p1","label":"control"}]}]}`)
	setting := parseObject(t, `{"param-id":"p1","label":"changed"}`)
	setParameter(firstByID(paramsInOrder(body)), setting, map[*object]bool{})
	if label, _ := body.objects("params")[0].str("label"); label != "changed" {
		t.Fatalf("loose param label = %q, want changed", label)
	}
	if label, _ := body.objects("controls")[0].objects("params")[0].str("label"); label != "control" {
		t.Fatalf("control param label = %q, want control", label)
	}
}

// applyAlterTo applies the modify node of the profile text to body.
func applyAlterTo(t *testing.T, body *object, profileText string) {
	t.Helper()
	profile := parseObject(t, profileText)
	modifyValue, _ := profile.get("modify")
	applyModify(body, modifyValue, map[*object]bool{})
}

func TestExplicitAddTitleChangesTheTargetOnly(t *testing.T) { // PRR-052.01
	body := parseObject(t, `{"controls":[{"id":"c1","title":"Control","parts":[{"id":"s1","name":"statement","prose":"1"}]}]}`)
	applyAlterTo(t, body, `{"modify":{"alters":[{"control-id":"c1","adds":[{"by-id":"s1","position":"starting","title":"New"}]}]}}`)
	control := body.objects("controls")[0]
	if title, _ := control.objects("parts")[0].str("title"); title != "New" {
		t.Errorf("title of the part = %q, want New", title)
	}
	if title, _ := control.str("title"); title != "Control" {
		t.Errorf("title of the control = %q, want Control", title)
	}
}

func TestExplicitAddTitleIsIgnoredForAParam(t *testing.T) { // PRR-052.02
	body := parseObject(t, `{"controls":[{"id":"c1","title":"Control","params":[{"id":"p1"}]}]}`)
	applyAlterTo(t, body, `{"modify":{"alters":[{"control-id":"c1","adds":[{"by-id":"p1","position":"starting","title":"New","props":[{"name":"x","value":"1"}]}]}]}}`)
	control := body.objects("controls")[0]
	param := control.objects("params")[0]
	if _, ok := param.get("title"); ok {
		t.Error("the param has a title")
	}
	if len(param.objects("props")) != 1 {
		t.Errorf("the param holds %d props, want 1", len(param.objects("props")))
	}
	if title, _ := control.str("title"); title != "Control" {
		t.Errorf("title of the control = %q, want Control", title)
	}
}

func TestExplicitAddTitleIsIgnoredForAPosition(t *testing.T) { // PRR-052.03
	body := parseObject(t, `{"controls":[{"id":"c1","title":"Control","parts":[{"id":"s1","name":"statement","prose":"1"}]}]}`)
	applyAlterTo(t, body, `{"modify":{"alters":[{"control-id":"c1","adds":[{"by-id":"s1","position":"after","title":"New","parts":[{"id":"s2","name":"statement","prose":"2"}]}]}]}}`)
	control := body.objects("controls")[0]
	requireIDs(t, control.objects("parts"), "s1", "s2")
	for _, part := range control.objects("parts") {
		if _, ok := part.get("title"); ok {
			t.Errorf("part %v has a title", part)
		}
	}
	if title, _ := control.str("title"); title != "Control" {
		t.Errorf("title of the control = %q, want Control", title)
	}
}

func TestExplicitAddTitleOfANestedControl(t *testing.T) { // PRR-052
	body := parseObject(t, `{"controls":[{"id":"ac-2","title":"AC-2","controls":[{"id":"ac-2.1","title":"Old"}]}]}`)
	applyAlterTo(t, body, `{"modify":{"alters":[{"control-id":"ac-2","adds":[{"by-id":"ac-2.1","position":"ending","title":"New"}]}]}}`)
	control := body.objects("controls")[0]
	if title, _ := control.objects("controls")[0].str("title"); title != "New" {
		t.Errorf("title of the nested control = %q, want New", title)
	}
	if title, _ := control.str("title"); title != "AC-2" {
		t.Errorf("title of the control = %q, want AC-2", title)
	}
}
