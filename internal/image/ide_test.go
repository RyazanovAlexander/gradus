package image

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"testing/fstest"

	"github.com/RyazanovAlexander/gradus/internal/theme"
)

func TestTheIDEIsInTheThemeOfTheInterface(t *testing.T) {
	own, err := readFile("settings.json")
	if err != nil {
		t.Fatal(err)
	}
	dark, err := IDESettings(theme.Dark)
	if err != nil || !bytes.Equal(dark, own) {
		t.Errorf("the dark settings are not the image's own: %v", err)
	}
	light, err := IDESettings(theme.Light)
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

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestTheIDEHasNoThemeTheInterfaceDoesNotHave(t *testing.T) {
	if _, err := IDESettings("sepia"); !errors.Is(err, theme.ErrUnknown) {
		t.Errorf("IDESettings says %v", err)
	}
}

func TestSettingsThatDoNotSetTheDarkWorkbenchAreRefused(t *testing.T) {
	saved := buildFiles
	t.Cleanup(func() { buildFiles = saved })
	buildFiles = fstest.MapFS{"settings.json": {Data: []byte(`{"workbench.colorTheme": "Monokai"}`)}}
	if _, err := IDESettings(theme.Light); err == nil {
		t.Error("settings with another theme were taken")
	}
	buildFiles = fstest.MapFS{}
	if _, err := IDESettings(theme.Dark); err == nil {
		t.Error("no settings were taken")
	}
}
