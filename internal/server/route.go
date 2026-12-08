package server

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// courseRoute is what the course's page shows (DECISIONS.md, entry 32): the confirmed goal, the
// finish the route leads to, null before one is confirmed; the route's nodes, as the projection of
// the journal keeps them; the open lesson, null with none, whose node is the current one; and
// whether a lesson was ever opened. How a node's marks are drawn together is the page's.
type courseRoute struct {
	Goal   *widget.GoalInput `json:"goal"`
	Nodes  []route.Node      `json:"nodes"`
	Lesson *openLesson       `json:"lesson"`
	Begun  bool              `json:"begun"`
}

// openLesson is the open lesson, with the whole path of its folder, which the learner opens in
// their own editor (entry 31).
type openLesson struct {
	lesson.Lesson
	Path string `json:"path"`
}

// routeOf reads the course's goal, route and lesson from its journal.
func routeOf(tu *tutor.Tutor, id string) (courseRoute, error) {
	entries, err := tu.Store().Entries(id)
	if err != nil {
		return courseRoute{}, err
	}
	graph, err := route.Read(entries)
	if err != nil {
		return courseRoute{}, fmt.Errorf("the journal of the course %s: %w", id, err)
	}
	widgets, err := widget.Read(entries)
	if err != nil {
		return courseRoute{}, fmt.Errorf("the journal of the course %s: %w", id, err)
	}
	lessons, err := lesson.Read(entries, graph)
	if err != nil {
		return courseRoute{}, fmt.Errorf("the journal of the course %s: %w", id, err)
	}
	out := courseRoute{Nodes: graph.Nodes(), Begun: lessons.Begun()}
	if goal, ok := widgets.Goal(); ok {
		out.Goal = &goal
	}
	if open, ok := lessons.Open(); ok {
		workspace := course.WorkspacePath(tu.Store().Folder(id))
		out.Lesson = &openLesson{Lesson: open, Path: filepath.Join(workspace, filepath.FromSlash(open.Dir))}
	}
	return out, nil
}

// routeCourse adds the course's route for the interface, and the two pages of a course: the
// course's page at /courses/{id}, and its chat at /courses/{id}/chat. Both are the page of the
// build, as at /, which shows the one its path names. A course with no node in its route has no
// page yet: it opens its chat (entry 32), wherever it is opened from; so does one whose route
// cannot be read.
func routeCourse(mux *http.ServeMux, files fs.FS, tu *tutor.Tutor) {
	mux.HandleFunc("GET /api/courses/{id}/route", func(w http.ResponseWriter, r *http.Request) {
		got, err := routeOf(tu, r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
	})
	mux.HandleFunc("GET /courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		got, err := routeOf(tu, id)
		switch {
		case errors.Is(err, course.ErrNotFound):
			http.NotFound(w, r)
			return
		case err != nil || len(got.Nodes) == 0:
			// A course whose route cannot be read opens its chat too, which shows what it can and
			// says what it cannot.
			http.Redirect(w, r, chatPath(id), http.StatusSeeOther)
			return
		}
		serveFile(w, r, files, "index.html", "text/html; charset=utf-8")
	})
	mux.HandleFunc("GET /courses/{id}/chat", func(w http.ResponseWriter, r *http.Request) {
		if _, err := tu.Store().Get(r.PathValue("id")); errors.Is(err, course.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		serveFile(w, r, files, "index.html", "text/html; charset=utf-8")
	})
}

// chatPath is the path of the chat of the course with the id, escaped as one segment.
func chatPath(id string) string {
	return "/courses/" + url.PathEscape(id) + "/chat"
}
