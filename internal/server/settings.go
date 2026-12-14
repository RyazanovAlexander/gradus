package server

import (
	"errors"
	"net/http"

	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/settings"
	"github.com/RyazanovAlexander/gradus/internal/theme"
)

// Settings is the learner's settings of gradus as the server reads and changes them: a
// *settings.Keeper in gradus, a fake in a test.
type Settings interface {
	// Get is the settings in use.
	Get() settings.View
	// Language is the language of the interface in use, "en" or "ru".
	Language() string
	// Set makes the model of s the settings', or refuses a choice that cannot be called with a
	// *settings.ChoiceError.
	Set(s settings.Settings) error
	// SetLanguage makes the language of the interface the settings', or refuses one the
	// interface is not in, wrapping language.ErrUnknown.
	SetLanguage(chosen string) error
	// Theme is the theme of the interface in use, "dark" or "light".
	Theme() string
	// SetTheme makes the theme of the interface the settings', or refuses one the interface does
	// not have, wrapping theme.ErrUnknown.
	SetTheme(chosen string) error
}

// Painter writes the theme of the interface into the IDE of every course whose container runs, in
// the background: *container.Manager is it.
type Painter interface {
	Repaint()
}

// errLongSettings is a body of settings larger than any the page sends.
var errLongSettings = errors.New("the settings are too long")

// modelChoice is the body of a choice of the model: the language and the theme are chosen apart.
type modelChoice struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"baseURL"`
}

// routeSettings adds the page of the settings at /settings and the settings themselves (DECISIONS.md,
// entries 24 and 27): GET /api/settings gives them, with whether the environment gives an API a
// key, never the key —
//
//	{"provider": "claude-code", "model": "", "baseURL": "", "key": false, "language": "en", "theme": "dark"}
//
// —; PUT /api/settings changes the choice of the model — the provider, the model and the base URL
// — and gives the settings back as GET does; a choice that cannot be called is refused, 400, with
// the field to blame and what the page says of it, in the language of the interface:
//
//	{"error": "Codex needs a model: its name at OpenAI.", "field": "model"}
//
// PUT /api/settings/language changes the language of the interface, {"language": "ru"}, and gives
// the settings back as GET does; one the interface is not in is refused, 400. PUT
// /api/settings/theme changes the theme of the interface, {"theme": "light"}, writes it into
// the IDE of every course whose container runs, and gives the settings back as GET does; one the
// interface does not have is refused, 400.
func routeSettings(mux *http.ServeMux, page page, s Settings, ide Painter) {
	mux.HandleFunc("GET /settings", func(w http.ResponseWriter, r *http.Request) {
		page(w, r)
	})
	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.Get())
	})
	mux.HandleFunc("PUT /api/settings", func(w http.ResponseWriter, r *http.Request) {
		const shape = `{"provider": "…", "model": "…", "baseURL": "…"}`
		var body modelChoice
		if !readJSON(w, r, &body, shape, errLongSettings) {
			return
		}
		if err := s.Set(settings.Settings{Provider: body.Provider, Model: body.Model, BaseURL: body.BaseURL}); err != nil {
			var refused *settings.ChoiceError
			if errors.As(err, &refused) {
				said := refused.Said.In(s.Language())
				if said == "" {
					said = err.Error()
				}
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": said, "field": refused.Field})
				return
			}
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, s.Get())
	})
	mux.HandleFunc("PUT /api/settings/language", func(w http.ResponseWriter, r *http.Request) {
		const shape = `{"language": "en" or "ru"}`
		var body struct {
			Language string `json:"language"`
		}
		if !readJSON(w, r, &body, shape, errLongSettings) {
			return
		}
		if err := s.SetLanguage(body.Language); err != nil {
			if errors.Is(err, language.ErrUnknown) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, s.Get())
	})
	mux.HandleFunc("PUT /api/settings/theme", func(w http.ResponseWriter, r *http.Request) {
		const shape = `{"theme": "dark" or "light"}`
		var body struct {
			Theme string `json:"theme"`
		}
		if !readJSON(w, r, &body, shape, errLongSettings) {
			return
		}
		if err := s.SetTheme(body.Theme); err != nil {
			if errors.Is(err, theme.ErrUnknown) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			fail(w, err)
			return
		}
		ide.Repaint()
		writeJSON(w, http.StatusOK, s.Get())
	})
}
