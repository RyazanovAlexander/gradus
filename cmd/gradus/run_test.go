package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// TestTheServerRunsACommandThroughGradus: gradus mcp, given gradus's address, runs a command of a
// lesson by asking gradus's own API, which runs it in the course's container, and says what it
// answered.
func TestTheServerRunsACommandThroughGradus(t *testing.T) {
	folder, call := newCourse(t, true)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	var asked []string
	gradus := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in workspace.RunInput
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &in); err != nil {
			t.Errorf("the body %s: %v", body, err)
		}
		asked = append(asked, r.URL.Path+" "+in.Dir+": "+strings.Join(in.Command, " "))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":0,"output":"ok  \tlesson\t1.2s\n","truncated":false,"timedOut":false}`)
	}))
	defer gradus.Close()

	s := serve(t, toolset.Server{Folder: folder, Call: call, Gradus: gradus.URL}.Args())
	text, failed := s.call(workspace.RunName, `{"command":["abacus","check","-strict","."],"dir":"lesson"}`)
	if failed || !strings.Contains(text, "abacus check -strict . exited with code 0. Its output:\nok  \tlesson\t1.2s\n") {
		t.Errorf("run gave %q, %v", text, failed)
	}
	if want := "/api/courses/" + filepath.Base(folder) + "/run lesson: abacus check -strict ."; len(asked) != 1 || asked[0] != want {
		t.Errorf("gradus was asked %q, want %q", asked, want)
	}
	s.end()
}
