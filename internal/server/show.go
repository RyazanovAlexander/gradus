package server

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The paths of the lesson's files (DECISIONS.md, entry 35, decided on 2026-12-14): inline code of
// the tutor's text that names a path of the course's workspace is a link on the lesson's page, which
// shows it in the course's environment. The page asks for the paths the environment shows, and asks
// gradus to show one; gradus answers with the area of the page that shows it. Neither route names the
// IDE: what shows a path, and which paths, is the environment's — today code-server of the course's
// container, which shows a file —, so that another IDE, or a tool that shows a profile, may take its
// place behind it with no change to the page.

// Shower shows a path of a course's workspace in the course's environment. *container.Manager is it.
type Shower interface {
	// Shows says whether the environment of a course of the kit shows the path, counted from the
	// workspace, with slashes, of the kind, a folder or a file.
	Shows(kit kits.Kit, path string, dir bool) bool
	// Show shows the path, counted from the workspace, with slashes, in the environment of the
	// course, and gives the area of the lesson's page that shows it. container.ErrNotRunning while the
	// environment does not run, container.ErrNotFile when it finds no such file, container.ErrNoWindow
	// when no window of it took the path, container.ErrStopping once gradus stops.
	Show(ctx context.Context, id, path string) (string, error)
}

// showTimeout bounds the answer of a show: the environment may wait for its window to open.
const showTimeout = 30 * time.Second

// routeShow adds the paths of a course's workspace the environment shows, and their show.
func routeShow(mux *http.ServeMux, tu *tutor.Tutor, ide IDE, env Environment, key token.Token, lang func() string) {
	mux.HandleFunc("GET /api/courses/{id}/paths", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !tu.Store().Has(id) {
			fail(w, course.ErrNotFound)
			return
		}
		all, err := workspace.Paths(course.WorkspacePath(tu.Store().Folder(id)), workspace.PathsLimit)
		if err != nil {
			fail(w, err)
			return
		}
		kit, err := shownKit(tu, ide, id)
		if err != nil {
			fail(w, err)
			return
		}
		paths := []string{}
		for _, each := range all {
			if ide.Shows(kit, each.Path, each.Dir) {
				paths = append(paths, each.Path)
			}
		}
		writeJSON(w, http.StatusOK, map[string][]string{"paths": paths})
	})
	mux.HandleFunc("POST /api/courses/{id}/show", func(w http.ResponseWriter, r *http.Request) {
		showPath(w, r, tu, ide, env, key, lang())
	})
}

// shownKit is the kit whose environment shows the paths of the course: its kit, or, where gradus may not
// run that now, the version its container lives from; the zero kit, which shows none, with neither.
func shownKit(tu *tutor.Tutor, ide IDE, id string) (kits.Kit, error) {
	named, err := tu.Kit(id)
	if err != nil || named.Standing == kits.Ready {
		return named.Kit, err
	}
	_, kit, _ := ide.Living(id, named.ID)
	return kit, nil
}

// showPath takes {"path": "…"}, a path the lesson's page asks to show, counted from the workspace,
// and shows it in the course's environment: 200 and {"area": …}, the area of the page that shows
// it; 400 for a path outside the workspace, through a link, or one the environment does not
// show; 404 for a course or a path that is not there; 409 with the state of the IDE, as GET
// /api/courses/{id}/ide gives it, while the environment does not run — the page asks again once it
// runs —; 504 when no window of it took the path; 503 once gradus stops. The body is JSON, so a page
// of another site cannot send it without a preflight.
func showPath(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, ide IDE, env Environment, key token.Token, lang string) {
	var in struct {
		Path string `json:"path"`
	}
	if !readJSON(w, r, &in, `{"path":"lesson/main.go"}`, errLongBody) {
		return
	}
	id := r.PathValue("id")
	if !tu.Store().Has(id) {
		fail(w, course.ErrNotFound)
		return
	}
	kit, err := shownKit(tu, ide, id)
	if err != nil {
		fail(w, err)
		return
	}
	path, dir, err := workspace.CheckShow(course.WorkspacePath(tu.Store().Folder(id)), in.Path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		writeError(w, http.StatusNotFound, "there is no "+in.Path+" in the course's workspace")
		return
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case !ide.Shows(kit, path, dir):
		writeError(w, http.StatusBadRequest, "the course's environment does not show this path")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), showTimeout)
	defer cancel()
	area, err := ide.Show(ctx, id, path)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]string{"area": area})
	case errors.Is(err, container.ErrStopping):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, container.ErrNotRunning):
		named, _ := tu.Kit(id)
		waitForDocker(w)
		writeJSON(w, http.StatusConflict, ideOf(r.Context(), ide, env, ideAddress(id, r.Host, key), id, named, lang))
	case errors.Is(err, container.ErrNotFile):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, container.ErrNoWindow), errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}
