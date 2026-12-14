// Package settings keeps the learner's settings of gradus (DECISIONS.md, entry 27): what the model is
// called through — the provider, its model and, for an API, its base URL —, chosen on the page of
// the settings and kept in one file of the folder of courses, settings.json, which gradus alone
// writes. The flags of a start choose for that run alone and write nothing; a choice on the page is
// used from the next call on and kept, over the flags, for the rest of the run and the next ones.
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
	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// FileName is the file of the settings in the folder of courses. The list of the courses takes
// folders alone, so it is not taken for a course.
const FileName = "settings.json"

// Settings is the file of the settings:
//
//	{"provider": "openai", "model": "qwen3-coder:30b", "baseURL": "http://localhost:11434/v1"}
//
// Model and BaseURL are "" where none is given: the engine's own model, the API's own address.
type Settings struct {
	Provider string `json:"provider"`
	Model    string `json:"model,omitempty"`
	BaseURL  string `json:"baseURL,omitempty"`
}

// The fields a choice may be refused by, as ChoiceError names them: the page shows the refusal
// beside the field.
const (
	FieldProvider = "provider"
	FieldModel    = "model"
	FieldBaseURL  = "baseURL"
)

// ChoiceError is a choice of the model that cannot be called — a field it lacks, or one that does
// not go with the provider —, and the field to blame.
type ChoiceError struct {
	Field string
	Err   error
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
//	{"provider": "claude-code", "model": "", "baseURL": "", "key": false}
type View struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"baseURL"`
	Key      bool   `json:"key"`
}

// Keeper holds the settings of the running gradus: those it started with, from the flags or the
// file, and those chosen since on the page, which it writes into the file and gives the tutor.
type Keeper struct {
	dir   string
	build Build
	use   func(provider.Provider)
	key   func(Settings) bool

	mu      sync.Mutex
	current Settings
}

// NewKeeper is the keeper of the folder of courses, with the settings gradus started with. A choice
// is built by build and, once written, given to use; key says whether a choice is called with the
// key of the environment.
func NewKeeper(dir string, current Settings, key func(Settings) bool, build Build, use func(provider.Provider)) *Keeper {
	return &Keeper{dir: dir, build: build, use: use, key: key, current: current}
}

// Get is the settings in use.
func (k *Keeper) Get() View {
	k.mu.Lock()
	defer k.mu.Unlock()
	return View{Provider: k.current.Provider, Model: k.current.Model, BaseURL: k.current.BaseURL, Key: k.key(k.current)}
}

// Set makes s the settings: a choice that cannot be called is refused with a *ChoiceError and
// changes nothing; one that can is written into the file, then used from the next call on. A
// fault of the disk changes nothing either.
func (k *Keeper) Set(s Settings) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	p, err := k.build(s)
	if err != nil {
		return err
	}
	if err := Save(k.dir, s); err != nil {
		return err
	}
	k.use(p)
	k.current = s
	return nil
}
