package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// maxBody is the largest body of a request the server reads: room for a request of
// course.MaxRequest bytes, or a message of course.MaxMessage, each escaped in JSON.
const maxBody = 8 * max(course.MaxRequest, course.MaxMessage)

// routeCourses adds what the interface asks of the courses: to list them, to create one, to read
// one, to send the tutor a message, to answer a widget, to confirm a draft of the goal, to read the files
// of a kit the tutor shows and to confirm it, to give the tutor a failure of a kit, to ask for the next lesson and to watch what happens in it, the state of its IDE among it, its step named in the language of the interface, lang; the page of the
// list of courses at /courses; and, by routeCourse, the course's route, the files of its open
// lesson and its three pages.
func routeCourses(mux *http.ServeMux, page page, tu *tutor.Tutor, ide IDE, env Environment, key token.Token, lang func() string) {
	mux.HandleFunc("GET /api/courses", func(w http.ResponseWriter, r *http.Request) {
		got, err := tu.Store().List()
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
	})
	mux.HandleFunc("GET /courses", func(w http.ResponseWriter, r *http.Request) {
		page(w, r)
	})
	mux.HandleFunc("POST /api/courses", func(w http.ResponseWriter, r *http.Request) {
		createCourse(w, r, tu)
	})
	mux.HandleFunc("GET /api/courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		got, err := tu.Store().Get(r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
	})
	mux.HandleFunc("POST /api/courses/{id}/messages", func(w http.ResponseWriter, r *http.Request) {
		sendMessage(w, r, tu)
	})
	mux.HandleFunc("POST /api/courses/{id}/answers", func(w http.ResponseWriter, r *http.Request) {
		answerWidget(w, r, tu)
	})
	mux.HandleFunc("POST /api/courses/{id}/goal", func(w http.ResponseWriter, r *http.Request) {
		confirmGoal(w, r, tu, ide)
	})
	mux.HandleFunc("POST /api/courses/{id}/finish", func(w http.ResponseWriter, r *http.Request) {
		confirmFinish(w, r, tu)
	})
	mux.HandleFunc("GET /api/courses/{id}/kit/{tool}", func(w http.ResponseWriter, r *http.Request) {
		showKitFiles(w, r, tu)
	})
	mux.HandleFunc("POST /api/courses/{id}/kit", func(w http.ResponseWriter, r *http.Request) {
		confirmDraft(w, r, tu, ide, env)
	})
	mux.HandleFunc("POST /api/courses/{id}/kit/failure", func(w http.ResponseWriter, r *http.Request) {
		giveFailure(w, r, tu, env)
	})
	mux.HandleFunc("POST /api/courses/{id}/lesson", func(w http.ResponseWriter, r *http.Request) {
		askLesson(w, r, tu)
	})
	mux.HandleFunc("POST /api/courses/{id}/lesson/check", func(w http.ResponseWriter, r *http.Request) {
		actOnLesson(w, r, tu.Check)
	})
	mux.HandleFunc("POST /api/courses/{id}/lesson/skip", func(w http.ResponseWriter, r *http.Request) {
		actOnLesson(w, r, tu.Skip)
	})
	mux.HandleFunc("GET /api/courses/{id}/events", func(w http.ResponseWriter, r *http.Request) {
		streamEvents(w, r, tu, ide, env, key, lang)
	})
	mux.HandleFunc("DELETE /api/courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		deleteCourse(w, r, tu, ide)
	})
	routeCourse(mux, page, tu)
}

// createCourse takes {"request": "…"}, creates the course, which calls the model on it, and
// answers 201 with the course and its page in Location.
func createCourse(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor) {
	var body struct {
		Request *string `json:"request"`
	}
	const shape = `{"request": "…"}`
	if !readJSON(w, r, &body, shape, course.ErrLongRequest) {
		return
	}
	if body.Request == nil {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	created, err := tu.Create(*body.Request)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Location", "/courses/"+created.ID)
	writeJSON(w, http.StatusCreated, created)
}

// sendMessage takes {"text": "…"}, writes the learner's message into the course's journal, which
// calls the model on it, and answers 201 with the entry. While the tutor answers, the message is
// refused, 409, and not written.
func sendMessage(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor) {
	var body struct {
		Text *string `json:"text"`
	}
	const shape = `{"text": "…"}`
	if !readJSON(w, r, &body, shape, course.ErrLongMessage) {
		return
	}
	if body.Text == nil {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	entry, err := tu.Send(r.PathValue("id"), *body.Text)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

// errLongAnswer and errLongBody are a body of an answer, and of a confirmation, larger than the
// server reads.
var (
	errLongAnswer = errors.New("the answer is too long")
	errLongBody   = errors.New("the body is too long")
)

// answerWidget takes {"tool": n, "answer": {…}}, writes the learner's answer to the widget the
// call of a tool numbered n showed, which calls the model on it, and answers 201 with the entry.
// An answer that fits no widget is refused, 400; while the tutor answers, 409. A refused answer
// is not written.
func answerWidget(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor) {
	var body struct {
		Tool   *int64          `json:"tool"`
		Answer json.RawMessage `json:"answer"`
	}
	const shape = `{"tool": n, "answer": {…}}`
	if !readJSON(w, r, &body, shape, errLongAnswer) {
		return
	}
	if body.Tool == nil || len(body.Answer) == 0 {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	entry, err := tu.Answer(r.PathValue("id"), *body.Tool, body.Answer)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

// confirmGoal takes {"tool": n}, writes that the learner confirmed the draft of the goal the call
// of a tool numbered n showed, which calls the model to build the route (DECISIONS.md, entry 32),
// stops the course's container if the goal names another kit (entry 41),
// and answers 201 with the entry. A number that is no draft is refused, 400; a draft replaced by a
// later one or confirmed already, and any while the tutor answers, 409.
func confirmGoal(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, ide IDE) {
	var body struct {
		Tool *int64 `json:"tool"`
	}
	const shape = `{"tool": n}`
	if !readJSON(w, r, &body, shape, errLongBody) {
		return
	}
	if body.Tool == nil {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	entry, err := tu.Confirm(r.PathValue("id"), *body.Tool)
	if err != nil {
		fail(w, err)
		return
	}
	// The goal may name another kit: its container stops, and the page takes the new kit's IDE. A
	// journal that cannot be read now leaves the container to the next start, which stops one of
	// another kit too.
	if named, err := tu.Kit(r.PathValue("id")); err == nil {
		ide.Rekit(r.PathValue("id"), named.ID)
	}
	writeJSON(w, http.StatusCreated, entry)
}

// confirmFinish takes {"tool": n}, the proposal of the finish by the seq of the call of its tool,
// writes that the learner confirmed it — the button that confirms the finish —, which calls no
// model (DECISIONS.md, entry 34), and answers 201 with the entry. A body that names no proposal
// shown is refused, 400; a proposal not the latest shown, one confirmed already, one made before
// the latest goal confirmed, and any while the tutor answers, 409 — the first three with the word
// `why` that names which (refusals) —; a refusal is not written.
func confirmFinish(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor) {
	var body struct {
		Tool *int64 `json:"tool"`
	}
	const shape = `{"tool": n}`
	if !readJSON(w, r, &body, shape, errLongBody) {
		return
	}
	if body.Tool == nil {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	entry, err := tu.Finish(r.PathValue("id"), *body.Tool)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

// askLesson takes {}, writes that the learner asked for the next lesson — the button that goes on
// with the course, with no lesson open —, which calls the model to open one (DECISIONS.md, entry
// 32), and answers 201 with the entry. Before the goal is confirmed, while a lesson is open and
// while the tutor answers, it is refused, 409, and not written. The body is JSON though it says
// nothing: a page of another site cannot send JSON without a preflight (readJSON).
func askLesson(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor) {
	var body struct{}
	if !readJSON(w, r, &body, `{}`, errLongBody) {
		return
	}
	entry, err := tu.Ask(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

// actOnLesson takes {"lesson": n, "step": k}, the open lesson by the seq of the call of the tool
// that opened it and its current task by its number from 1 — none for a lesson of no steps
// (DECISIONS.md, entry 40) —, and writes that the learner handed in its solution — the button that
// checks it, with the snapshot of its folder — or skipped it — the button that skips it —, which
// calls the model (entry 32), and answers 201 with the entry. A lesson not named is refused, 400;
// with no lesson open, on another lesson — a page left open while the lesson was replaced —, on
// another task — a page left open while the lesson moved on —, with a folder that cannot be read
// and while the tutor answers, it is refused, 409, and not written.
func actOnLesson(w http.ResponseWriter, r *http.Request, act func(id string, seq int64, step int) (journal.Entry, error)) {
	var body struct {
		Lesson int64 `json:"lesson"`
		Step   int   `json:"step"`
	}
	const shape = `{"lesson": n, "step": k}`
	if !readJSON(w, r, &body, shape, errLongBody) {
		return
	}
	if body.Lesson < 1 || body.Step < 0 {
		writeError(w, http.StatusBadRequest, "the body is not "+shape+", n the seq of the call of the tool that opened the lesson, k its current task from 1, or none")
		return
	}
	entry, err := act(r.PathValue("id"), body.Lesson, body.Step)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

// deleteTimeout is how long a deletion waits for the removal of the course's container: longer than
// a removal's own time, after which docker is interrupted and then killed.
const deleteTimeout = 30 * time.Second

// deleteCourse deletes the course (DECISIONS.md, entry 37) — the button of the dialog that deletes
// it —: the call of the model under way interrupted, the course's container removed and its folder
// erased whole, and answers 204. A course that is not there is 404, one another gradus has taken 409, and
// once gradus stops, 503. The
// request has no body: a page of another site cannot send DELETE without a preflight this server
// never allows, and CrossOriginProtection refuses what a browser marks as another site's besides.
func deleteCourse(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, ide IDE) {
	id := r.PathValue("id")
	// A page closed while the deletion runs does not stop it half-way.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), deleteTimeout)
	defer cancel()
	if err := tu.Delete(id, func() error { return ide.Remove(ctx, id) }); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readJSON decodes the body, one JSON object of the shape and nothing after it, into value, or
// answers why not and returns false; a body larger than maxBody is refused with tooLong. A body
// that is not JSON is refused before it is read: a page of another site can send a form or text
// without asking, but JSON only after a preflight this server never allows, and
// CrossOriginProtection refuses what a browser marks as another site's besides.
func readJSON(w http.ResponseWriter, r *http.Request, value any, shape string, tooLong error) bool {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "send JSON: "+shape)
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, tooLong.Error())
			return false
		}
		writeError(w, http.StatusBadRequest, "the body is not "+shape+": "+err.Error())
		return false
	}
	if !errors.Is(decoder.Decode(&struct{}{}), io.EOF) {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return false
	}
	return true
}

// refusals are the refusals, 409, that the answer names by a word, `why`, so that the screen says which it
// is: of any action in a course another gradus has taken (entry 30), of a confirmation of the finish (DECISIONS.md, entry 34) — a later proposal replaced it, it is
// confirmed already, from another page, say, or a later goal was confirmed after it —, and of a kit by its
// card (entry 45), where a later card replaced it, or it is confirmed already, and of a failure of a kit
// given to the tutor (giveFailure).
var refusals = []struct {
	err error
	why string
}{
	{course.ErrElsewhere, "elsewhere"},
	{finish.ErrNotLatest, "replaced"},
	{finish.ErrConfirmed, "confirmed"},
	{finish.ErrBeforeGoal, "before-goal"},
	{draft.ErrNotLatest, "replaced"},
	{draft.ErrConfirmed, "confirmed"},
	{draft.ErrNoFailure, "none"},
	{draft.ErrLostOutput, "lost"},
	{draft.ErrAnotherKit, "another"},
	{draft.ErrGiven, "given"},
}

// fail answers with the status the error of the store or the tutor means; a fault of the disk is
// 500, and is written to the log too, where the learner who started gradus sees it.
func fail(w http.ResponseWriter, err error) {
	for _, refusal := range refusals {
		if errors.Is(err, refusal.err) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error(), "why": refusal.why})
			return
		}
	}
	switch {
	case errors.Is(err, course.ErrNotFound), errors.Is(err, container.ErrDeleted):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, course.ErrNoRequest), errors.Is(err, course.ErrNoMessage),
		errors.Is(err, widget.ErrNoWidget), errors.Is(err, widget.ErrBadAnswer), errors.Is(err, widget.ErrNoDraft),
		errors.Is(err, finish.ErrNoProposal), errors.Is(err, draft.ErrNoCard):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, widget.ErrNotLatest), errors.Is(err, widget.ErrConfirmed),
		errors.Is(err, lesson.ErrNoGoal), errors.Is(err, lesson.ErrOpen), errors.Is(err, lesson.ErrClosed),
		errors.Is(err, lesson.ErrAnother), errors.Is(err, lesson.ErrAnotherTask), errors.Is(err, lesson.ErrFolder):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, course.ErrLongRequest), errors.Is(err, course.ErrLongMessage):
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
	case errors.Is(err, tutor.ErrBusy):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, tutor.ErrStopping):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	default:
		log.Printf("gradus: %s", oneLine(err.Error()))
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

// oneLine is the text on one line, for the log: an error may carry what a request sent — a
// course's id in a path, say —, and a line break in it would forge a line of the log.
func oneLine(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r", ""), "\n", " ")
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
