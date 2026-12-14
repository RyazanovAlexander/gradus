package image

import (
	"bytes"
	"fmt"

	"github.com/RyazanovAlexander/gradus/internal/theme"
)

// The themes of code-server's workbench for the themes of the interface (DECISIONS.md, entry 35):
// VS Code's own pair, dark and light. The image's settings set the dark one, the one of the
// interface with none chosen.
const (
	DarkIDE  = "Default Dark Modern"
	LightIDE = "Default Light Modern"
)

// darkLine is the line of the image's settings.json that sets the workbench's theme.
const darkLine = `"workbench.colorTheme": "` + DarkIDE + `"`

// IDESettings is code-server's settings.json of the image with the workbench in the theme of the
// interface: the image's own file for the dark theme, and the same with the light workbench for the
// light one. gradus writes it into the user's data of a running container, a tmpfs, where a
// window of code-server takes it as it loads; the image's files, and so its tag, stay as they
// are, and a learner's image built before is not built again.
func IDESettings(chosen string) ([]byte, error) {
	if err := theme.Check(chosen); err != nil {
		return nil, err
	}
	content, err := readFile("settings.json")
	if err != nil {
		return nil, err
	}
	if bytes.Count(content, []byte(darkLine)) != 1 {
		return nil, fmt.Errorf("the image's settings.json does not set %s once", darkLine)
	}
	if chosen == theme.Light {
		content = bytes.Replace(content, []byte(darkLine), []byte(`"workbench.colorTheme": "`+LightIDE+`"`), 1)
	}
	return content, nil
}
