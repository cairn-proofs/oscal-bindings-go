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
