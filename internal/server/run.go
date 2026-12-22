package server

import (
	"errors"
	"net/http"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// routeRun adds gradus's own way to run a command of the model in a course's container, for gradus
// mcp (DECISIONS.md, entry 35): an engine starts gradus mcp with the course and gradus's address,
// and its run asks gradus, which keeps the containers and runs Docker in the learner's environment.
// It is no request of the interface.
func routeRun(mux *http.ServeMux, tu *tutor.Tutor) {
	mux.HandleFunc("POST /api/courses/{id}/run", func(w http.ResponseWriter, r *http.Request) {
		runCommand(w, r, tu)
	})
}

// runCommand takes the input of run, {"command": […], "dir": "…"}, checks it again as run checks it
// — a command of the list of the course's kit, in a folder of the course's workspace/, through no
// link —, and runs it in the course's container, started if it is not, with the kit's limit of
// time: 200 and how it ended, container.Result; 400 for a command the check refuses; 409 for a
// course with no kit it may use now — its goal names none, or one of the learner's own that is not
// confirmed as it is, cannot be read or is gone (DECISIONS.md, entries 41 and 45) —, and when the container cannot
// run — no Docker, no image, one that crashed —, with why; 503 once gradus stops. The answer
// comes once the command has ended, after its limit at most, and is not bound by the server's time
// to write one. The body is JSON, so a page of another site cannot send it without a preflight.
func runCommand(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor) {
	var in workspace.RunInput
	if !readJSON(w, r, &in, `{"command":["…"],"dir":"…"}`, errLongBody) {
		return
	}
	id := r.PathValue("id")
	if !tu.Store().Has(id) {
		fail(w, course.ErrNotFound)
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	res, err := tu.Run(r.Context(), id, in)
	var (
		notReady *container.NotReadyError
		noKit    *tutor.NoKitError
		refused  *tutor.CommandError
	)
	switch {
	case errors.Is(err, container.ErrStopping):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case errors.As(err, &refused):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.As(err, &noKit), errors.As(err, &notReady):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusOK, res)
	}
}
