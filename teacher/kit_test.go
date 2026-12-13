package teacher

import (
	"strings"
	"testing"
)

func TestTheKitIsRead(t *testing.T) {
	if len(Kits) != 1 {
		t.Fatalf("the kits: %+v", Kits)
	}
	kit := Kits[0]
	if kit.ID != "go" || kit.Name != "Go" || kit.Purpose == "" || !strings.Contains(kit.Description, ". ") {
		t.Errorf("the kit: %+v", kit)
	}
}

func TestReadKit(t *testing.T) {
	good := "id: go-2\nname: Go\npurpose: Язык Go.\ndescription: >-\n  Одно предложение.\n  И второе.\n"
	kit, err := ReadKit([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Kit{ID: "go-2", Name: "Go", Purpose: "Язык Go.", Description: "Одно предложение. И второе."}); kit != want {
		t.Errorf("the kit is %+v, want %+v", kit, want)
	}
	for name, test := range map[string]struct{ raw, why string }{
		"unknown field":          {good + "version: 1.27\n", "field version not found"},
		"no id":                  {"name: Go\npurpose: p\ndescription: d\n", "id is missing or empty"},
		"empty name":             {"id: go\nname: ''\npurpose: p\ndescription: d\n", "name is missing or empty"},
		"blank purpose":          {"id: go\nname: Go\npurpose: '  '\ndescription: d\n", "purpose is missing or empty"},
		"no description":         {"id: go\nname: Go\npurpose: p\n", "description is missing or empty"},
		"id with a capital":      {"id: Go\nname: Go\npurpose: p\ndescription: d\n", "lowercase Latin letters"},
		"id with a digit first":  {"id: 1go\nname: Go\npurpose: p\ndescription: d\n", "a letter first"},
		"id with a hyphen first": {"id: -go\nname: Go\npurpose: p\ndescription: d\n", "a letter first"},
		"id of Cyrillic":         {"id: го\nname: Go\npurpose: p\ndescription: d\n", "lowercase Latin letters"},
		"id with a slash":        {"id: go/x\nname: Go\npurpose: p\ndescription: d\n", "lowercase Latin letters"},
		"name of two lines":      {"id: go\nname: \"Go\\nGo\"\npurpose: p\ndescription: d\n", "name is more than one line"},
		"purpose of two lines":   {"id: go\nname: Go\npurpose: |\n  p\n  q\ndescription: d\n", "purpose is more than one line"},
		"a list for a name":      {"id: go\nname: [Go]\npurpose: p\ndescription: d\n", "cannot unmarshal"},
		"not yaml":               {"id: [\n", "yaml"},
		"nothing":                {"", "EOF"},
		"two documents":          {good + "---\nid: rust\n", "more than one document"},
		"a document of rubbish":  {good + "---\n[\n", "more than one document"},
	} {
		if _, err := ReadKit([]byte(test.raw)); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
}
