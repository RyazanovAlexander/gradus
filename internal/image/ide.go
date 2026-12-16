package image

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/RyazanovAlexander/gradus/internal/theme"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The themes of code-server's workbench for the themes of the interface (DECISIONS.md, entry 35):
// VS Code's own pair, dark and light. A kit's settings of code-server set the dark one, the one of
// the interface with none chosen.
const (
	DarkIDE  = "Default Dark Modern"
	LightIDE = "Default Light Modern"
)

// SettingsFile is code-server's settings.json in the context of a kit's image, which the image copies
// into the user's data of code-server at each start.
const SettingsFile = kits.SettingsFile

// darkLine is the line of the kit's settings.json that sets the workbench's theme.
const darkLine = `"workbench.colorTheme": "` + DarkIDE + `"`

// ErrNoSettings is a kit whose image has no settings of code-server.
var ErrNoSettings = errors.New("the kit's image has no " + SettingsFile + " of code-server")

// IDESettings is code-server's settings.json of the kit's image with the workbench in the theme of
// the interface: the image's own file for the dark theme, and the same with the light workbench for
// the light one. gradus writes it into the user's data of a running container, a tmpfs, where a
// window of code-server takes it as it loads; the image's files, and so its tag, stay as they
// are, and a learner's image built before is not built again.
func IDESettings(kit kits.Kit, chosen string) ([]byte, error) {
	if err := theme.Check(chosen); err != nil {
		return nil, err
	}
	content, found := kit.Image.File(SettingsFile)
	if !found {
		return nil, ErrNoSettings
	}
	if bytes.Count(content, []byte(darkLine)) != 1 {
		return nil, fmt.Errorf("the settings.json of the kit %s do not set %s once", kit.ID, darkLine)
	}
	if chosen == theme.Light {
		content = bytes.Replace(content, []byte(darkLine), []byte(`"workbench.colorTheme": "`+LightIDE+`"`), 1)
	}
	return content, nil
}
