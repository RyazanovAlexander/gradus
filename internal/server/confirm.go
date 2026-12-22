package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// kitConfirmation is what the learner is shown of a kit of their own to confirm it, as GET
// /api/kits/{id}/confirmation gives it (DECISIONS.md, entry 45): whether it is confirmed as it is —
// kits.Ready —, waits for it — kits.Unconfirmed — or cannot be read — kits.Unreadable, with why, in
// English, as the errors of a build are —; and, of one gradus reads, its card, with the hash the
// confirmation names, and the contents of its files that are text, by their paths, all of one reading
// of the folder:
//
//	{"id": "own-haskell", "standing": "unconfirmed", "card": {"hash": "9f86…", …},
//	 "texts": {"image/Dockerfile": "FROM …", …}}
type kitConfirmation struct {
	ID       string            `json:"id"`
	Standing kits.Standing     `json:"standing"`
	Error    string            `json:"error,omitempty"`
	Card     *kits.Card        `json:"card,omitempty"`
	Texts    map[string]string `json:"texts,omitempty"`
}

// routeConfirmation adds the confirmation of a kit of the learner's own: what it is of, and the
// confirmation itself, which starts the kit's build.
func routeConfirmation(mux *http.ServeMux, registry *kits.Registry, env Environment, ide IDE, lang func() string) {
	mux.HandleFunc("GET /api/kits/{id}/confirmation", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		now := registry.Now()
		own, found := now.OwnKit(id)
		if !found {
			writeError(w, http.StatusNotFound, "there is no kit of your own "+id)
			return
		}
		shown := kitConfirmation{ID: id, Standing: now.Named(id).Standing}
		if own.Err != nil {
			shown.Error = own.Err.Error()
		} else {
			card := own.Card()
			shown.Card, shown.Texts = &card, own.Texts()
		}
		writeJSON(w, http.StatusOK, shown)
	})
	mux.HandleFunc("POST /api/kits/{id}/confirm", func(w http.ResponseWriter, r *http.Request) {
		confirmKit(w, r, registry, env, ide, lang())
	})
}

// confirmKit takes {"hash": "…"}, the hash of the files the learner was shown, and is their one action
// that confirms the kit and builds it (DECISIONS.md, entry 45): the mark is written, the build of those
// very files started, and the answer is the state of the environment the build leaves, as GET
// /api/environment/{kit} gives it — 202 and building, or 200 and any other: the image there already, or
// Docker missing or refusing, the kit confirmed all the same. Files that have another hash by now are
// refused, 409, with why, "changed", and so is a kit that cannot be read, "unreadable"; a kit the
// learner's folder does not hold, one of the binary among them, is 404. A mark that could not be
// written is 500, and then nothing is confirmed or built. The body is JSON, so a page of another site
// cannot send it without a preflight, and the page of a kit's IDE is one.
func confirmKit(w http.ResponseWriter, r *http.Request, registry *kits.Registry, env Environment, ide IDE, lang string) {
	var body struct {
		Hash string `json:"hash"`
	}
	const shape = `{"hash": "…"}`
	if !readJSON(w, r, &body, shape, errLongBody) {
		return
	}
	if body.Hash == "" {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	kit, err := registry.Confirm(r.PathValue("id"), body.Hash)
	switch {
	case errors.Is(err, kits.ErrNoOwn):
		writeError(w, http.StatusNotFound, err.Error())
		return
	case errors.Is(err, kits.ErrAnotherHash):
		writeRefusal(w, err.Error(), "changed")
		return
	case errors.Is(err, kits.ErrUnreadable):
		writeRefusal(w, err.Error(), string(kits.Unreadable))
		return
	case err != nil:
		fail(w, err)
		return
	}
	// The courses on the kit have it again, or have another version of it, whatever Docker answers.
	ide.Wake()
	// The page that asked may go before Docker answers: the kit is confirmed, and its build with it.
	waitForDocker(w)
	state := stateIn(env.Build(context.WithoutCancel(r.Context()), kit), kit, lang)
	status := http.StatusOK
	if state.State == image.Building {
		status = http.StatusAccepted
	}
	writeJSON(w, status, state)
}

// writeRefusal answers 409 with the error and the word the interface tells it by, why.
func writeRefusal(w http.ResponseWriter, message, why string) {
	writeJSON(w, http.StatusConflict, map[string]string{"error": message, "why": why})
}
