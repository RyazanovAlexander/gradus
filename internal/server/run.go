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

// errNoKit is why a command of a course with no kit is not run: its goal names none of the binary.
var errNoKit = errors.New("the course has no kit: its goal names none, and nothing runs until a goal that names one is confirmed")

// routeRun adds gradus's own way to run a command of the model in a course's container, for gradus
// mcp (DECISIONS.md, entry 35): an engine starts gradus mcp with the course and gradus's address,
// and its run asks gradus, which keeps the containers and runs Docker in the learner's environment.
// It is no request of the interface.
func routeRun(mux *http.ServeMux, tu *tutor.Tutor, ide IDE) {
	mux.HandleFunc("POST /api/courses/{id}/run", func(w http.ResponseWriter, r *http.Request) {
		runCommand(w, r, tu, ide)
	})
}

// runCommand takes the input of run, {"command": […], "dir": "…"}, checks it again as run checks it
// — a command of the list of the course's kit, in a folder of the course's workspace/, through no
// link —, and runs it in the course's container, started if it is not, with the kit's limit of
// time: 200 and how it ended, container.Result; 400 for a command the check refuses; 409 for a
// course with no kit, whose goal names none (DECISIONS.md, entry 41), and when the container cannot
// run — no Docker, no image, one that crashed —, with why; 503 once gradus stops. The answer
// comes once the command has ended, after its limit at most, and is not bound by the server's time
// to write one. The body is JSON, so a page of another site cannot send it without a preflight.
func runCommand(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, ide IDE) {
	var in workspace.RunInput
	if !readJSON(w, r, &in, `{"command":["…"],"dir":"…"}`, errLongBody) {
		return
	}
	id := r.PathValue("id")
	if !tu.Store().Has(id) {
		fail(w, course.ErrNotFound)
		return
	}
	kit, ok, err := tu.Kit(id)
	switch {
	case err != nil:
		fail(w, err)
		return
	case !ok:
		writeError(w, http.StatusConflict, errNoKit.Error())
		return
	}
	work := course.WorkspacePath(tu.Store().Folder(id))
	dir, err := workspace.CheckRun(work, kit.Commands, in)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	res, err := ide.Exec(r.Context(), id, kit, work, dir, in.Command, kit.Commands.Limit)
	switch notReady := new(container.NotReadyError); {
	case errors.Is(err, container.ErrStopping):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case errors.As(err, &notReady):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusOK, res)
	}
}
