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
//
// A kit of the learner's own (entry 45) is a folder of the same contract, its example among it, in the
// folder of courses: Registry reads it there, within bounds and trusting nothing of it (own.go), and
// gives it beside the kits of the binary.
package kits

import (
	"embed"
	"fmt"
	"io/fs"
	"maps"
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

// environmentForm is a form of the description and its files, English first, then Russian.
type environmentForm struct {
	form  Form
	files [2]string
}

// forms are the forms of the description.
var forms = []environmentForm{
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

// contents are what the folder of a kit holds, read: its files, each by its path in the folder with
// slashes, and the names of the folders at its top. The kit is made of them (kitOf), not of the
// disk, however they were read.
type contents struct {
	files   []File
	folders []string
}

// under are the files of the folder dir at the top of the kit's, each by its path in dir.
func (c contents) under(dir string) []File {
	var files []File
	for _, file := range c.files {
		if name, found := strings.CutPrefix(file.Path, dir+"/"); found {
			files = append(files, File{Path: name, Content: file.Content})
		}
	}
	return files
}

// readKit reads the kit of the folder dir of fsys, with its example or with none.
func readKit(fsys fs.FS, dir string, examples bool) (Kit, error) {
	read, err := gather(fsys, dir)
	if err != nil {
		return Kit{}, err
	}
	kit, err := kitOf(dir, read, examples)
	if err != nil || !examples {
		return kit, err
	}
	if kit.Example, err = fs.Sub(fsys, dir+"/"+exampleFolder); err != nil {
		return Kit{}, err
	}
	return kit, nil
}

// gather reads the folder dir of fsys, a kit's: the files at its top, and every file of the folders
// the contract names. Another folder is named and not read, since it fails the kit. A file that is
// not a plain one fails it.
func gather(fsys fs.FS, dir string) (contents, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return contents{}, err
	}
	var read contents
	for _, entry := range entries {
		top := entry.Name()
		if !entry.IsDir() {
			if !entry.Type().IsRegular() {
				return contents{}, fmt.Errorf("%s is not a file", top)
			}
			content, err := fs.ReadFile(fsys, dir+"/"+top)
			if err != nil {
				return contents{}, err
			}
			read.files = append(read.files, File{Path: top, Content: content})
			continue
		}
		read.folders = append(read.folders, top)
		if top != imageFolder && top != exampleFolder {
			continue
		}
		err := fs.WalkDir(fsys, dir+"/"+top, func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			if !entry.Type().IsRegular() {
				return fmt.Errorf("%s is not a file", strings.TrimPrefix(name, dir+"/"+top+"/"))
			}
			content, err := fs.ReadFile(fsys, name)
			if err != nil {
				return err
			}
			read.files = append(read.files, File{Path: strings.TrimPrefix(name, dir+"/"), Content: content})
			return nil
		})
		if err != nil {
			return contents{}, fmt.Errorf("%s: %w", top, err)
		}
	}
	return read, nil
}

// kitOf is the kit of the folder named dir that holds what was read, strictly, as Read says: with
// examples, the folder holds an example, and with none it may not. It fails with the first of the
// faults kitAndFaults finds.
func kitOf(dir string, read contents, examples bool) (Kit, error) {
	kit, faults := kitAndFaults(dir, read, examples)
	if len(faults) > 0 {
		return Kit{}, faults[0]
	}
	return kit, nil
}

// kitAndFaults is the kit of the folder, and every fault found in it, so that who writes a kit mends
// them at once: of each file and of each folder at the top its own first one. With a fault the kit is
// not whole.
func kitAndFaults(dir string, read contents, examples bool) (Kit, []error) {
	var faults []error
	fail := func(format string, args ...any) { faults = append(faults, fmt.Errorf(format, args...)) }
	folders := []string{imageFolder}
	if examples {
		folders = append(folders, exampleFolder)
	}
	for _, name := range read.folders {
		if !slices.Contains(folders, name) {
			faults = append(faults, errFolder(name))
		}
	}
	raw := map[string][]byte{}
	for _, file := range read.files {
		if strings.Contains(file.Path, "/") {
			continue
		}
		if !slices.Contains(contract, file.Path) {
			fail("the file %s is not one a kit holds", file.Path)
			continue
		}
		raw[file.Path] = file.Content
	}
	for _, name := range contract {
		if _, found := raw[name]; !found {
			fail("there is no %s", name)
		}
	}
	var kit Kit
	described := false
	if content, found := raw[descriptionFile]; found {
		var err error
		if kit, err = ReadKit(content); err != nil {
			fail("%s: %w", descriptionFile, err)
		} else if described = true; kit.ID != dir {
			fail("%s: the id is %q, not the name of its folder", descriptionFile, kit.ID)
		}
	}
	kit.Files = slices.SortedFunc(slices.Values(read.files), byPath)
	if content, found := raw[pictureFile]; found {
		if err := ReadPicture(content); err != nil {
			fail("%s: %w", pictureFile, err)
		}
		kit.Picture = content
	}
	if content, found := raw[promptFile]; found {
		if kit.Prompt = string(content); strings.TrimSpace(kit.Prompt) == "" {
			fail("%s: the prompt is blank", promptFile)
		}
	}
	if content, found := raw[commandsFile]; found {
		var err error
		if kit.Commands, err = ReadList(content); err != nil {
			fail("%s: %w", commandsFile, err)
		}
	}
	for _, name := range folders {
		if !slices.Contains(read.folders, name) {
			fail("there is no folder %s", name)
		}
	}
	if slices.Contains(read.folders, imageFolder) {
		image := read.under(imageFolder)
		var err error
		if kit.Environment, err = readEnvironment(image); err != nil {
			fail("%s: %w", imageFolder, err)
		}
		if kit.Image, err = readImage(image); err != nil {
			fail("%s: %w", imageFolder, err)
		} else if described {
			faults = append(faults, checkImageOf(kit)...)
		}
	}
	if examples && slices.Contains(read.folders, exampleFolder) && len(read.under(exampleFolder)) == 0 {
		fail("%s: there is no file", exampleFolder)
	}
	return kit, faults
}

// checkImageOf are the faults of what the description of the kit says of its image: a step its
// Dockerfile does not name, and code-server with no settings of it in the image.
func checkImageOf(kit Kit) []error {
	var faults []error
	for _, name := range slices.Sorted(maps.Keys(kit.Steps)) {
		if !slices.Contains(kit.Image.Marks, name) {
			faults = append(faults, fmt.Errorf("%s: the step %q is not one its %s names", descriptionFile, name, dockerfile))
		}
	}
	if _, found := kit.Image.File(SettingsFile); kit.Container.CodeServer != nil && !found {
		faults = append(faults, fmt.Errorf("%s: code-server is named, and its image has no %s", descriptionFile, SettingsFile))
	}
	return faults
}

// errFolder is the refusal of a folder at the top of a kit's that the contract does not name.
func errFolder(name string) error {
	return fmt.Errorf("the folder %s is not one a kit holds", name)
}

// readEnvironment reads the description of a kit's environment from the files of the folder of its
// image: README.md and README.ru.md, or README.html and README.ru.html, or neither (DECISIONS.md,
// entry 41). A description in both forms, one in a language and not in the other, or a file that is
// blank fails it. The folder's other files are the context of the image's build, which this does not
// read.
func readEnvironment(files []File) (Environment, error) {
	found := Environment{}
	for _, form := range forms {
		var text [2]string
		present := 0
		for i, name := range form.files {
			at := slices.IndexFunc(files, func(file File) bool { return file.Path == name })
			if at < 0 {
				continue
			}
			text[i] = string(files[at].Content)
			if strings.TrimSpace(text[i]) == "" {
				return Environment{}, fmt.Errorf("%s is blank", name)
			}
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
// goal (entry 41); of one of the learner's own whose example did not pass, that too (entry 45). It is
// facts, as the teacher's prompt is (entry 38).
func Say(ks []Kit) string {
	var b strings.Builder
	b.WriteString("A course works in a kit: the container of its lessons, what you can run there, and a part of " +
		"this prompt for the kit's subject, given once the goal is confirmed. The draft of the goal names the " +
		"course's kit by its id, as `kit`. The kits:\n")
	for _, kit := range ks {
		fmt.Fprintf(&b, "\n- `%s`, %s. %s", kit.ID, kit.Name, kit.Tutor)
		if said := kit.Checked.Say(); said != "" {
			b.WriteString(" " + said)
		}
	}
	return b.String()
}
