package teacher

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

func TestTheKitIsRead(t *testing.T) {
	if len(Kits) != 1 {
		t.Fatalf("the kits: %+v", Kits)
	}
	kit := Kits[0]
	if kit.ID != "go" || kit.Name != "Go" || kit.Purpose.En == "" || !strings.Contains(kit.Description.En, ". ") || !strings.Contains(kit.Description.Ru, ". ") {
		t.Errorf("the kit: %+v", kit)
	}
	if !bytes.Equal(kit.Picture, rawPicture) || !bytes.Contains(kit.Picture, []byte(">Go</text>")) {
		t.Errorf("the kit's picture is %s, want kit.svg", kit.Picture)
	}
}

func TestReadPicture(t *testing.T) {
	const open = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 10 10">`
	good := `<?xml version="1.0" encoding="UTF-8"?>` + "\n<!-- a picture -->\n" + open +
		`<defs><linearGradient id="a"><stop offset="0" stop-color="#fff"/></linearGradient></defs>` +
		`<g fill="url(#a)"><rect width="10" height="10"/><path d="M0 0h1"/></g>` +
		`<text x="1" y="9" fill="url( '#a' )">Go<tspan>!</tspan></text></svg>` + "\n"
	if err := ReadPicture([]byte(good)); err != nil {
		t.Fatalf("a good picture: %v", err)
	}
	if err := ReadPicture([]byte("\xef\xbb\xbf" + good)); err != nil {
		t.Fatalf("a good picture with a mark of the byte order: %v", err)
	}
	for name, test := range map[string]struct{ raw, why string }{
		"nothing":                  {"", "holds no svg"},
		"only a comment":           {"<!-- x -->\n", "holds no svg"},
		"not xml":                  {"<svg", "unexpected EOF"},
		"unclosed":                 {open + "<g></svg>", "element <g> closed by </svg>"},
		"not svg at the root":      {`<html xmlns="http://www.w3.org/1999/xhtml"></html>`, "the root is html"},
		"svg of no namespace":      {`<svg viewBox="0 0 1 1"></svg>`, "not in the namespace of SVG"},
		"two roots":                {open + "</svg>" + open + "</svg>", "more than one root"},
		"text outside":             {open + "</svg>Go", "text outside its root"},
		"a document type":          {`<!DOCTYPE svg [<!ENTITY x "y">]>` + open + "</svg>", "declares a document type"},
		"an instruction":           {`<?xml-stylesheet href="a.css"?>` + open + "</svg>", "instruction xml-stylesheet"},
		"a declaration at the end": {open + `</svg><?xml version="1.0"?>`, "instruction xml, not as XML's declaration"},
		"a base of references":     {open + `<g xml:base="http://example.com/"/></svg>`, "sets a base of its references"},
		"an escape of CSS":         {open + `<rect fill="u\72l(http://example.com/a.svg#g)"/></svg>`, "an escape in the value of fill"},
		"a script":                 {open + "<script>alert(1)</script></svg>", "element script is not one"},
		"a style":                  {open + "<style>rect{fill:red}</style></svg>", "element style is not one"},
		"a foreign object":         {open + "<foreignObject/></svg>", "element foreignObject is not one"},
		"an image":                 {open + `<image href="#a"/></svg>`, "element image is not one"},
		"a link":                   {open + `<a href="#a"/></svg>`, "element a is not one"},
		"a use":                    {open + `<use href="#a"/></svg>`, "element use is not one"},
		"an animation":             {open + `<set attributeName="fill" to="red"/></svg>`, "element set is not one"},
		"html inside":              {open + `<div xmlns="http://www.w3.org/1999/xhtml"/></svg>`, "div is not in the namespace"},
		"an attribute of a script": {open + `<rect onload="alert(1)"/></svg>`, "attribute of a script onload"},
		"in capitals":              {open + `<rect ONCLICK="x"/></svg>`, "attribute of a script ONCLICK"},
		"a style attribute":        {open + `<rect style="fill:red"/></svg>`, "has a style attribute"},
		"an href outside":          {open + `<linearGradient href="http://example.com/a.svg#g"/></svg>`, "outside the picture"},
		"an xlink:href outside":    {open + `<linearGradient xlink:href="data:image/svg+xml,x"/></svg>`, "outside the picture"},
		"a url outside":            {open + `<rect fill="url(http://example.com/a.svg#g)"/></svg>`, "outside the picture"},
		"a second url outside":     {open + `<rect fill="url(#a) url( 'b.svg#c')"/></svg>`, "outside the picture"},
		"a url in capitals":        {open + `<rect mask="URL(b.svg#c)"/></svg>`, "outside the picture"},
	} {
		if err := ReadPicture([]byte(test.raw)); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
}

func TestReadKit(t *testing.T) {
	const p, d = "purpose:\n  en: p\n  ru: п\n", "description:\n  en: d\n  ru: о\n"
	good := "id: go-2\nname: Go\npurpose:\n  en: The Go language.\n  ru: Язык Go.\n" +
		"description:\n  en: >-\n    One sentence.\n    And a second.\n  ru: >-\n    Одно предложение.\n    И второе.\n"
	kit, err := ReadKit([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	want := Kit{
		ID:          "go-2",
		Name:        "Go",
		Purpose:     language.Words{En: "The Go language.", Ru: "Язык Go."},
		Description: language.Words{En: "One sentence. And a second.", Ru: "Одно предложение. И второе."},
	}
	if !reflect.DeepEqual(kit, want) {
		t.Errorf("the kit is %+v, want %+v", kit, want)
	}
	for name, test := range map[string]struct{ raw, why string }{
		"unknown field":            {good + "version: 1.27\n", "field version not found"},
		"no id":                    {"name: Go\n" + p + d, "id is missing or empty"},
		"empty name":               {"id: go\nname: ''\n" + p + d, "name is missing or empty"},
		"blank purpose in English": {"id: go\nname: Go\npurpose:\n  en: '  '\n  ru: п\n" + d, "purpose.en is missing or empty"},
		"no purpose in Russian":    {"id: go\nname: Go\npurpose:\n  en: p\n" + d, "purpose.ru is missing or empty"},
		"a purpose of one string":  {"id: go\nname: Go\npurpose: p\n" + d, "cannot unmarshal"},
		"a purpose in German":      {"id: go\nname: Go\npurpose:\n  en: p\n  ru: п\n  de: p\n" + d, "field de not found"},
		"no description":           {"id: go\nname: Go\n" + p, "description.en is missing or empty"},
		"no description in Russian": {
			"id: go\nname: Go\n" + p + "description:\n  en: d\n", "description.ru is missing or empty",
		},
		"id with a capital":      {"id: Go\nname: Go\n" + p + d, "lowercase Latin letters"},
		"id with a digit first":  {"id: 1go\nname: Go\n" + p + d, "a letter first"},
		"id with a hyphen first": {"id: -go\nname: Go\n" + p + d, "a letter first"},
		"id of Cyrillic":         {"id: го\nname: Go\n" + p + d, "lowercase Latin letters"},
		"id with a slash":        {"id: go/x\nname: Go\n" + p + d, "lowercase Latin letters"},
		"name of two lines":      {"id: go\nname: \"Go\\nGo\"\n" + p + d, "name is more than one line"},
		"purpose of two lines":   {"id: go\nname: Go\npurpose:\n  en: p\n  ru: |\n    п\n    р\n" + d, "purpose is more than one line"},
		"a list for a name":      {"id: go\nname: [Go]\n" + p + d, "cannot unmarshal"},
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
