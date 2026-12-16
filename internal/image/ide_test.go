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

// The settings of code-server a kit of the binary holds set the dark workbench once, as gradus
// turns it.
func TestTheSettingsOfTheKitsSetTheDarkWorkbench(t *testing.T) {
	for _, kit := range kits.Builtin {
		if _, found := kit.Image.File(SettingsFile); !found {
			continue
		}
		if _, err := IDESettings(kit, theme.Light); err != nil {
			t.Errorf("the kit %s: %v", kit.ID, err)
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
	if _, err := IDESettings(withSettings(darkLine), "sepia"); !errors.Is(err, theme.ErrUnknown) {
		t.Errorf("IDESettings says %v", err)
	}
}

func TestSettingsThatDoNotSetTheDarkWorkbenchAreRefused(t *testing.T) {
	if _, err := IDESettings(withSettings(`{"workbench.colorTheme": "Monokai"}`), theme.Light); err == nil {
		t.Error("settings with another theme were taken")
	}
	if _, err := IDESettings(kits.Kit{ID: "beads"}, theme.Dark); !errors.Is(err, ErrNoSettings) {
		t.Errorf("no settings were taken: %v", err)
	}
}
