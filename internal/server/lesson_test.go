package server

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

func TestALessonIsAskedForAndShownWithTheRoute(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{})
	handler, store := Handler(tu, testEnv(), testIDE()), tu.Store()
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

func TestALessonIsCheckedAndSkipped(t *testing.T) {
	hold := make(chan struct{})
	tu := newTutor(t, context.Background(), &fake.Provider{Hold: hold})
	handler, store := Handler(tu, testEnv(), testIDE()), tu.Store()
	id := routed(t, store)
	check, skip := "/api/courses/"+id+"/lesson/check", "/api/courses/"+id+"/lesson/skip"
	var failure struct{ Error string }
	answer(t, postTo(t, handler, check, `{"lesson": 3}`, nil), http.StatusConflict, &failure)
	if failure.Error != lesson.ErrClosed.Error() {
		t.Errorf("a check with no lesson: %q", failure.Error)
	}

	tool := called(t, store, id, lesson.Name, `{"node":"memory","title":"тест падает","dir":"lessons/01","theory":"Т","task":"З"}`, false)
	folder := filepath.Join(course.WorkspacePath(store.Folder(id)), "lessons", "01")
	// A file in the place of the lesson's folder: the check is refused.
	if err := os.MkdirAll(filepath.Dir(folder), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(folder, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	answer(t, postTo(t, handler, check, `{"lesson": `+strconv.FormatInt(tool, 10)+`}`, nil), http.StatusConflict, &failure)
	if !strings.HasPrefix(failure.Error, lesson.ErrFolder.Error()) {
		t.Errorf("a check of a folder that is a file: %q", failure.Error)
	}
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "counter.go"), []byte("package counter\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	body := `{"lesson": ` + strconv.FormatInt(tool, 10) + `}`
	var checked journal.Entry
	answer(t, postTo(t, handler, check, body, nil), http.StatusCreated, &checked)
	if checked.Type != lesson.TypeChecked || checked.By != journal.Learner ||
		string(checked.Data) != `{"lesson":`+strconv.FormatInt(tool, 10)+`,"files":[{"path":"lessons/01/counter.go","text":"package counter\n"}],"omitted":[],"more":0}` {
		t.Errorf("the entry is %+v: %s", checked, checked.Data)
	}
	// While the tutor answers, neither is written.
	for _, path := range []string{check, skip} {
		answer(t, postTo(t, handler, path, body, nil), http.StatusConflict, &failure)
		if failure.Error != tutor.ErrBusy.Error() {
			t.Errorf("%s while the tutor answers: %q", path, failure.Error)
		}
	}
	close(hold)
	ended(t, tu, id, checked.Seq+1)

	answer(t, postTo(t, handler, skip, `{"lesson": 2}`, nil), http.StatusConflict, &failure)
	if failure.Error != lesson.ErrAnother.Error() {
		t.Errorf("a skip of another lesson: %q", failure.Error)
	}
	var skipped journal.Entry
	answer(t, postTo(t, handler, skip, body, nil), http.StatusCreated, &skipped)
	if skipped.Type != lesson.TypeSkipped || string(skipped.Data) != `{"lesson":`+strconv.FormatInt(tool, 10)+`}` {
		t.Errorf("the entry is %+v: %s", skipped, skipped.Data)
	}
	ended(t, tu, id, skipped.Seq+1)
	var got courseRoute
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/route"), http.StatusOK, &got)
	if got.Lesson != nil || !got.Begun || got.Nodes[0].Known != "" {
		t.Errorf("after the skip the route is %+v", got)
	}

	// A verdict on the next lesson: the node is proven.
	called(t, store, id, lesson.Name, `{"node":"memory","title":"ещё","dir":"lessons/02","theory":"Т","task":"З"}`, false)
	called(t, store, id, lesson.VerdictName, `{"passed":true,"runs":["run-0123456789abcdef"]}`, false)
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/route"), http.StatusOK, &got)
	if got.Lesson != nil || got.Nodes[0].Known != route.Proven {
		t.Errorf("after the verdict the route is %+v", got)
	}
}

func TestACheckThatIsNotOneIsRefused(t *testing.T) {
	handler, store := courses(t)
	id := routed(t, store)
	for _, path := range []string{"/api/courses/" + id + "/lesson/check", "/api/courses/" + id + "/lesson/skip"} {
		for _, c := range []struct {
			name, path, body string
			status           int
		}{
			{"no lesson", path, `{}`, http.StatusBadRequest},
			{"a lesson of no number", path, `{"lesson": 0}`, http.StatusBadRequest},
			{"a lesson that is no number", path, `{"lesson": "t3"}`, http.StatusBadRequest},
			{"a field", path, `{"lesson": 3, "files": []}`, http.StatusBadRequest},
			{"no course", strings.Replace(path, id, "2026-12-08-153012-zzzz", 1), `{"lesson": 3}`, http.StatusNotFound},
		} {
			if response := postTo(t, handler, c.path, c.body, nil); response.StatusCode != c.status {
				t.Errorf("%s, %s: the answer is %d, want %d", path, c.name, response.StatusCode, c.status)
			}
		}
	}
	entries, err := store.Entries(id)
	if err != nil || len(entries) != 6 {
		t.Errorf("a refused check was written: %d entries, %v", len(entries), err)
	}
}
