package server

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/image"
)

// withFiles is withCourse with the lesson's files of a course in its workspace/: a folder lesson
// with NOTES.md and main.go, and a link to a file outside the workspace.
func withFiles(t *testing.T, ide *fakeIDE) (http.Handler, string) {
	t.Helper()
	handler, store, id := withCourse(t, ide)
	work := course.WorkspacePath(store.Folder(id))
	if err := os.MkdirAll(filepath.Join(work, "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"lesson/NOTES.md", "lesson/main.go"} {
		if err := os.WriteFile(filepath.Join(work, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(work, "lesson", "link")); err != nil {
		t.Fatal(err)
	}
	return handler, id
}

// TestThePathsTheEnvironmentShows: the paths of the course's workspace are those the environment
// shows, files and not folders while it shows none, with no link; a course with no workspace yet
// has none, and one that is not there is 404.
func TestThePathsTheEnvironmentShows(t *testing.T) {
	ide := testIDE()
	handler, id := withFiles(t, ide)
	var got struct{ Paths []string }
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/paths"), http.StatusOK, &got)
	slices.Sort(got.Paths)
	if want := []string{"lesson/NOTES.md", "lesson/main.go"}; !slices.Equal(got.Paths, want) {
		t.Errorf("the paths are %q, want %q", got.Paths, want)
	}
	ide.hidden = "lesson/NOTES.md"
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/paths"), http.StatusOK, &got)
	if want := []string{"lesson/main.go"}; !slices.Equal(got.Paths, want) {
		t.Errorf("with a path the environment does not show the paths are %q, want %q", got.Paths, want)
	}
	ide.folders = true
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/paths"), http.StatusOK, &got)
	if !slices.Contains(got.Paths, "lesson") {
		t.Errorf("an environment that shows folders is not given the folder: %q", got.Paths)
	}

	empty, _, other := withCourse(t, testIDE())
	answer(t, getFrom(t, empty, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+other+"/paths"), http.StatusOK, &got)
	if got.Paths == nil || len(got.Paths) != 0 {
		t.Errorf("a course with no workspace has the paths %#v, want an empty list", got.Paths)
	}
	var refused map[string]string
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/2026-12-10-120000-zzzz/paths"), http.StatusNotFound, &refused)
}

// TestAPathIsShownInTheEnvironment: a file of the workspace is shown in the course's environment,
// its path cleaned, and the answer names the area of the page that shows it.
func TestAPathIsShownInTheEnvironment(t *testing.T) {
	ide := testIDE()
	handler, id := withFiles(t, ide)
	var got map[string]string
	answer(t, postTo(t, handler, "/api/courses/"+id+"/show", `{"path":"lesson/./NOTES.md"}`, nil), http.StatusOK, &got)
	if got["area"] != container.AreaIDE {
		t.Errorf("the answer is %v", got)
	}
	if want := []string{id + " lesson/NOTES.md"}; !slices.Equal(ide.shown, want) {
		t.Errorf("shown %q, want %q", ide.shown, want)
	}
}

// TestAShowIsCheckedAndRefused: a path outside the workspace, through a link, of a folder or a
// file the environment does not show, or the workspace itself is 400, one that is not there 404, and none of
// them reaches the environment; a body not JSON is 415, another site's request 403. What the
// environment answers is said: 409 with the state of the IDE while it does not run, 404 for no such
// file in it, 504 for no window that took it, 503 once gradus stops, 500 for anything else.
func TestAShowIsCheckedAndRefused(t *testing.T) {
	ide := testIDE()
	handler, id := withFiles(t, ide)
	path := "/api/courses/" + id + "/show"
	ide.hidden = "lesson/NOTES.md"
	var refused map[string]string
	for body, status := range map[string]int{
		`{"path":"../secret"}`:        http.StatusBadRequest,
		`{"path":"/etc/passwd"}`:      http.StatusBadRequest,
		`{"path":"lesson\\main.go"}`:  http.StatusBadRequest,
		`{"path":"lesson/link"}`:      http.StatusBadRequest,
		`{"path":"lesson"}`:           http.StatusBadRequest,
		`{"path":"lesson/NOTES.md"}`:  http.StatusBadRequest,
		`{"path":"."}`:                http.StatusBadRequest,
		`{"path":""}`:                 http.StatusBadRequest,
		`{"path":"lesson","more":1}`:  http.StatusBadRequest,
		`{"path":"lesson/cpu.out"}`:   http.StatusNotFound,
		`{"path":"lesson/link/more"}`: http.StatusBadRequest,
	} {
		answer(t, postTo(t, handler, path, body, nil), status, &refused)
		if refused["error"] == "" {
			t.Errorf("%s: refused with no why", body)
		}
	}
	answer(t, postTo(t, handler, "/api/courses/2026-12-10-120000-zzzz/show", `{"path":"lesson/main.go"}`, nil), http.StatusNotFound, &refused)
	answer(t, postTo(t, handler, path, `{"path":"lesson/main.go"}`, map[string]string{"Content-Type": "text/plain"}), http.StatusUnsupportedMediaType, &refused)
	if response := postTo(t, handler, path, `{"path":"lesson/main.go"}`, map[string]string{"Origin": "https://example.com", "Sec-Fetch-Site": "cross-site"}); response.StatusCode != http.StatusForbidden {
		t.Errorf("another site's show is %d, want 403", response.StatusCode)
	}
	if len(ide.shown) != 0 {
		t.Errorf("the environment was asked to show %q", ide.shown)
	}

	ide.states[id] = image.State{State: container.Starting, Image: testImage}
	ide.showErr = fmt.Errorf("show: %w", container.ErrNotRunning)
	var state ideState
	answer(t, postTo(t, handler, path, `{"path":"lesson/main.go"}`, nil), http.StatusConflict, &state)
	if state.State.State != container.Starting || state.Address != ideAddress(id, testHost, testToken) {
		t.Errorf("a show while the IDE starts answers %+v", state)
	}
	for _, c := range []struct {
		err    error
		status int
	}{
		{container.ErrNotFile, http.StatusNotFound},
		{container.ErrNoWindow, http.StatusGatewayTimeout},
		{container.ErrStopping, http.StatusServiceUnavailable},
		{errors.New("docker: no such file"), http.StatusInternalServerError},
	} {
		ide.showErr = c.err
		answer(t, postTo(t, handler, path, `{"path":"lesson/main.go"}`, nil), c.status, &refused)
		if refused["error"] != c.err.Error() {
			t.Errorf("%v: refused with %q", c.err, refused["error"])
		}
	}
}
