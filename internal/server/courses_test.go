package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/web"
)

// newTutor is a tutor over a folder of courses of the test's own, calling p in ctx; once the test
// is over, it waits for its calls.
func newTutor(t *testing.T, ctx context.Context, p provider.Provider) *tutor.Tutor {
	t.Helper()
	return newTutorIn(t, ctx, course.NewStore(filepath.Join(t.TempDir(), "courses")), p)
}

func newTutorIn(t *testing.T, ctx context.Context, store *course.Store, p provider.Provider) *tutor.Tutor {
	t.Helper()
	return newTutorOf(t, ctx, store, p, kittest.Registry(t))
}

func newTutorOf(t *testing.T, ctx context.Context, store *course.Store, p provider.Provider, registry *kits.Registry) *tutor.Tutor {
	t.Helper()
	tu := tutor.New(ctx, store, p, registry)
	t.Cleanup(func() {
		waiting, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tu.Wait(waiting); err != nil {
			t.Error(err)
		}
	})
	return tu
}

// courses is a handler over a folder of courses of the test's own, which it returns too; the
// model it calls answers at once, with nothing.
func courses(t *testing.T) (http.Handler, *course.Store) {
	t.Helper()
	tu := newTutor(t, context.Background(), &fake.Provider{})
	return signedIn(tu, testEnv(), testIDE(), testSettings()), tu.Store()
}

// post sends the body to /api/courses as the page of gradus does, with the headers given on top.
func post(t *testing.T, handler http.Handler, body string, header map[string]string) *http.Response {
	t.Helper()
	return postTo(t, handler, "/api/courses", body, header)
}

// postTo sends the body to the path as the page of gradus does, with the headers given on top.
func postTo(t *testing.T, handler http.Handler, path, body string, header map[string]string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Host = "127.0.0.1:8158"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://127.0.0.1:8158")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	for name, value := range header {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

// answer checks the status and the type of a JSON answer and decodes it into value.
func answer(t *testing.T, response *http.Response, status int, value any) {
	t.Helper()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != status {
		t.Fatalf("the answer is %d, want %d: %s", response.StatusCode, status, body)
	}
	if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type is %q", got)
	}
	if err := json.Unmarshal(body, value); err != nil {
		t.Fatalf("the answer is not JSON: %s", body)
	}
}

// noCourse fails if the folder of courses holds anything.
func noCourse(t *testing.T, store *course.Store) {
	t.Helper()
	entries, err := os.ReadDir(store.Dir())
	if err == nil && len(entries) > 0 {
		t.Fatalf("the folder of courses holds %v", entries)
	}
}

func TestARequestCreatesACourse(t *testing.T) {
	handler, store := courses(t)
	response := post(t, handler, `{"request": "  Конкурентность в Go  "}`, nil)
	var created course.Course
	answer(t, response, http.StatusCreated, &created)
	if created.Name != "Конкурентность в Go" || created.ID == "" || created.Created.IsZero() {
		t.Fatalf("the course created is %+v", created)
	}
	if got := response.Header.Get("Location"); got != "/courses/"+created.ID {
		t.Errorf("Location is %q", got)
	}
	entries, err := journal.Read(filepath.Join(store.Dir(), created.ID, "state", "journal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	// The course created calls the model on its request at once.
	if len(entries) < 2 || entries[0].Type != course.TypeCreated || entries[0].By != journal.Learner ||
		entries[1].Type != tutor.TypeCallStarted || string(entries[1].Data) != `{"cause":1,"provider":"fake"}` {
		t.Fatalf("the journal is %+v", entries)
	}
}

func TestACourseIsReadWithItsPage(t *testing.T) {
	handler, store := courses(t)
	created, err := store.Create("Go с нуля")
	if err != nil {
		t.Fatal(err)
	}

	var got course.Course
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID), http.StatusOK, &got)
	if got.ID != created.ID || got.Name != "Go с нуля" || !got.Created.Equal(created.Created) {
		t.Errorf("GET /api/courses/%s is %+v, want %+v", created.ID, got, created)
	}

	want, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	page := served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+created.ID+"/chat"), "text/html; charset=utf-8")
	if !bytes.Equal(page, want) {
		t.Error("the page of the course's chat is not the page of the build")
	}
}

func TestACourseThatIsNotThereIsNotFound(t *testing.T) {
	handler, _ := courses(t)
	for _, id := range []string{"2026-12-08-153012-aaaa", "%2e%2e", "..%2Fx", "x"} {
		var failure struct{ Error string }
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id), http.StatusNotFound, &failure)
		if failure.Error == "" {
			t.Errorf("GET /api/courses/%s says nothing of why", id)
		}
		if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+id); response.StatusCode != http.StatusNotFound {
			t.Errorf("GET /courses/%s is %d, want 404", id, response.StatusCode)
		}
		for _, path := range []string{"/api/courses/" + id + "/route", "/courses/" + id + "/chat"} {
			if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path); response.StatusCode != http.StatusNotFound {
				t.Errorf("GET %s is %d, want 404", path, response.StatusCode)
			}
		}
	}
}

func TestACourseWhoseJournalIsBrokenOpensItsChat(t *testing.T) {
	handler, store := courses(t)
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.Dir(), created.ID, "state", "journal.jsonl")
	if err := os.WriteFile(path, []byte("{\n"), journal.FileMode); err != nil {
		t.Fatal(err)
	}
	var failure struct{ Error string }
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID), http.StatusInternalServerError, &failure)
	if !strings.Contains(failure.Error, "line 1") {
		t.Errorf("the error is %q, want it to name the line", failure.Error)
	}
	opensChat(t, handler, created.ID)
	_ = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+created.ID+"/chat"), "text/html; charset=utf-8")
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID+"/route"), http.StatusInternalServerError, &failure)
}

func TestARequestThatIsNotOneIsRefused(t *testing.T) {
	handler, store := courses(t)
	cases := []struct {
		name   string
		body   string
		header map[string]string
		status int
	}{
		{"empty", `{"request": "  "}`, nil, http.StatusBadRequest},
		{"no request", `{}`, nil, http.StatusBadRequest},
		{"a bracket after it", `{"request": "Go"}]`, nil, http.StatusBadRequest},
		{"a brace after it", `{"request": "Go"}}`, nil, http.StatusBadRequest},
		{"null", `{"request": null}`, nil, http.StatusBadRequest},
		{"not a string", `{"request": 1}`, nil, http.StatusBadRequest},
		{"an unknown field", `{"request": "Go", "name": "x"}`, nil, http.StatusBadRequest},
		{"two objects", `{"request": "Go"} {"request": "Go"}`, nil, http.StatusBadRequest},
		{"not JSON", `request=Go`, nil, http.StatusBadRequest},
		{"too long", `{"request": "` + strings.Repeat("я", course.MaxRequest/2+1) + `"}`, nil, http.StatusRequestEntityTooLarge},
		{"a body too large", `{"request": "` + strings.Repeat("a", maxBody) + `"}`, nil, http.StatusRequestEntityTooLarge},
		{"a form", `request=Go`, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, http.StatusUnsupportedMediaType},
		{"text", `{"request": "Go"}`, map[string]string{"Content-Type": "text/plain"}, http.StatusUnsupportedMediaType},
		{"no type", `{"request": "Go"}`, map[string]string{"Content-Type": ""}, http.StatusUnsupportedMediaType},
	}
	for _, c := range cases {
		var failure struct{ Error string }
		answer(t, post(t, handler, c.body, c.header), c.status, &failure)
		if failure.Error == "" {
			t.Errorf("%s: the answer says nothing of why", c.name)
		}
	}
	noCourse(t, store)

	var created course.Course
	answer(t, post(t, handler, `{"request": "Go"}`, map[string]string{"Content-Type": "application/json; charset=utf-8"}), http.StatusCreated, &created)
}

func TestAnotherSiteCannotCreateACourse(t *testing.T) {
	handler, store := courses(t)
	for name, header := range map[string]map[string]string{
		"marked another site's": {"Sec-Fetch-Site": "cross-site"},
		"of another origin":     {"Sec-Fetch-Site": "", "Origin": "http://evil.example"},
		"of another port":       {"Sec-Fetch-Site": "", "Origin": "http://127.0.0.1:9999"},
	} {
		if response := post(t, handler, `{"request": "Go"}`, header); response.StatusCode != http.StatusForbidden {
			t.Errorf("a request %s is %d, want 403", name, response.StatusCode)
		}
	}
	noCourse(t, store)
}

func TestAFaultOfTheDiskIsSaid(t *testing.T) {
	// The folder of courses is a file: no course can be made in it.
	dir := filepath.Join(t.TempDir(), "courses")
	if err := os.WriteFile(dir, nil, journal.FileMode); err != nil {
		t.Fatal(err)
	}
	var failure struct{ Error string }
	handler := signedIn(newTutorIn(t, context.Background(), course.NewStore(dir), &fake.Provider{}), testEnv(), testIDE(), testSettings())
	answer(t, post(t, handler, `{"request": "Go"}`, nil), http.StatusInternalServerError, &failure)
	if !strings.Contains(failure.Error, "folder of courses") {
		t.Errorf("the error is %q", failure.Error)
	}
}

// message sends the learner's message to the course as the page of gradus does.
func message(t *testing.T, handler http.Handler, id, body string, header map[string]string) *http.Response {
	t.Helper()
	return postTo(t, handler, "/api/courses/"+id+"/messages", body, header)
}

// ended waits for the end of the call numbered call in the course.
func ended(t *testing.T, tu *tutor.Tutor, id string, call int64) {
	t.Helper()
	w, err := tu.Watch(id, call)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	events := append([]tutor.Event(nil), w.Backlog...)
	for {
		for _, event := range events {
			if entry, ok := event.(tutor.Entry); ok && entry.Type == tutor.TypeCallEnded {
				return
			}
		}
		select {
		case event, ok := <-w.Events:
			if !ok {
				t.Fatal("the watcher was let go")
			}
			events = []tutor.Event{event}
		case <-time.After(5 * time.Second):
			t.Fatalf("the call %d did not end", call)
		}
	}
}

func TestAMessageIsSentToTheTutor(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{Events: []provider.Event{provider.Message{Text: "Привет"}}})
	handler := signedIn(tu, testEnv(), testIDE(), testSettings())
	var created course.Course
	answer(t, post(t, handler, `{"request": "Go"}`, nil), http.StatusCreated, &created)
	ended(t, tu, created.ID, 2)

	var sent journal.Entry
	answer(t, message(t, handler, created.ID, `{"text": " Что такое канал? "}`, nil), http.StatusCreated, &sent)
	if sent.Seq != 5 || sent.By != journal.Learner || sent.Type != course.TypeMessage || string(sent.Data) != `{"text":"Что такое канал?"}` {
		t.Errorf("the message sent is %+v", sent)
	}
	ended(t, tu, created.ID, 6)
}

func TestAMessageThatIsNotOneIsRefused(t *testing.T) {
	hold := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	tu := newTutor(t, ctx, &fake.Provider{Hold: hold})
	handler := signedIn(tu, testEnv(), testIDE(), testSettings())
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		id     string
		body   string
		header map[string]string
		status int
	}{
		{"empty", created.ID, `{"text": " "}`, nil, http.StatusBadRequest},
		{"no text", created.ID, `{}`, nil, http.StatusBadRequest},
		{"null", created.ID, `{"text": null}`, nil, http.StatusBadRequest},
		{"an unknown field", created.ID, `{"text": "Go", "request": "x"}`, nil, http.StatusBadRequest},
		{"two objects", created.ID, `{"text": "Go"} {}`, nil, http.StatusBadRequest},
		{"too long", created.ID, `{"text": "` + strings.Repeat("я", course.MaxMessage/2+1) + `"}`, nil, http.StatusRequestEntityTooLarge},
		{"a body too large", created.ID, `{"text": "` + strings.Repeat("a", maxBody) + `"}`, nil, http.StatusRequestEntityTooLarge},
		{"a form", created.ID, `text=Go`, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, http.StatusUnsupportedMediaType},
		{"to no course", "2026-12-08-153012-aaaa", `{"text": "Go"}`, nil, http.StatusNotFound},
	}
	for _, c := range cases {
		var failure struct{ Error string }
		answer(t, message(t, handler, c.id, c.body, c.header), c.status, &failure)
		if failure.Error == "" {
			t.Errorf("%s: the answer says nothing of why", c.name)
		}
	}
	for name, header := range map[string]map[string]string{
		"marked another site's": {"Sec-Fetch-Site": "cross-site"},
		"of another origin":     {"Sec-Fetch-Site": "", "Origin": "http://evil.example"},
	} {
		if response := message(t, handler, created.ID, `{"text": "Go"}`, header); response.StatusCode != http.StatusForbidden {
			t.Errorf("a message %s is %d, want 403", name, response.StatusCode)
		}
	}
	if entries, err := tu.Store().Entries(created.ID); err != nil || len(entries) != 1 {
		t.Fatalf("a refused message is in the journal: %+v, %v", entries, err)
	}

	// While the tutor answers, a second message waits.
	var sent journal.Entry
	answer(t, message(t, handler, created.ID, `{"text": "Go"}`, nil), http.StatusCreated, &sent)
	var failure struct{ Error string }
	answer(t, message(t, handler, created.ID, `{"text": "Ещё"}`, nil), http.StatusConflict, &failure)
	close(hold)
	ended(t, tu, created.ID, 3)

	// Once gradus stops, no message calls the model.
	cancel()
	if err := tu.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	answer(t, message(t, handler, created.ID, `{"text": "Ещё"}`, nil), http.StatusServiceUnavailable, &failure)
}

func TestTheCoursesAreListedWithTheirPage(t *testing.T) {
	handler, store := courses(t)
	var got []course.Listed
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses"), http.StatusOK, &got)
	if got == nil || len(got) != 0 {
		t.Errorf("GET /api/courses with no course is %#v, want an empty list", got)
	}

	first, err := store.Create("Профилирование")
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Create("Go с нуля")
	if err != nil {
		t.Fatal(err)
	}
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses"), http.StatusOK, &got)
	// The order is the store's, and its tests hold it: two courses made at once may be changed in
	// the same millisecond.
	names := map[string]string{}
	for _, each := range got {
		if each.Routed || each.Broken || each.Changed.IsZero() {
			t.Errorf("listed %+v, want a course read whole, with no route", each)
		}
		names[each.ID] = each.Name
	}
	if len(got) != 2 || names[first.ID] != "Профилирование" || names[second.ID] != "Go с нуля" {
		t.Errorf("GET /api/courses is %+v, want the two courses", got)
	}

	want, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if body := served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses"), "text/html; charset=utf-8"); !bytes.Equal(body, want) {
		t.Errorf("/courses is not the page of the build:\n%s", body)
	}
}

func TestTheCoursesCannotBeListedWhereTheirFolderIsAFile(t *testing.T) {
	handler, store := courses(t)
	if err := os.MkdirAll(filepath.Dir(store.Dir()), journal.DirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.Dir(), nil, journal.FileMode); err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses"), http.StatusInternalServerError, &got)
	if got["error"] == "" {
		t.Errorf("the answer is %v, want what failed", got)
	}
}

// A fault the server writes to the log is one line, whatever the error says: an error may carry
// what a request sent, and a line break in it would forge a line of the log.
func TestAFaultIsLoggedOnOneLine(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	w := httptest.NewRecorder()
	fail(w, errors.New("read the course x\r\ngradus: a forged line"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("the status is %d, not 500", w.Code)
	}
	if lines := strings.Count(strings.TrimSuffix(logged.String(), "\n"), "\n"); lines != 0 || strings.Contains(logged.String(), "\r") {
		t.Fatalf("the fault is not logged on one line: %q", logged.String())
	}
	if !strings.Contains(logged.String(), "read the course x gradus: a forged line") {
		t.Fatalf("the log does not say the fault: %q", logged.String())
	}
}
