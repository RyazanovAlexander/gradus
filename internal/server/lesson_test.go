package server

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

func TestALessonIsAskedForAndShownWithTheRoute(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{})
	handler, store := Handler(tu), tu.Store()
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/courses/" + created.ID + "/lesson"
	var failure struct{ Error string }
	answer(t, postTo(t, handler, path, `{}`, nil), http.StatusConflict, &failure)
	if failure.Error != lesson.ErrNoGoal.Error() {
		t.Errorf("a lesson before the goal: %q", failure.Error)
	}

	draft := called(t, store, created.ID, widget.Goal, `{"subject":"Go","why":"W","term":"T","finish":["F"]}`, false)
	if _, err := store.Append(created.ID, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft}); err != nil {
		t.Fatal(err)
	}
	called(t, store, created.ID, route.Name, `{"reason":"r","add":[{"node":"memory","title":"Модель памяти"}]}`, false)
	var got courseRoute
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID+"/route"), http.StatusOK, &got)
	if got.Lesson != nil || got.Begun {
		t.Errorf("a route with no lesson has %+v, begun %v", got.Lesson, got.Begun)
	}

	var asked journal.Entry
	answer(t, postTo(t, handler, path, `{}`, nil), http.StatusCreated, &asked)
	if asked.Type != lesson.TypeAsked || asked.By != journal.Learner || string(asked.Data) != "{}" {
		t.Errorf("the entry is %+v", asked)
	}
	ended(t, tu, created.ID, asked.Seq+1)

	tool := called(t, store, created.ID, lesson.Name, `{"node":"memory","title":"тест падает","dir":"lessons/01","theory":"Т","task":"З"}`, false)
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID+"/route"), http.StatusOK, &got)
	want := filepath.Join(course.WorkspacePath(store.Folder(created.ID)), "lessons", "01")
	if got.Lesson == nil || got.Lesson.Seq != tool || got.Lesson.Node != "memory" || got.Lesson.Title != "тест падает" ||
		got.Lesson.Dir != "lessons/01" || got.Lesson.Theory != "Т" || got.Lesson.Task != "З" || got.Lesson.Path != want || !got.Begun {
		t.Errorf("the lesson is %+v, begun %v; want its path %s", got.Lesson, got.Begun, want)
	}
	answer(t, postTo(t, handler, path, `{}`, nil), http.StatusConflict, &failure)
	if failure.Error != lesson.ErrOpen.Error() {
		t.Errorf("a lesson with one open: %q", failure.Error)
	}
}

func TestALessonAskedForThatIsNotOneIsRefused(t *testing.T) {
	handler, store := courses(t)
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/courses/" + created.ID + "/lesson"
	for _, c := range []struct {
		name, path, body string
		header           map[string]string
		status           int
	}{
		{"no JSON", path, `[]`, nil, http.StatusBadRequest},
		{"a field", path, `{"next": true}`, nil, http.StatusBadRequest},
		{"a form", path, ``, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, http.StatusUnsupportedMediaType},
		{"another site", path, `{}`, map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://example.com"}, http.StatusForbidden},
		{"no course", "/api/courses/2026-12-08-153012-zzzz/lesson", `{}`, nil, http.StatusNotFound},
	} {
		response := postTo(t, handler, c.path, c.body, c.header)
		if response.StatusCode != c.status {
			t.Errorf("%s: the answer is %d, want %d", c.name, response.StatusCode, c.status)
		}
	}
	entries, err := store.Entries(created.ID)
	if err != nil || len(entries) != 1 {
		t.Errorf("a refused lesson was written: %d entries, %v", len(entries), err)
	}
}

// routed is a course of the store with a confirmed goal and a route of one node, memory.
func routed(t *testing.T, store *course.Store) string {
	t.Helper()
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	draft := called(t, store, created.ID, widget.Goal, `{"subject":"Go","why":"W","term":"T","finish":["F"]}`, false)
	if _, err := store.Append(created.ID, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft}); err != nil {
		t.Fatal(err)
	}
	called(t, store, created.ID, route.Name, `{"reason":"r","add":[{"node":"memory","title":"Модель памяти"}]}`, false)
	return created.ID
}

func TestTheFilesOfTheOpenLessonAreListed(t *testing.T) {
	handler, store := courses(t)
	id := routed(t, store)
	path := "/api/courses/" + id + "/lesson/files"
	var failure struct{ Error string }
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path), http.StatusConflict, &failure)
	if failure.Error != lesson.ErrClosed.Error() {
		t.Errorf("the files with no lesson open: %q", failure.Error)
	}

	tool := called(t, store, id, lesson.Name, `{"node":"memory","title":"тест падает","dir":"lessons/01","theory":"Т","task":"З"}`, false)
	var got lessonFiles
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path), http.StatusOK, &got)
	if got.Lesson != tool || !got.Missing || got.Files == nil || len(got.Files) != 0 {
		t.Errorf("the files of a lesson whose folder is not there are %+v", got)
	}

	folder := filepath.Join(course.WorkspacePath(store.Folder(id)), "lessons", "01")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "task.md"), []byte("# Задача\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/passwd", filepath.Join(folder, "passwd")); err != nil {
		t.Fatal(err)
	}
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path), http.StatusOK, &got)
	want := []workspace.File{{Path: "task.md", Size: int64(len("# Задача\n"))}}
	if got.Lesson != tool || got.Missing || got.More != 0 || !reflect.DeepEqual(got.Files, want) {
		t.Errorf("the files are %+v, want %+v", got, want)
	}

	// A folder that is a link is not read.
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), folder); err != nil {
		t.Fatal(err)
	}
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path), http.StatusInternalServerError, &failure)
	if !strings.Contains(failure.Error, "is a link") {
		t.Errorf("the files of a folder that is a link: %q", failure.Error)
	}

	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/2026-12-08-153012-zzzz/lesson/files"), http.StatusNotFound, &failure)
	if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/2026-12-08-153012-zzzz/lesson"); response.StatusCode != http.StatusNotFound {
		t.Errorf("the lesson of no course is %d, want 404", response.StatusCode)
	}
}
