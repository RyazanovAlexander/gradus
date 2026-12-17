// Package kits is gradus's registry of kits (DECISIONS.md, entry 41): each kit is a folder of
// this one, kits/<id>/, embedded into the binary, and gradus knows a kit only by the contract of
// its folder, never by its name. A kit's folder holds its description, kit.yaml, with what the
// tutor is told of it before the goal, when the tutor chooses the course's kit in the draft of
// the goal, and the picture of its tile, kit.svg (entry 36); its part of the teacher's prompt,
// prompt.md, added after the teacher's part for the route once the goal is confirmed (entry 9);
// and what the model may run, teacher.yaml (entries 14 and 35); and the folder of its image,
// image/: the context of the build of the image, wholly the kit's, its Dockerfile among it, and the
// description of the kit's environment, in Markdown or in HTML, in each language of the interface
// (entry 41), which is no part of the context; and its example, example/: the folder of a lesson,
// with what a task of the kit looks like, which the example's command of its teacher.yaml passes in
// a container of the kit. The binary embeds every part of a kit's folder but its example, which
// gradus never reads while it runs, and which Go cannot embed where it is a module of its own, as
// the Go kit's is: the tests read the examples from the repository's folder, by ReadRepository.
package kits

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// Builtin are the kits built into the binary, in the order of their ids, with no example: read
// once, as the teacher's prompt is; a kit that cannot be read is a fault of gradus, found by its
// first test.
var Builtin = func() []Kit {
	kits, err := read(files, false, nil)
	if err != nil {
		panic(fmt.Sprintf("the kits: %v", err))
	}
	return kits
}()

// files are the folders of the kits, but their examples: the files the contract names, and every
// file of the folder of each image, those whose name starts with a dot or an underscore among them,
// so that no file of an image's context is left out of its build. A file of a kit's folder that the
// contract does not name is not embedded: ReadRepository, which a test runs on this folder, reads
// it, and fails.
//
//go:embed all:*/kit.yaml all:*/kit.svg all:*/prompt.md all:*/teacher.yaml all:*/image
var files embed.FS

// The files of a kit's folder, each required, and no other.
const (
	descriptionFile = "kit.yaml"
	pictureFile     = "kit.svg"
	promptFile      = "prompt.md"
	commandsFile    = "teacher.yaml"
)

// contract are the names of the files of a kit's folder.
var contract = []string{descriptionFile, pictureFile, promptFile, commandsFile}

// imageFolder is the folder of a kit's image: the context of its build and, if the kit has one, the
// description of its environment. A kit's folder holds it.
const imageFolder = "image"

// exampleFolder is the folder of a kit's example, a lesson. A kit's folder of the repository holds
// it; the binary's does not.
const exampleFolder = "example"

// Form is the form of the description of a kit's environment: none, Markdown or HTML.
type Form string

const (
	// Markdown is drawn as the chat draws the tutor's words.
	Markdown Form = "markdown"
	// HTML is one whole document, shown in a frame of its own in a sandbox.
	HTML Form = "html"
)

// forms are the files of each form of the description, English first, then Russian.
var forms = []struct {
	form  Form
	files [2]string
}{
	{Markdown, [2]string{"README.md", "README.ru.md"}},
	{HTML, [2]string{"README.html", "README.ru.html"}},
}

// Environment is the description of a kit's environment (DECISIONS.md, entry 41), the kit's own,
// which the kit's page shows: its form, none when the kit has no description, and its text in each
// language of the interface.
type Environment struct {
	Form Form
	Text language.Words
}

// Read reads the kits of a folder, fsys, strictly, as the repository holds them, each with its
// example: each folder at its top is a kit, named by its id, in the order of their ids. A file at
// its top, a kit's folder that holds a file the contract does not name, a folder other than image/
// and example/, or lacks a file the contract names, image/ or example/, a folder whose name is not
// its kit's id, a prompt that is blank, a description of the environment that readEnvironment
// refuses, an image that readImage refuses, an example that readExample refuses, a step of
// kit.yaml its Dockerfile does not name, code-server named by a kit whose image has no
// settings.json of it, or a file of the kit that its own reading fails, fails it.
func Read(fsys fs.FS) ([]Kit, error) {
	return read(fsys, true, nil)
}

// ReadRepository reads the kits of this folder of the repository, at dir on the disk, as Read
// reads a folder, each with its example: the tests' way to the examples, which the binary does not
// embed. The files of this package at its top, its Go, are left out; any other file there fails it.
func ReadRepository(dir string) ([]Kit, error) {
	return read(os.DirFS(dir), true, func(name string) bool { return path.Ext(name) == ".go" })
}

// read reads the kits of fsys, each with its example or, the binary's, with none, leaving out the
// files at its top that own says are not the kits'.
func read(fsys fs.FS, examples bool, own func(string) bool) ([]Kit, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	kits := make([]Kit, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			if own != nil && own(entry.Name()) {
				continue
			}
			return nil, fmt.Errorf("%s is a file among the folders of the kits", entry.Name())
		}
		kit, err := readKit(fsys, entry.Name(), examples)
		if err != nil {
			return nil, fmt.Errorf("the kit %s: %w", entry.Name(), err)
		}
		kits = append(kits, kit)
	}
	if err := CheckCategories(kits); err != nil {
		return nil, err
	}
	return kits, nil
}

// CheckCategories checks that a category is one across the kits ks: a key two kits name has the
// same name, in each language, in both, and a name, in either language, is that of one key, so
// that the filter of the page of kits names each category once.
func CheckCategories(ks []Kit) error {
	type named struct {
		kit  string
		name language.Words
	}
	first := map[string]named{}
	keyOf := map[string]string{}
	for _, kit := range ks {
		for _, category := range kit.Categories {
			was, found := first[category.ID]
			if found && was.name != category.Name {
				return fmt.Errorf("the category %s is named %q, %q by the kit %s and %q, %q by the kit %s", category.ID,
					was.name.En, was.name.Ru, was.kit, category.Name.En, category.Name.Ru, kit.ID)
			}
			first[category.ID] = named{kit.ID, category.Name}
			for _, name := range []string{"en:" + category.Name.En, "ru:" + category.Name.Ru} {
				if key, found := keyOf[name]; found && key != category.ID {
					return fmt.Errorf("the name %q is of the categories %s and %s", name[len("en:"):], key, category.ID)
				}
				keyOf[name] = category.ID
			}
		}
	}
	return nil
}

// readKit reads the kit of the folder dir of fsys, with its example or with none.
func readKit(fsys fs.FS, dir string, examples bool) (Kit, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return Kit{}, err
	}
	names := make([]string, 0, len(entries))
	image, example := false, false
	for _, entry := range entries {
		if entry.IsDir() {
			switch {
			case entry.Name() == imageFolder:
				image = true
			case entry.Name() == exampleFolder && examples:
				example = true
			default:
				return Kit{}, fmt.Errorf("the folder %s is not one a kit holds", entry.Name())
			}
			continue
		}
		names = append(names, entry.Name())
	}
	for _, name := range names {
		if !slices.Contains(contract, name) {
			return Kit{}, fmt.Errorf("the file %s is not one a kit holds", name)
		}
	}
	for _, name := range contract {
		if !slices.Contains(names, name) {
			return Kit{}, fmt.Errorf("there is no %s", name)
		}
	}
	raw := map[string][]byte{}
	for _, name := range contract {
		if raw[name], err = fs.ReadFile(fsys, dir+"/"+name); err != nil {
			return Kit{}, err
		}
	}
	kit, err := ReadKit(raw[descriptionFile])
	if err != nil {
		return Kit{}, fmt.Errorf("%s: %w", descriptionFile, err)
	}
	if kit.ID != dir {
		return Kit{}, fmt.Errorf("%s: the id is %q, not the name of its folder", descriptionFile, kit.ID)
	}
	if err := ReadPicture(raw[pictureFile]); err != nil {
		return Kit{}, fmt.Errorf("%s: %w", pictureFile, err)
	}
	prompt := string(raw[promptFile])
	if strings.TrimSpace(prompt) == "" {
		return Kit{}, fmt.Errorf("%s: the prompt is blank", promptFile)
	}
	commands, err := ReadList(raw[commandsFile])
	if err != nil {
		return Kit{}, fmt.Errorf("%s: %w", commandsFile, err)
	}
	kit.Picture, kit.Prompt, kit.Commands = raw[pictureFile], prompt, commands
	if !image {
		return Kit{}, fmt.Errorf("there is no folder %s", imageFolder)
	}
	if kit.Environment, err = readEnvironment(fsys, dir+"/"+imageFolder); err != nil {
		return Kit{}, fmt.Errorf("%s: %w", imageFolder, err)
	}
	if kit.Image, err = readImage(fsys, dir+"/"+imageFolder); err != nil {
		return Kit{}, fmt.Errorf("%s: %w", imageFolder, err)
	}
	for name := range kit.Steps {
		if !slices.Contains(kit.Image.Marks, name) {
			return Kit{}, fmt.Errorf("%s: the step %q is not one its %s names", descriptionFile, name, dockerfile)
		}
	}
	if _, found := kit.Image.File(SettingsFile); kit.Container.CodeServer != nil && !found {
		return Kit{}, fmt.Errorf("%s: code-server is named, and its image has no %s", descriptionFile, SettingsFile)
	}
	if !examples {
		return kit, nil
	}
	if !example {
		return Kit{}, fmt.Errorf("there is no folder %s", exampleFolder)
	}
	if kit.Example, err = readExample(fsys, dir+"/"+exampleFolder); err != nil {
		return Kit{}, fmt.Errorf("%s: %w", exampleFolder, err)
	}
	return kit, nil
}

// readExample reads the example of a kit, the folder dir of fsys: the folder of a lesson, which a
// test gives a container of the kit as a lesson's folder of its workspace/. A folder of no file, or
// a file that is not a plain file, fails it.
func readExample(fsys fs.FS, dir string) (fs.FS, error) {
	files := 0
	err := fs.WalkDir(fsys, dir, func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil || entry.IsDir():
			return err
		case !entry.Type().IsRegular():
			return fmt.Errorf("%s is not a file", strings.TrimPrefix(name, dir+"/"))
		}
		files++
		return nil
	})
	switch {
	case err != nil:
		return nil, err
	case files == 0:
		return nil, errors.New("there is no file")
	}
	return fs.Sub(fsys, dir)
}

// readEnvironment reads the description of a kit's environment from the folder of its image, dir:
// README.md and README.ru.md, or README.html and README.ru.html, or neither (DECISIONS.md, entry
// 41). A description in both forms, one in a language and not in the other, or a file that is
// blank fails it. The folder's other files are the context of the image's build, which this does not
// read.
func readEnvironment(fsys fs.FS, dir string) (Environment, error) {
	found := Environment{}
	for _, form := range forms {
		var text [2]string
		present := 0
		for i, name := range form.files {
			raw, err := fs.ReadFile(fsys, dir+"/"+name)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				continue
			case err != nil:
				return Environment{}, err
			case strings.TrimSpace(string(raw)) == "":
				return Environment{}, fmt.Errorf("%s is blank", name)
			}
			text[i] = string(raw)
			present++
		}
		switch {
		case present == 0:
			continue
		case present == 1:
			return Environment{}, fmt.Errorf("the description is in %s or %s alone, not in both", form.files[0], form.files[1])
		case found.Form != "":
			return Environment{}, fmt.Errorf("the description is in Markdown and in HTML, not in one of the two")
		}
		found = Environment{Form: form.form, Text: language.Words{En: text[0], Ru: text[1]}}
	}
	return found, nil
}

// IDs are the ids of the kits ks, in their order: the values the draft of the goal may name.
func IDs(ks []Kit) []string {
	ids := make([]string, len(ks))
	for i, kit := range ks {
		ids[i] = kit.ID
	}
	return ids
}

// Find is the kit of the id among ks, and whether there is one.
func Find(ks []Kit, id string) (Kit, bool) {
	at := slices.IndexFunc(ks, func(kit Kit) bool { return kit.ID == id })
	if at < 0 {
		return Kit{}, false
	}
	return ks[at], true
}

// Say is the part of the teacher's prompt that lists the kits ks, each by its id, its name and
// what the tutor is told of it, so that the tutor can choose the course's kit in the draft of the
// goal (entry 41). It is facts, as the teacher's prompt is (entry 38).
func Say(ks []Kit) string {
	var b strings.Builder
	b.WriteString("A course works in a kit: the container of its lessons, what you can run there, and a part of " +
		"this prompt for the kit's subject, given once the goal is confirmed. The draft of the goal names the " +
		"course's kit by its id, as `kit`. The kits:\n")
	for _, kit := range ks {
		fmt.Fprintf(&b, "\n- `%s`, %s. %s", kit.ID, kit.Name, kit.Tutor)
	}
	return b.String()
}
