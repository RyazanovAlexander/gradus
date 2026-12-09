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
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// courseRoute is what the course's page shows (DECISIONS.md, entry 32): the confirmed goal, the
// finish the route leads to, null before one is confirmed; the route's nodes, as the projection of
// the journal keeps them, each with what is known of the learner on it; the open lesson, null with
// none, whose node is the current one; and whether a lesson was ever opened. How a node's marks
// are drawn together is the page's.
type courseRoute struct {
	Goal   *widget.GoalInput `json:"goal"`
	Nodes  []routeNode       `json:"nodes"`
	Lesson *openLesson       `json:"lesson"`
	Begun  bool              `json:"begun"`
}

// openLesson is the open lesson, with the whole path of its folder, which the learner opens in
// their own editor (entry 31).
type openLesson struct {
	lesson.Lesson
	Path string `json:"path"`
}

// routeNode is a node of the route and what is known of the learner on it, route.Known: «proven»,
// «judged» or «said», and nothing when nothing is known.
type routeNode struct {
	route.Node
	Known string `json:"known,omitempty"`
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
	verdicts := lessons.Verdicts()
	out := courseRoute{Nodes: []routeNode{}, Begun: lessons.Begun()}
	for _, n := range graph.Nodes() {
		v, ok := verdicts[n.Key]
		out.Nodes = append(out.Nodes, routeNode{Node: n, Known: route.Known(n, v, ok)})
	}
	if goal, ok := widgets.Goal(); ok {
		out.Goal = &goal
	}
	if open, ok := lessons.Open(); ok {
		folder := course.WorkspacePath(tu.Store().Folder(id))
		out.Lesson = &openLesson{Lesson: open, Path: filepath.Join(folder, filepath.FromSlash(open.Dir))}
	}
	return out, nil
}

// lessonFiles is what the lesson's screen shows of the open lesson's folder: the seq of the call
// that opened the lesson, and the folder's files, as workspace.Files lists them.
type lessonFiles struct {
	Lesson int64 `json:"lesson"`
	workspace.Listing
}

// filesOf lists the files of the course's open lesson, or fails with lesson.ErrClosed when none is
// open. The folder is read as read_file reads: no link is followed, nothing outside the workspace
// is reached.
func filesOf(tu *tutor.Tutor, id string) (lessonFiles, error) {
	got, err := routeOf(tu, id)
	if err != nil {
		return lessonFiles{}, err
	}
	if got.Lesson == nil {
		return lessonFiles{}, lesson.ErrClosed
	}
	listing, err := workspace.Files(course.WorkspacePath(tu.Store().Folder(id)), got.Lesson.Dir, workspace.FilesLimit)
	if err != nil {
		return lessonFiles{}, fmt.Errorf("the folder of the lesson of the course %s: %w", id, err)
	}
	return lessonFiles{Lesson: got.Lesson.Seq, Listing: listing}, nil
}

// routeCourse adds the course's route for the interface, the files of its open lesson, and the
// three pages of a course: the course's page at /courses/{id}, its lesson at /courses/{id}/lesson,
// and its chat at /courses/{id}/chat. Each is the page of the build, as at /, which shows the one
// its path names. A course with no node in its route has no page and no lesson yet: it opens its
// chat (entry 32), wherever it is opened from; so does one whose route cannot be read.
func routeCourse(mux *http.ServeMux, files fs.FS, tu *tutor.Tutor) {
	mux.HandleFunc("GET /api/courses/{id}/route", func(w http.ResponseWriter, r *http.Request) {
		got, err := routeOf(tu, r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
	})
	mux.HandleFunc("GET /api/courses/{id}/lesson/files", func(w http.ResponseWriter, r *http.Request) {
		got, err := filesOf(tu, r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
	})
	routed := func(w http.ResponseWriter, r *http.Request) {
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
	}
	mux.HandleFunc("GET /courses/{id}", routed)
	mux.HandleFunc("GET /courses/{id}/lesson", routed)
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
