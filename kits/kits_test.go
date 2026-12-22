package kits_test

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The kits of the binary are read whole, in the order of their ids, each with every part of its
// folder: a kit that fails is found here, not by a learner.
func TestTheKitsOfTheBinaryAreRead(t *testing.T) {
	if len(kits.Builtin) == 0 {
		t.Fatal("the binary has no kit")
	}
	if !slices.IsSortedFunc(kits.Builtin, func(a, b kits.Kit) int { return strings.Compare(a.ID, b.ID) }) {
		t.Error("the kits are not in the order of their ids")
	}
	for _, kit := range kits.Builtin {
		if kit.Name == "" || kit.Purpose.En == "" || kit.Description.Ru == "" || !bytes.HasPrefix(kit.Picture, []byte("<svg")) ||
			strings.TrimSpace(kit.Prompt) == "" || len(kit.Image.Files) == 0 || kit.Example != nil {
			t.Errorf("the kit %s is %+v", kit.ID, kit)
		}
	}
}

// The kits of the repository's folder are those of the binary, each with its example, which the
// binary does not embed: a file of a kit's folder the contract does not name, which the binary does
// not embed either, or a kit with no example, fails here.
func TestTheKitsOfTheRepositoryAreTheBinarys(t *testing.T) {
	repository, err := kits.ReadRepository(".")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(kits.IDs(repository), kits.IDs(kits.Builtin)) {
		t.Fatalf("the repository's kits are %v, the binary's %v", kits.IDs(repository), kits.IDs(kits.Builtin))
	}
	for i, kit := range repository {
		built := kits.Builtin[i]
		if kit.Example == nil || kit.Prompt != built.Prompt || kit.Commands.String() != built.Commands.String() ||
			!slices.Equal(kit.Commands.Example, built.Commands.Example) || len(kit.Image.Files) != len(built.Image.Files) {
			t.Errorf("the kit %s of the repository is not the binary's", kit.ID)
		}
		for j, file := range kit.Image.Files {
			if j < len(built.Image.Files) && (file.Path != built.Image.Files[j].Path || !bytes.Equal(file.Content, built.Image.Files[j].Content)) {
				t.Errorf("the file %s of the image of %s is not the binary's", file.Path, kit.ID)
			}
		}
	}
	// The package's own files beside the kits are left out; any other file there is not.
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "notes.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := kits.ReadRepository(folder); err == nil || !strings.Contains(err.Error(), "notes.md is a file among the folders") {
		t.Errorf("a file among the kits: %v", err)
	}
}

// Every command a kit's prompt names in backquotes, whose program is one of its list's, is one the
// list allows: a command the list refuses would send the model to a run that fails. And the prompt
// names the first command of its list, the kit's check, as the kits of this repository write it
// first: a prompt that lost the sentence of how a solution is checked fails here.
func TestAKitsPromptNamesCommandsItsListAllows(t *testing.T) {
	for _, kit := range kittest.Kits(t) {
		if len(kit.Commands.Commands) == 0 {
			continue
		}
		programs := map[string]bool{}
		for _, command := range kit.Commands.Commands {
			programs[command.Run[0]] = true
		}
		check := kit.Commands.Commands[0].Run
		checked := false
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(kit.Prompt, -1) {
			argv := strings.Fields(m[1])
			if len(argv) == 0 || !programs[argv[0]] {
				continue
			}
			if err := kit.Commands.Allow(argv); err != nil {
				t.Errorf("the prompt of %s names %q, which its list refuses: %v", kit.ID, m[1], err)
			}
			if len(argv) >= len(check) && slices.Equal(argv[:len(check)], check) {
				checked = true
			}
		}
		if !checked {
			t.Errorf("the prompt of %s does not name %q, the first command of its list", kit.ID, check)
		}
	}
}

func TestReadTheKitsOfAFolder(t *testing.T) {
	read, err := kits.Read(kittest.Folder())
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 1 {
		t.Fatalf("the kits are %+v", read)
	}
	kit := read[0]
	picture, _ := fs.ReadFile(kittest.Folder(), "abacus/kit.svg")
	if kit.ID != kittest.ID || kit.Name != "Abacus" || kit.Purpose.Ru != "Устный счёт на счётах: набор тестов." ||
		!bytes.Equal(kit.Picture, picture) || !strings.Contains(kit.Prompt, "`abacus count`") {
		t.Errorf("the kit is %+v", kit)
	}
	if kit.Commands.Limit != 30*time.Second || kit.Commands.String() != "abacus count and paths; abacus check with -strict and paths" ||
		!slices.Equal(kit.Commands.Example, []string{"abacus", "check", "-strict", "."}) {
		t.Errorf("the commands are %+v", kit.Commands)
	}
	if sums, err := fs.ReadFile(kit.Example, "sums.txt"); err != nil || !strings.HasPrefix(string(sums), "ooo + oo = ooooo\n") {
		t.Errorf("the example's sums are %q, %v", sums, err)
	}
	english, _ := fs.ReadFile(kittest.Folder(), "abacus/image/README.md")
	russian, _ := fs.ReadFile(kittest.Folder(), "abacus/image/README.ru.md")
	if kit.Environment != (kits.Environment{Form: kits.Markdown, Text: language.Words{En: string(english), Ru: string(russian)}}) ||
		!strings.Contains(kit.Environment.Text.Ru, "Счёты тестов") {
		t.Errorf("the description of the environment is %+v", kit.Environment)
	}
	// The image: its context without the description, in the order of the paths; the marks of the
	// steps BuildKit numbers — the FROM of scratch it does not —, the beads' alone named.
	var paths []string
	for _, file := range kit.Image.Files {
		paths = append(paths, file.Path)
	}
	dockerfile, _ := fs.ReadFile(kittest.Folder(), "abacus/image/Dockerfile")
	beads, found := kit.Image.File("beads.txt")
	if !slices.Equal(paths, []string{"Dockerfile", "abacus.go", "beads.txt"}) || !bytes.Equal(kit.Image.Dockerfile(), dockerfile) ||
		!found || string(beads) != "10\n" {
		t.Errorf("the image's files are %v", paths)
	}
	if _, found := kit.Image.File("README.md"); found {
		t.Error("the description of the environment is a file of the image's context")
	}
	if !slices.Equal(kit.Image.Marks, []string{"", "", "", "", "", "Костяшки", ""}) {
		t.Errorf("the marks are %q", kit.Image.Marks)
	}
	if len(kit.Hosts) != 1 || kit.Hosts[0].What.Ru != "Go для сборки abacus" || !slices.Equal(kit.Hosts[0].Hosts, dockerHub) {
		t.Errorf("the hosts are %+v", kit.Hosts)
	}
	if kit.StepIn("Костяшки", language.English) != "Beads" || kit.StepIn("Костяшки", language.Russian) != "Костяшки" ||
		kit.StepIn("WORKDIR /abacus", language.English) != "WORKDIR /abacus" {
		t.Errorf("the steps are %v", kit.Steps)
	}
}

// The marks of a Dockerfile: one for each step BuildKit numbers, whatever the case of its
// instruction and whatever space follows it, the lines of an instruction continued skipped, a comment
// of another kind or an instruction BuildKit does not number between a mark and its step, and a FROM
// of scratch, flags before it or not, not a step.
func TestTheMarksOfADockerfile(t *testing.T) {
	folder := fstest.MapFS{}
	if err := fs.WalkDir(kittest.Folder(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(kittest.Folder(), path)
		folder[path] = &fstest.MapFile{Data: raw}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	folder["abacus/image/Dockerfile"] = &fstest.MapFile{Data: []byte(`# step: base
from busybox:1@sha256:0
ARG A=1
# step: Костяшки
# another comment
ENV B=2
RUN echo \
    # step: not a mark, inside an instruction
    two
add x /x
# step: the last
Workdir	/w
USER 1
FROM --platform=linux/amd64 scratch AS empty
COPY	--from=0 /x /x
`)}
	read, err := kits.Read(folder)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"base", "Костяшки", "", "the last", ""}; !slices.Equal(read[0].Image.Marks, want) {
		t.Errorf("the marks are %q, want %q", read[0].Image.Marks, want)
	}
}

// A category two kits name is one: the same name in both, in each language, or the registry fails.
func TestACategoryIsNamedAlikeByEveryKit(t *testing.T) {
	raw, err := fs.ReadFile(kittest.Folder(), "abacus/kit.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// twins is the folder of the kit of the tests and of its copy, beads, whose description is
	// edited: old replaced by new.
	twins := func(old, new string) fstest.MapFS {
		yaml := strings.Replace(string(raw), "id: abacus", "id: beads", 1)
		if !strings.Contains(yaml, old) {
			t.Fatalf("the kit's description holds no %q", old)
		}
		folder := fstest.MapFS{}
		if err := fs.WalkDir(kittest.Folder(), ".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := fs.ReadFile(kittest.Folder(), path)
			folder[path] = &fstest.MapFile{Data: data}
			folder[strings.Replace(path, "abacus/", "beads/", 1)] = &fstest.MapFile{Data: data}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		folder["beads/kit.yaml"] = &fstest.MapFile{Data: []byte(strings.Replace(yaml, old, new, 1))}
		return folder
	}
	read, err := kits.Read(twins("id: arithmetic\n    name: {en: Arithmetic, ru: Арифметика}", "id: counting\n    name: {en: Counting, ru: Счёт}"))
	if err != nil || len(read) != 2 || read[1].Categories[1].ID != "counting" {
		t.Fatalf("two kits of a category alike and one apart: %+v, %v", read, err)
	}
	for name, test := range map[string]struct{ old, new, why string }{
		"in Russian":         {"ru: Арифметика", "ru: Счёт", `the category arithmetic is named "Arithmetic", "Арифметика" by the kit abacus and "Arithmetic", "Счёт" by the kit beads`},
		"in English":         {"en: Arithmetic", "en: Counting", `the category arithmetic is named "Arithmetic", "Арифметика" by the kit abacus and "Counting", "Арифметика" by the kit beads`},
		"a name of two keys": {"id: arithmetic", "id: counting", `the name "Arithmetic" is of the categories arithmetic and counting`},
		"a Russian name of two keys": {
			"id: arithmetic\n    name: {en: Arithmetic,", "id: counting\n    name: {en: Counting,", `the name "Арифметика" is of the categories arithmetic and counting`,
		},
	} {
		if _, err := kits.Read(twins(test.old, test.new)); err == nil || err.Error() != test.why {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
	// The kits of the binary and the kit of the tests are checked together, as the tests take them.
	if err := kits.CheckCategories(kittest.Kits(t)); err != nil {
		t.Error(err)
	}
}

func TestReadTheKitsOfAFolderStrictly(t *testing.T) {
	good := fstest.MapFS{}
	if err := fs.WalkDir(kittest.Folder(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(kittest.Folder(), path)
		good[path] = &fstest.MapFile{Data: raw}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := kits.Read(good); err != nil {
		t.Fatalf("the copy of the folder: %v", err)
	}
	moved := func(from, to string) fstest.MapFS {
		folder := fstest.MapFS{}
		for path, file := range good {
			folder[strings.Replace(path, from, to, 1)] = file
		}
		return folder
	}
	// changed is the good folder with the files of set written and those of gone taken out.
	changed := func(set map[string]string, gone ...string) fstest.MapFS {
		folder := fstest.MapFS{}
		for name, file := range good {
			folder[name] = file
		}
		for path, data := range set {
			folder[path] = &fstest.MapFile{Data: []byte(data)}
		}
		for _, path := range gone {
			delete(folder, path)
		}
		return folder
	}
	with := func(path, data string) fstest.MapFS { return changed(map[string]string{path: data}) }
	without := func(paths ...string) fstest.MapFS { return changed(nil, paths...) }
	// emptied is the good folder with the folder dir holding nothing.
	emptied := func(dir string) fstest.MapFS {
		folder := fstest.MapFS{dir: &fstest.MapFile{Mode: fs.ModeDir | 0o755}}
		for name, file := range good {
			if !strings.HasPrefix(name, dir+"/") {
				folder[name] = file
			}
		}
		return folder
	}
	// symlinked is the good folder with a link at the path.
	symlinked := func(path string) fstest.MapFS {
		folder := changed(nil)
		folder[path] = &fstest.MapFile{Data: []byte("sums.txt"), Mode: fs.ModeSymlink}
		return folder
	}
	html := map[string]string{"abacus/image/README.html": "<p>x", "abacus/image/README.ru.html": "<p>x"}
	raw, _ := fs.ReadFile(kittest.Folder(), "abacus/kit.yaml")
	yaml := string(raw)
	// edited is the folder with the kit's description edited: old replaced by new, once.
	edited := func(old, new string) fstest.MapFS {
		if !strings.Contains(yaml, old) {
			t.Fatalf("the kit's description holds no %q", old)
		}
		return with("abacus/kit.yaml", strings.Replace(yaml, old, new, 1))
	}
	// image are the files of the folder of the image.
	var image []string
	for path := range good {
		if strings.HasPrefix(path, "abacus/image/") {
			image = append(image, path)
		}
	}
	// The description in HTML in place of Markdown, and the image with no description.
	for name, test := range map[string]struct {
		folder fstest.MapFS
		want   kits.Environment
	}{
		"in HTML": {
			changed(html, "abacus/image/README.md", "abacus/image/README.ru.md"),
			kits.Environment{Form: kits.HTML, Text: language.Words{En: "<p>x", Ru: "<p>x"}},
		},
		"none": {without("abacus/image/README.md", "abacus/image/README.ru.md"), kits.Environment{}},
	} {
		read, err := kits.Read(test.folder)
		if err != nil || read[0].Environment != test.want {
			t.Errorf("%s: got %+v, %v; want %+v", name, read, err, test.want)
		}
	}
	for name, test := range map[string]struct {
		folder fstest.MapFS
		why    string
	}{
		"a file among the folders":      {with("README.md", "x"), "README.md is a file among the folders"},
		"a file the contract lacks":     {with("abacus/notes.md", "x"), "the file notes.md is not one a kit holds"},
		"a hidden file":                 {with("abacus/.DS_Store", "x"), "the file .DS_Store is not one a kit holds"},
		"a folder in a kit":             {with("abacus/tests/main.go", "x"), "the folder tests is not one a kit holds"},
		"no example":                    {without("abacus/example/sums.txt"), "there is no folder example"},
		"an example of no file":         {emptied("abacus/example"), "example: there is no file"},
		"an example not a file":         {symlinked("abacus/example/link"), "example: link is not a file"},
		"a file named image":            {changed(map[string]string{"abacus/image": "x"}, image...), "the file image is not one a kit holds"},
		"no image":                      {without(image...), "there is no folder image"},
		"no Dockerfile":                 {without("abacus/image/Dockerfile"), "image: there is no Dockerfile"},
		"a step the Dockerfile lacks":   {edited("Костяшки: Beads", "Счёт: Count"), `kit.yaml: the step "Счёт" is not one its Dockerfile names`},
		"a step of no English name":     {edited("Костяшки: Beads", `Костяшки: ""`), `kit.yaml: the step "Костяшки" is named ""`},
		"a host of no name":             {edited("[registry-1.docker.io,", `["registry 1",`), `kit.yaml: the hosts 1, Go to build abacus: "registry 1" is not the name of a host`},
		"hosts with no host":            {edited("[registry-1.docker.io, auth.docker.io, production.cloudfront.docker.com]", "[]"), "kit.yaml: the hosts 1, Go to build abacus: there is no host"},
		"hosts of no words":             {edited("ru: Go для сборки abacus}", `ru: ""}`), "kit.yaml: the hosts 1: what is fetched is missing"},
		"two marks for a step":          {with("abacus/image/Dockerfile", "FROM scratch\n# step: a\n# step: b\nCOPY x /\n"), "image: Dockerfile: line 3 names a step, and line 2 named one with no instruction between"},
		"a mark of no name":             {with("abacus/image/Dockerfile", "# step:\nFROM scratch\n"), "image: Dockerfile: line 1 names a step with no name"},
		"a mark with no step":           {with("abacus/image/Dockerfile", "FROM scratch\nCOPY x /\n# step: a\nENV A=b\n"), "image: Dockerfile: line 3 names a step, and no instruction follows"},
		"a description in one language": {without("abacus/image/README.ru.md"), "image: the description is in README.md or README.ru.md alone"},
		"a description in two forms":    {changed(html), "image: the description is in Markdown and in HTML"},
		"a blank description":           {with("abacus/image/README.ru.md", "\n "), "image: README.ru.md is blank"},
		"no prompt":                     {without("abacus/prompt.md"), "there is no prompt.md"},
		"no picture":                    {without("abacus/kit.svg"), "there is no kit.svg"},
		"a folder not named its id":     {moved("abacus/", "beads/"), `the id is "abacus", not the name of its folder`},
		"a blank prompt":                {with("abacus/prompt.md", " \n"), "prompt.md: the prompt is blank"},
		"a description that fails":      {with("abacus/kit.yaml", "id: abacus\n"), "kit.yaml: the field name is missing or empty"},
		"a picture that fails":          {with("abacus/kit.svg", "<svg/>"), "kit.svg: the element svg is not in the namespace of SVG"},
		"a list of commands failing":    {with("abacus/teacher.yaml", "limit: 1m\n"), "teacher.yaml: there is no command, and a limit"},
		"code-server with no settings": {
			with("abacus/kit.yaml", yaml+"container:\n  relay: [r]\n  codeServer: {settings: /h/s.json}\n  tmpfs: [/h]\n"),
			"kit.yaml: code-server is named, and its image has no settings.json",
		},
	} {
		if _, err := kits.Read(test.folder); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
}

// The tutor is told the kits, each by its id, its name and its own words for the tutor, so that it
// chooses the course's kit by its id; a kit is found by that id.
func TestTheKitsAreSaidToTheTutorAndFoundByTheirIDs(t *testing.T) {
	all := kittest.Kits(t)
	ids := kits.IDs(all)
	if !slices.Contains(ids, kittest.ID) || len(ids) != len(all) || !slices.IsSorted(ids) {
		t.Fatalf("the ids are %v", ids)
	}
	said := kits.Say(all)
	for _, kit := range all {
		if !strings.Contains(said, "- `"+kit.ID+"`, "+kit.Name+". "+kit.Tutor) {
			t.Errorf("the kits are said as %q, without %s", said, kit.ID)
		}
		found, ok := kits.Find(all, kit.ID)
		if !ok || found.ID != kit.ID || found.Prompt != kit.Prompt {
			t.Errorf("the kit %s is found as %+v, %v", kit.ID, found.ID, ok)
		}
	}
	if !strings.Contains(said, "names the course's kit by its id, as `kit`") {
		t.Errorf("the kits are said as %q", said)
	}
	if _, ok := kits.Find(all, "none"); ok {
		t.Error("a kit of no id is found")
	}
}

// The tile of «Наборы» shows no name under its picture, which writes it (DECISIONS.md, entry 41):
// the picture of a kit of this repository writes the kit's name in a text of its own, so that a
// picture of no name, or of another, fails here. A rule of the repository's kits, not of the
// contract, which reads a picture of any drawing.
func TestThePictureOfAKitWritesItsName(t *testing.T) {
	for _, kit := range kits.Builtin {
		decoder := xml.NewDecoder(bytes.NewReader(kit.Picture))
		var texts []string
		inText := false
		for {
			token, err := decoder.Token()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatalf("the picture of %s: %v", kit.ID, err)
			}
			switch token := token.(type) {
			case xml.StartElement:
				inText = token.Name.Local == "text"
			case xml.EndElement:
				inText = false
			case xml.CharData:
				if inText {
					texts = append(texts, strings.TrimSpace(string(token)))
				}
			}
		}
		if !slices.Contains(texts, kit.Name) {
			t.Errorf("the picture of %s writes %q, not its name %q", kit.ID, texts, kit.Name)
		}
	}
}

// A step of a kit of this repository named in Russian has its name in English in kit.yaml, so
// that the card of a build speaks the language of the interface: a mark changed, a version raised,
// its English name not, fails here; a step of a name of programs and versions alone is the same in
// either language.
func TestTheStepsOfTheKitsHaveTheirNamesInEnglish(t *testing.T) {
	cyrillic := regexp.MustCompile(`\p{Cyrillic}`)
	for _, kit := range kittest.Kits(t) {
		for _, mark := range kit.Image.Marks {
			if cyrillic.MatchString(mark) && cyrillic.MatchString(kit.StepIn(mark, language.English)) {
				t.Errorf("the step %q of %s has no name in English", mark, kit.ID)
			}
		}
	}
}

// A kit of this repository has three examples of courses, as many as a row of its page holds, and
// the request of each names the kit, so that the tutor, which is told none of them, can choose it by
// the request alone (DECISIONS.md, entry 41): its name, or, for a kit whose name is not the
// subject's words, a word of its own.
func TestTheKitsOfTheRepositoryHaveThreeExamples(t *testing.T) {
	// The patterns of the words that name a kit whose name a request does not say as it is. A name
	// is a word of its own, in its own case: Go is not the "go" of "algorithms", Lean not "clean".
	named := map[string]map[string]string{
		"sql":           {language.English: `\bSQL\b|PostgreSQL`, language.Russian: `\bSQL\b|PostgreSQL`},
		"math":          {language.English: `(?i)\b(calculus|algebra|probability)`, language.Russian: `(?i)анализ|алгебр|вероятност`},
		"llm":           {language.English: `(?i)\blanguage model`, language.Russian: `(?i)языков`},
		"system-design": {language.English: `(?i)\bsystem design\b`, language.Russian: `(?i)проектировани. систем`},
		"networks":      {language.English: `(?i)\bnetworks?\b`, language.Russian: `(?i)сет(?:и|ев)`},
		"compilers":     {language.English: `(?i)\bcompilers?\b`, language.Russian: `(?i)компилятор`},
	}
	for _, kit := range kits.Builtin {
		if len(kit.Examples) != 3 {
			t.Errorf("%s has %d examples of courses, want 3", kit.ID, len(kit.Examples))
		}
		for i, example := range kit.Examples {
			for _, lang := range []string{language.English, language.Russian} {
				words := wordOf(kit.Name)
				if own, found := named[kit.ID]; found {
					words = own[lang]
				}
				if !regexp.MustCompile(words).MatchString(example.Request.In(lang)) {
					t.Errorf("the request %d of %s in %s names neither %q nor %s: %q", i+1, kit.ID, lang, kit.Name, words, example.Request.In(lang))
				}
			}
		}
	}
}

// wordOf is the pattern of a name as a word of its own: after no letter or digit where it starts
// with one, and followed by no letter, digit or plus where it ends with one, so that C is not the
// C of C++; a name that ends in a sign, as the pluses of C++, ends where it ends.
func wordOf(name string) string {
	word := regexp.MustCompile(`^\w`)
	pattern := regexp.QuoteMeta(name)
	if word.MatchString(name) {
		pattern = `\b` + pattern
	}
	if last := name[len(name)-1:]; word.MatchString(last) {
		pattern += `(?:[^\w+]|$)`
	}
	return pattern
}

// A name is a word of its own in a request: C is not named by C++, nor Go by Golang, and C++ is
// named before a sign as before a space.
func TestWordOfBoundsANameAsAWord(t *testing.T) {
	for _, c := range []struct {
		name, text string
		named      bool
	}{
		{"C", "Learn C from scratch", true},
		{"C", "Learn C.", true},
		{"C", "Learn C++ from scratch", false},
		{"Go", "Learn Golang", false},
		{"Go", "algorithms", false},
		{"C++", "Learn C++ from scratch", true},
		{"C++", "Learn C++.", true},
		{"C++", "Learn C from scratch", false},
	} {
		if got := regexp.MustCompile(wordOf(c.name)).MatchString(c.text); got != c.named {
			t.Errorf("%q in %q: named %v, want %v", c.name, c.text, got, c.named)
		}
	}
}

// The description of a kit's environment is written by hand, beside its image: a description of a
// kit of this repository names each step its Dockerfile names, in each language, as the card of a
// build does, so that a version raised in the Dockerfile and not in the description fails here
// (DECISIONS.md, entry 41).
func TestTheDescriptionsOfTheKitsNameTheStepsOfTheirImages(t *testing.T) {
	for _, kit := range kits.Builtin {
		if kit.Environment.Form == "" {
			continue
		}
		for _, mark := range kit.Image.Marks {
			if mark == "" {
				continue
			}
			for lang, text := range map[string]string{language.Russian: kit.Environment.Text.Ru, language.English: kit.Environment.Text.En} {
				if name := kit.StepIn(mark, lang); !strings.Contains(text, name) {
					t.Errorf("the description of %s in %s does not name the step %q", kit.ID, lang, name)
				}
			}
		}
	}
}

// dockerHub are the hosts of Docker Hub, which the build of the image of the kit of the tests
// reaches for Go's image.
var dockerHub = []string{"registry-1.docker.io", "auth.docker.io", "production.cloudfront.docker.com"}

// A kit of this repository whose start gives code-server a folder of extensions has a manifest
// there: its Dockerfile installs an extension, whose install writes it, or writes it, `[]` for a kit
// of none. code-server cannot write it on the container's read-only root, and without it runs its
// own extensions in the browser, which has none of their code: the preview of Markdown does not
// open (DECISIONS.md, entry 41, "Decided in the task of the mathematics kit"). A rule of the
// repository, not of the contract, which requires nothing of an image.
func TestAKitsFolderOfExtensionsHasItsManifest(t *testing.T) {
	folder := regexp.MustCompile(`--extensions-dir[ =](\S+)`)
	for _, kit := range kits.Builtin {
		start, err := os.ReadFile(filepath.Join(kit.ID, "image", "start.sh"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		named := folder.FindSubmatch(start)
		if named == nil {
			continue
		}
		dockerfile, err := os.ReadFile(filepath.Join(kit.ID, "image", "Dockerfile"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(dockerfile)
		manifest := string(named[1]) + "/extensions.json"
		if !strings.Contains(text, "--install-extension") && !strings.Contains(text, "> "+manifest) {
			t.Errorf("the image of %s gives code-server the folder of extensions %s with no manifest: write %s, [] for no extension", kit.ID, named[1], manifest)
		}
	}
}
