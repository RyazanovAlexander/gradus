package image

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/RyazanovAlexander/gradus/internal/theme"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The themes of code-server's workbench for the themes of the interface (DECISIONS.md, entry 35):
// VS Code's own pair, dark and light. The settings of code-server of a kit of the binary set the dark
// one, the one of the interface with none chosen.
const (
	DarkIDE  = "Default Dark Modern"
	LightIDE = "Default Light Modern"
)

// SettingsFile is code-server's settings.json in the context of a kit's image, which the image copies
// into the user's data of code-server at each start.
const SettingsFile = kits.SettingsFile

// themeKey is the setting of the workbench's theme.
const themeKey = `"workbench.colorTheme"`

// settingsTokens are what a settings.json is searched by, JSON with comments: a comment, a string and
// the opening of an object, so that nothing within a comment or a string is taken for a setting.
var settingsTokens = regexp.MustCompile(`(?s)//[^\n]*|/\*.*?\*/|"(?:[^"\\]|\\.)*"|\{`)

// ErrNoSettings is a kit whose image has no settings of code-server.
var ErrNoSettings = errors.New("the kit's image has no " + SettingsFile + " of code-server")

// IDESettings is code-server's settings.json of the kit's image with the workbench in the theme of
// the interface, whatever the file sets it to, and if it sets none: a kit of the learner's own is not
// asked for it. Nothing else of the file changes, and one that sets that theme already is given byte
// for byte. gradus writes it into the user's data of a running container, a tmpfs, where a window of
// code-server takes it as it loads; the image's files, and so its tag, stay as they are, and a
// learner's image built before is not built again.
func IDESettings(kit kits.Kit, chosen string) ([]byte, error) {
	if err := theme.Check(chosen); err != nil {
		return nil, err
	}
	content, found := kit.Image.File(SettingsFile)
	if !found {
		return nil, ErrNoSettings
	}
	workbench := DarkIDE
	if chosen == theme.Light {
		workbench = LightIDE
	}
	return withTheme(content, workbench, kit.ID)
}

// withTheme is the settings with the workbench's theme set: in the place of the value of the setting,
// or, with none, as the first of the object. A comma before the end of the object, which that leaves
// in an empty one, code-server takes, as it takes the comments.
func withTheme(content []byte, workbench, kit string) ([]byte, error) {
	value := []byte(`"` + workbench + `"`)
	tokens := settingsTokens.FindAllIndex(content, -1)
	open := -1
	for i, at := range tokens {
		switch token := string(content[at[0]:at[1]]); {
		case token == "{" && open < 0:
			open = at[1]
		case token == themeKey:
			if set, found := valueOf(content, tokens[i:]); found {
				return slices.Concat(content[:set[0]], value, content[set[1]:]), nil
			}
		}
	}
	if open < 0 {
		return nil, fmt.Errorf("the settings.json of the kit %s hold no object", kit)
	}
	return slices.Concat(content[:open], []byte("\n  "+themeKey+": "), value, []byte(","), content[open:]), nil
}

// valueOf is where the string lies that the first of the tokens, a string too, is the key of; and whether it
// is the key of one: the name of a setting is a value in a list of names, too.
func valueOf(content []byte, tokens [][]int) ([]int, bool) {
	var between []byte
	for i, at := range tokens[1:] {
		between = append(between, content[tokens[i][1]:at[0]]...)
		if content[at[0]] == '/' {
			continue
		}
		return at, content[at[0]] == '"' && string(bytes.TrimSpace(between)) == ":"
	}
	return nil, false
}
