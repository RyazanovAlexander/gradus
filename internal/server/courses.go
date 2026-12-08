package server

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"

	"github.com/RyazanovAlexander/gradus/internal/course"
)

// maxBody is the largest body of a request the server reads: room for a request of
// course.MaxRequest bytes, each escaped in JSON.
const maxBody = 8 * course.MaxRequest

// routeCourses adds what the interface asks of the courses: to create one, to read one, and the
// page of a course's chat, which is the page of the build as at /.
func routeCourses(mux *http.ServeMux, files fs.FS, courses *course.Store) {
	mux.HandleFunc("POST /api/courses", func(w http.ResponseWriter, r *http.Request) {
		createCourse(w, r, courses)
	})
	mux.HandleFunc("GET /api/courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		got, err := courses.Get(r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
	})
	mux.HandleFunc("GET /courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		if _, err := courses.Get(r.PathValue("id")); errors.Is(err, course.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		// A course whose journal cannot be read still gets its page, which says so from the API.
		serveFile(w, r, files, "index.html", "text/html; charset=utf-8")
	})
}

// createCourse takes {"request": "…"} as JSON, creates the course and answers 201 with it and its
// page in Location. A body that is not JSON is refused before it is read: a page of another site
// can send a form or text without asking, but JSON only after a preflight this server never
// allows, and CrossOriginProtection refuses what a browser marks as another site's besides.
func createCourse(w http.ResponseWriter, r *http.Request, courses *course.Store) {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "a course is created by JSON: {\"request\": \"…\"}")
		return
	}
	var body struct {
		Request *string `json:"request"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, course.ErrLongRequest.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "the body is not {\"request\": \"…\"}: "+err.Error())
		return
	}
	if body.Request == nil || !errors.Is(decoder.Decode(&struct{}{}), io.EOF) {
		writeError(w, http.StatusBadRequest, "the body is not {\"request\": \"…\"}")
		return
	}
	created, err := courses.Create(*body.Request)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Location", "/courses/"+created.ID)
	writeJSON(w, http.StatusCreated, created)
}

// fail answers with the status the error of the store means; a fault of the disk is 500, and is
// written to the log too, where the learner who started gradus sees it.
func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, course.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, course.ErrNoRequest):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, course.ErrLongRequest):
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
	default:
		log.Printf("gradus: %v", err)
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}
