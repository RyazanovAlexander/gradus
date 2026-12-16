// Package kits is gradus's registry of kits (DECISIONS.md, entry 41): each kit is a folder of
// this one, kits/<id>/, embedded into the binary, and gradus knows a kit only by the contract of
// its folder, never by its name. A kit's folder holds its description, kit.yaml, with what the
// tutor is told of it before the goal, when the tutor chooses the course's kit in the draft of
// the goal, and the picture of its tile, kit.svg (entry 36); its part of the teacher's prompt,
// prompt.md, added after the teacher's part for the route once the goal is confirmed (entry 9);
// and what the model may run, teacher.yaml (entries 14 and 35); and the folder of its image,
// image/: the context of the build of the image, wholly the kit's, its Dockerfile among it, and the
// description of the kit's environment, in Markdown or in HTML, in each language of the interface
// (entry 41), which is no part of the context. The kit's example, which entry 41 adds to the folder
// too, is not read yet: a task of the plan brings it, and until then a kit's folder that holds
// example/ fails as one that holds any other folder.
package kits

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// Builtin are the kits built into the binary, in the order of their ids: read once, as the
// teacher's prompt is; a kit that cannot be read is a fault of gradus, found by its first test.
var Builtin = func() []Kit {
	kits, err := Read(files)
	if err != nil {
		panic(fmt.Sprintf("the kits: %v", err))
	}
	return kits
}()

// files are the folders of the kits. The pattern takes every file of each folder, those whose name
// starts with a dot or an underscore among them, so that a file the contract does not name is read,
// and fails, rather than left out unseen, and no file of an image's context is left out of its build;
// it is also why this folder holds no other folder than kits.
//
//go:embed all:*/*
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
// description of its environment. It is the one folder a kit's folder holds, and it holds it.
const imageFolder = "image"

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

// Read reads the kits of a folder, fsys, strictly: each folder at its top is a kit, named by its
// id, in the order of their ids. A file at its top, a kit's folder that holds a file the contract
// does not name, a folder other than image/, or lacks a file the contract names or image/, a
// folder whose name is not its kit's id, a prompt that is blank, a description of the environment
// that readEnvironment refuses, an image that readImage refuses, a step of kit.yaml its Dockerfile
// does not name, code-server named by a kit whose image has no settings.json of it, or a file of the kit that its own reading fails, fails it.
func Read(fsys fs.FS) ([]Kit, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	kits := make([]Kit, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			return nil, fmt.Errorf("%s is a file among the folders of the kits", entry.Name())
		}
		kit, err := readKit(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("the kit %s: %w", entry.Name(), err)
		}
		kits = append(kits, kit)
	}
	return kits, nil
}

// readKit reads the kit of the folder dir of fsys.
func readKit(fsys fs.FS, dir string) (Kit, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return Kit{}, err
	}
	names := make([]string, 0, len(entries))
	image := false
	for _, entry := range entries {
		if entry.IsDir() {
			if entry.Name() != imageFolder {
				return Kit{}, fmt.Errorf("the folder %s is not one a kit holds", entry.Name())
			}
			image = true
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
	return kit, nil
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
