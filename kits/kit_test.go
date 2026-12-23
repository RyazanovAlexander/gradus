package kits

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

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

// oneExample is the field examples of a kit, in YAML, with one example.
const oneExample = "examples:\n  - title: {en: T, ru: Т}\n    level: {en: L, ru: У}\n    request: {en: R, ru: З}\n" +
	"    topics: [{en: t, ru: т}]\n"

func TestReadKit(t *testing.T) {
	const p, o = "purpose:\n  en: p\n  ru: п\n", "description:\n  en: d\n  ru: о\n"
	const c = "categories:\n  - id: languages\n    name: {en: Languages, ru: Языки}\n"
	const d = o + c + "tutor: t\n" + oneExample
	good := "id: go-2\nname: Go\npurpose:\n  en: The Go language.\n  ru: Язык Go.\n" +
		"description:\n  en: >-\n    One sentence.\n    And a second.\n  ru: >-\n    Одно предложение.\n    И второе.\n" +
		"categories:\n  - id: languages\n    name: {en: Programming languages, ru: Языки программирования}\n" +
		"  - id: concurrency-2\n    name:\n      en: Concurrency\n      ru: Конкурентность\n" +
		"tutor: >-\n    Courses on Go.\n    The container has no network.\n" +
		"examples:\n  - title: {en: \"Go: from scratch\", ru: Go с нуля}\n    level: {en: From scratch, ru: С нуля}\n" +
		"    request:\n      en: >-\n        Teach me Go\n        from scratch.\n      ru: Научи меня Go с нуля.\n" +
		"    topics:\n      - {en: syntax, ru: синтаксис}\n      - {en: tests, ru: тесты}\n"
	// kitWith is a kit whose categories are those given, in YAML.
	kitWith := func(categories string) string {
		return "id: go\nname: Go\n" + p + o + categories + "tutor: t\n" + oneExample
	}
	kit, err := ReadKit([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	want := Kit{
		ID:          "go-2",
		Name:        "Go",
		Purpose:     language.Words{En: "The Go language.", Ru: "Язык Go."},
		Description: language.Words{En: "One sentence. And a second.", Ru: "Одно предложение. И второе."},
		Categories: []Category{
			{ID: "languages", Name: language.Words{En: "Programming languages", Ru: "Языки программирования"}},
			{ID: "concurrency-2", Name: language.Words{En: "Concurrency", Ru: "Конкурентность"}},
		},
		Tutor: "Courses on Go. The container has no network.",
		Examples: []Example{{
			Title:   language.Words{En: "Go: from scratch", Ru: "Go с нуля"},
			Level:   language.Words{En: "From scratch", Ru: "С нуля"},
			Request: language.Words{En: "Teach me Go from scratch.", Ru: "Научи меня Go с нуля."},
			Topics:  []language.Words{{En: "syntax", Ru: "синтаксис"}, {En: "tests", Ru: "тесты"}},
		}},
	}
	if !reflect.DeepEqual(kit, want) {
		t.Errorf("the kit is %+v, want %+v", kit, want)
	}
	for name, test := range map[string]struct{ raw, why string }{
		"unknown field":            {good + "version: 1.27\n", "there is no field version here"},
		"no id":                    {"name: Go\n" + p + d, "id is missing or empty"},
		"empty name":               {"id: go\nname: ''\n" + p + d, "name is missing or empty"},
		"blank purpose in English": {"id: go\nname: Go\npurpose:\n  en: '  '\n  ru: п\n" + d, "purpose.en is missing or empty"},
		"no purpose in Russian":    {"id: go\nname: Go\npurpose:\n  en: p\n" + d, "purpose.ru is missing or empty"},
		"a purpose of one string":  {"id: go\nname: Go\npurpose: p\n" + d, "is expected here"},
		"a purpose in German":      {"id: go\nname: Go\npurpose:\n  en: p\n  ru: п\n  de: p\n" + d, "there is no field de here"},
		"no description":           {"id: go\nname: Go\n" + p, "description.en is missing or empty"},
		"no tutor":                 {"id: go\nname: Go\n" + p + o, "tutor is missing or empty"},
		"a blank tutor":            {"id: go\nname: Go\n" + p + o + "tutor: ' '\n", "tutor is missing or empty"},
		"no description in Russian": {
			"id: go\nname: Go\n" + p + "description:\n  en: d\n", "description.ru is missing or empty",
		},
		"id with a capital":      {"id: Go\nname: Go\n" + p + d, "lowercase Latin letters"},
		"id with a digit first":  {"id: 1go\nname: Go\n" + p + d, "a letter first"},
		"id with a hyphen first": {"id: -go\nname: Go\n" + p + d, "a letter first"},
		"id of Cyrillic":         {"id: го\nname: Go\n" + p + d, "lowercase Latin letters"},
		"id with a slash":        {"id: go/x\nname: Go\n" + p + d, "lowercase Latin letters"},
		"id of 65 characters":    {"id: " + strings.Repeat("a", 65) + "\nname: Go\n" + p + d, "64 at most"},
		"name of two lines":      {"id: go\nname: \"Go\\nGo\"\n" + p + d, "name is more than one line"},
		"purpose of two lines":   {"id: go\nname: Go\npurpose:\n  en: p\n  ru: |\n    п\n    р\n" + d, "purpose is more than one line"},
		"a list for a name":      {"id: go\nname: [Go]\n" + p + d, "is expected here"},
		"no categories":          {kitWith(""), "categories is missing or empty"},
		"no category":            {kitWith("categories: []\n"), "categories is missing or empty"},
		"a category of a string": {kitWith("categories: languages\n"), "is expected here"},
		"a category of no id":    {kitWith("categories:\n  - name: {en: L, ru: Я}\n"), `the category 1: the id ""`},
		"a category of capitals": {kitWith("categories:\n  - id: Lang\n    name: {en: L, ru: Я}\n"), `the id "Lang" is not lowercase`},
		"a category of no name":  {kitWith("categories:\n  - id: lang\n"), "the category lang: its name is missing"},
		"a category in English":  {kitWith("categories:\n  - id: lang\n    name: {en: L}\n"), "the category lang: its name is missing"},
		"a category blank":       {kitWith("categories:\n  - id: lang\n    name: {en: L, ru: ' '}\n"), "the category lang: its name is missing"},
		"a category of two lines": {
			kitWith("categories:\n  - id: lang\n    name: {en: \"L\\nM\", ru: Я}\n"), "the category lang: its name is missing, empty or more than one line",
		},
		"a category's unknown field": {kitWith("categories:\n  - id: lang\n    name: {en: L, ru: Я}\n    colour: red\n"), "there is no field colour here"},
		"a category twice": {
			kitWith("categories:\n  - id: lang\n    name: {en: L, ru: Я}\n  - id: lang\n    name: {en: M, ru: М}\n"), "the category lang is named twice",
		},
		"not yaml":              {"id: [\n", "a value was expected here"},
		"nothing":               {"", "holds nothing"},
		"two documents":         {good + "---\nid: rust\n", "more than one document"},
		"a document of rubbish": {good + "---\n[\n", "more than one document"},
	} {
		if _, err := ReadKit([]byte(test.raw)); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
}

func TestReadKitExamples(t *testing.T) {
	const kit = "id: go\nname: Go\npurpose:\n  en: p\n  ru: п\ndescription:\n  en: d\n  ru: о\n" +
		"categories:\n  - id: languages\n    name: {en: Languages, ru: Языки}\ntutor: t\n"
	// example is one example, in YAML, with the request given.
	example := func(request string) string {
		return "  - title: {en: T, ru: Т}\n    level: {en: L, ru: У}\n    request: " + request + "\n    topics: [{en: t, ru: т}]\n"
	}
	three := "examples:\n" + example("{en: A, ru: А}") + example("{en: B, ru: Б}") + example("{en: C, ru: В}")
	read, err := ReadKit([]byte(kit + three))
	if err != nil {
		t.Fatal(err)
	}
	if got := []string{read.Examples[0].Request.Ru, read.Examples[1].Request.Ru, read.Examples[2].Request.Ru}; !reflect.DeepEqual(got, []string{"А", "Б", "В"}) {
		t.Errorf("the requests are %q, want those of kit.yaml in its order", got)
	}
	for name, test := range map[string]struct{ raw, why string }{
		"no examples":                {kit, "the field examples is missing or empty"},
		"no example":                 {kit + "examples: []\n", "the field examples is missing or empty"},
		"examples of a string":       {kit + "examples: Go\n", "is expected here"},
		"four examples":              {kit + three + example("{en: D, ru: Г}"), "the kit has 4 examples, more than 3"},
		"a request in English alone": {kit + "examples:\n" + example("{en: R}"), "the example 1: its request is missing"},
		"a request in Russian alone": {kit + "examples:\n" + example("{ru: З}"), "the example 1: its request is missing"},
		"a request of a string":      {kit + "examples:\n" + example("R"), "is expected here"},
		"a request of two lines": {
			kit + "examples:\n" + example("{en: \"R\\nS\", ru: З}"), "the example 1: its request is missing, empty or more than one line",
		},
		"a blank title": {
			kit + "examples:\n  - title: {en: ' ', ru: Т}\n    level: {en: L, ru: У}\n    request: {en: R, ru: З}\n    topics: [{en: t, ru: т}]\n",
			"the example 1: its title is missing",
		},
		"no level": {
			kit + "examples:\n  - title: {en: T, ru: Т}\n    request: {en: R, ru: З}\n    topics: [{en: t, ru: т}]\n",
			"the example 1: its level is missing",
		},
		"no topics": {
			kit + "examples:\n  - title: {en: T, ru: Т}\n    level: {en: L, ru: У}\n    request: {en: R, ru: З}\n",
			"the example 1: the field topics is missing or empty",
		},
		"a topic in English alone": {
			kit + "examples:\n" + example("{en: A, ru: А}") +
				"  - title: {en: T, ru: Т}\n    level: {en: L, ru: У}\n    request: {en: R, ru: З}\n    topics: [{en: t, ru: т}, {en: u}]\n",
			"the example 2: its topic 2 is missing",
		},
		"an unknown field": {kit + "examples:\n" + example("{en: R, ru: З}") + "    kit: go\n", "there is no field kit here"},
		"a word in German": {kit + "examples:\n" + example("{en: R, ru: З, de: R}"), "there is no field de here"},
	} {
		if _, err := ReadKit([]byte(test.raw)); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
}

func TestReadKitContainerAndBuild(t *testing.T) {
	const kit = "id: go\nname: Go\npurpose:\n  en: p\n  ru: п\ndescription:\n  en: d\n  ru: о\n" +
		"categories:\n  - id: languages\n    name: {en: Languages, ru: Языки}\ntutor: t\n" + oneExample
	good := kit + "build:\n  contents:\n    en: >-\n      What it holds.\n      In two lines.\n    ru: Что в ней.\n" +
		"  disk: {en: about 1 GB, ru: около 1 ГБ}\n" +
		"container:\n  relay: [socat, STDIO, 'UNIX-CONNECT:/run/ide/ide.sock']\n" +
		"  codeServer: {settings: /home/learner/data/User/settings.json}\n" +
		"  tmpfs: [/home/learner, /run/ide]\n  cache: /cache\n"
	read, err := ReadKit([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	wantBuild := Build{Contents: language.Words{En: "What it holds. In two lines.", Ru: "Что в ней."}, Disk: language.Words{En: "about 1 GB", Ru: "около 1 ГБ"}}
	wantContainer := Container{
		Relay:      []string{"socat", "STDIO", "UNIX-CONNECT:/run/ide/ide.sock"},
		CodeServer: &CodeServer{Settings: "/home/learner/data/User/settings.json"},
		Tmpfs:      []string{"/home/learner", "/run/ide"},
		Cache:      "/cache",
	}
	if !reflect.DeepEqual(read.Build, wantBuild) || !reflect.DeepEqual(read.Container, wantContainer) {
		t.Errorf("the kit is %+v, %+v; want %+v, %+v", read.Build, read.Container, wantBuild, wantContainer)
	}
	if !read.Container.Web() || read.Container.Interface() != "code-server" {
		t.Errorf("the container is web %v, %q, want code-server", read.Container.Web(), read.Container.Interface())
	}

	// None of it is required: a kit with no web interface, no tmpfs and no cache.
	bare, err := ReadKit([]byte(kit))
	if err != nil || bare.Container.Web() || bare.Container.Interface() != "" {
		t.Errorf("a kit with no container is %+v, %v", bare.Container, err)
	}
	web, err := ReadKit([]byte(kit + "container:\n  relay: [relay]\n"))
	if err != nil || web.Container.Interface() != "web" {
		t.Errorf("a kit of another web interface is %+v, %v", web.Container, err)
	}

	for name, test := range map[string]struct{ raw, why string }{
		"a fact in one language":    {kit + "build:\n  time: {en: a minute}\n", "time of the build is in one language"},
		"a fact of two lines":       {kit + "build:\n  time: {en: \"a\\nb\", ru: b}\n", "time of the build is more than one line"},
		"an unknown fact":           {kit + "build:\n  price: {en: a, ru: b}\n", "there is no field price here"},
		"an unknown part":           {kit + "container:\n  command: [sh]\n", "there is no field command here"},
		"an empty word of a relay":  {kit + "container:\n  relay: [node, '']\n", "an empty word"},
		"code-server with no relay": {kit + "container:\n  codeServer: {settings: /a/settings.json}\n", "no relay"},
		"settings not absolute":     {kit + "container:\n  relay: [r]\n  codeServer: {settings: a/settings.json}\n", "not absolute"},
		"no settings":               {kit + "container:\n  relay: [r]\n  codeServer: {}\n", "the path is empty"},
		"settings on no tmpfs":      {kit + "container:\n  relay: [r]\n  codeServer: {settings: /etc/s.json}\n  tmpfs: [/home]\n", "on no tmpfs"},
		"settings, a tmpfs itself":  {kit + "container:\n  relay: [r]\n  codeServer: {settings: /home}\n  tmpfs: [/home]\n", "on no tmpfs"},
		"a tmpfs not clean":         {kit + "container:\n  tmpfs: [/home/../etc]\n", "not absolute and clean"},
		"a tmpfs of the root":       {kit + "container:\n  tmpfs: [/]\n", "the root"},
		"a tmpfs with a comma":      {kit + "container:\n  tmpfs: ['/a,b']\n", "a comma"},
		"a tmpfs with a colon":      {kit + "container:\n  tmpfs: ['/a:rw']\n", "a colon"},
		"a tmpfs on the workspace":  {kit + "container:\n  tmpfs: [/workspace/x]\n", "meets /workspace"},
		"a tmpfs on /tmp":           {kit + "container:\n  tmpfs: [/tmp]\n", "meets /tmp"},
		"two tmpfs in each other":   {kit + "container:\n  tmpfs: [/home, /home/coder]\n", "meets /home"},
		"the same tmpfs twice":      {kit + "container:\n  tmpfs: [/run, /run]\n", "meets /run"},
		"the cache in a tmpfs":      {kit + "container:\n  tmpfs: [/home]\n  cache: /home/cache\n", "meets /home"},
		"the cache relative":        {kit + "container:\n  cache: cache\n", "not absolute"},
	} {
		if _, err := ReadKit([]byte(test.raw)); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
}

func TestReadKitWiden(t *testing.T) {
	const kit = "id: go\nname: Go\npurpose:\n  en: p\n  ru: п\ndescription:\n  en: d\n  ru: о\n" +
		"categories:\n  - id: languages\n    name: {en: Languages, ru: Языки}\ntutor: t\n" + oneExample
	for name, test := range map[string]struct {
		raw  string
		want []Widening
	}{
		"none":            {kit, nil},
		"empty":           {kit + "container:\n  widen: []\n", []Widening{}},
		"namespaces":      {kit + "container:\n  widen: [namespaces]\n", []Widening{Namespaces}},
		"both":            {kit + "container:\n  widen: [namespaces, tun]\n", []Widening{Namespaces, TUN}},
		"tun named first": {kit + "container:\n  widen: [tun, namespaces]\n", []Widening{TUN, Namespaces}},
		"aslr alone":      {kit + "container:\n  widen: [aslr]\n", []Widening{ASLR}},
		"all three":       {kit + "container:\n  widen: [aslr, tun, namespaces]\n", []Widening{ASLR, TUN, Namespaces}},
		"perf alone":      {kit + "container:\n  widen: [perf]\n", []Widening{Perf}},
		"all four":        {kit + "container:\n  widen: [perf, aslr, tun, namespaces]\n", []Widening{Perf, ASLR, TUN, Namespaces}},
	} {
		read, err := ReadKit([]byte(test.raw))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !reflect.DeepEqual(read.Container.Widen, test.want) {
			t.Errorf("%s: widen is %q, want %q", name, read.Container.Widen, test.want)
		}
		for _, each := range Widenings {
			if read.Container.Widens(each) != slices.Contains(test.want, each) {
				t.Errorf("%s: widens %s is %v", name, each, read.Container.Widens(each))
			}
		}
		// Said in gradus's order, whatever the kit's, and [] for none.
		var ordered []Widening
		for _, each := range Widenings {
			if slices.Contains(test.want, each) {
				ordered = append(ordered, each)
			}
		}
		if got := read.Container.Widened(); got == nil || !slices.Equal(got, ordered) {
			t.Errorf("%s: widened is %q, want %q", name, got, ordered)
		}
	}
	for name, test := range map[string]struct{ raw, why string }{
		"an unknown name":         {kit + "container:\n  widen: [network]\n", `widen names "network", which gradus does not know`},
		"a capability":            {kit + "container:\n  widen: [namespaces, NET_ADMIN]\n", `"NET_ADMIN", which gradus does not know`},
		"a name twice":            {kit + "container:\n  widen: [namespaces, namespaces]\n", `widen names "namespaces" twice`},
		"aslr twice":              {kit + "container:\n  widen: [aslr, namespaces, aslr]\n", `widen names "aslr" twice`},
		"tun beside aslr alone":   {kit + "container:\n  widen: [aslr, tun]\n", `"tun" without "namespaces"`},
		"a value of personality":  {kit + "container:\n  widen: [ADDR_NO_RANDOMIZE]\n", "which gradus does not know"},
		"perf twice":              {kit + "container:\n  widen: [perf, aslr, perf]\n", `widen names "perf" twice`},
		"a capability of perf":    {kit + "container:\n  widen: [PERFMON]\n", "which gradus does not know"},
		"tun beside perf alone":   {kit + "container:\n  widen: [perf, tun]\n", `"tun" without "namespaces"`},
		"tun without namespaces":  {kit + "container:\n  widen: [tun]\n", `"tun" without "namespaces"`},
		"a word, not a list":      {kit + "container:\n  widen: namespaces\n", "is expected here"},
		"a name of another case":  {kit + "container:\n  widen: [Namespaces]\n", "which gradus does not know"},
		"a name with its setting": {kit + "container:\n  widen: [{namespaces: true}]\n", "is expected here"},
	} {
		if _, err := ReadKit([]byte(test.raw)); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
}

func TestReadKitCI(t *testing.T) {
	const kit = "id: go\nname: Go\npurpose:\n  en: p\n  ru: п\ndescription:\n  en: d\n  ru: о\n" +
		"categories:\n  - id: languages\n    name: {en: Languages, ru: Языки}\ntutor: t\n" + oneExample
	for raw, want := range map[string]bool{kit: true, kit + "ci: true\n": true, kit + "ci: false\n": false} {
		read, err := ReadKit([]byte(raw))
		if err != nil || read.OnCI() != want {
			t.Errorf("%q: on CI %v, %v; want %v", raw[len(kit):], read.OnCI(), err, want)
		}
	}
	for name, raw := range map[string]string{"a word": kit + "ci: local\n", "a list": kit + "ci: [false]\n"} {
		if _, err := ReadKit([]byte(raw)); err == nil || !strings.Contains(err.Error(), "is expected here") {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
