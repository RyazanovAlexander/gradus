package image

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/theme"
	"github.com/RyazanovAlexander/gradus/kits"
)

// withSettings is a kit whose image holds the settings of code-server given.
func withSettings(settings string) kits.Kit {
	return kits.Kit{ID: "beads", Image: kits.Image{Files: []kits.File{{Path: SettingsFile, Content: []byte(settings)}}}}
}

func TestTheIDEIsInTheThemeOfTheInterface(t *testing.T) {
	own := []byte(`{"telemetry.telemetryLevel": "off", "workbench.colorTheme": "Default Dark Modern", "workbench.tips.enabled": false}`)
	kit := withSettings(string(own))
	dark, err := IDESettings(kit, theme.Dark)
	if err != nil || !bytes.Equal(dark, own) {
		t.Errorf("the dark settings are not the image's own: %v", err)
	}
	light, err := IDESettings(kit, theme.Light)
	if err != nil {
		t.Fatal(err)
	}
	var lit, kept map[string]any
	if err := json.Unmarshal(light, &lit); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(own, &kept); err != nil {
		t.Fatal(err)
	}
	if lit["workbench.colorTheme"] != LightIDE {
		t.Errorf("the light workbench is %v", lit["workbench.colorTheme"])
	}
	// Nothing else changes: what the settings turn off stays off.
	delete(lit, "workbench.colorTheme")
	delete(kept, "workbench.colorTheme")
	if a, _ := json.Marshal(lit); !bytes.Equal(a, mustJSON(t, kept)) {
		t.Errorf("the light settings differ beyond the theme: %s", a)
	}
}

// The settings of code-server a kit of the binary holds set the dark workbench, the one its image is
// in before gradus writes anything.
func TestTheSettingsOfTheKitsSetTheDarkWorkbench(t *testing.T) {
	for _, kit := range kits.Builtin {
		own, found := kit.Image.File(SettingsFile)
		if !found {
			continue
		}
		if dark, err := IDESettings(kit, theme.Dark); err != nil || !bytes.Equal(dark, own) {
			t.Errorf("the kit %s does not set the dark workbench: %v", kit.ID, err)
		}
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestTheIDEHasNoThemeTheInterfaceDoesNotHave(t *testing.T) {
	if _, err := IDESettings(withSettings("{}"), "sepia"); !errors.Is(err, theme.ErrUnknown) {
		t.Errorf("IDESettings says %v", err)
	}
}

// A kit of the learner's own may set another theme or none, in JSON with comments, as code-server takes
// it: its workbench is in the theme of the interface all the same.
func TestTheIDEOfAnySettingsIsInTheThemeOfTheInterface(t *testing.T) {
	for _, test := range []struct{ name, settings, want string }{
		{"another theme", `{"a": 1, "workbench.colorTheme": "Monokai"}`, `{"a": 1, "workbench.colorTheme": "Default Light Modern"}`},
		{"another way to write it", "{\"workbench.colorTheme\"\n : \"Default Dark Modern\"}", "{\"workbench.colorTheme\"\n : \"Default Light Modern\"}"},
		{"no theme", "{\n  \"a\": 1\n}\n", "{\n  \"workbench.colorTheme\": \"Default Light Modern\",\n  \"a\": 1\n}\n"},
		{"a theme in a comment alone", "// {\n{\n  // \"workbench.colorTheme\": \"Monokai\",\n  \"a\": \"//\"}", "// {\n{\n  \"workbench.colorTheme\": \"Default Light Modern\",\n  // \"workbench.colorTheme\": \"Monokai\",\n  \"a\": \"//\"}"},
		{"the setting's name in a list", `{"ignored": ["workbench.colorTheme", "editor.fontSize"], "workbench.colorTheme": "Monokai"}`, `{"ignored": ["workbench.colorTheme", "editor.fontSize"], "workbench.colorTheme": "Default Light Modern"}`},
		{"the name in a list alone", `{"ignored": ["workbench.colorTheme"], "a": "b"}`, "{\n  \"workbench.colorTheme\": \"Default Light Modern\",\"ignored\": [\"workbench.colorTheme\"], \"a\": \"b\"}"},
		{"a comment before the value", `{"workbench.colorTheme": /* mine */ "Monokai"}`, `{"workbench.colorTheme": /* mine */ "Default Light Modern"}`},
		{"nothing set", "{}", "{\n  \"workbench.colorTheme\": \"Default Light Modern\",}"},
	} {
		got, err := IDESettings(withSettings(test.settings), theme.Light)
		if err != nil || string(got) != test.want {
			t.Errorf("%s: %s, %v, want %s", test.name, got, err, test.want)
		}
	}
}

func TestSettingsThatHoldNoObjectAreRefused(t *testing.T) {
	if _, err := IDESettings(withSettings("// {}"), theme.Light); err == nil {
		t.Error("settings of no object were taken")
	}
	if _, err := IDESettings(kits.Kit{ID: "beads"}, theme.Dark); !errors.Is(err, ErrNoSettings) {
		t.Errorf("no settings were taken: %v", err)
	}
}
