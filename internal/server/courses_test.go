package server

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/web"
)

// courses is a handler over a folder of courses of the test's own, which it returns too.
func courses(t *testing.T) (http.Handler, *course.Store) {
	t.Helper()
	store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
	return Handler(store), store
}

// post sends the body to /api/courses as the page of gradus does, with the headers given on top.
func post(t *testing.T, handler http.Handler, body string, header map[string]string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/courses", strings.NewReader(body))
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
	if len(entries) != 1 || entries[0].Type != course.TypeCreated || entries[0].By != journal.Learner {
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
	page := served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+created.ID), "text/html; charset=utf-8")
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
	}
}

func TestACourseWhoseJournalIsBrokenStillHasItsPage(t *testing.T) {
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
	_ = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+created.ID), "text/html; charset=utf-8")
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
	answer(t, post(t, Handler(course.NewStore(dir)), `{"request": "Go"}`, nil), http.StatusInternalServerError, &failure)
	if !strings.Contains(failure.Error, "folder of courses") {
		t.Errorf("the error is %q", failure.Error)
	}
}
