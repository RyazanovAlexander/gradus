// Package settings keeps the learner's settings of gradus (DECISIONS.md, entries 24 and 27): what
// the model is called through — the provider, its model and, for an API, its base URL —, and the
// language and the theme of the interface, chosen on the page of the settings and kept in one file of the folder
// of courses, settings.json, which gradus alone writes. The flags of a start choose the model for
// that run alone and write nothing; a choice on the page is used from the next call on and kept,
// over the flags, for the rest of the run and the next ones. The language and the theme are the
// file's alone: no flag chooses them.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/theme"
)

// FileName is the file of the settings in the folder of courses. The list of the courses takes
// folders alone, so it is not taken for a course.
const FileName = "settings.json"

// Settings is the file of the settings:
//
//	{"provider": "openai", "model": "qwen3-coder:30b", "baseURL": "http://localhost:11434/v1", "language": "ru", "theme": "light"}
//
// Model and BaseURL are "" where none is given: the engine's own model, the API's own address.
// Language is "" where none is chosen: English; Theme, dark.
type Settings struct {
	Provider string `json:"provider"`
	Model    string `json:"model,omitempty"`
	BaseURL  string `json:"baseURL,omitempty"`
	Language string `json:"language,omitempty"`
	Theme    string `json:"theme,omitempty"`
}

// LanguageOf is the language of the interface the settings choose: English where they choose none.
func LanguageOf(s Settings) string {
	if s.Language == "" {
		return language.English
	}
	return s.Language
}

// ThemeOf is the theme of the interface the settings choose: dark where they choose none.
func ThemeOf(s Settings) string {
	if s.Theme == "" {
		return theme.Dark
	}
	return s.Theme
}

// The fields a choice may be refused by, as ChoiceError names them: the page shows the refusal
// beside the field.
const (
	FieldProvider = "provider"
	FieldModel    = "model"
	FieldBaseURL  = "baseURL"
)

// ChoiceError is a choice of the model that cannot be called — a field it lacks, or one that does
// not go with the provider —, the field to blame and what the page says of it. Err says it as the
// flags would, in the start's own words; Said says it as the page does, in each language of the
// interface.
type ChoiceError struct {
	Field string
	Err   error
	Said  language.Words
}

func (e *ChoiceError) Error() string {
	return e.Err.Error()
}

func (e *ChoiceError) Unwrap() error {
	return e.Err
}

// Load is the settings of the folder of courses, and whether it has a file of them: none is no
// fault, since the folder is made with the first course or the first choice.
func Load(dir string) (Settings, bool, error) {
	body, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, false, nil
	}
	if err != nil {
		return Settings{}, false, err
	}
	// A field it does not know is a mistake of whoever wrote the file, a base_url for a baseURL,
	// which would call the API at its own address.
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	var s Settings
	if err := decoder.Decode(&s); err != nil {
		return Settings{}, false, fmt.Errorf("%s is not the settings of gradus: %w", filepath.Join(dir, FileName), err)
	}
	if s.Language != "" {
		if err := language.Check(s.Language); err != nil {
			return Settings{}, false, fmt.Errorf("%s is not the settings of gradus: %w", filepath.Join(dir, FileName), err)
		}
	}
	if s.Theme != "" {
		if err := theme.Check(s.Theme); err != nil {
			return Settings{}, false, fmt.Errorf("%s is not the settings of gradus: %w", filepath.Join(dir, FileName), err)
		}
	}
	return s, true, nil
}

// Save writes the settings into the folder of courses, making it if it is not there: whole, into a
// file beside it first, then in its place, so that a gradus stopped while it writes leaves the old
// settings or the new, never half of them.
func Save(dir string, s Settings) error {
	if err := os.MkdirAll(dir, journal.DirMode); err != nil {
		return err
	}
	body, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "."+FileName+"-*")
	if err != nil {
		return err
	}
	written := file.Name()
	defer func() { _ = os.Remove(written) }()
	_, err = file.Write(append(body, '\n'))
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(written, filepath.Join(dir, FileName))
}

// Build is the provider of a choice, or a *ChoiceError that says why it cannot be called.
type Build func(Settings) (provider.Provider, error)

// View is the settings as the page shows them, with whether the API they choose is called with the
// key of the environment: never the key.
//
//	{"provider": "claude-code", "model": "", "baseURL": "", "key": false, "language": "en", "theme": "dark"}
type View struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"baseURL"`
	Key      bool   `json:"key"`
	Language string `json:"language"`
	Theme    string `json:"theme"`
}

// Keeper holds the settings of the running gradus: those it started with, from the flags or the
// file, and those chosen since on the page, which it writes into the file and gives the tutor.
type Keeper struct {
	dir   string
	build Build
	use   func(provider.Provider)
	key   func(Settings) bool

	mu sync.Mutex
	// current is the settings in use: the model of the flags or of the file, and the file's
	// language and theme. kept is the file, as it was read and as it was written since: the flags
	// never change it, so a language or a theme chosen keeps the model the file holds.
	current Settings
	kept    Settings
}

// NewKeeper is the keeper of the folder of courses, with the settings gradus started with and those
// of its file, the zero Settings where there is none. A choice is built by build and, once written,
// given to use; key says whether a choice is called with the key of the environment.
func NewKeeper(dir string, current, kept Settings, key func(Settings) bool, build Build, use func(provider.Provider)) *Keeper {
	return &Keeper{dir: dir, build: build, use: use, key: key, current: current, kept: kept}
}

// Get is the settings in use.
func (k *Keeper) Get() View {
	k.mu.Lock()
	defer k.mu.Unlock()
	return View{
		Provider: k.current.Provider,
		Model:    k.current.Model,
		BaseURL:  k.current.BaseURL,
		Key:      k.key(k.current),
		Language: LanguageOf(k.current),
		Theme:    ThemeOf(k.current),
	}
}

// Language is the language of the interface in use.
func (k *Keeper) Language() string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return LanguageOf(k.current)
}

// Set makes the model of s the settings', keeping their language and their theme: a choice that cannot be called is
// refused with a *ChoiceError and changes nothing; one that can is written into the file, then used
// from the next call on. A fault of the disk changes nothing either.
func (k *Keeper) Set(s Settings) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	s.Language = k.kept.Language
	s.Theme = k.kept.Theme
	p, err := k.build(s)
	if err != nil {
		return err
	}
	if err := Save(k.dir, s); err != nil {
		return err
	}
	k.use(p)
	k.current, k.kept = s, s
	return nil
}

// SetLanguage makes the language of the interface the settings', keeping the model of the file
// and the one in use: a language the interface is not in is refused, wrapping language.ErrUnknown, and
// changes nothing, as a fault of the disk does.
func (k *Keeper) SetLanguage(chosen string) error {
	if err := language.Check(chosen); err != nil {
		return err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	kept := k.kept
	kept.Language = chosen
	if err := Save(k.dir, kept); err != nil {
		return err
	}
	k.kept = kept
	k.current.Language = chosen
	return nil
}

// Theme is the theme of the interface in use.
func (k *Keeper) Theme() string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return ThemeOf(k.current)
}

// SetTheme makes the theme of the interface the settings', keeping the model of the file and the
// one in use: a theme the interface does not have is refused, wrapping theme.ErrUnknown, and changes
// nothing, as a fault of the disk does.
func (k *Keeper) SetTheme(chosen string) error {
	if err := theme.Check(chosen); err != nil {
		return err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	kept := k.kept
	kept.Theme = chosen
	if err := Save(k.dir, kept); err != nil {
		return err
	}
	k.kept = kept
	k.current.Theme = chosen
	return nil
}
