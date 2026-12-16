// Package kits is gradus's registry of kits (DECISIONS.md, entry 41): each kit is a folder of
// this one, kits/<id>/, embedded into the binary, and gradus knows a kit only by the contract of
// its folder, never by its name. A kit's folder holds its description, kit.yaml, and the picture
// of its tile, kit.svg (entry 36); its part of the teacher's prompt, prompt.md, added after the
// teacher's part for the route once the goal is confirmed (entry 9); and what the model may run,
// teacher.yaml (entries 14 and 35). The image of a kit and its example, which entry 41 adds to the
// folder, are not in it yet: the tasks of the plan bring them, and until then a folder that holds
// them fails as one that holds any other file.
package kits

import (
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"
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

// files are the folders of the kits. The pattern takes every file at the top of each folder, those
// whose name starts with a dot among them, so that a file the contract does not name is read, and
// fails, rather than left out unseen; it is also why this folder holds no other folder than kits.
//
//go:embed */*
var files embed.FS

// Only is the one kit of the binary, which every course takes while a course does not record its
// kit: a rule of the time before the kit of a course is chosen in its goal (entry 41), which goes
// with it.
func Only() Kit {
	if len(Builtin) != 1 {
		panic(fmt.Sprintf("the binary has %d kits, and a course does not name its own", len(Builtin)))
	}
	return Builtin[0]
}

// The files of a kit's folder, each required, and no other.
const (
	descriptionFile = "kit.yaml"
	pictureFile     = "kit.svg"
	promptFile      = "prompt.md"
	commandsFile    = "teacher.yaml"
)

// contract are the names of the files of a kit's folder.
var contract = []string{descriptionFile, pictureFile, promptFile, commandsFile}

// Read reads the kits of a folder, fsys, strictly: each folder at its top is a kit, named by its
// id, in the order of their ids. A file at its top, a kit's folder that holds a file the contract
// does not name, a folder, or lacks one it names, a folder whose name is not its kit's id, a
// prompt that is blank, or a file of the kit that its own reading fails, fails it.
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
	names := make([]string, len(entries))
	for i, entry := range entries {
		if entry.IsDir() {
			return Kit{}, fmt.Errorf("the folder %s is not one a kit holds", entry.Name())
		}
		names[i] = entry.Name()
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
	return kit, nil
}
