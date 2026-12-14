package server

import (
	"errors"
	"io/fs"
	"net/http"

	"github.com/RyazanovAlexander/gradus/internal/settings"
)

// Settings is the learner's settings of gradus as the server reads and changes them: a
// *settings.Keeper in gradus, a fake in a test.
type Settings interface {
	// Get is the settings in use.
	Get() settings.View
	// Set makes s the settings, or refuses a choice that cannot be called with a
	// *settings.ChoiceError.
	Set(s settings.Settings) error
}

// errLongSettings is a body of settings larger than any the page sends.
var errLongSettings = errors.New("the settings are too long")

// routeSettings adds the page of the settings at /settings and the settings themselves (DECISIONS.md,
// entry 27): GET /api/settings gives them, with whether the environment gives an API a key, never
// the key —
//
//	{"provider": "claude-code", "model": "", "baseURL": "", "key": false}
//
// — and PUT /api/settings changes them, the provider, the model and the base URL, and gives them
// back as GET does; a choice that cannot be called is refused, 400, with the field to blame:
//
//	{"error": "-provider codex needs -model NAME, …", "field": "model"}
func routeSettings(mux *http.ServeMux, files fs.FS, s Settings) {
	mux.HandleFunc("GET /settings", func(w http.ResponseWriter, r *http.Request) {
		serveFile(w, r, files, "index.html", "text/html; charset=utf-8")
	})
	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.Get())
	})
	mux.HandleFunc("PUT /api/settings", func(w http.ResponseWriter, r *http.Request) {
		const shape = `{"provider": "…", "model": "…", "baseURL": "…"}`
		var body settings.Settings
		if !readJSON(w, r, &body, shape, errLongSettings) {
			return
		}
		if err := s.Set(body); err != nil {
			var refused *settings.ChoiceError
			if errors.As(err, &refused) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error(), "field": refused.Field})
				return
			}
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, s.Get())
	})
}
