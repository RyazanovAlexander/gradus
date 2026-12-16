package kits_test

import (
	"bytes"
	"io/fs"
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
			strings.TrimSpace(kit.Prompt) == "" || kit.Commands.Limit <= 0 || len(kit.Commands.Commands) == 0 {
			t.Errorf("the kit %s is %+v", kit.ID, kit)
		}
	}
}

// Every command a kit's prompt names in backquotes, whose program is one of its list's, is one the
// list allows: a command the list refuses would send the model to a run that fails. And the prompt
// names the first command of its list, the kit's check, as the kits of this repository write it
// first: a prompt that lost the sentence of how a solution is checked fails here.
func TestAKitsPromptNamesCommandsItsListAllows(t *testing.T) {
	for _, kit := range kittest.Kits(t) {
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
	if kit.Commands.Limit != 30*time.Second || kit.Commands.String() != "abacus count and paths; abacus check with -strict and paths" {
		t.Errorf("the commands are %+v", kit.Commands)
	}
	english, _ := fs.ReadFile(kittest.Folder(), "abacus/image/README.md")
	russian, _ := fs.ReadFile(kittest.Folder(), "abacus/image/README.ru.md")
	if kit.Environment != (kits.Environment{Form: kits.Markdown, Text: language.Words{En: string(english), Ru: string(russian)}}) ||
		!strings.Contains(kit.Environment.Text.Ru, "Счёты тестов") {
		t.Errorf("the description of the environment is %+v", kit.Environment)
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
	html := map[string]string{"abacus/image/README.html": "<p>x", "abacus/image/README.ru.html": "<p>x"}
	// The description in HTML in place of Markdown, the image with no description, and no image.
	for name, test := range map[string]struct {
		folder fstest.MapFS
		want   kits.Environment
	}{
		"in HTML": {
			changed(html, "abacus/image/README.md", "abacus/image/README.ru.md"),
			kits.Environment{Form: kits.HTML, Text: language.Words{En: "<p>x", Ru: "<p>x"}},
		},
		"none":     {changed(map[string]string{"abacus/image/Dockerfile": "FROM x"}, "abacus/image/README.md", "abacus/image/README.ru.md"), kits.Environment{}},
		"no image": {without("abacus/image/README.md", "abacus/image/README.ru.md"), kits.Environment{}},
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
		"a folder in a kit":             {with("abacus/example/main.go", "x"), "the folder example is not one a kit holds"},
		"a file named image":            {changed(map[string]string{"abacus/image": "x"}, "abacus/image/README.md", "abacus/image/README.ru.md"), "the file image is not one a kit holds"},
		"a description in one language": {without("abacus/image/README.ru.md"), "image: the description is in README.md or README.ru.md alone"},
		"a description in two forms":    {changed(html), "image: the description is in Markdown and in HTML"},
		"a blank description":           {with("abacus/image/README.ru.md", "\n "), "image: README.ru.md is blank"},
		"no prompt":                     {without("abacus/prompt.md"), "there is no prompt.md"},
		"no picture":                    {without("abacus/kit.svg"), "there is no kit.svg"},
		"a folder not named its id":     {moved("abacus/", "beads/"), `the id is "abacus", not the name of its folder`},
		"a blank prompt":                {with("abacus/prompt.md", " \n"), "prompt.md: the prompt is blank"},
		"a description that fails":      {with("abacus/kit.yaml", "id: abacus\n"), "kit.yaml: the field name is missing or empty"},
		"a picture that fails":          {with("abacus/kit.svg", "<svg/>"), "kit.svg: the element svg is not in the namespace of SVG"},
		"a list of commands failing":    {with("abacus/teacher.yaml", "limit: 1m\n"), "teacher.yaml: there is no command"},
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
