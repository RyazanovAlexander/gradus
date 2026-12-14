package settings

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/theme"
)

func TestAFolderWithNoFileHasNoSettings(t *testing.T) {
	s, found, err := Load(filepath.Join(t.TempDir(), "courses"))
	if err != nil || found || s != (Settings{}) {
		t.Errorf("Load is %+v, %v, %v", s, found, err)
	}
}

func TestTheSettingsSavedAreLoaded(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "courses")
	want := Settings{Provider: "openai", Model: "qwen3-coder:30b", BaseURL: "http://localhost:11434/v1"}
	if err := Save(dir, want); err != nil {
		t.Fatal(err)
	}
	got, found, err := Load(dir)
	if err != nil || !found || got != want {
		t.Errorf("Load is %+v, %v, %v", got, found, err)
	}
	body, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"baseURL": "http://localhost:11434/v1"`) {
		t.Errorf("the file is %s", body)
	}
	// The file and the folder are the learner's alone, as a course's are; nothing is left beside it.
	info, err := os.Stat(filepath.Join(dir, FileName))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the file's mode is %v, %v", info.Mode(), err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Errorf("the folder holds %v, %v", entries, err)
	}
}

func TestAnEngineWithItsOwnModelKeepsNoEmptyFields(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, Settings{Provider: "claude-code"}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil || string(body) != "{\n  \"provider\": \"claude-code\"\n}\n" {
		t.Errorf("the file is %q, %v", body, err)
	}
}

func TestAFileThatIsNotTheSettingsIsNamed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte("provider: codex\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(dir); err == nil || !strings.Contains(err.Error(), filepath.Join(dir, FileName)+" is not the settings of gradus") {
		t.Errorf("Load says %v", err)
	}
}

func TestAFileThatCannotBeReadIsAFault(t *testing.T) {
	dir := t.TempDir()
	// A folder in the file's place cannot be read as a file.
	if err := os.Mkdir(filepath.Join(dir, FileName), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, found, err := Load(dir); err == nil || found {
		t.Errorf("Load is %v, %v", found, err)
	}
	if err := Save(dir, Settings{Provider: "claude-code"}); err == nil {
		t.Error("the settings were written over a folder")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Errorf("the folder holds %v, %v", entries, err)
	}
}

func TestAFolderThatCannotBeMadeIsAFault(t *testing.T) {
	file := filepath.Join(t.TempDir(), "courses")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Save(file, Settings{Provider: "claude-code"}); err == nil {
		t.Error("the settings were written under a file")
	}
}

// named is a provider that is only its name.
type named string

func (n named) Name() string { return string(n) }

func (named) Call(context.Context, provider.Request, func(provider.Event)) error { return nil }

// keeper is a keeper of a folder of its own, whose build refuses a provider named "bad" and gives a
// fake one named as the choice otherwise; used is the provider last given to the tutor.
func keeper(t *testing.T) (k *Keeper, dir string, used *provider.Provider) {
	t.Helper()
	return keeperOf(t, Settings{Provider: "claude-code"}, Settings{})
}

// keeperOf is a keeper as keeper is, started with current in use and kept in its file, which it
// does not write.
func keeperOf(t *testing.T, current, kept Settings) (k *Keeper, dir string, used *provider.Provider) {
	t.Helper()
	dir = filepath.Join(t.TempDir(), "courses")
	used = new(provider.Provider)
	build := func(s Settings) (provider.Provider, error) {
		if s.Provider == "bad" {
			return nil, &ChoiceError{Field: FieldProvider, Err: errors.New("no such provider")}
		}
		return named(s.Provider), nil
	}
	k = NewKeeper(dir, current, kept, func(s Settings) bool { return s.Provider == "claude-code" }, build, func(p provider.Provider) { *used = p })
	return k, dir, used
}

func TestTheKeeperGivesTheSettingsItStartedWith(t *testing.T) {
	k, dir, used := keeper(t)
	if got := k.Get(); got != (View{Provider: "claude-code", Key: true, Language: "en", Theme: "dark"}) {
		t.Errorf("Get is %+v", got)
	}
	// Nothing is written, and nothing given to the tutor, until the learner chooses.
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder of courses is made: %v", err)
	}
	if *used != nil {
		t.Errorf("the tutor was given %v", *used)
	}
}

func TestAChoiceIsWrittenAndUsed(t *testing.T) {
	k, dir, used := keeper(t)
	chosen := Settings{Provider: "codex", Model: "gpt-6.2-sol"}
	if err := k.Set(chosen); err != nil {
		t.Fatal(err)
	}
	if got := k.Get(); got != (View{Provider: "codex", Model: "gpt-6.2-sol", Key: false, Language: "en", Theme: "dark"}) {
		t.Errorf("Get is %+v", got)
	}
	if *used == nil || (*used).Name() != "codex" {
		t.Errorf("the tutor was given %v", *used)
	}
	if saved, found, err := Load(dir); err != nil || !found || saved != chosen {
		t.Errorf("the file holds %+v, %v, %v", saved, found, err)
	}
}

func TestAChoiceThatCannotBeCalledChangesNothing(t *testing.T) {
	k, dir, used := keeper(t)
	err := k.Set(Settings{Provider: "bad"})
	var refused *ChoiceError
	if !errors.As(err, &refused) || refused.Field != FieldProvider || err.Error() != "no such provider" {
		t.Errorf("Set says %v", err)
	}
	if got := k.Get(); got.Provider != "claude-code" {
		t.Errorf("Get is %+v", got)
	}
	if *used != nil {
		t.Errorf("the tutor was given %v", *used)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder of courses is made: %v", err)
	}
}

func TestAChoiceThatCannotBeWrittenChangesNothing(t *testing.T) {
	k, dir, used := keeper(t)
	if err := os.MkdirAll(filepath.Join(dir, FileName), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := k.Set(Settings{Provider: "codex", Model: "m"}); err == nil {
		t.Error("a choice was kept that was not written")
	}
	if got := k.Get(); got.Provider != "claude-code" {
		t.Errorf("Get is %+v", got)
	}
	if *used != nil {
		t.Errorf("the tutor was given %v", *used)
	}
}

func TestAFieldTheSettingsDoNotKnowIsRefused(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"provider": "openai", "model": "qwen3", "base_url": "http://localhost:11434/v1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(dir); err == nil || !strings.Contains(err.Error(), `unknown field "base_url"`) {
		t.Errorf("Load says %v", err)
	}
}

func TestTheInterfaceIsInEnglishWithNoLanguageChosen(t *testing.T) {
	for _, c := range []struct {
		chosen string
		want   string
	}{{"", language.English}, {language.English, language.English}, {language.Russian, language.Russian}} {
		if got := LanguageOf(Settings{Language: c.chosen}); got != c.want {
			t.Errorf("LanguageOf %q is %q, want %q", c.chosen, got, c.want)
		}
	}
}

func TestALanguageIsWrittenWithTheModelOfTheFile(t *testing.T) {
	// gradus started by the flags with Codex, its file holding an API: the language chosen keeps
	// the file's model and the one in use.
	kept := Settings{Provider: "openai", Model: "qwen3"}
	k, dir, used := keeperOf(t, Settings{Provider: "codex", Model: "gpt-6.2-sol"}, kept)
	if err := k.SetLanguage(language.Russian); err != nil {
		t.Fatal(err)
	}
	if got := k.Get(); got != (View{Provider: "codex", Model: "gpt-6.2-sol", Language: "ru", Theme: "dark"}) || k.Language() != language.Russian {
		t.Errorf("Get is %+v, Language %q", got, k.Language())
	}
	if *used != nil {
		t.Errorf("the tutor was given %v", *used)
	}
	want := Settings{Provider: "openai", Model: "qwen3", Language: "ru"}
	if saved, found, err := Load(dir); err != nil || !found || saved != want {
		t.Errorf("the file holds %+v, %v, %v", saved, found, err)
	}
	// A model chosen then keeps the language.
	if err := k.Set(Settings{Provider: "claude-code"}); err != nil {
		t.Fatal(err)
	}
	if saved, _, err := Load(dir); err != nil || saved != (Settings{Provider: "claude-code", Language: "ru"}) {
		t.Errorf("the file holds %+v, %v", saved, err)
	}
	if got := k.Get(); got.Language != language.Russian {
		t.Errorf("Get is %+v", got)
	}
}

func TestAChoiceOfTheModelDoesNotChooseTheLanguage(t *testing.T) {
	k, dir, _ := keeper(t)
	if err := k.Set(Settings{Provider: "codex", Model: "m", Language: "ru"}); err != nil {
		t.Fatal(err)
	}
	if saved, _, err := Load(dir); err != nil || saved.Language != "" || k.Language() != language.English {
		t.Errorf("the file holds %+v, %v; the language is %q", saved, err, k.Language())
	}
}

func TestALanguageTheInterfaceIsNotInChangesNothing(t *testing.T) {
	k, dir, _ := keeper(t)
	if err := k.SetLanguage("de"); !errors.Is(err, language.ErrUnknown) || !strings.Contains(err.Error(), `"de"`) {
		t.Errorf("SetLanguage says %v", err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder of courses is made: %v", err)
	}
	if k.Language() != language.English {
		t.Errorf("the language is %q", k.Language())
	}
}

func TestALanguageThatCannotBeWrittenChangesNothing(t *testing.T) {
	k, dir, _ := keeper(t)
	if err := os.MkdirAll(filepath.Join(dir, FileName), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := k.SetLanguage(language.Russian); err == nil {
		t.Error("a language was kept that was not written")
	}
	if k.Language() != language.English {
		t.Errorf("the language is %q", k.Language())
	}
}

func TestAFileInALanguageTheInterfaceIsNotInIsRefused(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"provider": "codex", "model": "m", "language": "de"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(dir); !errors.Is(err, language.ErrUnknown) || !strings.Contains(err.Error(), "is not the settings of gradus") {
		t.Errorf("Load says %v", err)
	}
}

func TestTheInterfaceIsDarkWithNoThemeChosen(t *testing.T) {
	for _, c := range []struct {
		chosen string
		want   string
	}{{"", theme.Dark}, {theme.Dark, theme.Dark}, {theme.Light, theme.Light}} {
		if got := ThemeOf(Settings{Theme: c.chosen}); got != c.want {
			t.Errorf("ThemeOf %q is %q, want %q", c.chosen, got, c.want)
		}
	}
}

func TestAThemeIsWrittenWithTheModelAndTheLanguageOfTheFile(t *testing.T) {
	// gradus started by the flags with Codex, its file holding an API in Russian: the theme chosen
	// keeps the file's model and language, and the model in use.
	kept := Settings{Provider: "openai", Model: "qwen3", Language: "ru"}
	k, dir, used := keeperOf(t, Settings{Provider: "codex", Model: "gpt-6.2-sol", Language: "ru"}, kept)
	if err := k.SetTheme(theme.Light); err != nil {
		t.Fatal(err)
	}
	if got := k.Get(); got != (View{Provider: "codex", Model: "gpt-6.2-sol", Language: "ru", Theme: "light"}) || k.Theme() != theme.Light {
		t.Errorf("Get is %+v, Theme %q", got, k.Theme())
	}
	if *used != nil {
		t.Errorf("the tutor was given %v", *used)
	}
	want := Settings{Provider: "openai", Model: "qwen3", Language: "ru", Theme: "light"}
	if saved, found, err := Load(dir); err != nil || !found || saved != want {
		t.Errorf("the file holds %+v, %v, %v", saved, found, err)
	}
	// A model and a language chosen then keep the theme.
	if err := k.Set(Settings{Provider: "claude-code", Theme: "dark"}); err != nil {
		t.Fatal(err)
	}
	if err := k.SetLanguage(language.English); err != nil {
		t.Fatal(err)
	}
	if saved, _, err := Load(dir); err != nil || saved != (Settings{Provider: "claude-code", Language: "en", Theme: "light"}) {
		t.Errorf("the file holds %+v, %v", saved, err)
	}
	if k.Theme() != theme.Light {
		t.Errorf("the theme is %q", k.Theme())
	}
}

func TestAThemeTheInterfaceDoesNotHaveChangesNothing(t *testing.T) {
	k, dir, _ := keeper(t)
	if err := k.SetTheme("sepia"); !errors.Is(err, theme.ErrUnknown) || !strings.Contains(err.Error(), `"sepia"`) {
		t.Errorf("SetTheme says %v", err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder of courses is made: %v", err)
	}
	if k.Theme() != theme.Dark {
		t.Errorf("the theme is %q", k.Theme())
	}
}

func TestAThemeThatCannotBeWrittenChangesNothing(t *testing.T) {
	k, dir, _ := keeper(t)
	if err := os.MkdirAll(filepath.Join(dir, FileName), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := k.SetTheme(theme.Light); err == nil {
		t.Error("a theme was kept that was not written")
	}
	if k.Theme() != theme.Dark {
		t.Errorf("the theme is %q", k.Theme())
	}
}

func TestAFileInAThemeTheInterfaceDoesNotHaveIsRefused(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"provider": "codex", "model": "m", "theme": "sepia"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(dir); !errors.Is(err, theme.ErrUnknown) || !strings.Contains(err.Error(), "is not the settings of gradus") {
		t.Errorf("Load says %v", err)
	}
}
