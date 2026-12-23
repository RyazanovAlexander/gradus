package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// withLesson is withCourse with its goal confirmed, which names the kit of the tests, and a folder
// lesson in the course's workspace/, and the path of the run of the course.
func withLesson(t *testing.T, ide *fakeIDE) (http.Handler, *course.Store, string, string) {
	t.Helper()
	handler, store, id := withCourse(t, ide)
	writeGoal(t, store, id, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"`+kittest.ID+`"}`)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(store.Folder(id)), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	return handler, store, id, "/api/courses/" + id + "/run"
}

// TestACommandOfGradusMCPRunsInTheCoursesContainer: gradus runs the command gradus mcp sends in the
// course's container, on its workspace/, in the folder cleaned, with the teacher's limit, and answers
// how it ended.
func TestACommandOfGradusMCPRunsInTheCoursesContainer(t *testing.T) {
	ide := testIDE()
	ide.result = container.Result{Code: 1, Output: "WARNING: DATA RACE\n"}
	handler, store, id, path := withLesson(t, ide)

	var got container.Result
	answer(t, postTo(t, handler, path, `{"command":["abacus","check","-strict","."],"dir":"lesson/."}`, nil), http.StatusOK, &got)
	if got != ide.result {
		t.Errorf("the answer is %+v, want %+v", got, ide.result)
	}
	want := fmt.Sprintf("%s %s lesson %v: abacus check -strict .", id, course.WorkspacePath(store.Folder(id)), withTheKitOfTheTests(t).Commands.Limit)
	if !slices.Equal(ide.ran, []string{want}) {
		t.Errorf("the container ran %q, want %q", ide.ran, want)
	}
}

// TestGradusMCPReachesTheRunOfGradus: run of gradus mcp, toolset.Remote, and gradus's own API agree
// on the path, the body, the token and the answer, through a server on the loopback as gradus is.
func TestGradusMCPReachesTheRunOfGradus(t *testing.T) {
	ide := testIDE()
	ide.result = container.Result{Code: 0, Output: "ok\n"}
	handler, store, id, _ := withLesson(t, ide)
	keepToken(t, store.Dir())
	// gradus itself, with no token brought but gradus mcp's own.
	srv := httptest.NewServer(handler.(bringer).next)
	defer srv.Close()

	got, err := toolset.Remote(srv.URL, store.Folder(id))(context.Background(), "lesson", []string{"abacus", "count", "."})
	if err != nil || got != ide.result {
		t.Errorf("Remote = %+v, %v", got, err)
	}
	ide.execErr = &container.NotReadyError{State: image.State{State: image.NotBuilt}}
	if _, err := toolset.Remote(srv.URL, store.Folder(id))(context.Background(), "lesson", []string{"abacus", "count", "."}); err == nil || err.Error() != ide.execErr.Error() {
		t.Errorf("Remote with no image = %v, want %v", err, ide.execErr)
	}
}

// TestARunIsCheckedAgainAndRefused: gradus checks the command again, and says why it does not run it:
// 400 for a command off the teacher's list or outside the workspace, 404 for no course, 415 for a
// body not JSON, 403 for another site's request, 409 for a container that cannot run, 503 once
// gradus stops, 500 for what else failed. Nothing refused by the check reaches the container.
func TestARunIsCheckedAgainAndRefused(t *testing.T) {
	ide := testIDE()
	handler, _, _, path := withLesson(t, ide)
	for _, body := range []string{
		`{"command":["sh","-c","id"],"dir":"lesson"}`,
		`{"command":["abacus","check","-loud","."],"dir":"lesson"}`,
		`{"command":["abacus","count","."],"dir":"../.."}`,
		`{"command":["abacus","count","."],"dir":"none"}`,
		`{"command":["abacus","count","."],"dir":"lesson","more":1}`,
	} {
		var refused map[string]string
		answer(t, postTo(t, handler, path, body, nil), http.StatusBadRequest, &refused)
		if refused["error"] == "" {
			t.Errorf("%s: refused with no why", body)
		}
	}
	var refused map[string]string
	answer(t, postTo(t, handler, "/api/courses/2026-12-10-120000-zzzz/run", `{"command":["abacus","count","."],"dir":"."}`, nil), http.StatusNotFound, &refused)
	answer(t, postTo(t, handler, path, `{"command":["abacus","count","."],"dir":"lesson"}`, map[string]string{"Content-Type": "text/plain"}), http.StatusUnsupportedMediaType, &refused)
	if response := postTo(t, handler, path, `{"command":["abacus","count","."],"dir":"lesson"}`, map[string]string{"Origin": "https://example.com", "Sec-Fetch-Site": "cross-site"}); response.StatusCode != http.StatusForbidden {
		t.Errorf("another site's run is %d, want 403", response.StatusCode)
	}
	if len(ide.ran) != 0 {
		t.Errorf("the container ran %q", ide.ran)
	}

	for _, c := range []struct {
		err    error
		status int
	}{
		{&container.NotReadyError{State: image.State{State: container.Crashed, Error: "the container's start ended with 3"}}, http.StatusConflict},
		{fmt.Errorf("start: %w", container.ErrStopping), http.StatusServiceUnavailable},
		{errors.New("docker: no such file"), http.StatusInternalServerError},
	} {
		ide.execErr = c.err
		answer(t, postTo(t, handler, path, `{"command":["abacus","count","."],"dir":"lesson"}`, nil), c.status, &refused)
		if refused["error"] != c.err.Error() {
			t.Errorf("%v: refused with %q", c.err, refused["error"])
		}
	}
}

// writeGoal writes into the course's journal a draft of the goal, shown, and its confirmation.
func writeGoal(t *testing.T, store *course.Store, id, draft string) {
	t.Helper()
	tool, err := store.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: widget.Goal, Input: json.RawMessage(draft)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: tool.Seq, Text: "shown"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(id, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: tool.Seq}); err != nil {
		t.Fatal(err)
	}
}

// A course whose goal names no kit — confirmed before the kits — runs nothing until a goal that
// names one is confirmed (DECISIONS.md, entry 41): 409, and the container runs nothing.
func TestACourseWithNoKitRunsNothing(t *testing.T) {
	ide := testIDE()
	handler, store, id := withCourse(t, ide)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(store.Folder(id)), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	path, body := "/api/courses/"+id+"/run", `{"command":["abacus","count","."],"dir":"lesson"}`
	var refused map[string]string
	answer(t, postTo(t, handler, path, body, nil), http.StatusConflict, &refused)
	writeGoal(t, store, id, `{"subject":"S","why":"W","term":"T","finish":["F"]}`)
	answer(t, postTo(t, handler, path, body, nil), http.StatusConflict, &refused)
	if refused["error"] != "the course has no kit to run it in: the goal confirmed last names no kit: it was confirmed before a course had one" {
		t.Errorf("refused with %q", refused["error"])
	}
	writeGoal(t, store, id, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"slide-rule"}`)
	answer(t, postTo(t, handler, path, body, nil), http.StatusConflict, &refused)
	if len(ide.ran) != 0 {
		t.Errorf("the container ran %q", ide.ran)
	}
	writeGoal(t, store, id, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"`+kittest.ID+`"}`)
	var got container.Result
	answer(t, postTo(t, handler, path, body, nil), http.StatusOK, &got)
	if len(ide.ran) != 1 {
		t.Errorf("the container ran %q", ide.ran)
	}
}
